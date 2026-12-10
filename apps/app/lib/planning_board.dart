import 'package:flutter/material.dart';

import 'models.dart';
import 'planning_board_model.dart';
import 'theme.dart';
import 'two_weeks_model.dart';
import 'widgets.dart';

/// Width of the head of a row and of one day cell.
const boardHeadWidth = 220.0;
const boardDayWidth = 124.0;

/// The colour of a traffic light level: green within the limits, amber for
/// overtime, rose for minus hours.
Color plusMinusColor(PlusMinusLevel level) => switch (level) {
  PlusMinusLevel.ok => NahbarColors.green,
  PlusMinusLevel.over => NahbarColors.amber,
  PlusMinusLevel.under => NahbarColors.rose,
};

/// The plus and minus hours of a carer as a traffic light, "−2,0 Std.".
class PlusMinusCell extends StatelessWidget {
  const PlusMinusCell({super.key, required this.row});

  final BoardRow row;

  @override
  Widget build(BuildContext context) => StatusChip(
    differenceHours(row.plusMinus),
    plusMinusColor(row.level),
    key: Key('plusminus-${row.employeeId}'),
  );
}

/// A card of the open demand: client, Einsatz, rhythm, duration, wish time,
/// regular carer and city, with how much of the need the series cover. A
/// draggable card is picked up; any other offers [onPlan] ("Einplanen").
class DemandCard extends StatelessWidget {
  const DemandCard({super.key, required this.card, this.onPlan});

  final BoardCard card;

  /// Opens the planning of the Einsatz; offered on cards that cannot be dragged.
  final VoidCallback? onPlan;

  @override
  Widget build(BuildContext context) {
    final demand = card.demand;
    return Container(
      padding: const EdgeInsets.all(AppSpacing.md),
      decoration: BoxDecoration(
        color: NahbarColors.surface,
        borderRadius: AppRadius.md,
        border: Border.all(color: NahbarColors.border),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              if (card.draggable)
                const Padding(
                  padding: EdgeInsets.only(right: AppSpacing.sm),
                  child: Icon(
                    Icons.drag_indicator,
                    size: AppIconSize.md,
                    color: NahbarColors.muted,
                  ),
                ),
              Expanded(
                child: Text(
                  demand.clientName,
                  style: AppText.body.copyWith(fontWeight: FontWeight.w600),
                ),
              ),
            ],
          ),
          const SizedBox(height: AppSpacing.xs),
          Text(
            card.summary,
            key: Key('card-summary-${demand.slotId}'),
            style: AppText.small,
          ),
          if (demand.regularCarer.isNotEmpty)
            Text('Stammkraft ${demand.regularCarer}', style: AppText.small),
          const SizedBox(height: AppSpacing.xs),
          Text(
            card.coverage,
            key: Key('card-coverage-${demand.slotId}'),
            style: AppText.small.copyWith(color: NahbarColors.muted),
          ),
          if (!card.draggable && onPlan != null) ...[
            const SizedBox(height: AppSpacing.sm),
            OutlinedButton(
              key: Key('plan-${demand.slotId}'),
              onPressed: onPlan,
              child: const Text('Einplanen'),
            ),
          ],
        ],
      ),
    );
  }
}

/// The planning board: one row per carer with Soll, Ist and plus and minus
/// hours at its head, then the tour of every day of week A and week B.
/// Saturday and Sunday appear with [showWeekend]. Scrolls sideways when the
/// days do not fit.
class PlanningBoard extends StatelessWidget {
  const PlanningBoard({
    super.key,
    required this.rows,
    required this.weekA,
    required this.weekB,
    this.showWeekend = false,
  });

  final List<BoardRow> rows;
  final DateTime weekA;
  final DateTime weekB;
  final bool showWeekend;

  int get _days => showWeekend ? 7 : 5;

  @override
  Widget build(BuildContext context) {
    final width = boardHeadWidth + 2 * _days * boardDayWidth;
    return SingleChildScrollView(
      scrollDirection: Axis.horizontal,
      child: SizedBox(
        width: width,
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            _header(),
            for (final row in rows) _BoardRowView(row: row, days: _days),
          ],
        ),
      ),
    );
  }

  Widget _header() {
    Widget week(String text) => SizedBox(
      width: _days * boardDayWidth,
      child: Padding(
        padding: const EdgeInsets.symmetric(vertical: AppSpacing.sm),
        child: Text(
          text,
          style: AppText.small.copyWith(fontWeight: FontWeight.w600),
        ),
      ),
    );
    String title(String name, DateTime monday) =>
        '$name · ${calendarWeekLabel(monday)}';
    return Row(
      children: [
        const SizedBox(width: boardHeadWidth),
        week(title('Woche A', weekA)),
        week(title('Woche B', weekB)),
      ],
    );
  }
}

class _BoardRowView extends StatelessWidget {
  const _BoardRowView({required this.row, required this.days});

  final BoardRow row;
  final int days;

