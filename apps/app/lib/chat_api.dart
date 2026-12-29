/// The requests of the staff chat (`/chat/*`), mapped to the view models of
/// `chat_models.dart`.
library;

import 'api_client.dart' show ApiError;
import 'api_mapping.dart';
import 'chat_mapping.dart';
import 'chat_models.dart';

/// A room as the signed-in person sees it. Of a room they have not [joined]
/// only name, membership and size are known.
class ChatRoom {
  const ChatRoom({
    required this.id,
    required this.name,
    required this.membership,
    this.memberCount = 0,
    this.joined = true,
    this.canTakeOver = false,
    this.purpose = '',
    this.roleKeys = const [],
    this.general = false,
    this.archived = false,
    this.muted = false,
    this.unread = false,
    this.mentions = 0,
    this.preview,
    this.lastAt,
  });

  final String id;
  final String name;
  final ChatMembership membership;
  final int memberCount;
  final bool joined;
  final bool canTakeOver;
  final String purpose;
  final List<String> roleKeys;

  /// The room „Allgemein“, which keeps its name and cannot be archived.
  final bool general;
  final bool archived;
  final bool muted;
  final bool unread;
  final int mentions;
  final String? preview;
  final DateTime? lastAt;

  /// The row of `ChatRoomList`.
  ChatRoomView get view => joined
      ? ChatRoomView(
          id: id,
          name: name,
          unread: unread,
          mentions: mentions,
          muted: muted,
          archived: archived,
          preview: preview,
          lastAt: lastAt,
        )
      : ChatRoomView.notJoined(
          id: id,
          name: name,
          membership: membership,
          memberCount: memberCount,
          archived: archived,
        );

  ChatRoom withMuted(bool muted) => ChatRoom(
    id: id,
    name: name,
    membership: membership,
    memberCount: memberCount,
    joined: joined,
    canTakeOver: canTakeOver,
    purpose: purpose,
    roleKeys: roleKeys,
    general: general,
    archived: archived,
    muted: muted,
    unread: unread,
    mentions: mentions,
    preview: preview,
    lastAt: lastAt,
  );
}

/// A slice of a history, oldest first.
class ChatPage {
  const ChatPage({
    this.entries = const [],
    this.root,
    this.hasOlder = false,
    this.firstUnreadId,
  });

  final List<ChatEntry> entries;

  /// The message a thread hangs under; null for the history of a room.
  final ChatMessageView? root;
  final bool hasOlder;

  /// Where the unread part starts, if the API says.
  final String? firstUnreadId;
}

/// What the person has not read, over all their rooms.
class ChatCounters {
  const ChatCounters({this.mentions = 0, this.rooms = const {}});

  /// The number beside „Chat“.
  final int mentions;
  final Map<String, ({bool unread, int mentions})> rooms;
}

/// What „Neuer Raum“ offers.
class ChatCandidates {
  const ChatCandidates({this.people = const [], this.roles = const {}});

  final List<ChatPerson> people;
  final Map<String, String> roles;
}

/// The chat as the server offers it. [threadId] names the message whose
/// replies are meant; without it the history of the room is.
abstract interface class ChatApi {
  Future<List<ChatRoom>> rooms();
  Future<ChatCounters> counters();

  /// The newest [limit] entries, or those [before] one. [poll] marks a request
  /// the app repeats by itself, which stays out of the access log.
  Future<ChatPage> messages(
    String roomId, {
    String? threadId,
    String? before,
    int limit = 50,
    bool poll = false,
  });

  /// Sends a message under the id the caller chose; repeating it is harmless.
  /// Returns when the server took it.
  Future<DateTime> send(
    String roomId,
    String id,
    ChatDraft draft, {
    String? threadId,
  });

  /// Sets the reaction, or takes it back when it is already set.
  Future<ChatMessageView> react(String roomId, String messageId, String emoji);
  Future<ChatMessageView> delete(String roomId, String messageId);
  Future<void> markRead(String roomId, String messageId);
  Future<void> mute(String roomId, bool muted);
  Future<List<ChatPerson>> members(String roomId);
  Future<ChatCandidates> candidates();

  /// Returns the id of the new room.
  /// A [key] given again answers with the room made the first time.
  Future<String> createRoom(ChatRoomDraft room, {String? key});
  Future<void> updateRoom(String roomId, ChatRoomDraft room);

  /// Sets the chosen people of a room: of a room of people its members, of a
  /// room of roles those who keep having taken it over. Leaving one out removes
  /// them.
  Future<void> setSelection(String roomId, List<String> personIds);

  /// Joins a room in which nobody can manage it any more.
  Future<void> takeOver(String roomId);
  Future<void> archive(String roomId);

  /// The published visits from [first] to [last] the person may open.
  Future<List<ChatVisitView>> visits(DateTime first, DateTime last);
}

/// Sends one request with the session token and answers its JSON body.
typedef ChatRequest = Future<Json> Function(
  String path, {
  Object? data,
  Json? query,
  String? method,
  Map<String, String>? headers,
  bool emptyOk,
});

class HttpChatApi implements ChatApi {
  const HttpChatApi(this._request);

  final ChatRequest _request;

