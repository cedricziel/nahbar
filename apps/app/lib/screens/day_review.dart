import 'package:material_ui/material_ui.dart';
import 'package:go_router/go_router.dart';

import '../api_client.dart';
import '../api_mapping.dart';
import '../app_state.dart';
import '../buttons.dart';
import '../day_review_table.dart';
import '../day_timeline.dart';
import '../filter_bar.dart';
import '../models.dart';
import '../theme.dart';
import '../visit_deviation.dart';
import '../visit_review_model.dart';
import '../widgets.dart';
import 'visit_correction.dart';
import 'work_day_dialogs.dart';

/// How the day review lays out the visits.
enum DayReviewView {
  list('Liste'),
  timeline('Zeitstrahl');

  const DayReviewView(this.label);
  final String label;

  /// The `view` query parameter; the list is the default and needs none.
  static DayReviewView parse(String? value) =>
      value == 'zeitstrahl' ? timeline : list;
}

/// The day review (Tagesprüfung): the team's visits of a day with plan and
/// actual times, deviations and comments highlighted, released one by one or
/// all at once, with the times correctable in place. The timeline view shows
/// the same visits per carer against the plan.
class DayReviewPage extends StatefulWidget {
  const DayReviewPage({
    super.key,
    this.state,
    this.initialDay,
    this.initialView = DayReviewView.list,
    this.initialOnlyBesonderheit = false,
  });

  /// Defaults to the global app state.
  final AppState? state;

  /// Defaults to yesterday.
  final DateTime? initialDay;
  final DayReviewView initialView;

  /// Shows only visits with a Besonderheit; the `besonderheit=1` parameter.
  final bool initialOnlyBesonderheit;

  @override
  State<DayReviewPage> createState() => _DayReviewPageState();
}

/// The table scrolls inside the page, so it needs a height of its own.
const _tableHeight = 560.0;

class _DayReviewPageState extends State<DayReviewPage> {
  late final AppState _app = widget.state ?? appState;
  late DateTime _day = widget.initialDay ?? _yesterday();
  late DayReviewView _view = widget.initialView;
  late bool _only = widget.initialOnlyBesonderheit;
  ReviewDay? _review;
  Object? _error;
  int _loads = 0;

  static DateTime _yesterday() {
    final now = DateTime.now();
    return DateTime(now.year, now.month, now.day - 1);
  }

  @override
  void initState() {
    super.initState();
    _load();
  }

  /// Loads the day; an answer overtaken by a later day is dropped.
  Future<void> _load() async {
    final load = ++_loads;
    setState(() {
      _review = null;
      _error = null;
    });
    try {
      final review = await _app.visitReview(_day);
      if (mounted && load == _loads) setState(() => _review = review);
    } on ApiError catch (error) {
      if (mounted && load == _loads) setState(() => _error = error);
    }
  }

  /// A link or the back button changes day or view from outside.
  @override
  void didUpdateWidget(DayReviewPage old) {
    super.didUpdateWidget(old);
    final day = widget.initialDay;
    final dayChanged = day != null && day != old.initialDay && day != _day;
    if (dayChanged) _day = DateTime(day.year, day.month, day.day);
    _view = widget.initialView == old.initialView ? _view : widget.initialView;
    _only = widget.initialOnlyBesonderheit == old.initialOnlyBesonderheit
        ? _only
        : widget.initialOnlyBesonderheit;
    if (dayChanged) _load();
  }

  void _setDay(DateTime day) {
    _day = DateTime(day.year, day.month, day.day);
    _showInPath();
    _load();
  }

  void _setView(DayReviewView view) {
    setState(() => _view = view);
    _showInPath();
  }

  void _setOnly(bool only) {
    setState(() => _only = only);
    _showInPath();
  }

  /// Puts day and view in the path so a link keeps them.
  void _showInPath() => GoRouter.maybeOf(context)?.go(
    Uri(
      path: '/day-review',
      queryParameters: {
        'date': apiDate(_day),
        if (_view == DayReviewView.timeline) 'view': 'zeitstrahl',
        if (_only) 'besonderheit': '1',
      },
    ).toString(),
  );

