import 'dart:math';

import 'package:flutter/rendering.dart';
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

/// How far from the newest entry a reader still counts as seeing it.
const _endSlack = 24.0;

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
    this.onAtEnd,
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
    this.onAtEnd,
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
      onAtEnd = null,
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
       olderFailed = false,
       onAtEnd = null;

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

  /// Told after layout whether the newest entry is in view, and again when
  /// another one became the newest, so that only what was seen counts as
  /// read.
  final ValueChanged<bool>? onAtEnd;

  @override
  State<ChatTimeline> createState() => _ChatTimelineState();
}

/// Tells entries apart. The kind is part of it, so that an id given to a note
/// and a message, against the rule, does not break the list.
typedef _EntryKey = (bool, String);

_EntryKey _keyOf(ChatEntry entry) => (entry is ChatRoomNoteView, entry.id);

class _ChatTimelineState extends State<ChatTimeline> {
  static const _center = ValueKey('center');

  final _unread = GlobalKey();

  /// The topmost row, to notice room above it.
  final _start = GlobalKey();
  final _scroll = ScrollController();

  /// Finds the rows that are laid out, and keeps their state when the centre of
  /// the list moves past them.
  final _rowKeys = <_EntryKey, GlobalKey>{};

  /// The first entry below the centre of the list, or null while all are above
  /// it. Below the centre the list grows downwards, so nothing that changes
  /// there moves what is above.
  _EntryKey? _held;

  /// Whether the list still has to be brought to „Neu“.
  late var _seeking = widget.firstUnreadId != null;

  /// Whether the list is being brought to „Neu“ and is not where it will be.
  var _placing = false;

  /// What [ChatTimeline.onAtEnd] was told last, and of which entry.
  (bool, _EntryKey?)? _told;

  /// Something arrived below what is read.
  var _below = false;

  /// Something arrived that has not been looked for in the view yet.
  var _fresh = false;
  var _settling = false;

  /// The oldest entry when older ones were last asked for.
  _EntryKey? _askedBefore;

  @override
  void initState() {
    super.initState();
    widget.controller?.addListener(_showNewest);
    _openAtUnread();
    _settle();
  }

  @override
  void didUpdateWidget(ChatTimeline oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.controller != widget.controller) {
      oldWidget.controller?.removeListener(_showNewest);
      widget.controller?.addListener(_showNewest);
    }
    if (oldWidget.olderFailed && !widget.olderFailed) _askedBefore = null;
    if (_arrived(oldWidget)) _fresh = true;
    widget.thread ? _followThread(oldWidget) : _follow(oldWidget);
    _openAtUnread();
    if (!widget.thread) _fillWindow();
    _settle();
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

  /// A reader at the newest entry follows what arrives. One further up is held
  /// at the entry they read: the centre of the list is put at its top.
  void _follow(ChatTimeline oldWidget) {
    if (!_scroll.hasClients) {
      _held = null;
      return;
    }
    final position = _scroll.position;
    if (position.pixels <= position.minScrollExtent + _endSlack) {
      _held = null;
      // The newest entry is at offset zero again.
      if (position.pixels != 0) position.correctPixels(0);
      return;
    }
    final read = _read(oldWidget.entries ?? const []);
    if (read == null) return;
    final (entry, top) = read;
    _held = entry;
    position.correctPixels(top - position.viewportDimension);
  }

  /// Whether a new entry arrived, also above messages still being sent or
  /// refused.
  bool _arrived(ChatTimeline oldWidget) {
    final newest = _newestSent;
    final before = oldWidget.entries;
    return newest != null &&
        before != null &&
        before.isNotEmpty &&
        !before.any((entry) => _keyOf(entry) == newest);
  }

  /// The newest entry that is not still being sent.
  _EntryKey? get _newestSent {
    for (final entry in widget.entries?.reversed ?? const <ChatEntry>[]) {
      if (entry is! ChatMessageView || entry.delivery == ChatDelivery.sent) {
        return _keyOf(entry);
      }
    }
    return null;
  }

