import 'dart:math' as math;

import 'package:flutter/gestures.dart';
import 'package:material_ui/material_ui.dart';

import 'models.dart';
import 'theme.dart';

/// What a bar of the [DayTimeline] stands for.
enum TimelineBarKind {
  /// The planned working day of a carer, from the first to the last visit.
  workPlan,

  /// The recorded working day of a carer.
  workActual,

  /// A planned visit.
  plan,

  /// A visit as it happened.
  actual;

  /// The part of the bar's widget key that names the kind.
  String get keyName => switch (this) {
    workPlan => 'work-plan',
    workActual => 'work-actual',
    plan => 'plan',
    actual => 'actual',
  };
}

/// One bar on a track of a [DayTimeline].
class TimelineBar {
  const TimelineBar({
    required this.id,
    required this.kind,
    required this.start,
    required this.end,
    this.label = '',
    this.tooltip = '',
    this.muted = false,
    this.open = false,
    this.highlighted = false,
    this.reviewed = false,
    this.besonderheit = '',
    this.onTap,
    this.onChangeTimes,
  });

  /// Names the bar in the widget keys: `bar-<kind>-<id>`.
  final String id;
  final TimelineBarKind kind;
  final DateTime start;
  final DateTime end;
  final String label;
  final String tooltip;

  /// Greyed out: the visit was called off.
  final bool muted;

  /// Drawn outlined: the end is not known yet.
  final bool open;

  /// Stands out against the plan, drawn in the warning colour.
  final bool highlighted;

  /// Carries the reviewed mark.
  final bool reviewed;

  /// The texts of the visit's Besonderheit; a mark with this tooltip when set.
  final String besonderheit;
  final VoidCallback? onTap;

  /// Set makes the bar draggable: it is called with the times it was dropped
  /// at, and the bar stays there until the future completes.
  final Future<void> Function(DateTime start, DateTime end)? onChangeTimes;
}

/// One carer on the [DayTimeline]: a name with marks above three tracks.
class TimelineRow {
  const TimelineRow({
    required this.id,
    required this.title,
    this.marks = const [],
    this.workPlan = const [],
    this.workActual = const [],
    this.plan = const [],
    this.actual = const [],
  });

  final String id;
  final String title;

  /// Chips beside the name, e.g. the double staffing.
  final List<Widget> marks;
  final List<TimelineBar> workPlan;
  final List<TimelineBar> workActual;
  final List<TimelineBar> plan;
  final List<TimelineBar> actual;

  Iterable<TimelineBar> get bars => [
    ...workPlan,
    ...workActual,
    ...plan,
    ...actual,
  ];
}

/// Soll and Ist of one [day] per carer on a shared hour axis: the working day,
/// the planned visits and the visits as they happened. The axis spans 06:00 to
/// 20:00 and widens to whole hours for bars outside that. Below the width the
/// axis needs, it scrolls inside the card while names and track labels stay.
class DayTimeline extends StatefulWidget {
  const DayTimeline({
    super.key,
    required this.day,
    required this.rows,
    this.now,
  });

  final DateTime day;
  final List<TimelineRow> rows;

  /// No bar can be dragged to end after this; defaults to the current time.
  final DateTime? now;

  @override
  State<DayTimeline> createState() => _DayTimelineState();
}

const _firstHour = 6;
const _lastHour = 20;
const _labelWidth = 64.0;
const _minHourWidth = 56.0;
const _trackHeight = 30.0;
const _snap = 5;
const _lastMinute = 24 * 60 - _snap;
const _chipWidth = 96.0;

enum _Grip { start, move, end }

int _minuteOfDay(DateTime t) => t.hour * 60 + t.minute;

int _snapped(double minutes) => (minutes / _snap).round() * _snap;

/// A bar being dragged, or waiting at its new place for [TimelineBar.onChangeTimes].
class _Drag {
  _Drag(this.bar, this.grip, this.originX) : start = bar.start, end = bar.end;

  final TimelineBar bar;
  final _Grip grip;
  final double originX;
  DateTime start;
  DateTime end;
  bool dropped = false;

  /// By name, as a rebuild of the page brings new bar objects.
  bool holds(TimelineBar other) => other.kind == bar.kind && other.id == bar.id;

