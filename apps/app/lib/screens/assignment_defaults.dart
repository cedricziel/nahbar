import 'package:material_ui/material_ui.dart';

import '../app_state.dart';
import '../assignment_choice.dart';
import '../care_proof_model.dart';
import '../form_dialog.dart';
import '../models.dart';
import '../search_select.dart';
import '../theme.dart';
import '../widgets.dart';

/// The office chooses a client and sets which assignments are preselected when
/// she signs a month. [month] is the one the preselection is shown for.
class AssignmentDefaultsDialog extends StatefulWidget {
  const AssignmentDefaultsDialog({
    super.key,
    required this.state,
    required this.month,
  });
  final AppState state;
  final DateTime month;

  @override
  State<AssignmentDefaultsDialog> createState() =>
      _AssignmentDefaultsDialogState();
}

class _AssignmentDefaultsDialogState extends State<AssignmentDefaultsDialog>
    with SaveFlow {
  Client? _client;
  Assignments? _loaded;
  Assignments? _chosen;

  Future<void> _choose(Client? client) async {
    setState(() {
      _client = client;
      _loaded = _chosen = null;
      error = null;
    });
    if (client == null) return;
    Assignments? loaded;
    final failure = await tryApi(() async {
      final proof = await widget.state.careProofOf(client, widget.month);
      loaded = proof.assignmentDefaults;
    });
    if (!mounted || _client != client) return;
    setState(() {
      _loaded = _chosen = loaded;
      error = failure?.message;
    });
  }

  /// Sends only what changed: an untouched § 45b keeps following the signed
  /// declaration.
  Future<void> _save() {
    final loaded = _loaded!;
    final chosen = _chosen!;
    return submit(
      const {},
      () => widget.state.setAssignmentDefaults(
        _client!,
        entlastung: chosen.entlastung == loaded.entlastung
            ? null
            : chosen.entlastung,
        verhinderung: chosen.verhinderung == loaded.verhinderung
            ? null
            : chosen.verhinderung,
      ),
    );
  }

  @override
  Widget build(BuildContext context) => FormDialog(
    title: 'Abtretung voreinstellen',
    saveLabel: 'Speichern',
    saving: saving,
    canSave: _chosen != _loaded,
    onSave: _save,
    error: error,
    children: [
      Text(
        'Diese Auswahl ist gesetzt, wenn der Kunde den Monat unterschreibt. Er '
        'kann sie dabei ändern. An wen abgerechnet wird, ändert sich nicht.',
        style: context.smallText,
      ),
      SearchSelect<Client>(
        label: 'Kunde',
        value: _client,
        options: {for (final c in widget.state.clients) c: c.name},
        onChanged: saving ? null : _choose,
      ),
      if (_loaded case final loaded?)
        AssignmentChoice(
          key: ValueKey(_client),
          initial: loaded,
          onChanged: saving ? null : (value) => setState(() => _chosen = value),
        )
      else if (_client != null && error == null)
        const LoadingState.inline(),
    ],
  );
}
