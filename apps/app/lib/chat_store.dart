/// The chat of one signed-in person: rooms, counters, open conversations and
/// what they have written but not yet sent. What has been received lives in
/// memory and goes with [ChatStore.dispose] at the end of the session; what
/// waits to be sent is kept in the [ChatOutbox].
library;

import 'dart:async';
import 'dart:convert';

import 'package:flutter/foundation.dart';
import 'package:uuid/uuid.dart';

import 'api_client.dart' show ApiError;
import 'chat_api.dart';
import 'chat_models.dart';

export 'chat_api.dart';
export 'chat_models.dart';

/// How often an open conversation is asked for news, and the counters.
const chatPollInterval = Duration(seconds: 5);
const chatCountersInterval = Duration(seconds: 60);

const _pageSize = 50;
const _pageMax = 200;

/// A room, or with [threadId] the replies below one of its messages.
typedef ChatKey = ({String roomId, String? threadId});

/// Keeps what one person has not sent yet on the device.
abstract interface class ChatOutbox {
  Future<String?> load();

  /// False when the device has no room for it.
  Future<bool> save(String json);
}

/// A message the server refused, to show also when its room is out of reach.
typedef ChatUnsent = ({
  String id,
  String room,
  DateTime at,
  String text,
  String reason,
  ChatVisitView? visit,
});

/// A message the server has not confirmed yet.
class _Pending {
  _Pending(this.key, this.draft, this.message, this.room);

  final ChatKey key;
  final ChatDraft draft;
  final String room;
  ChatMessageView message;

  /// Without the client and address of a linked visit, which stay off the
  /// device.
  Map<String, Object?> toJson() => {
    'id': message.id,
    'room': key.roomId,
    'roomName': room,
    'thread': key.threadId,
    'at': message.at.toUtc().toIso8601String(),
    'text': draft.text,
    'mentions': [
      for (final m in draft.mentions)
        {'person': m.personId, 'name': m.name, 'start': m.start, 'end': m.end},
    ],
    if (draft.visit case final visit?)
      'visit': {
        'id': visit.id,
        'start': visit.start.toUtc().toIso8601String(),
        'end': visit.end.toUtc().toIso8601String(),
        'service': visit.service,
      },
    'rejection': ?message.rejection,
  };

  static _Pending fromJson(Map<String, dynamic> data, ChatPerson me) {
    DateTime time(Object? value) => DateTime.parse(value as String).toLocal();
    final visit = data['visit'] as Map<String, dynamic>?;
    final draft = ChatDraft(
      text: data['text'] as String,
      mentions: [
        for (final m in data['mentions'] as List)
          ChatMention(
            personId: m['person'] as String,
            name: m['name'] as String,
            start: m['start'] as int,
            end: m['end'] as int,
            isMe: m['person'] == me.id,
          ),
      ],
      visit: visit == null
          ? null
          : ChatVisitView(
              id: visit['id'] as String,
              start: time(visit['start']),
              end: time(visit['end']),
              service: visit['service'] as String,
            ),
    );
    final rejection = data['rejection'] as String?;
    return _Pending(
      (roomId: data['room'] as String, threadId: data['thread'] as String?),
      draft,
      ChatMessageView(
        id: data['id'] as String,
        author: me,
        at: time(data['at']),
        text: draft.text,
        mentions: draft.mentions,
        visit: draft.visit,
        delivery: rejection == null
            ? ChatDelivery.waiting
            : ChatDelivery.rejected,
        rejection: rejection,
      ),
      data['roomName'] as String,
    );
  }
}

/// [message] under the same id, as far as sending it has got.
ChatMessageView _delivered(
  ChatMessageView message,
  ChatDelivery delivery, {
  DateTime? at,
  String? rejection,
  bool kept = true,
}) => ChatMessageView(
  id: message.id,
  author: message.author,
  at: at ?? message.at,
  text: message.text,
  mentions: message.mentions,
  visit: message.visit,
  delivery: delivery,
  rejection: rejection,
  kept: kept,
);

