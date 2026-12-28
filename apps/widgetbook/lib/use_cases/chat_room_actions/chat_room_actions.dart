import 'package:material_ui/material_ui.dart';
import 'package:nahbar/chat_room_actions.dart';
import 'package:nahbar/chat_store.dart';
import 'package:widgetbook/widgetbook.dart';

import '../../chat_fake.dart';
import '../../chat_fixtures.dart';
import '../../use_case.dart';

const _room = ChatRoom(
  id: 'room',
  name: 'Frühdienst',
  membership: ChatMembership.people,
  memberCount: 3,
);

class _WithStore extends StatefulWidget {
  const _WithStore(this.builder);

  final Widget Function(ChatStore store) builder;

  @override
  State<_WithStore> createState() => _WithStoreState();
}

class _WithStoreState extends State<_WithStore> {
  final _store = ChatStore(const FixtureChat(), me: chatNicole);

  @override
  void dispose() {
    _store.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) => widget.builder(_store);
}

WidgetbookUseCase _actions(
  String name, {
  ChatRoom room = _room,
  bool canManage = false,
}) => useCase(
  name,
  (_) => _WithStore(
    (store) => ChatRoomActions(store: store, room: room, canManage: canManage),
  ),
);

WidgetbookComponent chatRoomActions() => component('ChatRoomActions', [
  _actions('Mitglied'),
  _actions('mit Verwaltung', canManage: true),
  _actions(
    'stumm und archiviert',
    canManage: true,
    room: const ChatRoom(
      id: 'room',
      name: 'Sommerfest',
      membership: ChatMembership.people,
      memberCount: 1,
      muted: true,
      archived: true,
    ),
  ),
]);

WidgetbookComponent openNewRoomCase() => component('openNewRoom', [
  useCase(
    'Standard',
    (_) => _WithStore(
      (store) => trigger('Neuer Raum', (c) => openNewRoom(c, store)),
    ),
  ),
]);
