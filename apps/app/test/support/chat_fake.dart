import 'dart:async';

import 'package:nahbar/api_client.dart';
import 'package:nahbar/chat_store.dart';

/// A chat server in memory: histories by conversation, what was asked of it in
/// [calls], and [fail] to answer the next requests with an error.
class FakeChatApi implements ChatApi {
  final histories = <ChatKey, List<ChatEntry>>{};
  var roomList = <ChatRoom>[];
  var counted = const ChatCounters();
  final calls = <String>[];
  final keys = <String?>[];
  final sent = <({String id, ChatDraft draft, String? threadId})>[];
  Object? fail;

  /// Fail only the room list, or only the messages.
  Object? roomsFail;
  Object? messagesFail;

  /// Holds the answer to a send back until completed.
  Completer<void>? sendGate;
  var reactionsOnSend = const <ChatReaction>[];
  String? firstUnreadId;

  static ChatMessageView message(
    String id, {
    String text = 'Hallo',
    List<ChatReaction> reactions = const [],
  }) => ChatMessageView(
    id: id,
    author: const ChatPerson(id: 'o', name: 'Aylin'),
    at: DateTime(2026, 12, 1, 8),
    text: text,
    reactions: reactions,
  );

  void history(String roomId, List<String> ids, {String? threadId}) =>
      histories[(roomId: roomId, threadId: threadId)] = [
        for (final id in ids) message(id),
      ];

  void _call(String call) {
    calls.add(call);
    if (fail case final error?) throw error;
  }

  @override
  Future<List<ChatRoom>> rooms() async {
    _call('rooms');
    if (roomsFail case final error?) throw error;
    return roomList;
  }

  @override
  Future<ChatCounters> counters() async {
    _call('counters');
    return counted;
  }

  @override
  Future<ChatPage> messages(
    String roomId, {
    String? threadId,
    String? before,
    int limit = 50,
    bool poll = false,
  }) async {
    _call(
      'messages $roomId${threadId == null ? '' : '/$threadId'}'
      '${before == null ? '' : ' before $before'}'
      '${poll ? ' poll' : ''}',
    );
    if (messagesFail case final error?) throw error;
    final all = histories[(roomId: roomId, threadId: threadId)] ?? const [];
    final end = before == null
        ? all.length
        : all.indexWhere((e) => e.id == before);
    final start = end > limit ? end - limit : 0;
    return ChatPage(
      entries: all.sublist(start, end),
      root: threadId == null ? null : message(threadId),
      hasOlder: start > 0,
      firstUnreadId: firstUnreadId,
    );
  }

  @override
  Future<DateTime> send(
    String roomId,
    String id,
    ChatDraft draft, {
    String? threadId,
  }) async {
    _call('send $roomId $id');
    sent.add((id: id, draft: draft, threadId: threadId));
    (histories[(roomId: roomId, threadId: threadId)] ??= []).add(
      message(id, text: draft.text, reactions: reactionsOnSend),
    );
    await sendGate?.future;
    return DateTime(2026, 12, 1, 9);
  }

  @override
  Future<ChatMessageView> react(
    String roomId,
    String messageId,
    String emoji,
  ) async {
    _call('react $messageId $emoji');
    return message(
      messageId,
      reactions: [ChatReaction(emoji: emoji, count: 1, mine: true)],
    );
  }

  @override
  Future<ChatMessageView> delete(String roomId, String messageId) async {
    _call('delete $messageId');
    return ChatMessageView(
      id: messageId,
      author: const ChatPerson(id: 'o', name: 'Aylin'),
      at: DateTime(2026, 12, 1, 8),
      deletion: ChatDeletion(by: 'Karin', at: DateTime(2026, 12, 1, 9)),
    );
  }

  @override
  Future<void> markRead(String roomId, String messageId) async =>
      _call('read $roomId $messageId');

  @override
  Future<void> mute(String roomId, bool muted) async =>
      _call('mute $roomId $muted');

  var memberList = <ChatPerson>[];
  var offered = const ChatCandidates();
  final drafts = <ChatRoomDraft>[];
  List<String>? selection;

  @override
  Future<List<ChatPerson>> members(String roomId) async {
    _call('members $roomId');
    return memberList;
  }

  @override
  Future<ChatCandidates> candidates() async {
    _call('candidates');
    return offered;
  }

  @override
  Future<String> createRoom(ChatRoomDraft room, {String? key}) async {
    keys.add(key);
    _call('create ${room.name}');
    drafts.add(room);
    return 'new';
  }

  @override
  Future<void> updateRoom(String roomId, ChatRoomDraft room) async {
    _call('update $roomId');
    drafts.add(room);
  }

  @override
  Future<void> setSelection(String roomId, List<String> personIds) async {
    _call('selection $roomId');
    selection = personIds;
  }

  @override
  Future<void> takeOver(String roomId) async => _call('takeover $roomId');

  @override
  Future<void> archive(String roomId) async => _call('archive $roomId');

  @override
  Future<List<ChatVisitView>> visits(DateTime first, DateTime last) async =>
      const [];
}

const offline = ApiError('Der Server ist nicht erreichbar.');
