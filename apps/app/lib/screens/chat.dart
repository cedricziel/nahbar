import 'package:flutter/foundation.dart';
import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';

import '../access.dart';
import '../app_state.dart';
import '../buttons.dart';
import '../chat_conversation_view.dart';
import '../chat_polling.dart';
import '../chat_room_actions.dart';
import '../chat_rooms.dart';
import '../chat_store.dart';
import '../chat_unsent.dart';
import '../theme.dart';
import '../widgets.dart';

/// Page widths from which the room stands beside the list, and the replies
/// beside the room.
const _listBesideWidth = 640.0;
const _repliesBesideWidth = 1000.0;

const _listWidth = 248.0;
const _repliesWidth = 360.0;

/// The office chat: the rooms, the room named in the URL and, with a
/// [messageId], the replies to that message. Narrow pages show one of them.
class ChatPage extends StatefulWidget {
  const ChatPage({super.key, this.roomId, this.messageId});

  static const path = '/chat';

  static String pathTo(String roomId, [String? messageId]) =>
      messageId == null ? '$path/$roomId' : '$path/$roomId/$messageId';

  final String? roomId;
  final String? messageId;

  @override
  State<ChatPage> createState() => _ChatPageState();
}

class _ChatPageState extends State<ChatPage> {
  ChatStore? _loadedFrom;

  /// Loads the rooms once per chat session.
  void _load(ChatStore store) {
    if (identical(store, _loadedFrom)) return;
    _loadedFrom = store;
    store.loadRooms();
  }

  @override
  Widget build(BuildContext context) => ListenableBuilder(
    listenable: appState,
    builder: (context, _) {
      final store = appState.chatStore;
      if (store == null) {
        return const Center(
          child: EmptyState(
            icon: Icons.forum_outlined,
            title: 'Kein Chat',
            message: 'Den Chat gibt es mit einem angemeldeten Zugang.',
          ),
        );
      }
      _load(store);
      return ListenableBuilder(
        listenable: store,
        builder: (context, _) => LayoutBuilder(
          builder: (context, constraints) =>
              _layout(context, store, constraints.maxWidth),
        ),
      );
    },
  );