  @override
  Widget build(BuildContext context) => Container(
    decoration: const BoxDecoration(
      border: Border(top: BorderSide(color: NahbarColors.border)),
    ),
    child: Row(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        SizedBox(
          width: boardHeadWidth,
          child: _RowHead(row: row),
        ),
        for (final week in [true, false])
          for (final day in row.days(weekA: week).take(days))
            SizedBox(
              width: boardDayWidth,
              child: _DayCell(
                key: Key(
                  'cell-${row.employeeId}-${week ? 'a' : 'b'}-${day.weekday}',
                ),
                day: day,
              ),
            ),
      ],
    ),
  );
}

class _RowHead extends StatelessWidget {
  const _RowHead({required this.row});

  final BoardRow row;

  @override
  Widget build(BuildContext context) => Padding(
    padding: const EdgeInsets.all(AppSpacing.sm),
    child: Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(
          row.name,
          style: AppText.body.copyWith(fontWeight: FontWeight.w600),
        ),
        if (row.team.isNotEmpty || row.planningNote.isNotEmpty)
          Text(
            [row.team, row.planningNote].where((t) => t.isNotEmpty).join(' · '),
            style: AppText.small.copyWith(color: NahbarColors.muted),
          ),
        const SizedBox(height: AppSpacing.xs),
        Text(
          'Soll ${hours(row.weeklyHours)} · '
          'Ist A ${hours(row.a.istHours)} · B ${hours(row.b.istHours)}',
          key: Key('hours-${row.employeeId}'),
          style: AppText.small,
        ),
        const SizedBox(height: AppSpacing.xs),
        Wrap(
          spacing: AppSpacing.xs,
          runSpacing: AppSpacing.xs,
          children: [
            PlusMinusCell(row: row),
            if (row.a.overMax)
              StatusChip(
                'Woche A über Höchststunden',
                NahbarColors.rose,
                key: Key('over-max-a-${row.employeeId}'),
              ),
            if (row.b.overMax)
              StatusChip(
                'Woche B über Höchststunden',
                NahbarColors.rose,
                key: Key('over-max-b-${row.employeeId}'),
              ),
          ],
        ),
      ],
    ),
  );
}

class _DayCell extends StatelessWidget {
  const _DayCell({super.key, required this.day});

  final BoardDay day;

  @override
  Widget build(BuildContext context) {
    final blocked = day.blocked;
    return Container(
      constraints: const BoxConstraints(minHeight: 56),
      padding: const EdgeInsets.all(AppSpacing.xs),
      color: blocked == null ? null : NahbarColors.sand,
      child: blocked != null
          ? Text(
              blocked.label,
              style: AppText.small.copyWith(color: NahbarColors.muted),
            )
          : Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                for (final visit in day.visits)
                  Padding(
                    padding: const EdgeInsets.only(bottom: AppSpacing.xs),
                    child: Text(visit.label, style: AppText.small),
                  ),
              ],
            ),
    );
  }
}

/// Short weekday names, Monday first.
const _weekdayShort = ['Mo', 'Di', 'Mi', 'Do', 'Fr', 'Sa', 'So'];

/// The list mode for narrow screens: one card per carer with Soll, Ist, the
/// plus and minus hours and the tour of every day of one week. Nothing can be
/// dragged.
class PlanningBoardList extends StatelessWidget {
  const PlanningBoardList({
    super.key,
    required this.rows,
    required this.weekA,
    this.showWeekend = false,
  });

  final List<BoardRow> rows;

  /// Shows the days of week A, else those of week B.
  final bool weekA;
  final bool showWeekend;

  @override
  Widget build(BuildContext context) => Column(
    crossAxisAlignment: CrossAxisAlignment.stretch,
    children: [
      for (final row in rows)
        Container(
          key: Key('list-${row.employeeId}'),
          margin: const EdgeInsets.only(bottom: AppSpacing.sm),
          decoration: BoxDecoration(
            color: NahbarColors.surface,
            borderRadius: AppRadius.md,
            border: Border.all(color: NahbarColors.border),
          ),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              _RowHead(row: row),
              for (final day
                  in row.days(weekA: weekA).take(showWeekend ? 7 : 5))
                Padding(
                  padding: const EdgeInsets.fromLTRB(
                    AppSpacing.sm,
                    0,
                    AppSpacing.sm,
                    AppSpacing.xs,
                  ),
                  child: Row(
                    key: Key('list-${row.employeeId}-${day.weekday}'),
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      SizedBox(
                        width: 32,
                        child: Text(
                          _weekdayShort[day.weekday - 1],
                          style: AppText.small.copyWith(
                            fontWeight: FontWeight.w600,
                          ),
                        ),
                      ),
                      Expanded(
                        child: day.blocked != null
                            ? Text(
                                day.blocked!.label,
                                style: AppText.small.copyWith(
                                  color: NahbarColors.muted,
                                ),
                              )
                            : day.visits.isEmpty
                            ? Text(
                                '–',
                                style: AppText.small.copyWith(
                                  color: NahbarColors.muted,
                                ),
                              )
                            : Column(
                                crossAxisAlignment: CrossAxisAlignment.start,
                                children: [
                                  for (final v in day.visits)
                                    Text(v.label, style: AppText.small),
                                ],
                              ),
                      ),
                    ],
                  ),
                ),
              const SizedBox(height: AppSpacing.xs),
            ],
          ),
        ),
    ],
  );
}