class ChatStore extends ChangeNotifier {
  ChatStore(
    this.api, {
    required this.me,
    String Function()? newId,
    DateTime Function()? now,
    this.outbox,
  }) : _newId = newId ?? const Uuid().v4,
       _now = now ?? DateTime.now {
    if (outbox != null) _restoring = _restore();
  }

  /// Where waiting and refused messages survive the session; null keeps them in
  /// memory only.
  final ChatOutbox? outbox;

  /// Set while the kept messages are being read, which go out first.
  Future<void>? _restoring;

  final ChatApi api;

  /// The signed-in person, as the author of their own messages.
  final ChatPerson me;
  final String Function() _newId;
  final DateTime Function() _now;

  /// Null until [loadRooms] answered once, in the server's order.
  List<ChatRoom>? get rooms => _rooms;
  List<ChatRoom>? _rooms;

  /// Why the latest [loadRooms] failed, or null.
  Object? get roomsError => _roomsError;
  Object? _roomsError;

  /// Unread mentions and replies to own messages, over all rooms: the number
  /// beside „Chat“.
  int get mentions => _mentions;
  int _mentions = 0;

  final _conversations = <ChatKey, ChatConversation>{};
  final _outbox = <_Pending>[];
  final _drafts = <ChatKey, ChatDraft>{};

  Timer? _countersTimer;
  Timer? _pollTimer;

  /// How many shells want the counters; the next starts before the last stops.
  var _holders = 0;

  /// How many room lists are on screen.
  var _lists = 0;
  var _foreground = true;
  var _sending = false;
  var _disposed = false;

  ChatRoom? room(String id) => _rooms?.where((r) => r.id == id).firstOrNull;

  /// What the server refused, oldest first.
  List<ChatUnsent> get unsent => [
    for (final pending in _outbox)
      if (pending.message.delivery == ChatDelivery.rejected)
        (
          id: pending.message.id,
          room: pending.room,
          at: pending.message.at,
          text: pending.message.text,
          reason: pending.message.rejection!,
          visit: pending.message.visit,
        ),
  ];

  /// How many messages have not reached the server, waiting or refused.
  int get unsentCount => _outbox.length;

  void discardUnsent(String id) {
    _outbox.removeWhere((pending) => pending.message.id == id);
    _keep();
    _outboxChanged();
    _schedule();
  }

  /// Tells every screen that may show a message of [_outbox].
  void _outboxChanged() {
    for (final conversation in _conversations.values) {
      conversation.notifyListeners();
    }
    notifyListeners();
  }

  Future<void> _restore() async {
    final restored = <_Pending>[];
    try {
      final raw = await outbox!.load() ?? '[]';
      for (final data in jsonDecode(raw) as List) {
        try {
          restored.add(_Pending.fromJson(data as Map<String, dynamic>, me));
        } on Object {
          // One damaged entry must not cost the others.
        }
      }
    } on Object {
      // What cannot be read cannot be sent.
    }
    _restoring = null;
    if (_disposed || restored.isEmpty) return;
    // Before anything written since, which waits its turn.
    _outbox.insertAll(0, restored);
    // What was written meanwhile has replaced them on the device.
    _keep();
    _outboxChanged();
    _schedule();
    unawaited(_flush());
  }

  /// Called after every change of [_outbox], never from [dispose]: the end of a
  /// session must not empty what the next one sends.
  void _keep() {
    if (_disposed || outbox == null) return;
    unawaited(_save(jsonEncode([for (final p in _outbox) p.toJson()])));
  }

  Future<void> _save(String json) async {
    final full = !await outbox!.save(json);
    if (_disposed || full == _full) return;
    _full = full;
    _outboxChanged();
  }

  /// The device did not take the latest [_keep].
  var _full = false;