  /// Looks, once the frame is drawn, whether the newest entry is in view and
  /// whether the list shows room above its first row.
  void _settle() {
    if (_settling) return;
    _settling = true;
    WidgetsBinding.instance.addPostFrameCallback((_) {
      _settling = false;
      if (!mounted || !_scroll.hasClients) return;
      if (!widget.thread) _closeGap();
      final position = _scroll.position;
      final atEnd =
          !_seeking &&
          !_placing &&
          (widget.thread ? position.extentAfter : position.extentBefore) <=
              _endSlack;
      final below = !atEnd && (_below || _fresh);
      _fresh = false;
      if (below != _below) setState(() => _below = below);
      final told = (atEnd, _newestSent);
      if (told == _told) return;
      _told = told;
      widget.onAtEnd?.call(atEnd);
    });
    WidgetsBinding.instance.ensureVisualUpdate();
  }

  /// With little above the centre of the list, scrolling up would leave room
  /// above the first row. The centre then moves to the lowest row laid out.
  void _closeGap() {
    final position = _scroll.position;
    if (_held == null || position.pixels < position.maxScrollExtent) return;
    final start = _topOfKey(_start);
    if (start == null || start <= AppSpacing.sm) return;
    (_EntryKey, double)? lowest;
    for (final entry in widget.entries!) {
      final top = _topOf(_keyOf(entry));
      if (top != null && (lowest == null || top > lowest.$2)) {
        lowest = (_keyOf(entry), top);
      }
    }
    if (lowest == null) return;
    final (entry, top) = lowest;
    final pixels = top - start - position.viewportDimension;
    final fits = entry == _newest && pixels < 0;
    setState(() => _held = fits ? null : entry);
    position.correctPixels(fits ? 0 : pixels);
  }

  /// The entry of [shown] that is being read and stays, and where its top is in
  /// the view: the first that starts in view, else the one that fills it. A
  /// message that is not sent may still move, so any other comes first.
  (_EntryKey, double)? _read(List<ChatEntry> shown) {
    final stays = {for (final entry in widget.entries ?? []) _keyOf(entry)};
    final height = _scroll.position.viewportDimension;
    (_EntryKey, double)? filling;
    (_EntryKey, double)? unsent;
    for (final entry in shown) {
      final key = _keyOf(entry);
      final top = stays.contains(key) ? _topOf(key) : null;
      if (top == null || top >= height) continue;
      if (top < 0) {
        filling = (key, top);
      } else if (entry is ChatMessageView &&
          entry.delivery != ChatDelivery.sent) {
        unsent ??= (key, top);
      } else {
        return (key, top);
      }
    }
    return filling ?? unsent;
  }

  /// Where the row of [entry] starts in the view, if it is laid out.
  double? _topOf(_EntryKey entry) => switch (_rowKeys[entry]) {
    final key? => _topOfKey(key),
    null => null,
  };

  double? _topOfKey(GlobalKey key) {
    final box = key.currentContext?.findRenderObject() as RenderBox?;
    if (box == null) return null;
    final viewport = RenderAbstractViewport.of(box);
    // A row kept alive out of sight has no place.
    for (RenderObject node = box; node != viewport; node = node.parent!) {
      if (node.parentData case KeepAliveParentDataMixin(keptAlive: true)) {
        return null;
      }
    }
    return box.localToGlobal(Offset.zero, ancestor: viewport).dy;
  }

  /// A reply arriving while the thread is read to its end stays in view.
  void _followThread(ChatTimeline oldWidget) {
    final added =
        _arrived(oldWidget) ||
        _newest != null &&
            oldWidget.entries?.lastOrNull != null &&
            _keyOf(oldWidget.entries!.last) != _newest;
    if (!added || !_scroll.hasClients) return;
    final position = _scroll.position;
    if (position.maxScrollExtent > 0 &&
        position.pixels >= position.maxScrollExtent - _endSlack) {
      _toEnd();
    }
  }

  void _showNewest() {
    _seeking = false;
    _placing = false;
    if (widget.thread) return _toEnd();
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (!mounted || !_scroll.hasClients) return;
      setState(() => _held = null);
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
      _placing = true;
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
        _placing = false;
        _settle();
      } else if (position.pixels < position.maxScrollExtent) {
        _scroll.jumpTo(
          min(
            position.pixels + position.viewportDimension,
            position.maxScrollExtent,
          ),
        );
        _seekUnread();
      } else {
        _placing = false;
        _settle();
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
    WidgetsBinding.instance.ensureVisualUpdate();
  }

