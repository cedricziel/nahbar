import 'package:material_ui/material_ui.dart';

import 'buttons.dart';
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
Color plusMinusColor(NahbarPalette colors, PlusMinusLevel level) =>
    switch (level) {
      PlusMinusLevel.ok => colors.green,
      PlusMinusLevel.over => colors.amber,
      PlusMinusLevel.under => colors.rose,
    };

/// The plus and minus hours of a carer as a traffic light, "−2,0 Std.".
class PlusMinusCell extends StatelessWidget {
  const PlusMinusCell({super.key, required this.row});

  final BoardRow row;

  @override
  Widget build(BuildContext context) => StatusChip(
    differenceHours(row.plusMinus),
    plusMinusColor(context.colors, row.level),
    key: Key('plusminus-${row.employeeId}'),
  );
}

/// A card of the open demand: client, Einsatz, rhythm, duration, wish time,
/// regular carer and city, with how much of the need the series cover. A
/// draggable card is picked up by dragging it or by tapping it (or Enter on
/// the keyboard); any other offers [onPlan] ("Einplanen").
class DemandCard extends StatelessWidget {
  const DemandCard({
    super.key,
    required this.card,
    this.onPlan,
    this.onPick,
    this.picked = false,
    this.onDragEnd,
    this.onSuggest,
  });

  final BoardCard card;

  /// Shows the best cells for the card; offered where it cannot be dragged
  /// because the board is a list.
  final VoidCallback? onSuggest;

  /// Opens the planning of the Einsatz; offered on cards that cannot be dragged.
  final VoidCallback? onPlan;

  /// Picks the card up, by tap, key or drag; without it the card is plain.
  final VoidCallback? onPick;
  final bool picked;

  /// The card was let go without being dropped on a cell.
  final VoidCallback? onDragEnd;

  @override
  Widget build(BuildContext context) {
    final content = _content(context);
    if (!card.draggable || onPick == null) return content;
    final id = card.demand.slotId;
    return Semantics(
      button: true,
      selected: picked,
      label: 'Karte aufnehmen: ${card.summary}',
      child: InkWell(
        key: Key('pick-$id'),
        borderRadius: AppRadius.md,
        onTap: onPick,
        child: Draggable<BoardCard>(
          key: Key('drag-$id'),
          data: card,
          onDragStarted: picked ? null : onPick,
          onDraggableCanceled: (_, _) => onDragEnd?.call(),
          feedback: Material(
            color: Colors.transparent,
            child: SizedBox(width: 280, child: content),
          ),
          childWhenDragging: Opacity(opacity: 0.4, child: content),
          child: content,
        ),
      ),
    );
  }