  Future<void> loadRooms() async {
    try {
      final rooms = await api.rooms();
      final before = {
        for (final room in _rooms ?? const <ChatRoom>[])
          if (room.joined) room.id,
      };
      _rooms = rooms;
      _roomsError = null;
      // Only a room newly there: asking again about a thread that is not would
      // go on for ever.
      for (final conversation in _conversations.values.toList()) {
        final id = conversation.key.roomId;
        if (conversation.gone &&
            (!before.contains(id) || conversation._unconfirmed) &&
            room(id)?.joined == true) {
          conversation._revive();
        }
        conversation._unconfirmed = false;
      }
    } catch (error) {
      _roomsError = error;
      // The list kept here does not know yet what made a page go.
      for (final conversation in _conversations.values) {
        if (conversation.gone) conversation._unconfirmed = true;
      }
    }
    notifyListeners();
  }

  /// Takes over the counters; a failure keeps what is shown.
  /// An open room counted as unread is marked read again: the replies below
  /// its messages count towards it. Not after marking, which would go on.
  Future<void> refreshCounters({bool remark = true}) async {
    final ChatCounters counters;
    try {
      counters = await api.counters();
    } catch (_) {
      return;
    }
    if (_disposed) return;
    final rooms = _rooms;
    // An unread room may have newer messages that change no count. Only a
    // list on screen needs them: asking for it is written to the access log.
    final changed =
        rooms != null &&
        ((_lists > 0 && counters.rooms.values.any((r) => r.unread)) ||
            counters.rooms.keys.any((id) => room(id)?.joined != true) ||
            rooms.any((r) {
              if (!r.joined) return false;
              final now = counters.rooms[r.id];
              return now == null ||
                  now.unread != r.unread ||
                  now.mentions != r.mentions;
            }));
    if (_mentions != counters.mentions) {
      _mentions = counters.mentions;
      notifyListeners();
    }
    if (remark) {
      for (final conversation in _conversations.values.toList()) {
        if (conversation.key.threadId == null &&
            counters.rooms[conversation.key.roomId]?.unread == true) {
          conversation._readAgain();
        }
      }
    }
    // The last message of the list changed with them.
    if (changed) await loadRooms();
  }

  /// Asks for the counters now and every [chatCountersInterval], until as many
  /// [stop]s as starts have come.
  void start() {
    if (_disposed || _holders++ > 0) return;
    _schedule();
    if (_foreground) unawaited(refreshCounters());
  }

  void stop() {
    if (_holders > 0) _holders--;
    _schedule();
  }

  /// A room list came on screen; [hideRooms] when it leaves.
  void showRooms() => _lists++;

  void hideRooms() {
    if (_lists > 0) _lists--;
  }

  /// Nothing is asked for while the app is not on screen.
  set foreground(bool value) {
    if (value == _foreground || _disposed) return;
    _foreground = value;
    _schedule();
    if (!value) return;
    if (_holders > 0) unawaited(refreshCounters());
    _tick();
  }

  void _schedule() {
    final counters = _holders > 0 && _foreground && !_disposed;
    if (!counters) {
      _countersTimer?.cancel();
      _countersTimer = null;
    } else {
      _countersTimer ??= Timer.periodic(
        chatCountersInterval,
        (_) => unawaited(refreshCounters()),
      );
    }
    final polling =
        _foreground &&
        !_disposed &&
        (_outbox.any((p) => p.message.delivery == ChatDelivery.waiting) ||
            _conversations.values.any((c) => c._polled));
    if (!polling) {
      _pollTimer?.cancel();
      _pollTimer = null;
    } else {
      _pollTimer ??= Timer.periodic(chatPollInterval, (_) => _tick());
    }
  }

  void _tick() {
    unawaited(_flush());
    for (final conversation in _conversations.values.toList()) {
      if (conversation._polled) {
        unawaited(conversation.refresh(poll: true));
      }
    }
  }

