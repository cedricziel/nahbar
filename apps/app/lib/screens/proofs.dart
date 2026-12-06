import 'package:flutter/material.dart';

import '../api_client.dart';
import '../app_state.dart';
import '../care_proof_model.dart';
import '../filter_bar.dart';
import '../models.dart';
import '../theme.dart';
import '../widgets.dart';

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
  List<CareProof>? _proofs;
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
      final proofs = await _app.missingSignatures(_month);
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
    final month = _month;
    final noted = await runApiAction(
      context,
      () => _app.setPaperSignature(proof.clientId, month, paper: true),
    );
    if (!noted || !mounted) return;
    ScaffoldMessenger.of(context).showSnackBar(
      SnackBar(
        content: Text('Papierform für ${proof.clientName} vermerkt.'),
        action: SnackBarAction(
          label: 'Rückgängig',
          onPressed: () async {
            await runApiAction(
              context,
              () => _app.setPaperSignature(proof.clientId, month, paper: false),
            );
            if (mounted && _month == month) _load();
          },
        ),
      ),
    );
    await _load();
  }

  @override
  Widget build(BuildContext context) {
    final proofs = _proofs;
    return SingleChildScrollView(
      padding: const EdgeInsets.all(16),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          PageHeader(
            title: 'Unterschriften',
            subtitle: 'Wo im Monat die Unterschrift der Kunden fehlt',
            actions: [MonthStepper(month: _month, onChanged: _setMonth)],
          ),
          const SizedBox(height: 18),
          if (_error case final error?)
            LoadError(
              title: 'Die Unterschriften konnten nicht geladen werden.',
              error: error,
              onRetry: _load,
            )
          else if (proofs == null)
            const Center(child: CircularProgressIndicator())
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
    decoration: const BoxDecoration(
      border: Border(bottom: BorderSide(color: NahbarColors.border)),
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
              style: AppText.small,
            ),
          ],
        ),
        TextButton(
          onPressed: onPaper,
          child: const Text('Unterschrift liegt in Papierform vor'),
        ),
      ],
    ),
  );
}
