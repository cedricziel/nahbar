import 'dart:math' as math;

import 'package:material_ui/material_ui.dart';

import 'api_mapping.dart';
import 'legend.dart';
import 'models.dart';
import 'theme.dart';

/// The colour of an absence kind in the calendars: `vacation`, `sick`,
/// `other`, or `pending` for an open request.
Color absenceKindColor(BuildContext context, String kind) {
  final colors = context.colors;
  return switch (kind) {
    'vacation' => colors.blue,
    'pending' => colors.amber,
    'sick' => colors.rose,
    _ => colors.muted,
  };
}

const _dayWidth = 26.0;
const _rowHeight = 30.0;
const _headerHeight = 26.0;

String _letter(String type) => switch (type) {
  'vacation' => 'U',
  'sick' => 'K',
  _ => 'S',
};

bool _isWeekend(DateTime d) =>
    d.weekday == DateTime.saturday || d.weekday == DateTime.sunday;

/// The day count between two dates, immune to daylight saving time.
int _daysBetween(DateTime from, DateTime to) => DateTime.utc(
  to.year,
  to.month,
  to.day,
).difference(DateTime.utc(from.year, from.month, from.day)).inDays;

/// One row per employee and one column per day of [year], grouped under the
/// months. Weekends and holidays are shaded; open and approved absences are
/// marked by kind, open ones only outlined. The names stand still while the
/// days scroll sideways, starting at the month of [today] when it lies in
/// [year], else at January.
class YearPlanner extends StatefulWidget {
  const YearPlanner({
    super.key,
    required this.year,
    required this.employees,
    required this.absences,
    required this.holiday,
    required this.today,
    this.onOpen,
  });

  final int year;
  final List<Employee> employees;
  final List<Absence> absences;

  /// The holiday name of a day, or null.
  final String? Function(DateTime) holiday;
  final DateTime today;

  /// Called with the absence a mark belongs to; marks are not tappable
  /// without it.
  final ValueChanged<Absence>? onOpen;

  @override
  State<YearPlanner> createState() => _YearPlannerState();
}

class _YearPlannerState extends State<YearPlanner> {
  late final ScrollController _scroll = ScrollController(
    initialScrollOffset: _startOffset(),
  );

  double _startOffset() {
    final today = widget.today;
    if (today.year != widget.year) return 0;
    return _daysBetween(
          DateTime(widget.year),
          DateTime(today.year, today.month),
        ) *
        _dayWidth;
  }

  @override
  void didUpdateWidget(YearPlanner old) {
    super.didUpdateWidget(old);
    if (old.year != widget.year && _scroll.hasClients) {
      _scroll.jumpTo(
        math.min(_startOffset(), _scroll.position.maxScrollExtent),
      );
    }
  }

  @override
  void dispose() {
    _scroll.dispose();
    super.dispose();
  }

  List<Employee> get _rows =>
      widget.employees.where((e) => e.active).toList()..sort(
        (a, b) => '${a.lastName} ${a.firstName}'.toLowerCase().compareTo(
          '${b.lastName} ${b.firstName}'.toLowerCase(),
        ),
      );

