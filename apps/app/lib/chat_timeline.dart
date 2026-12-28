import 'dart:math';

import 'package:flutter/rendering.dart' show ScrollDirection;
import 'package:material_ui/material_ui.dart';

import 'buttons.dart';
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

/// Lets the screen bring a [ChatTimeline] to its newest entry, for instance
/// after the person sent a message while reading further up.
class ChatTimelineController extends ChangeNotifier {
  void showNewest() => notifyListeners();
}

/// The history of a room, oldest first: a divider per day, „Neu“ before the
/// first unread entry, messages grouped by author and the room's notes. It
/// opens at [firstUnreadId], else at the newest entry. A reader at the newest
/// entry follows what arrives; one further up is left where they are. Give it a
/// key per room, so that another room starts over.
class ChatTimeline extends StatefulWidget {
  const ChatTimeline({
    super.key,
    required List<ChatEntry> this.entries,
    this.firstUnreadId,
    this.actions = const ChatActions(),
    this.controller,
    this.onLoadOlder,
    this.loadingOlder = false,
    this.olderFailed = false,
  }) : thread = false,
       onRetry = null,
       error = null;

  /// A message with its replies, from the top down. It opens at the message;
  /// older replies are asked for with a button.
  ChatTimeline.thread({
    super.key,
    required ChatMessageView root,
    required List<ChatMessageView> replies,
    this.actions = const ChatActions(),
    this.controller,
    this.onLoadOlder,
    this.loadingOlder = false,
    this.olderFailed = false,
  }) : entries = [root, ...replies],
       thread = true,
       firstUnreadId = null,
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
      olderFailed = false,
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
       loadingOlder = false,
       olderFailed = false;

  final List<ChatEntry>? entries;
  final bool thread;

  /// The entry „Neu“ stands before. Keep it while the room is open, so the
  /// divider does not move under the reader. While it is not among [entries],
  /// older ones are asked for until it is.
  final String? firstUnreadId;
  final ChatActions actions;
  final ChatTimelineController? controller;

  /// Loads the page before the oldest entry, or in a thread the older replies;
  /// null when there is nothing older. Asked once per page.
  final VoidCallback? onLoadOlder;
  final bool loadingOlder;

  /// The last [onLoadOlder] failed: a retry is offered instead of asking again.
  final bool olderFailed;
  final VoidCallback? onRetry;
  final Object? error;

  @override
  State<ChatTimeline> createState() => _ChatTimelineState();
}

/// Tells entries apart: an id is unique only among entries of its kind.
typedef _EntryKey = (bool, String);

_EntryKey _keyOf(ChatEntry entry) => (entry is ChatRoomNoteView, entry.id);

class _ChatTimelineState extends State<ChatTimeline> {
  static const _center = ValueKey('center');

  final _unread = GlobalKey();
  final _scroll = ScrollController();

  /// The newest entry that was there when the reader last was at the newest.
  /// What arrived after it lies beyond the centre of the list, where it grows
  /// without moving what is being read.
  _EntryKey? _anchor;

  /// Whether the list still has to be brought to „Neu“.
  late var _seeking = widget.firstUnreadId != null;

  /// The oldest entry when older ones were last asked for.
  _EntryKey? _askedBefore;

  @override
  void initState() {
    super.initState();
    widget.controller?.addListener(_showNewest);
    _anchor = _newest;
    _openAtUnread();
  }