  /// Entries that do not fill the window leave nothing to scroll, so nothing
  /// else would ask for the next page. Looks once the frame is drawn.
  void _fillWindow() {
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (mounted && _scroll.hasClients) _onMetrics(_scroll.position);
    });
  }

  bool _onMetrics(ScrollMetrics metrics) {
    _settle();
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
  /// how many of them are above the centre of the list.
  (List<(Key, Widget)>, int) _rows() {
    final found = <_EntryKey>{};
    // Only one row may hold the key of an entry, whatever the ids.
    Widget findable(_EntryKey key, Widget row) => found.add(key)
        ? KeyedSubtree(
            key: _rowKeys.putIfAbsent(key, GlobalKey.new),
            child: row,
          )
        : row;
    final rows = <(Key, Widget)>[];
    final older = switch (_older()) {
      final widget? => (const ValueKey('older'), widget),
      null => null,
    };
    if (older != null && !widget.thread) rows.add(older);
    int? above;
    var marked = false;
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
      if (!marked && entry.id == widget.firstUnreadId) {
        marked = true;
        previous = null;
        rows.add((_unread, const ChatDivider.unread()));
      }
      final key = _keyOf(entry);
      if (key == _held) above = rows.length;
      switch (entry) {
        case ChatRoomNoteView():
          previous = null;
          rows.add((ValueKey(key), findable(key, ChatRoomNote(entry))));
        case ChatMessageView():
          final continued =
              previous != null &&
              previous.author.id == entry.author.id &&
              previous.deletion == null &&
              entry.deletion == null &&
              // A refused message needs its own time beside the reason.
              entry.delivery != ChatDelivery.rejected &&
              entry.at.difference(previous.at).abs() <= _groupWindow;
          final message = ChatMessage(
            message: entry,
            actions: widget.actions,
            continued: continued,
            inThread: widget.thread,
          );
          rows.add((ValueKey(key), findable(key, message)));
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
    }
    _rowKeys.removeWhere((key, _) => !found.contains(key));
    if (rows case [(final key, final row), ...]) {
      rows[0] = (key, KeyedSubtree(key: _start, child: row));
    }
    return (rows, above ?? rows.length);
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

  /// Scrolls when a keyboard and large text leave less room than it needs.
  Widget _placeholder(Widget child) =>
      Center(child: SingleChildScrollView(child: child));

  @override
  Widget build(BuildContext context) {
    if (widget.onRetry case final retry?) {
      return _placeholder(
        LoadError(
          title: 'Nachrichten konnten nicht geladen werden.',
          error: widget.error,
          onRetry: retry,
        ),
      );
    }
    final entries = widget.entries;
    if (entries == null) {
      return _placeholder(
        const LoadingState(label: 'Nachrichten werden geladen'),
      );
    }
    if (entries.isEmpty) {
      return _placeholder(
        const EmptyState(
          icon: Icons.forum_outlined,
          title: 'Noch keine Nachrichten',
          message: 'Hier hat noch niemand geschrieben.',
        ),
      );
    }
    final (rows, above) = _rows();
    const padding = EdgeInsets.symmetric(vertical: AppSpacing.sm);
    if (widget.thread) {
      return _withHint(
        NotificationListener<ScrollMetricsNotification>(
          onNotification: (_) {
            _settle();
            return false;
          },
          child: NotificationListener<ScrollUpdateNotification>(
            onNotification: (_) {
              _settle();
              return false;
            },
            child: ListView.custom(
              controller: _scroll,
              padding: padding,
              childrenDelegate: _delegate(rows),
            ),
          ),
        ),
      );
    }
    return _withHint(_room(rows, above, padding));
  }

  /// [history] with the way to what arrived below.
  Widget _withHint(Widget history) => Stack(
    children: [
      Positioned.fill(child: history),
      if (_below)
        Positioned(
          left: 0,
          right: 0,
          bottom: AppSpacing.sm,
          child: Center(
            child: Material(
              color: context.colors.surface,
              elevation: 2,
              borderRadius: AppRadius.md,
              child: AppButton.secondary(
                label: widget.thread ? 'Neue Antworten' : 'Neue Nachrichten',
                icon: Icons.arrow_downward,
                size: ButtonSize.small,
                onPressed: () {
                  setState(() => _below = false);
                  _showNewest();
                },
              ),
            ),
          ),
        ),
    ],
  );

  Widget _room(List<(Key, Widget)> rows, int above, EdgeInsets padding) {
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
                // Before the centre: from the held entry on, growing downwards.
                SliverList(delegate: _delegate(rows.sublist(above))),
                SliverList(
                  key: _center,
                  delegate: _delegate(rows.sublist(0, above).reversed.toList()),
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