  Future<void> _release(List<ReviewVisit> visits) async {
    ReleaseResult? result;
    final done = await runApiAction(
      context,
      () async => result = await _app.releaseVisits(visits),
    );
    if (!mounted) return;
    if (done && result != null) {
      final left = result!.refusals;
      showNotice(
        context,
        left.isEmpty
            ? '${einsaetze(result!.released)} freigegeben.'
            : '${einsaetze(result!.released)} freigegeben, ${left.length} nicht: ${left.first}',
        kind: NoticeKind.success,
      );
    }
    await _load();
  }

  /// [start] and [end] are the times a dragged bar was dropped at; cancelling
  /// those leaves the page as it is, scroll position included.
  Future<void> _correct(
    ReviewVisit visit, {
    DateTime? start,
    DateTime? end,
  }) async {
    final saved = await showReviewTimesDialog(
      context,
      visit,
      state: _app,
      start: start,
      end: end,
    );
    if (mounted && (saved || start == null)) await _load();
  }

  Future<void> _correctWorkDay(ReviewWorkDay day) async {
    final saved = await showWorkDayCorrectionDialog(context, day, state: _app);
    if (mounted && saved) await _load();
  }

  /// The rule of the "Zeiten korrigieren" button, for who may use it.
  bool _draggable(ReviewVisit v) =>
      _app.can('leistungen.freigeben') && _correctable(v);

  /// Opens the visit of a bar with its plan, actual times and actions.
  Future<void> _open(ReviewVisit visit) => showDialog<void>(
    context: context,
    builder: (dialog) => AlertDialog(
      content: SizedBox(
        width: 480,
        child: SingleChildScrollView(
          child: _VisitRow(
            visit: visit,
            onRelease: () {
              Navigator.pop(dialog);
              _release([visit]);
            },
            onCorrect: () {
              Navigator.pop(dialog);
              _correct(visit);
            },
          ),
        ),
      ),
      actions: [
        AppButton.tertiary(
          label: 'Schließen',
          onPressed: () => Navigator.pop(dialog),
        ),
      ],
    ),
  );

  List<TimelineRow> _timelineRows(ReviewDay review) {
    final carers = <String, String>{
      if (!_only)
        for (final w in review.workDays) w.employeeId: w.employeeName,
      for (final v in review.visits) v.employeeId: v.employeeName,
    };
    final ids = carers.keys.toList()
      ..sort(
        (a, b) =>
            carerSortName(carers[a]!).compareTo(carerSortName(carers[b]!)),
      );
    return [for (final id in ids) _timelineRow(review, id, carers[id]!)];
  }