  Widget _content(BuildContext context) {
    final demand = card.demand;
    return Container(
      padding: const EdgeInsets.all(AppSpacing.md),
      decoration: BoxDecoration(
        color: context.colors.surface,
        borderRadius: AppRadius.md,
        border: Border.all(
          color: picked ? context.colors.teal : context.colors.border,
          width: picked ? 2 : 1,
        ),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              if (card.draggable)
                Padding(
                  padding: EdgeInsets.only(right: AppSpacing.sm),
                  child: Icon(
                    Icons.drag_indicator,
                    size: AppIconSize.md,
                    color: context.colors.muted,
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
            style: context.smallText,
          ),
          if (demand.regularCarer.isNotEmpty)
            Text('Stammkraft ${demand.regularCarer}', style: context.smallText),
          const SizedBox(height: AppSpacing.xs),
          Text(
            card.coverage,
            key: Key('card-coverage-${demand.slotId}'),
            style: context.smallText.copyWith(color: context.colors.muted),
          ),
          if (card.draggable && onPick == null && onSuggest != null) ...[
            const SizedBox(height: AppSpacing.sm),
            AppButton.secondary(
              key: Key('suggest-${demand.slotId}'),
              label: 'Einplanen',
              onPressed: onSuggest,
              size: ButtonSize.small,
            ),
          ],
          if (!card.draggable && onPlan != null) ...[
            const SizedBox(height: AppSpacing.sm),
            AppButton.secondary(
              key: Key('plan-${demand.slotId}'),
              label: 'Einplanen',
              onPressed: onPlan,
              size: ButtonSize.small,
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
    this.picked,
    this.moving,
    this.suggested = const {},
    this.blocked = const {},
    this.onDrop,
    this.onPickVisit,
    this.onOpenVisit,
    this.onDragEnd,
  });

  final List<BoardRow> rows;
  final DateTime weekA;
  final DateTime weekB;
  final bool showWeekend;

  /// The card that was picked up; while there is one, the cells of the carers
  /// the caller may plan take it, by drop or by tap.
  final BoardCard? picked;

  /// The entry of a series that was picked up to move it; the cells take it
  /// like a card.
  final BoardMove? moving;

  /// The numbers 1 to 5 of the best cells for the picked card, by
  /// [BoardSuggestion.cellKey].
  final Map<String, int> suggested;

  /// Why a cell cannot take the picked card, by [BoardSuggestion.cellKey].
  final Map<String, String> blocked;
  final void Function(BoardRow row, bool weekA, int weekday)? onDrop;

  /// An entry of a series was picked up, by tap or drag; only called for the
  /// rows the caller may plan.
  final void Function(BoardMove move)? onPickVisit;

  /// A single visit was tapped; it has no series to move, so the schedule of
  /// its [day] opens.
  final void Function(BoardVisit visit, DateTime day)? onOpenVisit;

  /// Something was let go without being dropped on a cell.
  final VoidCallback? onDragEnd;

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
            _header(context),
            for (final row in rows)
              _BoardRowView(
                row: row,
                days: _days,
                weekA: weekA,
                weekB: weekB,
                suggested: suggested,
                blocked: blocked,
                onDrop: picked == null && moving == null ? null : onDrop,
                onPickVisit: onPickVisit,
                onOpenVisit: onOpenVisit,
                onDragEnd: onDragEnd,
              ),
          ],
        ),
      ),
    );
  }

  Widget _header(BuildContext context) {
    Widget week(String text) => SizedBox(
      width: _days * boardDayWidth,
      child: Padding(
        padding: const EdgeInsets.symmetric(vertical: AppSpacing.sm),
        child: Text(
          text,
          style: context.smallText.copyWith(fontWeight: FontWeight.w600),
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
  const _BoardRowView({
    required this.row,
    required this.days,
    required this.weekA,
    required this.weekB,
    this.suggested = const {},
    this.blocked = const {},
    this.onDrop,
    this.onPickVisit,
    this.onOpenVisit,
    this.onDragEnd,
  });

  final BoardRow row;
  final int days;
  final DateTime weekA;
  final DateTime weekB;
  final Map<String, int> suggested;
  final Map<String, String> blocked;
  final void Function(BoardRow row, bool weekA, int weekday)? onDrop;
  final void Function(BoardMove move)? onPickVisit;
  final void Function(BoardVisit visit, DateTime day)? onOpenVisit;
  final VoidCallback? onDragEnd;

  @override
  Widget build(BuildContext context) => Container(
    decoration: BoxDecoration(
      border: Border(top: BorderSide(color: context.colors.border)),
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
                onDrop:
                    onDrop == null ||
                        !row.editable ||
                        day.blocked == BoardBlock.notEmployed
                    ? null
                    : () => onDrop!(row, week, day.weekday),
                onPick: onPickVisit == null || !row.editable
                    ? null
                    : (visit) => onPickVisit!(
                        BoardMove(
                          visit: visit,
                          row: row,
                          weekA: week,
                          weekday: day.weekday,
                        ),
                      ),
                onOpen: onOpenVisit == null
                    ? null
                    : (visit) => onOpenVisit!(
                        visit,
                        DateTime(
                          (week ? weekA : weekB).year,
                          (week ? weekA : weekB).month,
                          (week ? weekA : weekB).day + day.weekday - 1,
                        ),
                      ),
                onDragEnd: onDragEnd,
                number:
                    suggested[boardCellKey(row.employeeId, week, day.weekday)],
                blockedBy:
                    blocked[boardCellKey(row.employeeId, week, day.weekday)],
                id: boardCellKey(row.employeeId, week, day.weekday),
                label:
                    '${row.name}, ${_weekdayLong[day.weekday - 1]}, '
                    'Woche ${week ? 'A' : 'B'}',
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
            style: context.smallText.copyWith(color: context.colors.muted),
          ),
        const SizedBox(height: AppSpacing.xs),
        Text(
          'Soll ${hours(row.weeklyHours)} · '
          'Ist A ${hours(row.a.istHours)} · B ${hours(row.b.istHours)}',
          key: Key('hours-${row.employeeId}'),
          style: context.smallText,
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
                context.colors.rose,
                key: Key('over-max-a-${row.employeeId}'),
              ),
            if (row.b.overMax)
              StatusChip(
                'Woche B über Höchststunden',
                context.colors.rose,
                key: Key('over-max-b-${row.employeeId}'),
              ),
          ],
        ),
      ],
    ),
  );
}

