import 'package:flutter/foundation.dart';
import 'package:flutter/services.dart';
import 'package:material_ui/material_ui.dart';

import 'models.dart';
import 'theme.dart';
import 'chat_composer.dart';
import 'chat_store.dart';
import 'chat_timeline.dart';
import 'widgets.dart';

/// The history of a room, or with [threadId] a message with its replies, and
/// the field to write below it. It opens the conversation in [store] while it
/// is shown. Give it a key per room and thread.
class ChatConversationView extends StatefulWidget {
  const ChatConversationView({
    super.key,
    required this.store,
    required this.roomId,
    this.threadId,
    this.canDelete = false,
    this.canLinkVisits = false,
    this.onOpenReplies,
    this.onThreadRoot,
    this.onOpenVisit,
    this.linkTo,
  });

  final ChatStore store;
  final String roomId;
  final String? threadId;

  /// Whether the person holds `chatnachrichten.loeschen`.
  final bool canDelete;

  /// Whether the person reads visits and may therefore link one.
  final bool canLinkVisits;
  final void Function(String messageId)? onOpenReplies;

  /// Told when [threadId] names a reply, with the message its thread hangs
  /// under, which is where answers go.
  final void Function(String messageId)? onThreadRoot;
  final void Function(ChatVisitView visit)? onOpenVisit;

  /// The address of a message, to copy; null offers no link.
  final Uri Function(String messageId)? linkTo;

  @override
  State<ChatConversationView> createState() => _ChatConversationViewState();
}

class _ChatConversationViewState extends State<ChatConversationView> {
  late final ChatConversation _conversation;
  final _timeline = ChatTimelineController();
  var _members = const <ChatPerson>[];