  TimelineRow _timelineRow(ReviewDay review, String id, String name) {
    final visits = review.visits.where((v) => v.employeeId == id).toList();
    final kept = visits.where(
      (v) => v.status != 'cancelled' && v.status != 'missed',
    );
    DateTime? planFrom, planTo;
    for (final v in kept) {
      if (planFrom == null || v.plannedStart.isBefore(planFrom)) {
        planFrom = v.plannedStart;
      }
      if (planTo == null || v.plannedEnd.isAfter(planTo)) planTo = v.plannedEnd;
    }
    return TimelineRow(
      id: id,
      title: name,
      marks: [
        for (final v in visits)
          if (v.staffingPairKey.isNotEmpty) _pairMark(review, v),
      ],
      workPlan: [
        if (planFrom != null && planTo != null)
          TimelineBar(
            id: id,
            kind: TimelineBarKind.workPlan,
            start: planFrom,
            end: planTo,
            label: _range(planFrom, planTo),
          ),
      ],
      workActual: [
        for (final (i, w)
            in review.workDays.where((w) => w.employeeId == id).indexed)
          TimelineBar(
            id: '$id-$i',
            kind: TimelineBarKind.workActual,
            start: w.start,
            end: w.end ?? w.start,
            open: w.end == null,
            label: w.end == null
                ? '${timeDe(w.start)}–offen'
                : _range(w.start, w.end!),
          ),
      ],
      plan: [
        for (final v in visits)
          TimelineBar(
            id: v.id,
            kind: TimelineBarKind.plan,
            start: v.plannedStart,
            end: v.plannedEnd,
            label: v.finished && v.status != 'completed'
                ? _calledOff(v)
                : v.clientName,
            tooltip:
                '${v.clientName} · ${_range(v.plannedStart, v.plannedEnd)}',
            besonderheit: v.actualStart == null ? v.besonderheitTooltip : '',
            muted: v.finished && v.status != 'completed',
            onTap: () => _open(v),
          ),
      ],
      actual: [
        for (final v in visits)
          if (v.actualStart case final start?)
            TimelineBar(
              id: v.id,
              kind: TimelineBarKind.actual,
              start: start,
              end: v.actualEnd ?? v.plannedEnd,
              open: v.actualEnd == null,
              label: v.actualEnd == null
                  ? 'Ist offen'
                  : _range(start, v.actualEnd!),
              tooltip:
                  '${v.clientName} · ${v.actualEnd == null ? 'Ist offen' : _range(start, v.actualEnd!)}',
              highlighted: v.deviates,
              reviewed: v.reviewed,
              besonderheit: v.besonderheitTooltip,
              onTap: () => _open(v),
              onChangeTimes: _draggable(v)
                  ? (from, to) => _correct(v, start: from, end: to)
                  : null,
            ),
      ],
    );
  }

  /// "2 Kräfte · Sandra" for a double-staffed visit, with the other carer's
  /// first name when the review holds their row too.
  Widget _pairMark(ReviewDay review, ReviewVisit visit) {
    final partner = review.visits
        .where(
          (v) => v.staffingPairKey == visit.staffingPairKey && v.id != visit.id,
        )
        .firstOrNull;
    return StatusChip.doubleStaffed(
      partner == null ? '' : partner.employeeName.split(' ').first,
      key: Key('pair-${visit.id}'),
    );
  }