  @override
  Widget build(BuildContext context) {
    final year = widget.year;
    final first = DateTime(year);
    final days = _daysBetween(first, DateTime(year + 1));
    final rows = _rows;
    return LayoutBuilder(
      builder: (context, constraints) {
        final nameWidth = (constraints.maxWidth * 0.3).clamp(88.0, 168.0);
        return Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                SizedBox(
                  width: nameWidth,
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.stretch,
                    children: [
                      const SizedBox(height: _headerHeight * 2),
                      for (final e in rows) _nameCell(e),
                    ],
                  ),
                ),
                Expanded(
                  child: SingleChildScrollView(
                    key: const Key('year-planner'),
                    controller: _scroll,
                    scrollDirection: Axis.horizontal,
                    child: SizedBox(
                      width: days * _dayWidth,
                      child: Stack(
                        children: [
                          for (final entry in _shaded(first, days))
                            Positioned(
                              left: entry.$1 * _dayWidth,
                              top: _headerHeight * 2,
                              bottom: 0,
                              width: _dayWidth,
                              child: ColoredBox(
                                key: ValueKey(
                                  'planner-shade-${apiDate(entry.$2)}',
                                ),
                                color: entry.$3,
                              ),
                            ),
                          Column(
                            children: [
                              _monthRow(),
                              _dayRow(first, days),
                              for (final e in rows) _row(e, first, days),
                            ],
                          ),
                        ],
                      ),
                    ),
                  ),
                ),
              ],
            ),
            const SizedBox(height: AppSpacing.md),
            _plannerLegend(context),
          ],
        );
      },
    );
  }

  /// Day index, date and colour of each shaded column.
  Iterable<(int, DateTime, Color)> _shaded(DateTime first, int days) sync* {
    for (var i = 0; i < days; i++) {
      final day = DateTime(first.year, 1, 1 + i);
      if (widget.holiday(day) != null) {
        yield (i, day, context.colors.amberSoft);
      } else if (_isWeekend(day)) {
        yield (i, day, context.colors.border.withValues(alpha: 0.55));
      }
    }
  }

  Widget _nameCell(Employee e) => Container(
    key: ValueKey('planner-name-${e.id}'),
    height: _rowHeight,
    alignment: Alignment.centerLeft,
    padding: const EdgeInsets.only(right: AppSpacing.sm),
    decoration: BoxDecoration(
      border: Border(bottom: BorderSide(color: context.colors.border)),
    ),
    child: Text(
      '${e.lastName}, ${e.firstName}',
      maxLines: 1,
      overflow: TextOverflow.ellipsis,
      style: context.smallText.copyWith(color: context.colors.ink),
    ),
  );

  Widget _monthRow() => SizedBox(
    height: _headerHeight,
    child: Row(
      children: [
        for (var month = 1; month <= 12; month++)
          Container(
            width: DateTime(widget.year, month + 1, 0).day * _dayWidth,
            alignment: Alignment.centerLeft,
            padding: const EdgeInsets.only(left: AppSpacing.sm),
            decoration: BoxDecoration(
              border: Border(left: BorderSide(color: context.colors.border)),
            ),
            child: Text(
              monthNameDe(DateTime(widget.year, month)),
              maxLines: 1,
              style: context.labelText,
            ),
          ),
      ],
    ),
  );

  Widget _dayRow(DateTime first, int days) => SizedBox(
    height: _headerHeight,
    child: Row(
      children: [
        for (var i = 0; i < days; i++) _dayCell(DateTime(first.year, 1, 1 + i)),
      ],
    ),
  );

  Widget _dayCell(DateTime day) {
    final holiday = widget.holiday(day);
    final today = DateUtils.isSameDay(day, widget.today);
    final cell = Container(
      key: ValueKey('planner-day-${apiDate(day)}'),
      width: _dayWidth,
      alignment: Alignment.center,
      decoration: BoxDecoration(
        border: today
            ? Border.all(color: context.colors.teal, width: 1.5)
            : null,
        borderRadius: today ? AppRadius.sm : null,
      ),
      child: Text(
        '${day.day}',
        style: context.smallText.copyWith(
          fontWeight: today || holiday != null ? FontWeight.w800 : null,
          color: holiday != null ? context.colors.amber : context.colors.muted,
        ),
      ),
    );
    return holiday == null ? cell : Tooltip(message: holiday, child: cell);
  }

  Widget _row(Employee e, DateTime first, int days) {
    final last = DateTime(first.year, 12, 31);
    final marks = <Widget>[];
    for (final a in widget.absences) {
      if ((a.status != 'requested' && a.status != 'approved') || !a.isOf(e)) {
        continue;
      }
      final from = a.start.isBefore(first) ? first : a.start;
      final to = a.end.isAfter(last) ? last : a.end;
      for (
        var day = from;
        !day.isAfter(to);
        day = DateTime(day.year, day.month, day.day + 1)
      ) {
        marks.add(_mark(e, a, day, _daysBetween(first, day)));
      }
    }
    return Container(
      key: ValueKey('planner-row-${e.id}'),
      height: _rowHeight,
      decoration: BoxDecoration(
        border: Border(bottom: BorderSide(color: context.colors.border)),
      ),
      child: Stack(children: marks),
    );
  }

  Widget _mark(Employee e, Absence a, DateTime day, int index) {
    final pending = a.status == 'requested';
    final color = absenceKindColor(context, a.type);
    final mark = Container(
      key: ValueKey('planner-mark-${e.id}-${apiDate(day)}'),
      margin: const EdgeInsets.symmetric(horizontal: 1.5, vertical: 1.5),
      alignment: Alignment.center,
      decoration: BoxDecoration(
        color: pending ? null : color,
        borderRadius: AppRadius.sm,
        border: pending ? Border.all(color: color, width: 1.5) : null,
      ),
      child: Text(
        _letter(a.type),
        style: context.labelText.copyWith(
          color: pending ? color : context.colors.onAccent,
        ),
      ),
    );
    final tap = widget.onOpen;
    return Positioned(
      left: index * _dayWidth,
      width: _dayWidth,
      top: 0,
      bottom: 0,
      child: Tooltip(
        message: pending ? 'Beantragt' : a.typeLabel,
        child: tap == null
            ? mark
            : InkWell(
                borderRadius: AppRadius.sm,
                onTap: () => tap(a),
                child: mark,
              ),
      ),
    );
  }
}

/// Legend of the planner's marks; `Legend` itself lives in `legend.dart`.
Widget _plannerLegend(BuildContext context) => Legend(
  key: const Key('planner-legend'),
  entries: [
    LegendEntry.badge('U', absenceKindColor(context, 'vacation'), 'Urlaub'),
    LegendEntry.badge('K', absenceKindColor(context, 'sick'), 'Krank'),
    LegendEntry.badge('S', absenceKindColor(context, 'other'), 'Sonstiges'),
    LegendEntry.badge(
      'U',
      absenceKindColor(context, 'pending'),
      'Beantragt',
      outlined: true,
    ),
    LegendEntry.swatch(
      context.colors.border.withValues(alpha: 0.55),
      'Wochenende',
      large: true,
    ),
    LegendEntry.swatch(context.colors.amberSoft, 'Feiertag', large: true),
  ],
);
