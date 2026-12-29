import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';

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
import 'field.dart';

/// The page of a room, or with [messageId] of the replies to one of its
/// messages.
String fieldChatPath(String roomId, [String? messageId]) =>
    [FieldPage.chat.path, roomId, ?messageId].join('/');

/// The „Chat“ tab of the field app: the rooms of the person.
class FieldChatRooms extends StatefulWidget {
  const FieldChatRooms({super.key});

  @override
  State<FieldChatRooms> createState() => _FieldChatRoomsState();
}

class _FieldChatRoomsState extends State<FieldChatRooms> {
  @override
  void initState() {
    super.initState();
    appState.chatStore?.loadRooms();
  }

  @override
  Widget build(BuildContext context) {
    final store = appState.chatStore;
    if (store == null) return const SizedBox.shrink();
    return ChatRoomsOnScreen(
      store: store,
      child: ListenableBuilder(
        listenable: store,
        builder: (context, _) => PullToRefresh(
          onRefresh: store.loadRooms,
          child: ListView(
            physics: const AlwaysScrollableScrollPhysics(),
            padding: const EdgeInsets.all(AppSpacing.lg),
            children: [
              Wrap(
                alignment: WrapAlignment.spaceBetween,
                crossAxisAlignment: WrapCrossAlignment.center,
                spacing: AppSpacing.md,
                runSpacing: AppSpacing.sm,
                children: [
                  Semantics(
                    header: true,
                    child: Text('Räume', style: AppText.h1),
                  ),
                  if (appState.can('chatraeume.verwalten'))
                    AppButton.secondary(
                      label: 'Neuer Raum',
                      icon: Icons.add,
                      onPressed: () => _newRoom(store),
                    ),
                ],
              ),
              const SizedBox(height: AppSpacing.md),
              ChatUnsentList(
                messages: store.unsent,
                onDiscard: store.discardUnsent,
              ),
              _rooms(store),
            ],
          ),
        ),
      ),
    );
  }

  Future<void> _newRoom(ChatStore store) async {
    final id = await openNewRoom(context, store);
    if (id != null && mounted) context.go(fieldChatPath(id));
  }

  Widget _rooms(ChatStore store) {
    final rooms = store.rooms;
    if (rooms == null) {
      return store.roomsError == null
          ? const ChatRoomList.loading()
          : ChatRoomList.failed(
              error: store.roomsError,
              onRetry: store.loadRooms,
            );
    }
    return ChatRoomList(
      // Rooms to manage that the person is not in belong to the office.
      rooms: [
        for (final room in rooms)
          if (room.joined) room.view,
      ],
      style: ChatRoomListStyle.roomy,
      onSelect: (room) => context.go(fieldChatPath(room.id)),
    );
  }
}

/// A room, or a thread of it, over the whole screen with its own way back.
class FieldChatPage extends StatefulWidget {
  const FieldChatPage({super.key, required this.roomId, this.threadId});

  final String roomId;
  final String? threadId;

  @override
  State<FieldChatPage> createState() => _FieldChatPageState();
}

class _FieldChatPageState extends State<FieldChatPage> {
  @override
  void initState() {
    super.initState();
    // A linked room arrives without the list, which holds its name.
    final store = appState.chatStore;
    if (store?.room(widget.roomId) == null) store?.loadRooms();
  }

  void _openVisit(ChatVisitView visit) {
    // The visit page only shows what the field app has loaded.
    if (appState.visits.any((v) => v.id == visit.id)) {
      context.push('/visits/${visit.id}');
    } else {
      showNotice(context, 'Diesen Einsatz findest du unter „Woche“.');
    }
  }

  @override
  Widget build(BuildContext context) => ListenableBuilder(
    listenable: appState,
    builder: (context, _) {
      final store = appState.chatStore;
      if (store == null) return const Scaffold();
      final page = Scaffold(
        backgroundColor: context.colors.surface,
        appBar: AppBar(
          backgroundColor: context.colors.surface,
          leading: BackButton(onPressed: context.pop),
          titleSpacing: 0,
          title: ListenableBuilder(
            listenable: store,
            builder: (context, _) => _title(store.room(widget.roomId)?.name),
          ),
          actions: [
            if (widget.threadId == null)
              ListenableBuilder(
                listenable: store,
                builder: (context, _) => switch (store.room(widget.roomId)) {
                  final room? when room.joined => ChatRoomActions(
                    store: store,
                    room: room,
                    canManage: appState.can('chatraeume.verwalten'),
                  ),
                  _ => const SizedBox.shrink(),
                },
              ),
          ],
        ),
        body: SafeArea(
          top: false,
          // Another session starts the conversation over.
          child: KeyedSubtree(
            key: ObjectKey(store),
            child: _conversation(store),
          ),
        ),
      );
      return FieldFrame(phone: page, child: page);
    },
  );

  Widget _title(String? room) {
    final thread = widget.threadId != null;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      mainAxisSize: MainAxisSize.min,
      children: [
        EllipsisText(thread ? 'Antworten' : room ?? 'Raum', style: AppText.h3),
        if (thread && room != null)
          EllipsisText('in $room', style: context.smallText),
      ],
    );
  }

  Widget _conversation(ChatStore store) {
    final threadId = widget.threadId;
    return ChatConversationView(
      key: ValueKey((widget.roomId, threadId)),
      store: store,
      roomId: widget.roomId,
      threadId: threadId,
      canDelete: appState.can('chatnachrichten.loeschen'),
      canLinkVisits: appState.can('einsaetze.lesen'),
      onOpenReplies: (id) => context.go(fieldChatPath(widget.roomId, id)),
      // Not an entry of its own in the browser's history: back would return
      // to the reply and be sent on again.
      onThreadRoot: (id) => Router.neglect(
        context,
        () => context.go(fieldChatPath(widget.roomId, id)),
      ),
      onOpenVisit: (visit) {
        if (visit.id.isNotEmpty) _openVisit(visit);
      },
      // Only a web address can be shared; a role picks the view it opens.
      linkTo: Uri.base.scheme.startsWith('http')
          ? (id) => Uri.base.resolve('/chat/${widget.roomId}/$id')
          : null,
    );
  }
}
