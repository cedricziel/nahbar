import 'package:flutter/material.dart';

import '../api_client.dart';
import '../app_state.dart';
import '../models.dart';
import '../theme.dart';
import '../visit_deviation.dart';
import '../visit_review_model.dart';
import '../widgets.dart';
import 'visit_correction.dart';

/// The day review (Tagesprüfung): the team's visits of a day with plan and
/// actual times, deviations and comments highlighted, released one by one or
/// all at once, with the times correctable in place.
class DayReviewPage extends StatefulWidget {
  const DayReviewPage({super.key, this.state, this.initialDay});

  /// Defaults to the global app state.
  final AppState? state;

  /// Defaults to yesterday.
  final DateTime? initialDay;

  @override
  State<DayReviewPage> createState() => _DayReviewPageState();
}

class _DayReviewPageState extends State<DayReviewPage> {
  late final AppState _app = widget.state ?? appState;
  late DateTime _day = widget.initialDay ?? _yesterday();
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

  void _setDay(DateTime day) {
    _day = DateTime(day.year, day.month, day.day);
    _load();
  }

  Future<void> _release(List<ReviewVisit> visits) async {
    ReleaseResult? result;
    final done = await runApiAction(
      context,
      () async => result = await _app.releaseVisits(visits),
    );
    if (!mounted) return;
    if (done && result != null) {
      final left = result!.refusals;
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(
          content: Text(
            left.isEmpty
                ? '${einsaetze(result!.released)} freigegeben.'
                : '${einsaetze(result!.released)} freigegeben, ${left.length} nicht: ${left.first}',
          ),
        ),
      );
    }
    await _load();
  }

  Future<void> _correct(ReviewVisit visit) async {
    await showReviewTimesDialog(context, visit, state: _app);
    if (mounted) await _load();
  }

  @override
  Widget build(BuildContext context) {
    final review = _review;
    final releasable = review?.releasable.toList() ?? const <ReviewVisit>[];
    return SingleChildScrollView(
      padding: const EdgeInsets.all(16),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          PageHeader(
            title: 'Tagesprüfung',
            subtitle: 'Plan- und Ist-Zeit prüfen und die Einsätze freigeben',
            actions: [
              _DayStepper(day: _day, onChanged: _setDay),
              FilledButton.icon(
                key: const Key('release-all'),
                onPressed: releasable.isEmpty
                    ? null
                    : () => _release(releasable),
                icon: const Icon(Icons.done_all, size: 18),
                label: Text('Alle freigeben (${releasable.length})'),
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
            const Center(child: CircularProgressIndicator())
          else if (review.visits.isEmpty)
            const EmptyState(
              icon: Icons.event_available_outlined,
              title: 'Keine Einsätze',
              message: 'An diesem Tag gab es im Team keine Einsätze.',
            )
          else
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
        ],
      ),
    );
  }
}

class _DayStepper extends StatelessWidget {
  const _DayStepper({required this.day, required this.onChanged});
  final DateTime day;
  final ValueChanged<DateTime> onChanged;

  @override
  Widget build(BuildContext context) => Row(
    mainAxisSize: MainAxisSize.min,
    children: [
      IconButton(
        key: const Key('day-prev'),
        tooltip: 'Vorheriger Tag',
        icon: const Icon(Icons.chevron_left),
        onPressed: () => onChanged(DateTime(day.year, day.month, day.day - 1)),
      ),
      Text(dateDe(day), style: AppText.h3),
      IconButton(
        key: const Key('day-next'),
        tooltip: 'Nächster Tag',
        icon: const Icon(Icons.chevron_right),
        onPressed: () => onChanged(DateTime(day.year, day.month, day.day + 1)),
      ),
    ],
  );
}

String _range(DateTime start, DateTime end) =>
    '${timeDe(start)}–${timeDe(end)}';

String _minutes(Duration d) => '${d.inMinutes} Min.';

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
    final corrects = visit.status != 'cancelled' && visit.status != 'missed';
    return Container(
      key: Key('review-${visit.id}'),
      padding: const EdgeInsets.symmetric(vertical: 12),
      decoration: BoxDecoration(
        color: highlighted
            ? NahbarColors.amberSoft.withValues(alpha: 0.5)
            : null,
        border: const Border(bottom: BorderSide(color: NahbarColors.border)),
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
                  NahbarColors.amber,
                ),
              if (!visit.finished) ...[
                StatusChip(
                  visit.status == 'planned' ? 'Geplant' : 'Läuft',
                  NahbarColors.blue,
                ),
              ] else if (visit.status != 'completed')
                StatusChip(
                  visit.status == 'cancelled'
                      ? 'Abgesagt'
                      : 'Nicht stattgefunden',
                  NahbarColors.rose,
                ),
              if (visit.reviewed)
                const StatusChip('Geprüft', NahbarColors.green),
            ],
          ),
          Text(
            '${visit.serviceName} · ${visit.employeeName}',
            style: AppText.small,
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
          if (visit.correctionReason.isNotEmpty)
            Text('Korrigiert: ${visit.correctionReason}', style: AppText.small),
          if (visit.reviewed && visit.reviewedByName.isNotEmpty)
            Text(
              'Freigegeben von ${visit.reviewedByName}',
              style: AppText.small,
            ),
          Wrap(
            spacing: 8,
            children: [
              if (visit.canRelease)
                TextButton(
                  key: Key('release-${visit.id}'),
                  onPressed: onRelease,
                  child: const Text('Freigeben'),
                ),
              if (corrects)
                TextButton(
                  key: Key('correct-${visit.id}'),
                  onPressed: onCorrect,
                  child: const Text('Zeiten korrigieren'),
                ),
            ],
          ),
        ],
      ),
    );
  }
}
