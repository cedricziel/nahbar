import 'dart:math';

import 'package:material_ui/material_ui.dart';

import 'chat_message.dart';
import 'chat_models.dart';
import 'models.dart';
import 'theme.dart';
import 'widgets.dart';

export 'chat_message.dart';

/// Messages of one author this close together share name and avatar.
const _groupWindow = Duration(minutes: 5);

/// How close to the oldest message the next page is asked for.
const _loadAhead = 200.0;

/// The history of a room, oldest first: a divider per day, „Neu“ before the
/// first unread message, messages grouped by author and the room's notes. It
/// opens at [firstUnreadId], else at the newest message. Give it a key per room,
/// so that another room starts over.
class ChatTimeline extends StatefulWidget {
  const ChatTimeline({
    super.key,
    required List<ChatEntry> this.entries,
    this.firstUnreadId,
    this.actions = const ChatActions(),
    this.controller,
    this.onLoadOlder,
    this.loadingOlder = false,
  }) : thread = false,
       onRetry = null,
       error = null;

  /// A message with its replies, from the top down.
  ChatTimeline.thread({
    super.key,
    required ChatMessageView root,
    required List<ChatMessageView> replies,
    this.actions = const ChatActions(),
    this.controller,
  }) : entries = [root, ...replies],
       thread = true,
       firstUnreadId = null,
       onLoadOlder = null,
       loadingOlder = false,
       onRetry = null,
       error = null;

  const ChatTimeline.loading({super.key})
    : entries = null,
      thread = false,
      firstUnreadId = null,
      actions = const ChatActions(),
      controller = null,
      onLoadOlder = null,
      loadingOlder = false,
      onRetry = null,
      error = null;

  const ChatTimeline.failed({
    super.key,
    required VoidCallback this.onRetry,
    this.error,
  }) : entries = null,
       thread = false,
       firstUnreadId = null,
       actions = const ChatActions(),
       controller = null,
       onLoadOlder = null,
       loadingOlder = false;

  final List<ChatEntry>? entries;
  final bool thread;

  /// The message „Neu“ stands before. Keep it while the room is open, so the
  /// divider does not move under the reader.
  final String? firstUnreadId;
  final ChatActions actions;

  /// The list runs from the newest message upwards: `jumpTo(0)` shows the
  /// newest, for instance after sending.
  final ScrollController? controller;

  /// Asked once when the reader nears the oldest message; null when there is
  /// nothing older.
  final VoidCallback? onLoadOlder;
  final bool loadingOlder;
  final VoidCallback? onRetry;
  final Object? error;

  @override
  State<ChatTimeline> createState() => _ChatTimelineState();
}

class _ChatTimelineState extends State<ChatTimeline> {
  final _unread = GlobalKey();
  ScrollController? _own;
  var _showedUnread = false;

  /// How many entries there were when older ones were last asked for.
  int? _askedAt;

  ScrollController get _scroll =>
      widget.controller ?? (_own ??= ScrollController());

  @override
  void initState() {
    super.initState();
    _openAtUnread();
  }

  @override
  void didUpdateWidget(ChatTimeline oldWidget) {
    super.didUpdateWidget(oldWidget);
    // A finished page, even a failed one, may be asked for again.
    if (oldWidget.loadingOlder && !widget.loadingOlder) _askedAt = null;
    _openAtUnread();
  }

  @override
  void dispose() {
    _own?.dispose();
    super.dispose();
  }

  void _openAtUnread() {
    if (_showedUnread ||
        widget.firstUnreadId == null ||
        (widget.entries?.isEmpty ?? true)) {
      return;
    }
    _showedUnread = true;
    _seekUnread();
  }