  /// Moves by [delta] minutes, keeping the result between [first] and [last].
  void moveBy(double delta, {required int first, required int last}) {
    start = bar.start;
    end = bar.end;
    if (delta.abs() < _snap / 2) return;
    final from = _minuteOfDay(bar.start);
    // An open visit is drawn to its planned end, which may still lie ahead.
    final to = math.max(from + _snap, math.min(_minuteOfDay(bar.end), last));
    var newFrom = from;
    var newTo = to;
    switch (grip) {
      case _Grip.start:
        newFrom = math.max(first, math.min(_snapped(from + delta), to - _snap));
      case _Grip.end:
        newTo = math.max(from + _snap, math.min(_snapped(to + delta), last));
      case _Grip.move:
        newFrom = math.max(
          first,
          math.min(_snapped(from + delta), last - (to - from)),
        );
        newTo = newFrom + to - from;
    }
    DateTime at(int minute) =>
        DateTime(bar.start.year, bar.start.month, bar.start.day, 0, minute);
    start = at(newFrom);
    end = at(newTo);
  }
}

class _DayTimelineState extends State<DayTimeline> {
  final _scroll = ScrollController();
  _Drag? _drag;

  /// Only a bar on the shown day can move: the correction holds one day.
  bool _draggable(TimelineBar bar) =>
      bar.onChangeTimes != null &&
      DateUtils.isSameDay(bar.start, widget.day) &&
      DateUtils.isSameDay(bar.end, widget.day) &&
      !DateUtils.dateOnly(widget.now ?? DateTime.now())
          .isBefore(DateUtils.dateOnly(widget.day));

  void _dragStart(TimelineBar bar, _Grip grip, double x) {
    if (_drag != null) return;
    setState(() => _drag = _Drag(bar, grip, x));
  }

  void _dragUpdate(double x, double hourWidth, int from, int hours) {
    final drag = _drag;
    if (drag == null || drag.dropped) return;
    final now = widget.now ?? DateTime.now();
    var last = math.min((from + hours) * 60, _lastMinute);
    if (DateUtils.isSameDay(widget.day, now)) {
      last = math.min(last, _minuteOfDay(now) ~/ _snap * _snap);
    }
    setState(
      () => drag.moveBy(
        (x - drag.originX) / hourWidth * 60,
        first: from * 60,
        last: last,
      ),
    );
  }

  Future<void> _drop() async {
    final drag = _drag;
    if (drag == null || drag.dropped) return;
    drag.dropped = true;
    try {
      if (drag.start != drag.bar.start || drag.end != drag.bar.end) {
        await drag.bar.onChangeTimes!(drag.start, drag.end);
      }
    } finally {
      if (mounted) setState(() => _drag = null);
    }
  }

  void _dragCancel() {
    if (_drag == null || _drag!.dropped) return;
    setState(() => _drag = null);
  }

  @override
  void dispose() {
    _scroll.dispose();
    super.dispose();
  }

  double _hours(DateTime t) =>
      t
          .difference(
            DateTime(widget.day.year, widget.day.month, widget.day.day),
          )
          .inMinutes /
      60;

  @override
  Widget build(BuildContext context) {
    final bars = [for (final row in widget.rows) ...row.bars];
    var from = _firstHour;
    var to = _lastHour;
    for (final bar in bars) {
      from = math.min(from, _hours(bar.start).floor());
      to = math.max(to, _hours(bar.end).ceil());
    }
    from = math.max(0, from);
    final hours = math.min(24, to) - from;
    return LayoutBuilder(
      builder: (context, constraints) {
        final hourWidth = math.max(
          _minHourWidth,
          (constraints.maxWidth - _labelWidth) / hours,
        );
        final canvas = _labelWidth + hours * hourWidth;
        return SingleChildScrollView(
          key: const Key('timeline'),
          controller: _scroll,
          scrollDirection: Axis.horizontal,
          child: SizedBox(
            width: canvas,
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                _Axis(from: from, hours: hours, hourWidth: hourWidth),
                for (final row in widget.rows)
                  _Row(
                    row: row,
                    from: from,
                    hours: hours,
                    hourWidth: hourWidth,
                    viewport: constraints.maxWidth,
                    scroll: _scroll,
                    hoursOf: _hours,
                    drag: _drag,
                    draggable: _draggable,
                    onDragStart: _dragStart,
                    onDragUpdate: (x) => _dragUpdate(x, hourWidth, from, hours),
                    onDrop: _drop,
                    onDragCancel: _dragCancel,
                  ),
              ],
            ),
          ),
        );
      },
    );
  }
}

