import 'dart:math' as math;

import 'package:flutter/material.dart';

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
  const DayTimeline({super.key, required this.day, required this.rows});

  final DateTime day;
  final List<TimelineRow> rows;

  @override
  State<DayTimeline> createState() => _DayTimelineState();
}

const _firstHour = 6;
const _lastHour = 20;
const _labelWidth = 64.0;
const _minHourWidth = 56.0;
const _trackHeight = 30.0;

class _DayTimelineState extends State<DayTimeline> {
  final _scroll = ScrollController();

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
  });

  final TimelineRow row;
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
          for (final bar in bars)
            Positioned(
              left: _labelWidth + (hoursOf(bar.start) - from) * hourWidth,
              top:
                  1 + (bar.kind == TimelineBarKind.workActual ? slotHeight : 0),
              width: math.max(
                4.0,
                (hoursOf(bar.end) - hoursOf(bar.start)) * hourWidth,
              ),
              height: slotHeight - 1,
              child: _BarBox(bar: bar),
            ),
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
        ],
      ),
    );
  }
}

class _BarBox extends StatelessWidget {
  const _BarBox({required this.bar});
  final TimelineBar bar;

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
    return Tooltip(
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
                    bar.label,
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
