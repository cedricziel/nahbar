import 'package:material_ui/material_ui.dart';

import '../api_client.dart';
import '../app_state.dart';
import '../buttons.dart';
import '../care_proof_model.dart';
import '../filter_bar.dart';
import '../models.dart';
import '../theme.dart';
import '../widgets.dart';
import 'assignment_defaults.dart';

/// Where the service proofs of a month still lack the client's signature, with
/// the note that the signature is on paper instead.
class ProofsPage extends StatefulWidget {
  const ProofsPage({super.key, this.state, this.initialMonth});

  /// Defaults to the global app state.
  final AppState? state;

  /// Defaults to the current month.
  final DateTime? initialMonth;

  @override
  State<ProofsPage> createState() => _ProofsPageState();
}

class _ProofsPageState extends State<ProofsPage> {
  late final AppState _app = widget.state ?? appState;
  late DateTime _month = widget.initialMonth ?? _currentMonth();
  ProofsToCheck? _proofs;
  Object? _error;
  int _loads = 0;

  static DateTime _currentMonth() {
    final now = DateTime.now();
    return DateTime(now.year, now.month);
  }

  @override
  void initState() {
    super.initState();
    _load();
  }

  /// Loads the open proofs; an answer overtaken by a later month is dropped.
  Future<void> _load() async {
    final load = ++_loads;
    setState(() {
      _proofs = null;
      _error = null;
    });
    try {
      final proofs = await _app.proofsToCheck(_month);
      if (mounted && load == _loads) setState(() => _proofs = proofs);
    } on ApiError catch (error) {
      if (mounted && load == _loads) setState(() => _error = error);
    }
  }

  void _setMonth(DateTime month) {
    _month = month;
    _load();
  }

  Future<void> _notePaper(CareProof proof) async {
    final noticeContext = context;
    final month = _month;
    final noted = await runApiAction(
      context,
      () => _app.setPaperSignature(proof.clientId, month, paper: true),
    );
    if (!noted || !mounted) return;
    showNotice(
      context,
      'Papierform für ${proof.clientName} vermerkt.',
      kind: NoticeKind.success,
      onAction: () async {
        await runApiAction(
          noticeContext,
          () => _app.setPaperSignature(proof.clientId, month, paper: false),
        );
        if (mounted && _month == month) _load();
      },
    );
    await _load();
  }

  Future<void> _setAssignmentDefaults() async {
    final saved = await showDialog<bool>(
      context: context,
      builder: (_) => AssignmentDefaultsDialog(state: _app, month: _month),
    );
    if (saved != true || !mounted) return;
    showNotice(
      context,
      'Voreinstellung der Abtretung gespeichert.',
      kind: NoticeKind.success,
    );
  }

  @override
  Widget build(BuildContext context) {
    final proofs = _proofs?.open;
    final withdrawn = _proofs?.assignmentWithdrawn ?? const <CareProof>[];
    return SingleChildScrollView(
      padding: context.pagePadding,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          PageHeader(
            title: 'Unterschriften',
            subtitle: 'Wo im Monat die Unterschrift der Kunden fehlt',
            actions: [
              MonthStepper(month: _month, onChanged: _setMonth),
              if (_app.can('klienten.bearbeiten'))
                AppButton.secondary(
                  label: 'Abtretung voreinstellen',
                  onPressed: _setAssignmentDefaults,
                ),
            ],
          ),
          const SizedBox(height: 18),
          if (withdrawn.isNotEmpty) ...[
            WarningNotice(
              '${withdrawn.map((p) => p.clientName).join(', ')}: Bei der '
              'Unterschrift nicht gewählt, abgerechnet wird weiter an die '
              'Pflegekasse. Bitte klären.',
              title: 'Abtretung Entlastungsleistung (§ 45b) fehlt',
            ),
            const SizedBox(height: 18),
          ],
          if (_error case final error?)
            LoadError(
              title: 'Die Unterschriften konnten nicht geladen werden.',
              error: error,
              onRetry: _load,
            )
          else if (proofs == null)
            const LoadingState()
          else if (proofs.isEmpty)
            const EmptyState(
              icon: Icons.task_alt,
              title: 'Nichts offen',
              message: 'In diesem Monat fehlt keine Unterschrift. Jeder Leistungsnachweis ist unterschrieben oder liegt in Papierform vor.',
            )
          else
            SectionCard(
              title: 'Unterschrift fehlt',
              subtitle: kunden(proofs.length),
              padding: const EdgeInsets.fromLTRB(20, 8, 20, 12),
              child: Column(
                children: [
                  for (final p in proofs)
                    ProofRow(proof: p, onPaper: () => _notePaper(p)),
                ],
              ),
            ),
        ],
      ),
    );
  }
}

/// A client whose proof lacks the signature, with the note that it is on paper.
class ProofRow extends StatelessWidget {
  const ProofRow({super.key, required this.proof, required this.onPaper});
  final CareProof proof;
  final VoidCallback onPaper;

  @override
  Widget build(BuildContext context) => Container(
    padding: const EdgeInsets.symmetric(vertical: 10),
    decoration: BoxDecoration(
      border: Border(bottom: BorderSide(color: context.colors.border)),
    ),
    child: Wrap(
      spacing: 12,
      runSpacing: 4,
      crossAxisAlignment: WrapCrossAlignment.center,
      children: [
        Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(proof.clientName, style: AppText.h3),
            Text(
              '${proof.unsignedVisitIds.length} von ${proof.visitCount} Einsätzen ohne Unterschrift',
              style: context.smallText,
            ),
          ],
        ),
        AppButton.tertiary(
          onPressed: onPaper,
          label: 'Unterschrift liegt in Papierform vor',
        ),
      ],
    ),
  );
}