  /// The conversation of a room or thread, loaded and polled until [close].
  /// Each call needs its own [close].
  ChatConversation open(String roomId, {String? threadId}) {
    final key = (roomId: roomId, threadId: threadId);
    final conversation = _conversations[key] ??= ChatConversation._(this, key);
    if (conversation._open++ == 0) {
      // Loads anew, to learn where the unread part starts now, and asks again
      // about a room the person may have joined since.
      conversation
        .._gone = false
        .._error = null
        .._loaded = false
        .._answered = false
        .._firstUnreadId = null
        .._covered = false
        .._atEnd = false
        .._readUpTo = null;
      unawaited(conversation.refresh());
    }
    _schedule();
    return conversation;
  }

  /// The history stays in memory for the next [open].
  void close(ChatConversation conversation) {
    if (conversation._open > 0) conversation._open--;
    _schedule();
    // What was written there is the preview in the list now.
    if (conversation._open == 0) _reloadRooms();
  }

  /// Keeps a list that is shown in step with what has happened to a room.
  void _reloadRooms() {
    if (_rooms != null && !_disposed) unawaited(loadRooms());
  }

  /// A room may have been archived, or the person removed from it, meanwhile.
  Future<T> _orReload<T>(Future<T> action) async {
    try {
      return await action;
    } on ApiError catch (error) {
      if (const [403, 404, 409].contains(error.status)) _reloadRooms();
      rethrow;
    }
  }

  /// What was typed and not sent, kept per room and thread.
  ChatDraft? draft(String roomId, {String? threadId}) =>
      _drafts[(roomId: roomId, threadId: threadId)];

  void saveDraft(String roomId, ChatDraft draft, {String? threadId}) {
    final key = (roomId: roomId, threadId: threadId);
    if (draft.text.isEmpty && draft.visit == null) {
      _drafts.remove(key);
    } else {
      _drafts[key] = draft;
    }
  }

  Future<List<ChatPerson>> members(String roomId) => api.members(roomId);

  Future<void> mute(String roomId, bool muted) async {
    await api.mute(roomId, muted);
    _rooms = [
      for (final room in _rooms ?? const <ChatRoom>[])
        room.id == roomId ? room.withMuted(muted) : room,
    ];
    notifyListeners();
  }

  Future<ChatCandidates> candidates() => api.candidates();

  /// Creates the room and returns its id once the list holds it.
  /// A [key] given again creates the room only once.
  Future<String> createRoom(ChatRoomDraft room, {String? key}) async {
    final id = await api.createRoom(room, key: key);
    await loadRooms();
    return id;
  }

  Future<void> updateRoom(String roomId, ChatRoomDraft room) =>
      _thenReload(roomId, api.updateRoom(roomId, room));

  Future<void> setSelection(String roomId, List<String> personIds) =>
      _thenReload(roomId, api.setSelection(roomId, personIds));

  Future<void> takeOver(String roomId) =>
      _thenReload(roomId, api.takeOver(roomId));

  Future<void> archive(String roomId) =>
      _thenReload(roomId, api.archive(roomId));

  /// A changed room shows in the list, and its history holds a new note.
  Future<void> _thenReload(String roomId, Future<void> change) async {
    await change;
    for (final conversation in _conversations.values) {
      if (conversation.key.roomId == roomId) {
        conversation
          .._gone = false
          ..refresh(poll: true).ignore();
      }
    }
    await loadRooms();
    _schedule();
  }

  /// The visits to offer for linking: last week to four weeks ahead.
  Future<List<ChatVisitView>> linkableVisits() {
    final today = _now();
    return api.visits(
      DateTime(today.year, today.month, today.day - 7),
      DateTime(today.year, today.month, today.day + 28),
    );
  }