  /// The list builds only what is near the viewport, so it steps back a screen
  /// at a time until the divider exists.
  void _seekUnread() {
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (!mounted || !_scroll.hasClients) return;
      final position = _scroll.position;
      final divider = _unread.currentContext;
      if (divider != null) {
        Scrollable.ensureVisible(divider, alignment: 1);
      } else if (position.pixels < position.maxScrollExtent) {
        _scroll.jumpTo(
          min(
            position.pixels + position.viewportDimension,
            position.maxScrollExtent,
          ),
        );
        _seekUnread();
      }
    });
  }

  bool _onMetrics(ScrollMetrics metrics) {
    final load = widget.onLoadOlder;
    final count = widget.entries!.length;
    if (load != null &&
        !widget.loadingOlder &&
        _askedAt != count &&
        metrics.extentAfter < _loadAhead) {
      _askedAt = count;
      // Metrics arrive during layout, when the caller may not rebuild yet.
      WidgetsBinding.instance.addPostFrameCallback((_) {
        if (mounted) load();
      });
    }
    return false;
  }

  /// The rows from top to bottom, each with the key that keeps its state.
  List<(Key, Widget)> _rows() {
    final rows = <(Key, Widget)>[];
    if (widget.loadingOlder) {
      rows.add((
        const ValueKey('older'),
        const Padding(
          padding: EdgeInsets.all(AppSpacing.sm),
          child: Center(child: LoadingState.inline()),
        ),
      ));
    }
    ChatMessageView? previous;
    DateTime? day;
    for (final (index, entry) in widget.entries!.indexed) {
      if (day == null || !DateUtils.isSameDay(day, entry.at)) {
        day = entry.at;
        previous = null;
        final date = DateUtils.dateOnly(entry.at);
        rows.add((ValueKey(date), ChatDivider.day(date)));
      }
      switch (entry) {
        case ChatRoomNoteView():
          previous = null;
          rows.add((ValueKey(('note', entry.id)), ChatRoomNote(entry)));
        case ChatMessageView():
          if (entry.id == widget.firstUnreadId) {
            previous = null;
            rows.add((_unread, const ChatDivider.unread()));
          }
          final continued =
              previous != null &&
              previous.author.id == entry.author.id &&
              previous.deletion == null &&
              entry.deletion == null &&
              entry.at.difference(previous.at) <= _groupWindow;
          rows.add((
            ValueKey(entry.id),
            ChatMessage(
              message: entry,
              actions: widget.actions,
              continued: continued,
              inThread: widget.thread,
            ),
          ));
          previous = entry;
      }
      if (widget.thread && index == 0) {
        previous = null;
        rows.add((
          const ValueKey('replies'),
          ChatDivider.replies(widget.entries!.length - 1),
        ));
      }
    }
    return rows;
  }

  @override
  Widget build(BuildContext context) {
    if (widget.onRetry case final retry?) {
      return Center(
        child: LoadError(
          title: 'Nachrichten konnten nicht geladen werden.',
          error: widget.error,
          onRetry: retry,
        ),
      );
    }
    final entries = widget.entries;
    if (entries == null) {
      return const LoadingState(label: 'Nachrichten werden geladen');
    }
    if (entries.isEmpty) {
      return const Center(
        child: SingleChildScrollView(
          child: EmptyState(
            icon: Icons.forum_outlined,
            title: 'Noch keine Nachrichten',
            message: 'Hier hat noch niemand geschrieben.',
          ),
        ),
      );
    }
    final rows = _rows().reversed.toList();
    final indexes = {for (final (index, row) in rows.indexed) row.$1: index};
    final list = NotificationListener<ScrollMetricsNotification>(
      onNotification: (notification) => _onMetrics(notification.metrics),
      child: NotificationListener<ScrollUpdateNotification>(
        onNotification: (notification) => _onMetrics(notification.metrics),
        child: ListView.builder(
          controller: _scroll,
          reverse: true,
          shrinkWrap: widget.thread,
          padding: const EdgeInsets.symmetric(vertical: AppSpacing.sm),
          itemCount: rows.length,
          findChildIndexCallback: (key) => indexes[key],
          itemBuilder: (context, index) {
            final (key, child) = rows[index];
            return KeyedSubtree(key: key, child: child);
          },
        ),
      ),
    );
    // A short thread stays at the top instead of hanging above the composer.
    return widget.thread
        ? Align(alignment: Alignment.topCenter, child: list)
        : list;
  }
}

/// A line across the history: a day, the start of the unread messages or the
/// number of replies below a message.
class ChatDivider extends StatelessWidget {
  const ChatDivider.day(DateTime this.date, {super.key}) : replies = null;

  const ChatDivider.unread({super.key}) : date = null, replies = null;

  const ChatDivider.replies(int this.replies, {super.key}) : date = null;

  final DateTime? date;
  final int? replies;

  @override
  Widget build(BuildContext context) => LayoutBuilder(
    builder: (context, constraints) =>
        _line(context, maxLabelWidth: constraints.maxWidth * 0.7),
  );

  Widget _line(BuildContext context, {required double maxLabelWidth}) {
    final colors = context.colors;
    final line = Expanded(child: Divider(color: colors.border));
    const gap = SizedBox(width: AppSpacing.md);
    // The label takes what it needs; the lines share the rest of the width.
    Widget label(String text, TextStyle style) => ConstrainedBox(
      constraints: BoxConstraints(maxWidth: maxLabelWidth),
      child: Text(text, style: style, textAlign: TextAlign.center),
    );

    final children = switch ((date, replies)) {
      (final date?, _) => [
        line,
        gap,
        label('${weekdayDe(date)}, ${dateDe(date)}', context.labelText),
        gap,
        line,
      ],
      (_, final replies?) => [
        label(antworten(replies), context.labelText),
        gap,
        line,
      ],
      _ => [
        Expanded(child: Divider(color: colors.amber)),
        gap,
        label('Neu', context.labelText.copyWith(color: colors.amber)),
      ],
    };
    final row = Padding(
      padding: const EdgeInsets.symmetric(
        horizontal: AppSpacing.md,
        vertical: AppSpacing.xs,
      ),
      child: Row(children: children),
    );
    final unread = date == null && replies == null;
    return Semantics(
      container: true,
      header: true,
      label: unread ? 'Ab hier neu' : null,
      excludeSemantics: unread,
      child: row,
    );
  }
}

/// A line the system wrote into the room, with its time.
class ChatRoomNote extends StatelessWidget {
  const ChatRoomNote(this.note, {super.key});

  final ChatRoomNoteView note;

  @override
  Widget build(BuildContext context) => Padding(
    padding: const EdgeInsets.symmetric(
      horizontal: AppSpacing.md,
      vertical: AppSpacing.sm,
    ),
    child: Row(
      mainAxisAlignment: MainAxisAlignment.center,
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Icon(
          Icons.info_outline,
          size: AppIconSize.sm,
          color: context.colors.muted,
        ),
        const SizedBox(width: AppSpacing.sm),
        Flexible(
          child: Text(
            '${note.text} · ${timeDe(note.at)}',
            style: context.smallText,
          ),
        ),
      ],
    ),
  );
}