class _Axis extends StatelessWidget {
  const _Axis({
    required this.from,
    required this.hours,
    required this.hourWidth,
  });
  final int from;
  final int hours;
  final double hourWidth;

  @override
  Widget build(BuildContext context) => SizedBox(
    height: 22,
    child: Stack(
      children: [
        for (var h = from; h <= from + hours; h++)
          Positioned(
            left: _labelWidth + (h - from) * hourWidth,
            top: 0,
            bottom: 0,
            width: hourWidth,
            child: SizedBox(
              key: Key('axis-$h'),
              child: Text(
                h.toString().padLeft(2, '0'),
                style: context.smallText,
              ),
            ),
          ),
      ],
    ),
  );
}

class _Row extends StatelessWidget {
  const _Row({
    required this.row,
    required this.from,
    required this.hours,
    required this.hourWidth,
    required this.viewport,
    required this.scroll,
    required this.hoursOf,
    required this.drag,
    required this.draggable,
    required this.onDragStart,
    required this.onDragUpdate,
    required this.onDrop,
    required this.onDragCancel,
  });

  final TimelineRow row;
  final _Drag? drag;
  final bool Function(TimelineBar) draggable;
  final void Function(TimelineBar, _Grip, double) onDragStart;
  final ValueChanged<double> onDragUpdate;
  final VoidCallback onDrop;
  final VoidCallback onDragCancel;
  final int from;
  final int hours;
  final double hourWidth;
  final double viewport;
  final ScrollController scroll;
  final double Function(DateTime) hoursOf;

  /// Keeps [child] at the left edge of the card while the axis scrolls.
  Widget _pinned(Widget child) => AnimatedBuilder(
    animation: scroll,
    builder: (context, _) => Transform.translate(
      offset: Offset(scroll.hasClients ? scroll.offset : 0, 0),
      child: child,
    ),
  );

  @override
  Widget build(BuildContext context) {
    return Container(
      key: Key('timeline-row-${row.id}'),
      margin: const EdgeInsets.only(top: AppSpacing.md),
      padding: const EdgeInsets.only(top: AppSpacing.sm),
      decoration: BoxDecoration(
        border: Border(top: BorderSide(color: context.colors.border)),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          _pinned(
            Align(
              alignment: Alignment.centerLeft,
              child: SizedBox(
                key: Key('timeline-name-${row.id}'),
                width: viewport,
                child: Wrap(
                  spacing: AppSpacing.sm,
                  runSpacing: AppSpacing.xs,
                  crossAxisAlignment: WrapCrossAlignment.center,
                  children: [
                    Text(row.title, style: AppText.h3),
                    ...row.marks,
                  ],
                ),
              ),
            ),
          ),
          const SizedBox(height: AppSpacing.xs),
          _track(context, 'Arbeitstag', [
            ...row.workPlan,
            ...row.workActual,
          ], slots: 2),
          _track(context, 'Soll', row.plan),
          _track(context, 'Ist', row.actual),
        ],
      ),
    );
  }

  double _left(DateTime t) => _labelWidth + (hoursOf(t) - from) * hourWidth;

  Widget _positioned(TimelineBar bar, double slotHeight) {
    final dragged = (drag?.holds(bar) ?? false) ? drag : null;
    final start = dragged?.start ?? bar.start;
    final end = dragged?.end ?? bar.end;
    final width = math.max(4.0, (hoursOf(end) - hoursOf(start)) * hourWidth);
    final movable = draggable(bar);
    final box = _BarBox(
      bar: bar,
      draggable: movable,
      label: dragged == null ? null : _times(dragged),
    );
    return Positioned(
      key: ValueKey((bar.kind, bar.id)),
      left: _left(start),
      top: 1 + (bar.kind == TimelineBarKind.workActual ? slotHeight : 0),
      width: width,
      height: slotHeight - 1,
      child: movable
          ? _DragHandle(
              width: width,
              onStart: (grip, x) => onDragStart(bar, grip, x),
              onUpdate: onDragUpdate,
              onEnd: onDrop,
              onCancel: onDragCancel,
              child: box,
            )
          : box,
    );
  }

  String _times(_Drag drag) => '${timeDe(drag.start)}–${timeDe(drag.end)}';

  /// The new times above the dragged bar, clear of the finger.
  Widget _timesChip(BuildContext context, _Drag drag) => Positioned(
    key: Key('drag-times-${drag.bar.id}'),
    left: math.min(
      _left(drag.start),
      _labelWidth + hours * hourWidth - _chipWidth,
    ),
    top: -_trackHeight,
    width: _chipWidth,
    height: _trackHeight,
    child: IgnorePointer(
      child: Material(
        color: context.colors.surface,
        elevation: 3,
        borderRadius: AppRadius.sm,
        child: Center(child: Text(_times(drag), style: context.smallText)),
      ),
    ),
  );

  Widget _track(
    BuildContext context,
    String label,
    List<TimelineBar> bars, {
    int slots = 1,
  }) {
    final height = slots == 1 ? _trackHeight : _trackHeight * 0.9;
    final slotHeight = (height - 2) / slots;
    return SizedBox(
      height: height,
      child: Stack(
        clipBehavior: Clip.none,
        children: [
          Positioned.fill(
            left: _labelWidth,
            child: Row(
              children: [
                for (var h = 0; h < hours; h++)
                  Container(
                    width: hourWidth,
                    decoration: BoxDecoration(
                      border: Border(
                        left: BorderSide(color: context.colors.border),
                      ),
                    ),
                  ),
              ],
            ),
          ),
          for (final bar in bars) _positioned(bar, slotHeight),
          Positioned(
            left: 0,
            top: 0,
            bottom: 0,
            width: _labelWidth,
            child: _pinned(
              Container(
                color: context.colors.surface,
                alignment: Alignment.centerLeft,
                child: Text(label, style: context.smallText),
              ),
            ),
          ),
          for (final bar in bars)
            if (drag?.holds(bar) ?? false) _timesChip(context, drag!),
        ],
      ),
    );
  }
}

