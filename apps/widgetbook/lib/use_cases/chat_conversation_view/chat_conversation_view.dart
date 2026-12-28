import 'package:material_ui/material_ui.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/chat_conversation_view.dart';
import 'package:nahbar/chat_store.dart';
import 'package:widgetbook/widgetbook.dart';

import '../../chat_fake.dart';
import '../../chat_fixtures.dart';
import '../../use_case.dart';

class _Room extends StatefulWidget {
  const _Room({this.api = const FixtureChat(), this.threadId});

  final FixtureChat api;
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
      (_) => const _Room(api: FixtureChat(archived: true)),
    ),
    useCase(
      'nicht verfügbar',
      scroll: false,
      (_) => const _Room(api: FixtureChat(refuse: ApiError('x', status: 403))),
    ),
    useCase(
      'Laden fehlgeschlagen',
      scroll: false,
      (_) => const _Room(
        api: FixtureChat(refuse: ApiError('Der Server ist nicht erreichbar.')),
      ),
    ),
  ],
);