  void _queue(ChatKey key, ChatDraft draft) {
    _outbox.add(
      _Pending(
        key,
        draft,
        ChatMessageView(
          id: _newId(),
          author: me,
          at: _now(),
          text: draft.text,
          mentions: draft.mentions,
          visit: draft.visit,
          delivery: ChatDelivery.waiting,
        ),
        room(key.roomId)?.name ?? 'Raum',
      ),
    );
    _keep();
    _conversations[key]?.notifyListeners();
    _schedule();
    unawaited(_flush());
  }

  /// Sends what waits, oldest first and one at a time. A message that could not
  /// reach the server holds back the later ones until the next try.
  Future<void> _flush() async {
    if (_sending) return;
    _sending = true;
    try {
      // Kept messages are older than anything written now.
      if (_restoring case final restoring?) await restoring;
      while (!_disposed) {
        final next = _outbox
            .where((p) => p.message.delivery == ChatDelivery.waiting)
            .firstOrNull;
        if (next == null || !await _deliver(next)) break;
      }
    } finally {
      _sending = false;
      _schedule();
    }
  }

  /// False when the server could not be reached.
  Future<bool> _deliver(_Pending pending) async {
    final (:roomId, :threadId) = pending.key;
    final waiting = pending.message;
    try {
      final at = await api.send(
        roomId,
        waiting.id,
        pending.draft,
        threadId: threadId,
      );
      // Should the session have ended meanwhile, the message stays kept and
      // goes out again under its id, which the server stores once.
      if (_disposed) return false;
      _outbox.remove(pending);
      _keep();
      // What a poll has loaded already may be newer than what was sent.
      final conversation = _conversations[pending.key];
      if (conversation != null) {
        conversation._history.any((entry) => entry.id == waiting.id)
            ? conversation.notifyListeners()
            : conversation._put(_delivered(waiting, ChatDelivery.sent, at: at));
      }
      if (_rooms != null) unawaited(loadRooms());
      return true;
    } catch (error) {
      final refusal = _refusal(error, waiting);
      if (refusal == null || _disposed) return false;
      if (error case ApiError(status: 403 || 404 || 409)) _reloadRooms();
      pending.message = _delivered(
        waiting,
        ChatDelivery.rejected,
        rejection: refusal,
      );
      _keep();
      _conversations[pending.key]?.notifyListeners();
      notifyListeners();
      return true;
    }
  }

  /// Why the server refused the message, or null when trying again may work.
  static String? _refusal(Object error, ChatMessageView message) {
    if (error is! ApiError) return null;
    return switch (error.status) {
      null || 401 || 408 || 429 => null,
      >= 500 => null,
      404 => 'Du gehörst nicht mehr zu diesem Raum.',
      409 => 'Der Raum ist archiviert.',
      422 when message.text.runes.length > 4000 => 'Die Nachricht ist zu lang.',
      _ => error.message,
    };
  }

  @override
  void notifyListeners() {
    if (!_disposed) super.notifyListeners();
  }

  @override
  void dispose() {
    _disposed = true;
    _schedule();
    for (final conversation in _conversations.values) {
      conversation.dispose();
    }
    _conversations.clear();
    _outbox.clear();
    _drafts.clear();
    _rooms = null;
    super.dispose();
  }
}

/// One room or thread as a `ChatTimeline` shows it.
class ChatConversation extends ChangeNotifier {
  ChatConversation._(this._store, this.key);

  final ChatStore _store;
  final ChatKey key;

  var _history = <ChatEntry>[];
  var _open = 0;
  var _disposed = false;
  var _refreshing = false;

  /// Counts the changes made here, so that an answer asked for before one of
  /// them does not undo it.
  var _changes = 0;
  String? _readUpTo;

  /// Whether a page has arrived; until then [error] or loading is shown.
  bool get loaded => _loaded;
  var _loaded = false;

  /// Whether a page has arrived since opening. [loaded] is also true when only
  /// the history of an earlier opening is shown.
  var _answered = false;

  /// Why nothing could be loaded, or null.
  Object? get error => _error;
  Object? _error;

