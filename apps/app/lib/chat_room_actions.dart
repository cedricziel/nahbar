/// What a person does with rooms: create one, and the actions in the header of
/// an open one. Office and field pages share them.
library;

import 'dart:convert';

import 'package:material_ui/material_ui.dart';
import 'package:uuid/uuid.dart';

import 'buttons.dart';
import 'chat_members.dart';
import 'chat_new_room.dart';
import 'chat_store.dart';
import 'theme.dart';
import 'widgets.dart';

/// The person as the candidates know them, with their roles.
ChatPerson _me(ChatStore store, List<ChatPerson> people) =>
    people.where((p) => p.id == store.me.id).firstOrNull ?? store.me;

/// Opens „Neuer Raum“ and returns the id of the room created, or null. Needs
/// `chatraeume.verwalten`.
Future<String?> openNewRoom(BuildContext context, ChatStore store) async {
  ChatCandidates? offered;
  await runApiAction(context, () async => offered = await store.candidates());
  final candidates = offered;
  if (candidates == null || !context.mounted) return null;
  String? id;
  // Trying the same room again must not create it twice. An edited one gets a
  // new key, or the server would answer with the room made before.
  String? tried;
  var key = '';
  await showNewRoomDialog(
    context,
    me: _me(store, candidates.people),
    people: candidates.people,
    roles: candidates.roles,
    onCreate: (room) async {
      final draft = jsonEncode([
        room.name,
        room.purpose,
        room.membership.name,
        [...room.roleKeys]..sort(),
        [...room.personIds]..sort(),
      ]);
      if (draft != tried) {
        tried = draft;
        key = const Uuid().v4();
      }
      id = await store.createRoom(room, key: key);
    },
  );
  return id;
}

/// Changes name, purpose and membership of a room the person is in.
Future<void> openEditRoom(
  BuildContext context,
  ChatStore store,
  ChatRoom room,
) async {
  ChatCandidates? offered;
  var members = const <ChatPerson>[];
  await runApiAction(context, () async {
    members = await store.members(room.id);
    offered = await store.candidates();
  });
  final candidates = offered;
  if (candidates == null || !context.mounted) return;
  // Those who cannot take part just now stay chosen unless left out.
  final people = [
    ...candidates.people,
    for (final member in members)
      if (member.inactive && !candidates.people.any((p) => p.id == member.id))
        member,
  ];
  await showDialog<bool>(
    context: context,
    builder: (_) => NewRoomDialog(
      me: _me(store, people),
      people: people,
      roles: candidates.roles,
      general: room.general,
      initial: ChatRoomDraft(
        name: room.name,
        purpose: room.purpose,
        membership: room.membership,
        roleKeys: room.roleKeys,
        personIds: room.membership == ChatMembership.people
            ? [for (final member in members) member.id]
            : const [],
      ),
      onCreate: (draft) => store.updateRoom(room.id, draft),
    ),
  );
}

/// The members of an open room and what the person may do with it: mute it, and
/// with [canManage] change or archive it.
class ChatRoomActions extends StatelessWidget {
  const ChatRoomActions({
    super.key,
    required this.store,
    required this.room,
    this.canManage = false,
  });

  final ChatStore store;
  final ChatRoom room;

  /// Whether the person holds `chatraeume.verwalten`.
  final bool canManage;

  String get _count =>
      room.memberCount == 1 ? '1 Person' : '${room.memberCount} Personen';

  Future<void> _members(BuildContext context) => showChatMembers(
    context,
    load: () => store.members(room.id),
    onRemove: canManage && !room.archived
        ? (person, members) => store.setSelection(room.id, [
            // Of a room of roles only those who took it over are chosen.
            for (final member in members)
              if (member.id != person.id &&
                  (room.membership == ChatMembership.people || member.inactive))
                member.id,
          ])
        : null,
  );

  Future<void> _archive(BuildContext context) async {
    final confirmed = await confirmAction(
      context,
      title: '„${room.name}“ archivieren?',
      message: 'Der Verlauf bleibt lesbar, neue Nachrichten sind nicht mehr möglich.',
      confirmLabel: 'Archivieren',
    );
    if (confirmed && context.mounted) {
      await runApiAction(context, () => store.archive(room.id));
    }
  }

  @override
  Widget build(BuildContext context) {
    final change = canManage && !room.archived;
    return Row(
      mainAxisSize: MainAxisSize.min,
      spacing: AppSpacing.xs,
      children: [
        AppButton.tertiary(
          label: _count,
          icon: Icons.group_outlined,
          size: ButtonSize.small,
          onPressed: () => _members(context),
        ),
        MenuAnchor(
          menuChildren: [
            MenuItemButton(
              leadingIcon: Icon(
                room.muted
                    ? Icons.notifications_outlined
                    : Icons.notifications_off_outlined,
              ),
              onPressed: () =>
                  runApiAction(context, () => store.mute(room.id, !room.muted)),
              child: Text(
                room.muted ? 'Stummschaltung aufheben' : 'Stummschalten',
              ),
            ),
            if (change)
              MenuItemButton(
                leadingIcon: const Icon(Icons.edit_outlined),
                onPressed: () => openEditRoom(context, store, room),
                child: const Text('Raum ändern'),
              ),
            if (change && !room.general)
              MenuItemButton(
                leadingIcon: const Icon(Icons.archive_outlined),
                onPressed: () => _archive(context),
                child: const Text('Archivieren'),
              ),
          ],
          builder: (context, menu, _) => AppIconButton(
            icon: Icons.more_vert,
            tooltip: 'Aktionen zum Raum',
            onPressed: () => menu.isOpen ? menu.close() : menu.open(),
          ),
        ),
      ],
    );
  }
}