  @override
  Widget build(BuildContext context) {
    final review = switch (_review) {
      final full? when _only => full.onlyBesonderheit(),
      final full => full,
    };
    final releasable = review?.releasable.toList() ?? const <ReviewVisit>[];
    final timeline = _view == DayReviewView.timeline;
    final rows = review == null ? const <TimelineRow>[] : _timelineRows(review);
    return SingleChildScrollView(
      padding: context.pagePadding,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          PageHeader(
            title: 'Tagesprüfung',
            subtitle: 'Plan- und Ist-Zeit prüfen und die Einsätze freigeben',
            actions: [
              ViewSwitch<DayReviewView>(
                key: const Key('review-view'),
                segments: [
                  for (final v in DayReviewView.values) ViewSegment(v, v.label),
                ],
                selected: _view,
                onChanged: _setView,
              ),
              StatusChip.filter(
                'Nur mit Besonderheit',
                context.colors.teal,
                key: const Key('only-besonderheit'),
                selected: _only,
                onSelected: _setOnly,
              ),
              DayStepper(day: _day, onChanged: _setDay),
              AppButton.primary(
                key: const Key('release-all'),
                label: 'Alle freigeben (${releasable.length})',
                onPressed: releasable.isEmpty
                    ? null
                    : () => _release(releasable),
                icon: Icons.done_all,
              ),
            ],
          ),
          const SizedBox(height: 18),
          if (_error case final error?)
            LoadError(
              title: 'Die Einsätze konnten nicht geladen werden.',
              error: error,
              onRetry: _load,
            )
          else if (review == null)
            const LoadingState()
          else if (timeline ? rows.isEmpty : review.visits.isEmpty)
            EmptyState(
              icon: Icons.event_available_outlined,
              title: _only
                  ? 'Keine Einsätze mit Besonderheit'
                  : 'Keine Einsätze',
              message: _only
                  ? 'An diesem Tag hat kein Einsatz eine Besonderheit.'
                  : 'An diesem Tag gab es im Team keine Einsätze.',
            )
          else if (timeline) ...[
            SectionCard(
              title: '${weekdayDe(_day)}, ${dateDe(_day)}',
              subtitle: 'Soll und Ist je Betreuungskraft',
              child: DayTimeline(day: _day, rows: rows),
            ),
            if (review.visits.isNotEmpty) ...[
              const SizedBox(height: AppSpacing.lg),
              SizedBox(
                height: _tableHeight,
                child: SollIstTable(
                  key: const Key('soll-ist'),
                  visits: review.visits,
                  day: _day,
                  onOpen: _open,
                  save: _app.saveFile,
                ),
              ),
            ],
          ] else
            SectionCard(
              title: '${weekdayDe(_day)}, ${dateDe(_day)}',
              subtitle:
                  '${review.reviewedCount} von ${review.visits.length} ${review.visits.length == 1 ? 'Einsatz' : 'Einsätzen'} geprüft',
              padding: const EdgeInsets.fromLTRB(20, 8, 20, 12),
              child: Column(
                children: [
                  for (final v in review.visits)
                    _VisitRow(
                      visit: v,
                      onRelease: () => _release([v]),
                      onCorrect: () => _correct(v),
                    ),
                ],
              ),
            ),
          if (review != null && !_only && review.workDays.isNotEmpty) ...[
            const SizedBox(height: AppSpacing.lg),
            SectionCard(
              title: 'Arbeitszeiten',
              subtitle: 'Arbeitstage des Teams von Start bis Ende',
              padding: const EdgeInsets.fromLTRB(20, 8, 20, 12),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  for (final day in review.workDays)
                    _WorkDayRow(
                      day: day,
                      onCorrect: _app.can('arbeitszeit.korrigieren')
                          ? () => _correctWorkDay(day)
                          : null,
                    ),
                ],
              ),
            ),
          ],
        ],
      ),
    );
  }
}

/// A carer's work day with its marks and, for who may, its correction.
class _WorkDayRow extends StatelessWidget {
  const _WorkDayRow({required this.day, required this.onCorrect});
  final ReviewWorkDay day;
  final VoidCallback? onCorrect;

  @override
  Widget build(BuildContext context) => Padding(
    key: Key('work-day-${day.id}'),
    padding: const EdgeInsets.symmetric(vertical: 6),
    child: Wrap(
      spacing: 8,
      runSpacing: 4,
      crossAxisAlignment: WrapCrossAlignment.center,
      children: [
        Text(day.employeeName, style: AppText.h3),
        Text(
          '${day.end == null ? '${timeDe(day.start)}–offen' : _range(day.start, day.end!)} '
          '(${day.startOrtLabel})',
          style: AppText.body,
        ),
        if (day.backfilled) StatusChip('nachgetragen', context.colors.amber),
        if (day.corrected) StatusChip('korrigiert', context.colors.blue),
        if (onCorrect != null)
          AppButton.tertiary(
            key: Key('correct-work-day-${day.id}'),
            label: 'Korrigieren',
            onPressed: onCorrect,
            size: ButtonSize.small,
          ),
      ],
    ),
  );
}

bool _correctable(ReviewVisit v) =>
    v.status != 'cancelled' && v.status != 'missed';

String _range(DateTime start, DateTime end) =>
    '${timeDe(start)}–${timeDe(end)}';

String _minutes(Duration d) => '${d.inMinutes} Min.';

String _calledOff(ReviewVisit v) =>
    v.status == 'cancelled' ? 'Abgesagt' : 'Nicht stattgefunden';

class _VisitRow extends StatelessWidget {
  const _VisitRow({
    required this.visit,
    required this.onRelease,
    required this.onCorrect,
  });
  final ReviewVisit visit;
  final VoidCallback onRelease;
  final VoidCallback onCorrect;

