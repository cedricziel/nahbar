import 'package:nahbar/api_client.dart';
import 'package:nahbar/chat_store.dart';

import 'chat_fixtures.dart';

/// A chat server that answers with the fixtures, or [refuse]s every page.
class FixtureChat implements ChatApi {
  const FixtureChat({this.archived = false, this.refuse});

  final bool archived;
  final ApiError? refuse;

  @override
  Future<List<ChatRoom>> rooms() async => [
    ChatRoom(
      id: 'room',
      name: 'Frühdienst',
      membership: ChatMembership.people,
      archived: archived,
    ),
  ];

  @override
  Future<ChatCounters> counters() async => const ChatCounters();

  @override
  Future<ChatPage> messages(
    String roomId, {
    String? threadId,
    String? before,
    int limit = 50,
    bool poll = false,
  }) async {
    if (refuse case final error?) throw error;
    return threadId == null
        ? ChatPage(entries: fixtureHistory)
        : ChatPage(entries: fixtureReplies, root: fixtureSwapRequest);
  }

  @override
  Future<DateTime> send(
    String roomId,
    String id,
    ChatDraft draft, {
    String? threadId,
  }) async => DateTime.now();

  @override
  Future<ChatMessageView> react(
    String roomId,
    String messageId,
    String emoji,
  ) async => fixtureGreeting;

  @override
  Future<ChatMessageView> delete(String roomId, String messageId) async =>
      fixtureGreeting;

  @override
  Future<void> markRead(String roomId, String messageId) async {}

  @override
  Future<void> mute(String roomId, bool muted) async {}

  @override
  Future<List<ChatPerson>> members(String roomId) async => const [
    chatPetra,
    chatNicole,
    chatThomas,
  ];

  @override
  Future<ChatCandidates> candidates() async => const ChatCandidates(
    people: [chatNicole, chatPetra, chatThomas, chatAylin, chatFatima],
    roles: fixtureRoomRoles,
  );

  @override
  Future<String> createRoom(ChatRoomDraft room, {String? key}) async => 'room';

  @override
  Future<void> updateRoom(String roomId, ChatRoomDraft room) async {}

  @override
  Future<void> setSelection(String roomId, List<String> personIds) async {}

  @override
  Future<void> takeOver(String roomId) async {}

  @override
  Future<void> archive(String roomId) async {}

  @override
  Future<List<ChatVisitView>> visits(DateTime first, DateTime last) async => [
    fixtureClientVisit,
  ];
}
