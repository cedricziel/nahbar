import 'package:material_ui/material_ui.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/chat_conversation_view.dart';
import 'package:nahbar/chat_store.dart';
import 'package:widgetbook/widgetbook.dart';

import '../../chat_fixtures.dart';
import '../../use_case.dart';

/// A chat server that answers with the fixtures, or [refuse]s every page.
class _FixtureChat implements ChatApi {
  const _FixtureChat({this.archived = false, this.refuse});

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
  Future<List<ChatVisitView>> visits(DateTime first, DateTime last) async => [
    fixtureClientVisit,
  ];
}

class _Room extends StatefulWidget {
  const _Room({this.api = const _FixtureChat(), this.threadId});

  final _FixtureChat api;
  final String? threadId;

  @override
  State<_Room> createState() => _RoomState();
}

class _RoomState extends State<_Room> {
  late final _store = ChatStore(widget.api, me: chatPetra)..loadRooms();

  @override
  void dispose() {
    _store.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) => Align(
    alignment: Alignment.topLeft,
    child: ConstrainedBox(
      constraints: const BoxConstraints(maxWidth: 640),
      child: ChatConversationView(
        store: _store,
        roomId: 'room',
        threadId: widget.threadId,
        canDelete: true,
        canLinkVisits: true,
        onOpenReplies: (_) => tapped(context)(),
      ),
    ),
  );
}

WidgetbookComponent chatConversationView() => component(
  'ChatConversationView',
  [
    useCase('Raum', scroll: false, (_) => const _Room()),
    useCase(
      'Antworten',
      scroll: false,
      (_) => _Room(threadId: fixtureSwapRequest.id),
    ),
    useCase(
      'archiviert',
      scroll: false,
      (_) => const _Room(api: _FixtureChat(archived: true)),
    ),
    useCase(
      'nicht verfügbar',
      scroll: false,
      (_) => const _Room(api: _FixtureChat(refuse: ApiError('x', status: 403))),
    ),
    useCase(
      'Laden fehlgeschlagen',
      scroll: false,
      (_) => const _Room(
        api: _FixtureChat(refuse: ApiError('Der Server ist nicht erreichbar.')),
      ),
    ),
  ],
);