  static final _wellFormed = RegExp(r'^[A-Za-z0-9_-]+$');

  /// [id] as a path segment. One that is none came from a typed or forged link
  /// and must not reach another route.
  static String _id(String id) => _wellFormed.hasMatch(id)
      ? id
      : throw const ApiError('Das gibt es nicht.', status: 404);

  static String _room(String roomId) => '/chat/rooms/${_id(roomId)}';

  static String _messages(String roomId, String? threadId) => threadId == null
      ? '${_room(roomId)}/messages'
      : '${_room(roomId)}/messages/${_id(threadId)}/replies';

  @override
  Future<List<ChatRoom>> rooms() async =>
      jsonRows((await _request('/chat/rooms'))['items'])
          .map(chatRoomFromJson)
          .toList();

  @override
  Future<ChatCounters> counters() async =>
      chatCountersFromJson(await _request('/chat/counters'));

  @override
  Future<ChatPage> messages(
    String roomId, {
    String? threadId,
    String? before,
    int limit = 50,
    bool poll = false,
  }) async => chatPageFromJson(
    await _request(
      _messages(roomId, threadId),
      query: {'limit': limit, 'before': ?before, if (poll) 'poll': 'true'},
    ),
  );

  @override
  Future<DateTime> send(
    String roomId,
    String id,
    ChatDraft draft, {
    String? threadId,
  }) async {
    final receipt = await _request(
      _messages(roomId, threadId),
      data: {
        'id': id,
        'text': draft.text,
        'mentions': [
          for (final mention in draft.mentions)
            {
              'personId': mention.personId,
              'start': mention.start,
              'end': mention.end,
            },
        ],
        'visitId': ?draft.visit?.id,
      },
    );
    return DateTime.parse(receipt['at'] as String).toLocal();
  }

  @override
  Future<ChatMessageView> react(
    String roomId,
    String messageId,
    String emoji,
  ) async => chatMessageFromJson(
    await _request(
      '${_room(roomId)}/messages/${_id(messageId)}/reactions',
      data: {'emoji': emoji},
    ),
  );

  @override
  Future<ChatMessageView> delete(String roomId, String messageId) async =>
      chatMessageFromJson(
        await _request(
          '${_room(roomId)}/messages/${_id(messageId)}',
          method: 'DELETE',
        ),
      );

  @override
  Future<void> markRead(String roomId, String messageId) => _request(
    '${_room(roomId)}/read',
    data: {'messageId': messageId},
    emptyOk: true,
  );

  @override
  Future<void> mute(String roomId, bool muted) =>
      _request('${_room(roomId)}/mute', method: 'PUT', data: {'muted': muted});

  @override
  Future<List<ChatPerson>> members(String roomId) async =>
      jsonRows((await _request('${_room(roomId)}/members'))['items'])
          .map(chatPersonFromJson)
          .toList();

  @override
  Future<ChatCandidates> candidates() async =>
      chatCandidatesFromJson(await _request('/chat/candidates'));

  static Json _roomBody(ChatRoomDraft room) => {
    'name': room.name,
    'purpose': room.purpose,
    'kind': chatMembershipKinds[room.membership],
    if (room.membership == ChatMembership.roles) 'roleKeys': room.roleKeys,
    if (room.membership == ChatMembership.people) 'userIds': room.personIds,
  };

  @override
  Future<String> createRoom(ChatRoomDraft room, {String? key}) async =>
      (await _request(
            '/chat/rooms',
            data: _roomBody(room),
            headers: key == null ? null : {'Idempotency-Key': key},
          ))['id']
          as String;

  @override
  Future<void> updateRoom(String roomId, ChatRoomDraft room) =>
      _request(_room(roomId), method: 'PATCH', data: _roomBody(room));

  @override
  Future<void> setSelection(String roomId, List<String> personIds) =>
      _request(_room(roomId), method: 'PATCH', data: {'userIds': personIds});

  @override
  Future<void> takeOver(String roomId) =>
      _request('${_room(roomId)}/takeover', method: 'POST');

  @override
  Future<void> archive(String roomId) =>
      _request('${_room(roomId)}/archive', method: 'POST');

  /// A week at a time: one request for the whole period would stop at the
  /// API's limit and leave its end out.
  @override
  Future<List<ChatVisitView>> visits(DateTime first, DateTime last) async {
    final weeks = <Future<Json>>[];
    var from = first;
    while (!from.isAfter(last)) {
      final next = DateTime(from.year, from.month, from.day + 7);
      final end = DateTime(next.year, next.month, next.day - 1);
      weeks.add(
        _request(
          '/visits',
          query: {
            'from': apiDate(from),
            'to': apiDate(end.isAfter(last) ? last : end),
            'limit': 2000,
          },
        ),
      );
      from = next;
    }
    return [
      for (final week in await Future.wait(weeks))
        for (final row in jsonRows(week['items']))
          // A visit still to be replanned is not binding, and the API refuses
          // it.
          if (row['publishState'] != 'draft' &&
              row['status'] != 'cancelled' &&
              (row['replanReason'] ?? '') == '')
            chatVisitOptionFromJson(row),
    ];
  }
}