class _DayCell extends StatelessWidget {
  const _DayCell({
    super.key,
    required this.day,
    this.onDrop,
    this.onPick,
    this.onOpen,
    this.onDragEnd,
    this.number,
    this.blockedBy,
    this.id = '',
    this.label = '',
  });

  final BoardDay day;

  /// Takes the picked card or entry; null while the cell takes none.
  final VoidCallback? onDrop;

  /// Picks up an entry of a series; null where the carer may not be planned.
  final void Function(BoardVisit visit)? onPick;

  /// Opens a single visit.
  final void Function(BoardVisit visit)? onOpen;
  final VoidCallback? onDragEnd;

  /// Among the best cells for the picked card: 1 is the best.
  final int? number;

  /// The reason the picked card does not fit this cell.
  final String? blockedBy;

  /// Names the cell in the keys of its entries, see [boardCellKey].
  final String id;
  final String label;

  @override
  Widget build(BuildContext context) {
    final cell = _cell(context);
    final onDrop = this.onDrop;
    if (onDrop == null) return cell;
    return DragTarget<Object>(
      onWillAcceptWithDetails: (_) => true,
      onAcceptWithDetails: (_) => onDrop(),
      builder: (context, candidates, _) => Semantics(
        button: true,
        label: 'Karte ablegen: $label',
        child: InkWell(
          onTap: onDrop,
          child: DecoratedBox(
            position: DecorationPosition.foreground,
            decoration: BoxDecoration(
              border: Border.all(
                color: candidates.isEmpty
                    ? context.colors.border
                    : context.colors.teal,
                width: candidates.isEmpty ? 1 : 2,
              ),
            ),
            child: cell,
          ),
        ),
      ),
    );
  }

  /// A series can be picked up where the carer may be planned; a single visit
  /// opens the schedule. Anything else is plain text. While something is
  /// picked up, a tap on an entry is a tap on its cell.
  Widget _entry(BuildContext context, BoardVisit visit) {
    final text = Text(visit.label, style: context.smallText);
    final key = '${visit.assignmentId ?? visit.visitId}';
    final pick = onPick;
    final open = onOpen;
    if (visit.assignmentId != null && pick != null) {
      return Semantics(
        button: true,
        label: 'Serie verschieben: ${visit.label}',
        child: InkWell(
          key: Key('entry-$id-$key'),
          onTap: onDrop ?? () => pick(visit),
          child: Draggable<BoardVisit>(
            data: visit,
            onDragStarted: () => pick(visit),
            onDraggableCanceled: (_, _) => onDragEnd?.call(),
            feedback: Material(
              color: Colors.transparent,
              child: SizedBox(
                width: 200,
                child: Container(
                  padding: const EdgeInsets.all(AppSpacing.xs),
                  color: context.colors.surface,
                  child: text,
                ),
              ),
            ),
            childWhenDragging: Opacity(opacity: 0.4, child: text),
            child: text,
          ),
        ),
      );
    }
    if (visit.visitId != null && open != null) {
      return Semantics(
        button: true,
        label: 'Einsatz öffnen: ${visit.label}',
        child: InkWell(
          key: Key('entry-$id-$key'),
          onTap: onDrop ?? () => open(visit),
          child: text,
        ),
      );
    }
    return text;
  }

