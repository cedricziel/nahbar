import 'package:material_ui/material_ui.dart';

import '../app_state.dart';
import '../assignment_declaration_model.dart';
import '../buttons.dart';
import '../form_dialog.dart';
import '../models.dart';
import '../signature_dialog.dart';
import '../theme.dart';
import '../widgets.dart';
import 'client_documents.dart' show DocumentPicker, pickDocumentFile;

/// Lets the client sign the prepared [declaration]; true once it is stored.
Future<bool> signAssignmentDeclaration(
  BuildContext context,
  AppState state,
  Client client,
  AssignmentDeclaration declaration,
) async {
  final data = await showSignatureDialog(
    context,
    title: 'Abtretungserklärung ${declaration.budgetLabel}',
    message: declaration.text,
  );
  if (data == null || !context.mounted) return false;
  return runApiAction(
    context,
    () => state.signAssignmentDeclaration(client.id, declaration.id, data),
  );
}

enum _Action { sign, open, upload, withdraw, delete }

/// The Abtretungserklärungen of a client per budget with validity and
/// document. Who edits clients also prepares, signs, uploads and withdraws.
class AssignmentDeclarationsCard extends StatefulWidget {
  const AssignmentDeclarationsCard({
    super.key,
    required this.client,
    this.pickDocument = pickDocumentFile,
  });

  final Client client;
  final DocumentPicker pickDocument;

  @override
  State<AssignmentDeclarationsCard> createState() =>
      _AssignmentDeclarationsCardState();
}

class _AssignmentDeclarationsCardState
    extends State<AssignmentDeclarationsCard> {
  late Future<List<AssignmentDeclaration>> _declarations = _load();

  bool get _mayEdit => appState.can('klienten.bearbeiten');

  Future<List<AssignmentDeclaration>> _load() =>
      appState.assignmentDeclarations(widget.client.id);

  void _reload() {
    if (!mounted) return;
    setState(() {
      _declarations = _load();
    });
  }

  Future<void> _dialog(Widget dialog) async {
    final saved = await showDialog<bool>(
      context: context,
      builder: (_) => dialog,
    );
    if (saved ?? false) _reload();
  }

  Future<void> _run(AssignmentDeclaration d, _Action action) async {
    final id = widget.client.id;
    switch (action) {
      case _Action.sign:
        if (await signAssignmentDeclaration(
          context,
          appState,
          widget.client,
          d,
        )) {
          _reload();
        }
      case _Action.open:
        await runApiAction(
          context,
          () => appState.downloadAssignmentDeclaration(id, d.id),
        );
      case _Action.upload:
        final file = await widget.pickDocument();
        if (file == null || !mounted) return;
        final uploaded = await runApiAction(
          context,
          () => appState.uploadClientDocument(
            id,
            'abtretung',
            file.name,
            file.bytes,
            declarationId: d.id,
          ),
        );
        if (uploaded) _reload();
      case _Action.withdraw:
        await _dialog(_WithdrawalDialog(widget.client, d));
      case _Action.delete:
        final confirmed = await confirmAction(
          context,
          title: 'Erklärung löschen?',
          message:
              '${d.budgetLabel}, ${d.periodLabel}. Sie ist noch nicht unterschrieben.',
          confirmLabel: 'Löschen',
        );
        if (!confirmed || !mounted) return;
        final deleted = await runApiAction(
          context,
          () => appState.deleteAssignmentDeclaration(id, d.id),
        );
        if (deleted) _reload();
    }
  }

  @override
  Widget build(BuildContext context) => SectionCard(
    title: 'Abtretungserklärungen',
    subtitle: 'Je Budget einmal unterschrieben, gültig bis zum Widerruf',
    action: _mayEdit
        ? AppButton.tertiary(
            onPressed: () => _dialog(_DeclarationDialog(widget.client)),
            icon: Icons.add,
            label: 'Erklärung',
          )
        : null,
    child: FutureBuilder<List<AssignmentDeclaration>>(
      future: _declarations,
      builder: (context, snapshot) {
        if (snapshot.hasError) {
          return LoadError(
            title: 'Die Abtretungserklärungen konnten nicht geladen werden.',
            error: snapshot.error,
            onRetry: _reload,
          );
        }
        final all = snapshot.data;
        if (all == null) return const SoftProgress.loading();
        return Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            for (final MapEntry(key: budget, value: label)
                in assignmentBudgets.entries) ...[
              Text(label, style: context.labelText),
              if (!all.any((d) => d.budget == budget))
                Text('Keine Erklärung hinterlegt.', style: context.smallText),
              for (final d in all)
                if (d.budget == budget)
                  _DeclarationRow(
                    d,
                    onAction: _mayEdit ? (action) => _run(d, action) : null,
                  ),
              const SizedBox(height: AppSpacing.md),
            ],
          ],
        );
      },
    ),
  );
}

class _DeclarationRow extends StatelessWidget {
  const _DeclarationRow(this.declaration, {this.onAction});
  final AssignmentDeclaration declaration;
  final ValueChanged<_Action>? onAction;

  Map<_Action, String> get _actions => {
    if (declaration.awaitsSignature) ...{
      _Action.sign: 'Auf diesem Gerät unterschreiben',
      _Action.delete: 'Löschen',
    } else ...{
      if (declaration.documentId != null) _Action.open: 'Dokument öffnen',
      if (!declaration.digital && appState.can('kundendokumente.hochladen'))
        _Action.upload: declaration.documentId == null
            ? 'Dokument hochladen'
            : 'Dokument ersetzen',
      _Action.withdraw: declaration.validUntil == null
          ? 'Widerrufen'
          : 'Ende ändern',
    },
  };