  @override
  void initState() {
    super.initState();
    _conversation = widget.store.open(widget.roomId, threadId: widget.threadId);
    _conversation.addListener(_followRoot);
    _loadMembers();
  }

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    // Off while a page lies over this one.
    _conversation.covered = !TickerMode.valuesOf(context).enabled;
  }

  @override
  void dispose() {
    _conversation.removeListener(_followRoot);
    widget.store.close(_conversation);
    _timeline.dispose();
    super.dispose();
  }

  void _followRoot() {
    final root = _conversation.root?.id;
    if (root != null && root != widget.threadId) {
      widget.onThreadRoot?.call(root);
    }
  }

  /// Without them nobody can be mentioned; the timeline says what is wrong.
  Future<void> _loadMembers() async {
    try {
      final members = await widget.store.members(widget.roomId);
      if (!mounted) return;
      // Whoever cannot take part cannot be mentioned.
      setState(() => _members = [...members.where((m) => !m.inactive)]);
    } catch (_) {}
  }

  ChatActions _actions({required bool archived}) => ChatActions(
    onReact: archived
        ? null
        : (message, emoji) => runApiAction(
            context,
            () => _conversation.react(message.id, emoji),
          ),
    onOpenReplies: switch (widget.onOpenReplies) {
      final open? when widget.threadId == null => (message) => open(message.id),
      _ => null,
    },
    onCopyLink: widget.linkTo == null ? null : _copyLink,
    onDelete: widget.canDelete
        ? (message) =>
              runApiAction(context, () => _conversation.delete(message.id))
        : null,
    onDiscard: (message) => _conversation.discard(message.id),
    onOpenVisit: widget.onOpenVisit,
  );

  Future<void> _copyLink(ChatMessageView message) async {
    await Clipboard.setData(
      ClipboardData(text: '${widget.linkTo!(message.id)}'),
    );
    if (mounted) {
      showNotice(context, 'Link kopiert', kind: NoticeKind.success);
    }
  }

  void _send(ChatDraft draft) {
    _conversation.send(draft);
    _timeline.showNewest();
  }

  Widget _history(ChatActions actions) {
    final conversation = _conversation;
    final thread = widget.threadId != null;
    if (!conversation.loaded) {
      return conversation.error == null
          ? const ChatTimeline.loading()
          : ChatTimeline.failed(
              onRetry: conversation.refresh,
              error: conversation.error,
            );
    }
    // A key of its own, so that it starts with where the unread part begins.
    final key = ValueKey(conversation.key);
    final older = conversation.hasOlder ? conversation.loadOlder : null;
    if (thread) {
      final root = conversation.root;
      if (root == null) return const ChatTimeline.loading();
      return ChatTimeline.thread(
        key: key,
        root: root,
        replies: conversation.entries.whereType<ChatMessageView>().toList(),
        actions: actions,
        controller: _timeline,
        onLoadOlder: older,
        loadingOlder: conversation.loadingOlder,
        olderFailed: conversation.olderFailed,
        onAtEnd: (atEnd) => conversation.atEnd = atEnd,
      );
    }
    return ChatTimeline(
      key: key,
      entries: conversation.entries,
      firstUnreadId: conversation.firstUnreadId,
      actions: actions,
      controller: _timeline,
      onLoadOlder: older,
      loadingOlder: conversation.loadingOlder,
      olderFailed: conversation.olderFailed,
      onAtEnd: (atEnd) => conversation.atEnd = atEnd,
    );
  }

  @override
  Widget build(BuildContext context) => ListenableBuilder(
    listenable: Listenable.merge([widget.store, _conversation]),
    builder: (context, _) {
      if (_conversation.gone) {
        return const SingleChildScrollView(
          child: EmptyState(
            icon: Icons.lock_outline,
            title: 'Nicht verfügbar',
            message: 'Du gehörst nicht zu diesem Raum, oder es gibt ihn nicht.',
          ),
        );
      }
      final room = widget.store.room(widget.roomId);
      final archived = room?.archived ?? false;
      final thread = widget.threadId != null;
      return Column(
        children: [
          if (_conversation.asOf case final asOf?)
            Semantics(
              liveRegion: true,
              child: Padding(
                padding: const EdgeInsets.symmetric(
                  horizontal: AppSpacing.md,
                  vertical: AppSpacing.xs,
                ),
                child: Text(
                  '${_conversation.offline ? 'Keine Verbindung' : 'Nicht aktualisiert'} · Stand ${timeDe(asOf)}',
                  textAlign: TextAlign.center,
                  style: context.smallText,
                ),
              ),
            ),
          Expanded(
            child: _OwnContextMenu(
              child: _history(_actions(archived: archived)),
            ),
          ),
          ChatComposer(
            key: ValueKey(_conversation.key),
            hint: thread
                ? 'Antworten …'
                : room == null
                ? 'Nachricht schreiben'
                : 'Nachricht an ${room.name}',
            onSend: _send,
            members: _members,
            loadVisits: widget.canLinkVisits
                ? widget.store.linkableVisits
                : null,
            archived: archived,
            initialDraft: widget.store.draft(
              widget.roomId,
              threadId: widget.threadId,
            ),
            onChanged: (draft) => widget.store.saveDraft(
              widget.roomId,
              draft,
              threadId: widget.threadId,
            ),
          ),
        ],
      );
    },
  );
}

/// Keeps the browser's own menu away while the pointer is over the messages, so
/// that a right click opens theirs.
class _OwnContextMenu extends StatefulWidget {
  const _OwnContextMenu({required this.child});

  final Widget child;

  @override
  State<_OwnContextMenu> createState() => _OwnContextMenuState();
}

class _OwnContextMenuState extends State<_OwnContextMenu> {
  var _suppressed = false;

  void _suppress(bool suppress) {
    if (!kIsWeb || suppress == _suppressed) return;
    _suppressed = suppress;
    suppress
        ? BrowserContextMenu.disableContextMenu()
        : BrowserContextMenu.enableContextMenu();
  }

  @override
  void dispose() {
    _suppress(false);
    super.dispose();
  }

  @override
  Widget build(BuildContext context) => MouseRegion(
    onEnter: (_) => _suppress(true),
    onExit: (_) => _suppress(false),
    child: widget.child,
  );
}