  /// Since when what is shown has not been confirmed, while the latest request
  /// failed; null otherwise.
  DateTime? get asOf => _failing ? _answeredAt : null;
  DateTime? _answeredAt;
  var _failing = false;

  /// Whether that latest request reached no server.
  bool get offline => _failing && _unreachable;
  var _unreachable = false;

  /// The person left the room or it is gone; nothing more is asked for.
  bool get gone => _gone;
  var _gone = false;

  /// Gone, and the list has failed to load since.
  var _unconfirmed = false;

  /// Another page lies over the view: nothing is asked for or marked read.
  set covered(bool value) {
    if (value == _covered || _disposed) return;
    _covered = value;
    _store._schedule();
    if (_polled) unawaited(refresh(poll: true));
  }

  var _covered = false;

  /// The view shows the newest entry. Only then is the conversation marked
  /// read, and only up to what was there: another newest entry has to be seen
  /// first.
  set atEnd(bool value) {
    if (_disposed) return;
    _atEnd = value;
    if (value) unawaited(_markRead());
  }

  var _atEnd = false;

  bool get _polled => _open > 0 && !_gone && !_covered;

  /// The message a thread hangs under.
  ChatMessageView? get root => _root;
  ChatMessageView? _root;

  bool get hasOlder => _hasOlder;
  var _hasOlder = false;
  bool get loadingOlder => _loadingOlder;
  var _loadingOlder = false;
  bool get olderFailed => _olderFailed;
  var _olderFailed = false;

  /// Where „Neu“ stands; fixed from opening until closing.
  String? get firstUnreadId => _firstUnreadId;
  String? _firstUnreadId;

  /// Oldest first, what is still waiting or was refused at the end. In a thread
  /// these are the replies without the [root].
  List<ChatEntry> get entries {
    if (_store._outbox.isEmpty) return _history;
    final known = {for (final entry in _history) entry.id};
    return [
      ..._history,
      for (final pending in _store._outbox)
        if (pending.key == key && !known.contains(pending.message.id))
          _store._full && pending.message.delivery == ChatDelivery.waiting
              ? _delivered(pending.message, ChatDelivery.waiting, kept: false)
              : pending.message,
    ];
  }

  /// Asks for the newest entries. [poll] is for the app's own repetition.
  Future<void> refresh({bool poll = false}) async {
    if (_refreshing || _disposed) return;
    _refreshing = true;
    final changes = _changes;
    final first = !_answered;
    try {
      final page = await _store.api.messages(
        key.roomId,
        threadId: key.threadId,
        // As many as are shown, so that reactions and deletions arrive.
        limit: _history.length.clamp(_pageSize, _pageMax),
        poll: poll && _loaded,
      );
      if (_disposed) return;
      if (changes != _changes) {
        // Asked before a change made here: ask again.
        _refreshing = false;
        return await refresh(poll: poll);
      }
      _merge(page);
      if (first || !poll) _firstUnreadId ??= page.firstUnreadId;
      _error = null;
      _gone = false;
      _loaded = true;
      _answered = true;
      _answeredAt = _store._now();
      _failing = false;
      notifyListeners();
      await _markRead();
    } catch (error) {
      if (_disposed) return;
      if (error is ApiError && (error.status == 403 || error.status == 404)) {
        _gone = true;
        _history = [];
        _root = null;
        _error = error;
        _answeredAt = null;
        _failing = false;
        _store._schedule();
        _store._reloadRooms();
        notifyListeners();
      } else if (_answeredAt != null) {
        // What was loaded before stays readable, an empty room too.
        _loaded = true;
        _failing = true;
        _unreachable = error is ApiError && error.status == null;
        notifyListeners();
      } else if (!_loaded) {
        _error = error;
        notifyListeners();
      }
    } finally {
      _refreshing = false;
    }
  }