  @override
  Widget build(BuildContext context) {
    final start = visit.actualStart;
    final end = visit.actualEnd;
    final planned = visit.plannedEnd.difference(visit.plannedStart);
    final actual = start != null && end != null ? end.difference(start) : null;
    final deviation = start != null && end != null
        ? visitDeviationMinutes(
            plannedStart: visit.plannedStart,
            plannedEnd: visit.plannedEnd,
            actualStart: start,
            stop: end,
          )
        : 0;
    final highlighted = visit.highlights.isNotEmpty;
    return Container(
      key: Key('review-${visit.id}'),
      padding: const EdgeInsets.symmetric(vertical: 12),
      decoration: BoxDecoration(
        color: highlighted
            ? context.colors.amberSoft.withValues(alpha: 0.5)
            : null,
        border: Border(bottom: BorderSide(color: context.colors.border)),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Wrap(
            spacing: 8,
            runSpacing: 4,
            crossAxisAlignment: WrapCrossAlignment.center,
            children: [
              Text(visit.clientName, style: AppText.h3),
              if (visit.deviates)
                StatusChip(
                  'Abweichung ${deviation > 0 ? '+' : '−'}${deviation.abs()} Min.',
                  context.colors.amber,
                ),
              if (!visit.finished) ...[
                StatusChip(
                  visit.status == 'planned' ? 'Geplant' : 'Läuft',
                  context.colors.blue,
                ),
              ] else if (visit.status != 'completed')
                StatusChip(
                  visit.status == 'cancelled'
                      ? 'Abgesagt'
                      : 'Nicht stattgefunden',
                  context.colors.rose,
                ),
              if (visit.hasBesonderheit)
                StatusChip('Besonderheit', context.colors.teal),
              if (visit.reviewed) StatusChip('Geprüft', context.colors.green),
            ],
          ),
          Text(
            '${visit.serviceName} · ${visit.employeeName}',
            style: context.smallText,
          ),
          const SizedBox(height: 6),
          Wrap(
            spacing: 18,
            runSpacing: 2,
            children: [
              Text(
                'Plan ${_range(visit.plannedStart, visit.plannedEnd)} (${_minutes(planned)})',
                style: AppText.body,
              ),
              if (start != null && end != null && actual != null)
                Text(
                  'Ist ${_range(start, end)} (${_minutes(actual)})',
                  style: AppText.body.copyWith(fontWeight: FontWeight.w600),
                )
              else if (visit.finished && visit.status == 'completed')
                const Text('Ist offen', style: AppText.body),
            ],
          ),
          if (visit.note.isNotEmpty)
            Padding(
              padding: const EdgeInsets.only(top: 4),
              child: Text(
                '„${visit.note}“',
                key: Key('note-${visit.id}'),
                style: AppText.body.copyWith(fontStyle: FontStyle.italic),
              ),
            ),
          for (final b in visit.besonderheiten)
            Padding(
              padding: const EdgeInsets.only(top: 4),
              child: Text(
                '${b.label}: ${b.text}',
                key: Key('besonderheit-${visit.id}-${b.label}'),
                style: AppText.body,
              ),
            ),
          if (visit.correctionReason.isNotEmpty)
            Text(
              'Korrigiert: ${visit.correctionReason}',
              style: context.smallText,
            ),
          if (visit.reviewed && visit.reviewedByName.isNotEmpty)
            Text(
              'Freigegeben von ${visit.reviewedByName}',
              style: context.smallText,
            ),
          Wrap(
            spacing: 8,
            children: [
              if (visit.canRelease)
                AppButton.tertiary(
                  key: Key('release-${visit.id}'),
                  label: 'Freigeben',
                  onPressed: onRelease,
                  size: ButtonSize.small,
                ),
              if (_correctable(visit))
                AppButton.tertiary(
                  key: Key('correct-${visit.id}'),
                  label: 'Zeiten korrigieren',
                  onPressed: onCorrect,
                  size: ButtonSize.small,
                ),
            ],
          ),
        ],
      ),
    );
  }
}