  Widget _cell(BuildContext context) {
    final blocked = day.blocked;
    final number = this.number;
    final reason = blockedBy;
    return Container(
      constraints: const BoxConstraints(minHeight: 56),
      padding: const EdgeInsets.all(AppSpacing.xs),
      color: blocked != null || reason != null
          ? context.colors.sand
          : number != null
          ? context.colors.teal.withValues(alpha: 0.12)
          : null,
      child: blocked != null
          ? Text(
              blocked.label,
              style: context.smallText.copyWith(color: context.colors.muted),
            )
          : Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                if (number != null)
                  SuggestionBadge(number, key: Key('suggestion-badge-$id')),
                if (reason != null)
                  Text(
                    reason,
                    key: Key('blocked-$id'),
                    style: context.smallText.copyWith(
                      color: context.colors.muted,
                    ),
                  ),
                for (final visit in day.visits)
                  Padding(
                    padding: const EdgeInsets.only(bottom: AppSpacing.xs),
                    child: _entry(context, visit),
                  ),
              ],
            ),
    );
  }
}

/// Short weekday names, Monday first.
const _weekdayShort = ['Mo', 'Di', 'Mi', 'Do', 'Fr', 'Sa', 'So'];

const _weekdayLong = [
  'Montag',
  'Dienstag',
  'Mittwoch',
  'Donnerstag',
  'Freitag',
  'Samstag',
  'Sonntag',
];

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
            color: context.colors.surface,
            borderRadius: AppRadius.md,
            border: Border.all(color: context.colors.border),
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
                          style: context.smallText.copyWith(
                            fontWeight: FontWeight.w600,
                          ),
                        ),
                      ),
                      Expanded(
                        child: day.blocked != null
                            ? Text(
                                day.blocked!.label,
                                style: context.smallText.copyWith(
                                  color: context.colors.muted,
                                ),
                              )
                            : day.visits.isEmpty
                            ? Text(
                                '–',
                                style: context.smallText.copyWith(
                                  color: context.colors.muted,
                                ),
                              )
                            : Column(
                                crossAxisAlignment: CrossAxisAlignment.start,
                                children: [
                                  for (final v in day.visits)
                                    Text(v.label, style: context.smallText),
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

/// The confirmation of a card dropped on a cell: where it lands, the rhythm
/// and the start, the first day, and what the check found. A conflict blocks
/// "Anlegen"; warnings turn it into "Trotzdem anlegen".
class DropBar extends StatelessWidget {
  const DropBar({
    super.key,
    required this.drop,
    required this.firstDay,
    required this.check,
    required this.onRhythm,
    required this.onStart,
    required this.onConfirm,
    required this.onCancel,
    this.checking = false,
    this.saving = false,
    this.problems = const [],
  });

  final BoardDrop drop;

  /// The first day the series takes place on.
  final DateTime firstDay;

  /// The answer of the check, null while it is on its way or failed.
  final BoardSuggestion? check;
  final bool checking;
  final bool saving;

  /// What the server refused the series for.
  final List<String> problems;
  final ValueChanged<int> onRhythm;
  final ValueChanged<TimeOfDay> onStart;
  final VoidCallback onConfirm;
  final VoidCallback onCancel;

  @override
  Widget build(BuildContext context) {
    final card = drop.card.demand;
    final conflicts = [...?check?.conflicts, ...problems];
    final warnings = check?.warnings ?? const <String>[];
    final blocked = conflicts.isNotEmpty || check == null || !check!.fits;
    final day = '${weekdayDe(firstDay)}, ${dateDe(firstDay)}';
    return SectionCard(
      key: const Key('drop-bar'),
      title: '${card.clientName} · ${card.slotName}',
      subtitle:
          '${drop.row.name} · ${weekdayDe(firstDay)}, '
          'Woche ${drop.weekA ? 'A' : 'B'}',
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Wrap(
            spacing: AppSpacing.md,
            runSpacing: AppSpacing.sm,
            crossAxisAlignment: WrapCrossAlignment.center,
            children: [
              if (drop.choosesRhythm)
                SegmentedButton<int>(
                  key: const Key('drop-rhythm'),
                  showSelectedIcon: false,
                  segments: [
                    ButtonSegment(value: 1, label: Text('Woche A+B')),
                    ButtonSegment(value: 2, label: Text('nur diese Woche')),
                  ],
                  selected: {drop.intervalWeeks},
                  onSelectionChanged: (v) => onRhythm(v.single),
                )
              else
                Text('14-tägig', style: context.smallText),
              TimeField(
                key: const Key('drop-start'),
                label: 'Beginn',
                emptyText: 'Beginn wählen',
                value: check == null || !check!.fits
                    ? null
                    : _clock(check!.start),
                valuePrefix: 'Beginn',
                valueSuffix: check == null ? null : '– ${check!.end}',
                onChanged: checking || saving
                    ? null
                    : (time) {
                        if (time != null) onStart(time);
                      },
              ),
              Text(
                'Erster Termin $day',
                key: const Key('drop-first-day'),
                style: context.smallText,
              ),
            ],
          ),
          if (checking) ...[
            const SizedBox(height: AppSpacing.sm),
            const SoftProgress.loading(),
          ],
          for (final conflict in conflicts) ...[
            const SizedBox(height: AppSpacing.sm),
            WarningNotice(conflict, icon: Icons.block),
          ],
          for (final warning in warnings) ...[
            const SizedBox(height: AppSpacing.sm),
            WarningNotice(warning),
          ],
          const SizedBox(height: AppSpacing.md),
          Wrap(
            spacing: AppSpacing.sm,
            runSpacing: AppSpacing.sm,
            children: [
              AppButton.primary(
                key: const Key('drop-confirm'),
                label: saving
                    ? 'Wird angelegt …'
                    : warnings.isEmpty
                    ? 'Anlegen'
                    : 'Trotzdem anlegen',
                onPressed: blocked || checking ? null : onConfirm,
                busy: saving,
              ),
              AppButton.secondary(
                key: const Key('drop-cancel'),
                label: 'Abbrechen',
                onPressed: saving ? null : onCancel,
              ),
            ],
          ),
        ],
      ),
    );
  }
}

TimeOfDay? _clock(String text) {
  final parts = text.split(':');
  if (parts.length != 2) return null;
  final hour = int.tryParse(parts[0]);
  final minute = int.tryParse(parts[1]);
  if (hour == null || minute == null) return null;
  return TimeOfDay(hour: hour, minute: minute);
}

/// The confirmation of moving a series: from which day on it belongs to the
/// carer, weekday and week of the cell. A conflict of the server stays on the
/// bar and nothing moves.
class MoveBar extends StatelessWidget {
  const MoveBar({
    super.key,
    required this.drop,
    required this.today,
    required this.saving,
    required this.problems,
    required this.onFrom,
    required this.onConfirm,
    required this.onCancel,
  });

  final BoardMoveDrop drop;
  final DateTime today;
  final bool saving;
  final List<String> problems;
  final ValueChanged<DateTime> onFrom;
  final VoidCallback onConfirm;
  final VoidCallback onCancel;

  @override
  Widget build(BuildContext context) {
    final visit = drop.move.visit;
    String place(BoardRow row, bool weekA, int weekday) =>
        '${row.name}, ${weekdayNames[weekday - 1]}, '
        'Woche ${weekA ? 'A' : 'B'}';
    return SectionCard(
      key: const Key('move-bar'),
      title: '${visit.clientName} verschieben',
      subtitle:
          'von ${place(drop.move.row, drop.move.weekA, drop.move.weekday)} '
          'nach ${place(drop.row, drop.weekA, drop.weekday)}',
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Wrap(
            spacing: AppSpacing.md,
            runSpacing: AppSpacing.sm,
            crossAxisAlignment: WrapCrossAlignment.center,
            children: [
              Text(
                visit.intervalWeeks == 2 ? '14-tägig' : 'wöchentlich',
                style: context.smallText,
              ),
              DateField(
                key: const Key('move-from'),
                label: 'Ab wann?',
                valuePrefix: 'Ab',
                value: drop.from,
                firstDate: today,
                lastDate: DateTime(today.year + 2, today.month, today.day),
                onChanged: saving
                    ? null
                    : (date) {
                        if (date != null) onFrom(date);
                      },
              ),
            ],
          ),
          for (final problem in problems) ...[
            const SizedBox(height: AppSpacing.sm),
            WarningNotice(problem, icon: Icons.block),
          ],
          const SizedBox(height: AppSpacing.md),
          Wrap(
            spacing: AppSpacing.sm,
            runSpacing: AppSpacing.sm,
            children: [
              AppButton.primary(
                key: const Key('move-confirm'),
                label: saving ? 'Wird verschoben …' : 'Verschieben',
                onPressed: saving ? null : onConfirm,
              ),
              AppButton.tertiary(
                key: const Key('move-cancel'),
                label: 'Abbrechen',
                onPressed: saving ? null : onCancel,
              ),
            ],
          ),
        ],
      ),
    );
  }
}