  Widget _layout(BuildContext context, ChatStore store, double width) {
    final roomId = widget.roomId;
    final messageId = widget.messageId;
    final two = width >= _listBesideWidth;
    final three = width >= _repliesBesideWidth;
    final line = VerticalDivider(width: 1, color: context.colors.border);
    // Under the replies it stays where it was read, out of sight.
    final coverRoom = !three && messageId != null;
    final showReplies = roomId != null && messageId != null;

    final manages = appState.can('chatraeume.verwalten');
    final list = SingleChildScrollView(
      padding: const EdgeInsets.all(AppSpacing.sm),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          ChatUnsentList(
            messages: store.unsent,
            onDiscard: store.discardUnsent,
          ),
          _rooms(context, store, roomy: !two),
          ..._takeOvers(context, store, manages),
        ],
      ),
    );

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        // A narrow room has its own header with the way back.
        if (two || roomId == null)
          Padding(
            padding: EdgeInsets.fromLTRB(
              context.pageGutter,
              context.pageGutter,
              context.pageGutter,
              AppSpacing.md,
            ),
            child: PageHeader(
              title: 'Chat',
              subtitle: 'Absprachen der Mitarbeitenden',
              actions: [
                if (manages)
                  AppButton.primary(
                    label: 'Neuer Raum',
                    icon: Icons.add,
                    onPressed: () => _newRoom(context, store),
                  ),
              ],
            ),
          ),
        Divider(height: 1, color: context.colors.border),
        Expanded(
          child: !two && roomId == null
              ? list
              : Row(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    if (two) ...[
                      SizedBox(width: _listWidth, child: list),
                      line,
                    ],
                    if (roomId == null)
                      const Expanded(
                        child: Center(
                          child: SingleChildScrollView(
                            child: EmptyState(
                              icon: Icons.forum_outlined,
                              title: 'Wähle einen Raum',
                              message: 'Links stehen deine Räume.',
                            ),
                          ),
                        ),
                      ),
                    if (roomId != null)
                      Expanded(
                        key: const ValueKey('room'),
                        child: Stack(
                          fit: StackFit.expand,
                          children: [
                            Offstage(
                              offstage: coverRoom,
                              child: TickerMode(
                                enabled: !coverRoom,
                                child: _room(
                                  context,
                                  store,
                                  roomId,
                                  back: !two,
                                ),
                              ),
                            ),
                            if (coverRoom)
                              _replies(context, store, roomId, messageId),
                          ],
                        ),
                      ),
                    if (showReplies && three) ...[
                      line,
                      SizedBox(
                        width: _repliesWidth,
                        child: _replies(context, store, roomId, messageId),
                      ),
                    ],
                  ],
                ),
        ),
      ],
    );
  }

  Future<void> _newRoom(BuildContext context, ChatStore store) async {
    final id = await openNewRoom(context, store);
    if (id != null && context.mounted) context.go(ChatPage.pathTo(id));
  }

  /// Rooms nobody can manage any more, which the person may join.
  List<Widget> _takeOvers(
    BuildContext context,
    ChatStore store,
    bool manages,
  ) => [
    for (final room in store.rooms ?? const <ChatRoom>[])
      if (room.canTakeOver && manages)
        Padding(
          padding: const EdgeInsets.only(top: AppSpacing.sm),
          child: AppButton.secondary(
            label: '„${room.name}“ übernehmen',
            icon: Icons.person_add_alt,
            onPressed: () => _takeOver(context, store, room),
          ),
        ),
  ];

  Future<void> _takeOver(
    BuildContext context,
    ChatStore store,
    ChatRoom room,
  ) async {
    final confirmed = await confirmAction(
      context,
      title: '„${room.name}“ übernehmen?',
      message:
          'Du wirst Mitglied und siehst den bisherigen Verlauf. Die Übernahme '
          'wird im Raum vermerkt.',
      confirmLabel: 'Übernehmen',
    );
    if (!confirmed || !context.mounted) return;
    final taken = await runApiAction(context, () => store.takeOver(room.id));
    if (taken && context.mounted) context.go(ChatPage.pathTo(room.id));
  }

  Widget _rooms(BuildContext context, ChatStore store, {required bool roomy}) =>
      ChatRoomsOnScreen(
        store: store,
        child: _roomList(context, store, roomy: roomy),
      );

  Widget _roomList(
    BuildContext context,
    ChatStore store, {
    required bool roomy,
  }) {
    final rooms = store.rooms;
    if (rooms == null) {
      return store.roomsError == null
          ? const ChatRoomList.loading()
          : ChatRoomList.failed(
              onRetry: store.loadRooms,
              error: store.roomsError,
            );
    }
    return ChatRoomList(
      // Alone on a narrow page there is room for what was last written.
      style: roomy ? ChatRoomListStyle.roomy : ChatRoomListStyle.compact,
      rooms: [for (final room in rooms) room.view],
      selectedId: widget.roomId,
      onSelect: (room) => context.go(ChatPage.pathTo(room.id)),
    );
  }

  Widget _room(
    BuildContext context,
    ChatStore store,
    String roomId, {
    required bool back,
  }) {
    final room = store.room(roomId);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        _PaneHeader(
          title: room?.name ?? 'Raum',
          subtitle: room?.purpose ?? '',
          onBack: back ? () => context.go(ChatPage.path) : null,
          actions: room == null || !room.joined
              ? null
              : ChatRoomActions(
                  store: store,
                  room: room,
                  canManage: appState.can('chatraeume.verwalten'),
                ),
        ),
        Expanded(child: _conversation(context, store, roomId, null)),
      ],
    );
  }

  Widget _replies(
    BuildContext context,
    ChatStore store,
    String roomId,
    String messageId,
  ) => Column(
    crossAxisAlignment: CrossAxisAlignment.stretch,
    children: [
      _PaneHeader(
        title: 'Antworten',
        subtitle: store.room(roomId)?.name ?? '',
        onClose: () => context.go(ChatPage.pathTo(roomId)),
      ),
      Expanded(child: _conversation(context, store, roomId, messageId)),
    ],
  );

  Widget _conversation(
    BuildContext context,
    ChatStore store,
    String roomId,
    String? threadId,
  ) => ChatConversationView(
    key: ValueKey((roomId, threadId)),
    store: store,
    roomId: roomId,
    threadId: threadId,
    canDelete: appState.can('chatnachrichten.loeschen'),
    canLinkVisits: appState.can('einsaetze.lesen'),
    onOpenReplies: (id) => context.go(ChatPage.pathTo(roomId, id)),
    onThreadRoot: (id) => WidgetsBinding.instance.addPostFrameCallback((_) {
      if (context.mounted) context.replace(ChatPage.pathTo(roomId, id));
    }),
    onOpenVisit: (visit) {
      final path = '/visits/${visit.id}';
      // The card says nothing of the client to someone who may not open it.
      if (visit.id.isEmpty || !mayOpen(appState.access, path)) return;
      // The visit page only shows what the app has loaded.
      if (!appState.visits.any((v) => v.id == visit.id)) {
        showNotice(context, 'Diesen Einsatz findest du im Einsatzplan.');
        return;
      }
      context.push(path);
    },
    linkTo: kIsWeb
        ? (id) => Uri.base.replace(
            path: ChatPage.pathTo(roomId, id),
            query: null,
            fragment: null,
          )
        : null,
  );
}

/// The name above a room or the replies, with the way back on a narrow page or
/// a button to close.
class _PaneHeader extends StatelessWidget {
  const _PaneHeader({
    required this.title,
    required this.subtitle,
    this.onBack,
    this.onClose,
    this.actions,
  });

  final String title;
  final String subtitle;
  final VoidCallback? onBack;
  final VoidCallback? onClose;
  final Widget? actions;

  @override
  Widget build(BuildContext context) => Container(
    constraints: const BoxConstraints(minHeight: 56),
    padding: const EdgeInsets.symmetric(
      horizontal: AppSpacing.md,
      vertical: AppSpacing.xs,
    ),
    decoration: BoxDecoration(
      border: Border(bottom: BorderSide(color: context.colors.border)),
    ),
    child: Row(
      children: [
        if (onBack != null)
          AppIconButton(
            icon: Icons.arrow_back,
            tooltip: 'Zurück zu den Räumen',
            onPressed: onBack,
          ),
        Expanded(
          child: Semantics(
            header: true,
            child: Column(
              mainAxisSize: MainAxisSize.min,
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                EllipsisText(title, style: AppText.h2),
                if (subtitle.isNotEmpty)
                  EllipsisText(subtitle, style: context.smallText),
              ],
            ),
          ),
        ),
        ?actions,
        if (onClose != null)
          AppIconButton(
            icon: Icons.close,
            tooltip: 'Antworten schließen',
            onPressed: onClose,
          ),
      ],
    ),
  );
}