  @override
  void didUpdateWidget(ChatTimeline oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.controller != widget.controller) {
      oldWidget.controller?.removeListener(_showNewest);
      widget.controller?.addListener(_showNewest);
    }
    widget.thread ? _followThread(oldWidget) : _follow(oldWidget);
    _openAtUnread();
  }

  @override
  void dispose() {
    widget.controller?.removeListener(_showNewest);
    _scroll.dispose();
    super.dispose();
  }

  _EntryKey? get _newest {
    final entries = widget.entries;
    return entries == null || entries.isEmpty ? null : _keyOf(entries.last);
  }

  /// Moves the anchor along with a reader at the newest entry.
  void _follow(ChatTimeline oldWidget) {
    if (!_scroll.hasClients ||
        _scroll.position.pixels <= _scroll.position.minScrollExtent + 1) {
      _anchor = _newest;
      // The newest entry is at offset zero again.
      if (_scroll.hasClients && _scroll.position.pixels != 0) {
        _scroll.position.correctPixels(0);
      }
      return;
    }
    final keys = {for (final entry in widget.entries ?? []) _keyOf(entry)};
    if (keys.contains(_anchor)) return;
    // It is gone, e.g. a waiting message that got its id from the server.
    _anchor =
        oldWidget.entries?.map(_keyOf).where(keys.contains).lastOrNull ??
        _newest;
  }

  /// A reply arriving while the thread is read to its end stays in view.
  void _followThread(ChatTimeline oldWidget) {
    final added =
        _newest != null &&
        oldWidget.entries?.lastOrNull != null &&
        _keyOf(oldWidget.entries!.last) != _newest;
    if (!added || !_scroll.hasClients) return;
    final position = _scroll.position;
    if (position.maxScrollExtent > 0 &&
        position.pixels >= position.maxScrollExtent - 1) {
      _toEnd();
    }
  }

  void _showNewest() {
    _seeking = false;
    if (widget.thread) return _toEnd();
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (!mounted || !_scroll.hasClients) return;
      setState(() => _anchor = _newest);
      _scroll.jumpTo(0);
    });
    WidgetsBinding.instance.ensureVisualUpdate();
  }

  /// The length of a lazy list is an estimate until its end is built.
  void _toEnd() {
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (!mounted || !_scroll.hasClients) return;
      final position = _scroll.position;
      if (position.pixels < position.maxScrollExtent) {
        _scroll.jumpTo(position.maxScrollExtent);
        _toEnd();
      }
    });
    WidgetsBinding.instance.ensureVisualUpdate();
  }

  void _openAtUnread() {
    final entries = widget.entries;
    if (!_seeking || entries == null || entries.isEmpty) return;
    if (entries.any((entry) => entry.id == widget.firstUnreadId)) {
      _seeking = false;
      _seekUnread();
    } else if (widget.onLoadOlder == null) {
      _seeking = false;
    } else {
      _loadOlder();
    }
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

  void _loadOlder() {
    final load = widget.onLoadOlder;
    final oldest = _keyOf(widget.entries!.first);
    if (load == null ||
        widget.loadingOlder ||
        widget.olderFailed ||
        _askedBefore == oldest) {
      return;
    }
    _askedBefore = oldest;
    // Asked during layout or an update, when the caller may not rebuild yet.
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (mounted) load();
    });
  }

  bool _onMetrics(ScrollMetrics metrics) {
    if (metrics.extentAfter < _loadAhead) _loadOlder();
    return false;
  }

  /// What stands where older entries are still missing, or null.
  Widget? _older() {
    if (widget.loadingOlder) {
      return const Padding(
        padding: EdgeInsets.all(AppSpacing.sm),
        child: Center(child: LoadingState.inline()),
      );
    }
    final load = widget.onLoadOlder;
    if (load == null) return null;
    if (widget.olderFailed) {
      return Padding(
        padding: const EdgeInsets.all(AppSpacing.md),
        child: LoadError(
          title: widget.thread
              ? 'Ältere Antworten konnten nicht geladen werden.'
              : 'Ältere Nachrichten konnten nicht geladen werden.',
          onRetry: load,
        ),
      );
    }
    if (!widget.thread) return null;
    return Center(
      child: AppButton.tertiary(
        label: 'Ältere Antworten laden',
        size: ButtonSize.small,
        onPressed: load,
      ),
    );
  }

  /// The rows from top to bottom, each with the key that keeps its state, and
  /// how many of them belong to the entries up to the anchor.
  (List<(Key, Widget)>, int) _rows() {
    final rows = <(Key, Widget)>[];
    final older = switch (_older()) {
      final widget? => (const ValueKey('older'), widget),
      null => null,
    };
    if (older != null && !widget.thread) rows.add(older);
    int? upToAnchor;
    ChatMessageView? previous;
    DateTime? day;
    for (final (index, entry) in widget.entries!.indexed) {
      if (day == null || !DateUtils.isSameDay(day, entry.at)) {
        day = entry.at;
        previous = null;
        final date = DateUtils.dateOnly(entry.at);
        // A day can come twice, e.g. with a message waiting since before
        // midnight, so the entry it stands before is part of the key.
        rows.add((ValueKey((date, _keyOf(entry))), ChatDivider.day(date)));
      }
      if (entry.id == widget.firstUnreadId) {
        previous = null;
        rows.add((_unread, const ChatDivider.unread()));
      }
      switch (entry) {
        case ChatRoomNoteView():
          previous = null;
          rows.add((ValueKey(_keyOf(entry)), ChatRoomNote(entry)));
        case ChatMessageView():
          final continued =
              previous != null &&
              previous.author.id == entry.author.id &&
              previous.deletion == null &&
              entry.deletion == null &&
              // A refused message needs its own time beside the reason.
              entry.delivery != ChatDelivery.rejected &&
              entry.at.difference(previous.at).abs() <= _groupWindow;
          rows.add((
            ValueKey(_keyOf(entry)),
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
        final replies = max(
          entry is ChatMessageView ? entry.replies?.count ?? 0 : 0,
          widget.entries!.length - 1,
        );
        rows.add((const ValueKey('replies'), ChatDivider.replies(replies)));
        if (older != null) rows.add(older);
      }
      if (_keyOf(entry) == _anchor) upToAnchor = rows.length;
    }
    return (rows, upToAnchor ?? rows.length);
  }

  /// A lazy list of [rows] that keeps each row's state when others are added.
  SliverChildDelegate _delegate(List<(Key, Widget)> rows) {
    final indexes = {for (final (index, row) in rows.indexed) row.$1: index};
    return SliverChildBuilderDelegate(
      childCount: rows.length,
      findChildIndexCallback: (key) => indexes[key],
      (context, index) {
        final (key, child) = rows[index];
        return KeyedSubtree(key: key, child: child);
      },
    );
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
    final (rows, upToAnchor) = _rows();
    const padding = EdgeInsets.symmetric(vertical: AppSpacing.sm);
    if (widget.thread) {
      return ListView.custom(
        controller: _scroll,
        padding: padding,
        childrenDelegate: _delegate(rows),
      );
    }
    return NotificationListener<UserScrollNotification>(
      // Whoever scrolls on their own is no longer brought to „Neu“.
      onNotification: (notification) {
        if (notification.direction != ScrollDirection.idle) _seeking = false;
        return false;
      },
      child: NotificationListener<ScrollMetricsNotification>(
        onNotification: (notification) => _onMetrics(notification.metrics),
        child: NotificationListener<ScrollUpdateNotification>(
          onNotification: (notification) => _onMetrics(notification.metrics),
          child: Padding(
            padding: padding,
            child: CustomScrollView(
              controller: _scroll,
              reverse: true,
              center: _center,
              slivers: [
                // Before the centre: what arrived since, growing downwards.
                SliverList(delegate: _delegate(rows.sublist(upToAnchor))),
                SliverList(
                  key: _center,
                  delegate: _delegate(
                    rows.sublist(0, upToAnchor).reversed.toList(),
                  ),
                ),
              ],
            ),
          ),
        ),
      ),
    );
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