/// The number of a suggested cell, 1 being the best.
class SuggestionBadge extends StatelessWidget {
  const SuggestionBadge(this.number, {super.key});

  final int number;

  @override
  Widget build(BuildContext context) => Padding(
    padding: const EdgeInsets.only(bottom: AppSpacing.xs),
    child: Semantics(
      label: 'Vorschlag $number',
      excludeSemantics: true,
      child: Container(
        width: 20,
        height: 20,
        alignment: Alignment.center,
        decoration: BoxDecoration(
          color: context.colors.teal,
          shape: BoxShape.circle,
        ),
        child: Text(
          '$number',
          style: context.smallText.copyWith(
            color: context.colors.surface,
            fontWeight: FontWeight.w600,
          ),
        ),
      ),
    ),
  );
}

/// The best cells for a picked card, numbered like their badges on the board,
/// each with its reasons and warnings. A tap on one lays the card there.
class SuggestionPanel extends StatelessWidget {
  const SuggestionPanel({
    super.key,
    required this.suggestions,
    required this.rows,
    required this.loading,
    required this.onChoose,
    required this.onClose,
    this.failed = false,
  });

  final List<BoardSuggestion> suggestions;
  final List<BoardRow> rows;
  final bool loading;
  final bool failed;
  final ValueChanged<BoardSuggestion> onChoose;
  final VoidCallback onClose;