  @override
  Widget build(BuildContext context) => Row(
    children: [
      Expanded(
        child: Padding(
          padding: const EdgeInsets.symmetric(vertical: AppSpacing.sm),
          child: Wrap(
            spacing: AppSpacing.sm,
            runSpacing: AppSpacing.xs,
            crossAxisAlignment: WrapCrossAlignment.center,
            children: [
              Text(
                '${declaration.digital ? 'Digital' : 'Papier'} · ${declaration.periodLabel}',
                style: AppText.body,
              ),
              if (declaration.awaitsSignature)
                StatusChip('Unterschrift fehlt', context.colors.amber)
              else if (declaration.documentId == null)
                StatusChip('Dokument fehlt', context.colors.amber),
            ],
          ),
        ),
      ),
      if (onAction != null)
        PopupMenuButton<_Action>(
          tooltip: 'Erklärung bearbeiten',
          onSelected: onAction,
          itemBuilder: (_) => [
            for (final MapEntry(:key, :value) in _actions.entries)
              PopupMenuItem(value: key, child: Text(value)),
          ],
        ),
    ],
  );
}

class _DeclarationDialog extends StatefulWidget {
  const _DeclarationDialog(this.client);
  final Client client;

  @override
  State<_DeclarationDialog> createState() => _DeclarationDialogState();
}

class _DeclarationDialogState extends State<_DeclarationDialog>
    with SaveFlow<_DeclarationDialog> {
  var _budget = assignmentBudgets.keys.first;
  var _digital = true;
  DateTime? _from;
  DateTime? _until;

  Future<void> _save() => submit(
    {
      if (_from == null) 'validFrom': 'Pflichtfeld',
      if (!_digital && _from != null && (_until?.isBefore(_from!) ?? false))
        'validUntil': 'Das Ende liegt vor dem Beginn.',
    },
    () => appState.addAssignmentDeclaration(
      widget.client.id,
      budget: _budget,
      digital: _digital,
      validFrom: _from!,
      validUntil: _digital ? null : _until,
    ),
  );

  @override
  Widget build(BuildContext context) => FormDialog(
    title: 'Abtretungserklärung anlegen',
    saveLabel: 'Anlegen',
    saving: saving,
    onSave: _save,
    error: error,
    children: [
      Text(widget.client.name, style: context.smallText),
      dropdownField<String>(
        label: 'Budget',
        value: _budget,
        options: assignmentBudgets,
        errorText: fieldError('budget'),
        onChanged: (v) => setState(() => _budget = v ?? _budget),
      ),
      dropdownField<bool>(
        label: 'Unterschrift',
        value: _digital,
        options: const {
          true: 'Digital in Nahbar',
          false: 'Liegt auf Papier vor',
        },
        onChanged: (v) => setState(() => _digital = v ?? _digital),
      ),
      DateField(
        label: 'Gültig ab',
        value: _from,
        valuePrefix: 'Gültig ab ',
        errorText: fieldError('validFrom'),
        onChanged: saving ? null : (picked) => setState(() => _from = picked),
      ),
      if (!_digital)
        DateField(
          label: 'Gültig bis',
          value: _until,
          valuePrefix: 'Gültig bis ',
          emptyText: 'Bis auf Widerruf',
          clearable: true,
          firstDate: _from,
          errorText: fieldError('validUntil'),
          onChanged: saving
              ? null
              : (picked) => setState(() => _until = picked),
        ),
      Text(
        _digital
            ? 'Der Kunde unterschreibt im eigenen Zugang oder auf diesem Gerät. Erst dann gilt die Erklärung.'
            : 'Lade die unterschriebene Erklärung danach über das Menü der Erklärung hoch.',
        style: context.smallText,
      ),
    ],
  );
}

class _WithdrawalDialog extends StatefulWidget {
  const _WithdrawalDialog(this.client, this.declaration);
  final Client client;
  final AssignmentDeclaration declaration;

  @override
  State<_WithdrawalDialog> createState() => _WithdrawalDialogState();
}

class _WithdrawalDialogState extends State<_WithdrawalDialog>
    with SaveFlow<_WithdrawalDialog> {
  late DateTime? _until = widget.declaration.validUntil;

  Future<void> _save() => submit(
    {if (_until == null) 'validUntil': 'Pflichtfeld'},
    () => appState.withdrawAssignmentDeclaration(
      widget.client.id,
      widget.declaration.id,
      _until!,
    ),
  );

  @override
  Widget build(BuildContext context) => FormDialog(
    title: 'Abtretung widerrufen',
    saveLabel: 'Speichern',
    saving: saving,
    onSave: _save,
    error: error,
    children: [
      Text(
        '${widget.client.name} · ${widget.declaration.budgetLabel}',
        style: context.smallText,
      ),
      DateField(
        label: 'Letzter gültiger Tag',
        value: _until,
        valuePrefix: 'Letzter gültiger Tag ',
        firstDate: widget.declaration.validFrom,
        errorText: fieldError('validUntil'),
        onChanged: saving ? null : (picked) => setState(() => _until = picked),
      ),
      Text(
        'Unterschriebene Leistungsnachweise und ausgestellte Rechnungen bleiben unverändert.',
        style: context.smallText,
      ),
    ],
  );
}
