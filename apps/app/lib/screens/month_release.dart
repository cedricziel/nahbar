import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../api_client.dart';
import '../app_state.dart';
import '../care_proof_model.dart';
import '../filter_bar.dart';
import '../month_release_model.dart';
import '../models.dart';
import '../theme.dart';
import '../widgets.dart';
import 'proofs.dart';

/// The monthly release (Monatsfreigabe): at the start of the next month the
/// team lead sees what keeps the previous month from billing, notes paper
/// signatures and releases the month, which locks it.
class MonthReleasePage extends StatefulWidget {
  const MonthReleasePage({super.key, this.state, this.initialMonth});

  /// Defaults to the global app state.
  final AppState? state;

  /// Defaults to the previous month.
  final DateTime? initialMonth;

  @override
  State<MonthReleasePage> createState() => _MonthReleasePageState();
}

class _MonthReleasePageState extends State<MonthReleasePage> {
  /// Open visits listed before the rest is summarised.
  static const _listed = 50;

  late final AppState _app = widget.state ?? appState;
  late DateTime _month = widget.initialMonth ?? _previousMonth();
  MonthOverview? _overview;
  Object? _error;
  int _loads = 0;

  static DateTime _previousMonth() {
    final now = DateTime.now();
    return DateTime(now.year, now.month - 1);
  }

  @override
  void initState() {
    super.initState();
    _load();
  }

  /// Loads the month; an answer overtaken by a later month is dropped.
  Future<void> _load() async {
    final load = ++_loads;
    setState(() {
      _overview = null;
      _error = null;
    });
    try {
      final overview = await _app.monthOverview(_month);
      if (mounted && load == _loads) setState(() => _overview = overview);
    } on ApiError catch (error) {
      if (mounted && load == _loads) setState(() => _error = error);
    }
  }

  void _setMonth(DateTime month) {
    _month = month;
    _load();
  }

  Future<void> _notePaper(CareProof proof) async {
    final noted = await runApiAction(
      context,
      () => _app.setPaperSignature(proof.clientId, _month, paper: true),
    );
    if (noted && mounted) await _load();
  }

  Future<void> _release() async {
    final confirmed = await confirmAction(
      context,
      title: '${monthDe(_month)} freigeben?',
      message: 'Danach ist der Monat gesperrt und lässt sich abrechnen. Änderungen sind nur noch mit Begründung möglich und werden im Änderungsprotokoll festgehalten.',
      confirmLabel: 'Monat freigeben',
    );
    if (!confirmed || !mounted) return;
    MonthRelease? result;
    final done = await runApiAction(
      context,
      () async => result = await _app.releaseMonth(_month),
    );
    if (!mounted) return;
    if (done && result != null) {
      final waiting = result!.waiting;
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(
          content: Text(
            waiting == 0
                ? '${monthDe(_month)} freigegeben, ${kunden(result!.locked)} gesperrt.'
                : '${kunden(result!.locked)} gesperrt, ${kunden(waiting)} warten auf andere Teams.',
          ),
        ),
      );
    }
    await _load();
  }

  @override
  Widget build(BuildContext context) {
    final overview = _overview;
    return SingleChildScrollView(
      padding: const EdgeInsets.all(16),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          PageHeader(
            title: 'Monatsfreigabe',
            subtitle: 'Den Monat prüfen und für die Abrechnung freigeben',
            actions: [
              MonthStepper(month: _month, onChanged: _setMonth),
              FilledButton.icon(
                key: const Key('release-month'),
                onPressed: overview != null && overview.releasable
                    ? _release
                    : null,
                icon: const Icon(Icons.lock_outline, size: 18),
                label: const Text('Monat freigeben'),
              ),
            ],
          ),
          const SizedBox(height: 18),
          if (_error case final error?)
            LoadError(
              title: 'Der Monat konnte nicht geladen werden.',
              error: error,
              onRetry: _load,
            )
          else if (overview == null)
            const Center(child: CircularProgressIndicator())
          else if (overview.visitCount == 0)
            const EmptyState(
              icon: Icons.event_available_outlined,
              title: 'Keine Einsätze',
              message: 'In diesem Monat gab es im Team keine Einsätze.',
            )
          else
            ..._sections(overview),
        ],
      ),
    );
  }

  List<Widget> _sections(MonthOverview overview) {
    final missing = overview.missingSignatures;
    final open = overview.openVisits;
    return [
      SectionCard(
        title: 'Stand',
        subtitle: monthDe(_month),
        action: overview.locked
            ? const StatusChip(
                'Freigegeben',
                NahbarColors.green,
                key: Key('month-locked'),
              )
            : null,
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(
              '${overview.reviewedCount} von ${overview.visitCount} ${overview.visitCount == 1 ? 'Einsatz' : 'Einsätzen'} geprüft',
              key: const Key('reviewed-count'),
              style: AppText.body,
            ),
            const SizedBox(height: 4),
            Text(
              missing.isEmpty
                  ? 'Alle Unterschriften liegen vor.'
                  : 'Bei ${kunden(missing.length)} fehlt die Unterschrift.',
              key: const Key('signature-count'),
              style: AppText.body,
            ),
            if (overview.locked) ...[
              const SizedBox(height: 8),
              const Text(
                'Der Monat ist gesperrt. Änderungen sind nur mit Begründung möglich und stehen im Änderungsprotokoll.',
                style: AppText.small,
              ),
            ],
          ],
        ),
      ),
      if (open.isNotEmpty) ...[
        const SizedBox(height: 16),
        SectionCard(
          title: 'Einsätze offen',
          subtitle: '${einsaetze(open.length)} noch nicht geprüft',
          action: TextButton(
            onPressed: () => context.go('/day-review'),
            child: const Text('Zur Tagesprüfung'),
          ),
          padding: const EdgeInsets.fromLTRB(20, 8, 20, 12),
          child: Column(
            children: [
              for (final v in open.take(_listed)) _OpenVisitRow(visit: v),
              if (open.length > _listed)
                Padding(
                  padding: const EdgeInsets.only(top: 10),
                  child: Text(
                    'und ${open.length - _listed} weitere',
                    style: AppText.small,
                  ),
                ),
            ],
          ),
        ),
      ],
      if (missing.isNotEmpty) ...[
        const SizedBox(height: 16),
        SectionCard(
          title: 'Unterschrift fehlt',
          subtitle: kunden(missing.length),
          padding: const EdgeInsets.fromLTRB(20, 8, 20, 12),
          child: Column(
            children: [
              for (final p in missing)
                ProofRow(proof: p, onPaper: () => _notePaper(p)),
            ],
          ),
        ),
      ],
    ];
  }
}

class _OpenVisitRow extends StatelessWidget {
  const _OpenVisitRow({required this.visit});
  final OpenVisit visit;

  @override
  Widget build(BuildContext context) => Container(
    key: Key('open-${visit.visitId}'),
    padding: const EdgeInsets.symmetric(vertical: 10),
    decoration: const BoxDecoration(
      border: Border(bottom: BorderSide(color: NahbarColors.border)),
    ),
    child: Wrap(
      spacing: 12,
      runSpacing: 4,
      crossAxisAlignment: WrapCrossAlignment.center,
      children: [
        Text(visit.clientName, style: AppText.h3),
        Text(
          '${dateDe(visit.plannedStart)} · ${timeDe(visit.plannedStart)}',
          style: AppText.small,
        ),
        StatusChip(
          visit.notCompleted ? 'Nicht abgeschlossen' : 'Nicht geprüft',
          visit.notCompleted ? NahbarColors.blue : NahbarColors.amber,
        ),
      ],
    ),
  );
}