class _BarBox extends StatelessWidget {
  const _BarBox({required this.bar, this.label, this.draggable = false});
  final TimelineBar bar;

  /// Replaces the bar's label while it is dragged.
  final String? label;

  /// A long press then drags the bar, so the tooltips must not take it.
  final bool draggable;

  @override
  Widget build(BuildContext context) {
    final work =
        bar.kind == TimelineBarKind.workPlan ||
        bar.kind == TimelineBarKind.workActual;
    final color = bar.muted
        ? context.colors.border
        : bar.highlighted
        ? context.colors.amber
        : switch (bar.kind) {
            TimelineBarKind.workPlan => context.colors.tealSoft,
            TimelineBarKind.workActual => context.colors.green,
            TimelineBarKind.plan => context.colors.blueSoft,
            TimelineBarKind.actual => context.colors.teal,
          };
    final onColor =
        bar.muted ||
            bar.kind == TimelineBarKind.plan ||
            bar.kind == TimelineBarKind.workPlan
        ? context.colors.ink
        : context.colors.onAccent;
    final text = bar.open ? context.colors.ink : onColor;
    final trigger = draggable ? TooltipTriggerMode.manual : null;
    return Tooltip(
      triggerMode: trigger,
      message: bar.tooltip.isEmpty ? bar.label : bar.tooltip,
      child: Material(
        key: Key(
          'bar-${bar.kind.name == 'workPlan'
              ? 'work-plan'
              : bar.kind.name == 'workActual'
              ? 'work-actual'
              : bar.kind.name}-${bar.id}',
        ),
        color: bar.open ? context.colors.surface : color,
        shape: RoundedRectangleBorder(
          borderRadius: AppRadius.sm,
          side: bar.open || work
              ? BorderSide(
                  color: bar.highlighted
                      ? context.colors.amber
                      : context.colors.teal,
                )
              : BorderSide.none,
        ),
        clipBehavior: Clip.antiAlias,
        child: InkWell(
          onTap: bar.onTap,
          child: Padding(
            padding: const EdgeInsets.symmetric(horizontal: AppSpacing.xs),
            child: Row(
              children: [
                if (bar.highlighted && !bar.muted)
                  Icon(
                    Icons.warning_amber_rounded,
                    key: Key('deviation-${bar.id}'),
                    size: AppIconSize.sm,
                    color: bar.open
                        ? context.colors.amber
                        : context.colors.surface,
                  ),
                if (bar.reviewed)
                  Tooltip(
                    triggerMode: trigger,
                    message: 'Geprüft',
                    child: Icon(
                      Icons.check_circle_outline,
                      key: Key('reviewed-${bar.id}'),
                      size: AppIconSize.sm,
                      color: text,
                    ),
                  ),
                if (bar.besonderheit.isNotEmpty)
                  Tooltip(
                    triggerMode: trigger,
                    message: bar.besonderheit,
                    child: Icon(
                      Icons.sticky_note_2_outlined,
                      key: Key('besonderheit-${bar.id}'),
                      size: AppIconSize.sm,
                      color: text,
                    ),
                  ),
                Expanded(
                  child: Text(
                    label ?? bar.label,
                    maxLines: 1,
                    overflow: TextOverflow.clip,
                    softWrap: false,
                    style: context.smallText.copyWith(color: text),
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

/// Drags [child] directly with a mouse and after a long press on touch, where
/// a swipe scrolls the axis. The outer parts of the bar change one side.
class _DragHandle extends StatelessWidget {
  const _DragHandle({
    required this.width,
    required this.onStart,
    required this.onUpdate,
    required this.onEnd,
    required this.onCancel,
    required this.child,
  });

  final double width;
  final void Function(_Grip grip, double x) onStart;
  final ValueChanged<double> onUpdate;
  final VoidCallback onEnd;
  final VoidCallback onCancel;
  final Widget child;

  double _edge(double most) => math.min(most, width / 3);

  void _start(Offset local, Offset global, double most) {
    final edge = _edge(most);
    final grip = local.dx < edge
        ? _Grip.start
        : local.dx > width - edge
        ? _Grip.end
        : _Grip.move;
    onStart(grip, global.dx);
  }

  /// The resize cursor and, where there is room, a grip line at one side.
  Widget _side(Color color, {double? left, double? right}) => Positioned(
    left: left,
    right: right,
    top: 0,
    bottom: 0,
    width: _edge(8),
    child: MouseRegion(
      cursor: SystemMouseCursors.resizeLeftRight,
      opaque: false,
      hitTestBehavior: HitTestBehavior.translucent,
      child: width < 24
          ? null
          : Center(
              child: Container(width: 2, height: AppIconSize.sm, color: color),
            ),
    ),
  );

  @override
  Widget build(BuildContext context) => Semantics(
    container: true,
    hint:
        'Antippen öffnet den Einsatz mit „Zeiten korrigieren“. '
        'Ziehen schlägt neue Zeiten vor.',
    child: RawGestureDetector(
      excludeFromSemantics: true,
      gestures: {
        HorizontalDragGestureRecognizer:
            GestureRecognizerFactoryWithHandlers<
              HorizontalDragGestureRecognizer
            >(
              () => HorizontalDragGestureRecognizer(
                supportedDevices: {PointerDeviceKind.mouse},
              ),
              (drag) => drag
                ..dragStartBehavior = DragStartBehavior.down
                ..onStart = ((d) =>
                    _start(d.localPosition, d.globalPosition, 8))
                ..onUpdate = ((d) => onUpdate(d.globalPosition.dx))
                ..onEnd = ((_) => onEnd())
                ..onCancel = onCancel,
            ),
        LongPressGestureRecognizer:
            GestureRecognizerFactoryWithHandlers<LongPressGestureRecognizer>(
              () => LongPressGestureRecognizer(
                supportedDevices: {
                  PointerDeviceKind.touch,
                  PointerDeviceKind.stylus,
                  PointerDeviceKind.invertedStylus,
                  PointerDeviceKind.unknown,
                },
              ),
              (press) => press
                ..onLongPressStart = ((d) =>
                    _start(d.localPosition, d.globalPosition, 16))
                ..onLongPressMoveUpdate = ((d) => onUpdate(d.globalPosition.dx))
                ..onLongPressEnd = ((_) => onEnd())
                ..onLongPressCancel = onCancel,
            ),
      },
      child: Stack(
        fit: StackFit.expand,
        children: [
          child,
          _side(context.colors.border, left: 0),
          _side(context.colors.border, right: 0),
        ],
      ),
    ),
  );
}