  @override
  Widget build(BuildContext context) {
    final names = {for (final row in rows) row.employeeId: row.name};
    final best = bestSuggestions(suggestions);
    return SectionCard(
      key: const Key('suggestions'),
      title: 'Vorschläge',
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          if (loading)
            const SoftProgress.loading()
          else if (failed)
            Text(
              'Die Vorschläge konnten nicht geladen werden.',
              key: const Key('suggestions-failed'),
              style: context.smallText,
            )
          else if (best.isEmpty)
            Text(
              'Keine Zelle dieser zwei Wochen passt.',
              key: const Key('no-suggestions'),
              style: context.smallText,
            ),
          for (final (index, cell) in best.indexed)
            InkWell(
              key: Key('suggestion-${index + 1}'),
              onTap: () => onChoose(cell),
              child: Padding(
                padding: const EdgeInsets.symmetric(vertical: AppSpacing.xs),
                child: Row(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    SuggestionBadge(index + 1),
                    const SizedBox(width: AppSpacing.sm),
                    Expanded(
                      child: SuggestionDetails(
                        suggestion: SubstituteSuggestion(
                          employeeId: cell.employeeId,
                          employeeName: cell.line(names[cell.employeeId] ?? ''),
                          reasons: cell.reasons,
                          warnings: cell.warnings,
                        ),
                      ),
                    ),
                  ],
                ),
              ),
            ),
          Align(
            alignment: Alignment.centerRight,
            child: AppButton.tertiary(
              key: const Key('suggestions-close'),
              label: 'Schließen',
              onPressed: onClose,
            ),
          ),
        ],
      ),
    );
  }
}