  /// Puts the newest page over what is shown and keeps older entries, unless
  /// more arrived than a page holds.
  void _merge(ChatPage page) {
    if (_loaded && page.entries.lastOrNull?.id != _history.lastOrNull?.id) {
      _atEnd = false;
    }
    _root = page.root ?? _root;
    final first = page.entries.firstOrNull?.id;
    final at = _history.indexWhere((entry) => entry.id == first);
    if (at > 0) {
      _history = [..._history.take(at), ...page.entries];
    } else {
      _history = [...page.entries];
      _hasOlder = page.hasOlder;
    }
  }

  Future<void> _markRead() async {
    final newest = _history.lastOrNull?.id;
    if (newest == null || newest == _readUpTo) return;
    if (_open == 0 || _covered || !_atEnd || !_store._foreground) return;
    try {
      await _store.api.markRead(key.roomId, newest);
    } catch (_) {
      return;
    }
    _readUpTo = newest;
    // Its replies count towards the room.
    if (key.threadId != null) {
      _store._conversations[(roomId: key.roomId, threadId: null)]?._readAgain();
    }
    await _store.refreshCounters(remark: false);
  }

  /// The person is in the room again.
  void _revive() {
    if (_open == 0 || _disposed) return;
    _gone = false;
    _error = null;
    _loaded = false;
    _answered = false;
    _atEnd = false;
    _readUpTo = null;
    notifyListeners();
    _store._schedule();
    unawaited(refresh());
  }

  void _readAgain() {
    _readUpTo = null;
    unawaited(_markRead());
  }

  /// Loads the page before the oldest entry.
  Future<void> loadOlder() async {
    final oldest = _history.firstOrNull?.id;
    if (oldest == null || !_hasOlder || _loadingOlder) return;
    _loadingOlder = true;
    _olderFailed = false;
    notifyListeners();
    try {
      final page = await _store.api.messages(
        key.roomId,
        threadId: key.threadId,
        before: oldest,
      );
      if (_disposed) return;
      _changes++;
      final known = {for (final entry in _history) entry.id};
      _history = [
        ...page.entries.where((entry) => !known.contains(entry.id)),
        ..._history,
      ];
      _hasOlder = page.hasOlder;
    } catch (_) {
      _olderFailed = true;
    }
    _loadingOlder = false;
    notifyListeners();
  }

  /// Shows the message as waiting at once and sends it.
  void send(ChatDraft draft) => _store._queue(key, draft);

  /// Tries a refused or waiting message again.
  void retry(String id) {
    for (final pending in _store._outbox) {
      if (pending.message.id == id) {
        pending.message = _delivered(pending.message, ChatDelivery.waiting);
      }
    }
    _store._keep();
    notifyListeners();
    _store._schedule();
    unawaited(_store._flush());
  }

  /// Drops a waiting or refused message.
  void discard(String id) => _store.discardUnsent(id);

  /// Sets or takes back a reaction on a message or the [root]. Throws when the
  /// server refuses.
  Future<void> react(String messageId, String emoji) async => _put(
    await _store._orReload(_store.api.react(key.roomId, messageId, emoji)),
  );

  /// Removes the content of a message for good. Throws when the server refuses.
  Future<void> delete(String messageId) async {
    _put(await _store._orReload(_store.api.delete(key.roomId, messageId)));
    _store._reloadRooms();
  }

  /// Puts a message in place of the one of its id, or at the end.
  void _put(ChatMessageView message) {
    if (_disposed) return;
    _changes++;
    if (_root?.id == message.id) {
      _root = message;
    } else {
      final at = _history.indexWhere((entry) => entry.id == message.id);
      if (at >= 0) {
        _history = [..._history]..[at] = message;
      } else if (_loaded) {
        _history = [..._history, message];
      }
    }
    notifyListeners();
  }

  @override
  void notifyListeners() {
    if (!_disposed) super.notifyListeners();
  }

  @override
  void dispose() {
    _disposed = true;
    super.dispose();
  }
}
