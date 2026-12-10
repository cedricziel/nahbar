import 'package:flutter/material.dart';

import '../app_state.dart';
import '../employee_document_model.dart';
import '../models.dart';
import '../theme.dart';
import '../widgets.dart';
import 'client_documents.dart'
    show DocumentPicker, PickedDocument, pickDocumentFile;
import 'form_dialog.dart';

/// The documents of [employee] (Führerschein, Führungszeugnis, Nachweise),
/// newest first within each kind. Whoever has `personalakte.bearbeiten` files
/// and deletes them; the police certificate may be noted as seen without a file.
class EmployeeDocumentsSection extends StatefulWidget {
  const EmployeeDocumentsSection({
    super.key,
    required this.employee,
    required this.state,
    this.pickDocument = pickDocumentFile,
  });

  final Employee employee;
  final AppState state;
  final DocumentPicker pickDocument;

  @override
  State<EmployeeDocumentsSection> createState() =>
      _EmployeeDocumentsSectionState();
}

class _EmployeeDocumentsSectionState extends State<EmployeeDocumentsSection> {
  late Future<List<EmployeeDocument>> _documents = _load();

  Future<List<EmployeeDocument>> _load() =>
      widget.state.employeeDocuments(widget.employee.id);

  void _reload() {
    setState(() {
      _documents = _load();
    });
  }

  Future<void> _file() async {
    final filed = await showDialog<bool>(
      context: context,
      builder: (_) => _DocumentDialog(
        employee: widget.employee,
        state: widget.state,
        pickDocument: widget.pickDocument,
      ),
    );
    if (filed == true && mounted) _reload();
  }

  Future<void> _delete(EmployeeDocument document) async {
    final sure = await confirmAction(
      context,
      title: 'Dokument löschen?',
      message:
          '${document.kindLabel} vom ${dateDe(document.checkedOn)} wird '
          'gelöscht. Die Wiedervorlage richtet sich dann nach dem '
          'vorherigen Dokument dieser Art.',
      confirmLabel: 'Löschen',
    );
    if (!sure || !mounted) return;
    final deleted = await runApiAction(
      context,
      () =>
          widget.state.deleteEmployeeDocument(widget.employee.id, document.id),
    );
    if (deleted && mounted) _reload();
  }

  @override
  Widget build(BuildContext context) {
    return SectionCard(
      title: 'Dokumente',
      subtitle: 'Nachweise und Wiedervorlagen. Nur mit Recht zur Personalakte.',
      action: widget.state.can('personalakte.bearbeiten')
          ? TextButton.icon(
              onPressed: _file,
              icon: const Icon(
                Icons.upload_file_outlined,
                size: AppIconSize.sm,
              ),
              label: const Text('Ablegen'),
            )
          : null,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          FutureBuilder<List<EmployeeDocument>>(
            future: _documents,
            builder: (context, snapshot) {
              if (snapshot.hasError) {
                return const Text(
                  'Die Dokumente konnten nicht geladen werden.',
                  style: AppText.small,
                );
              }
              final documents = snapshot.data;
              if (documents == null) return const SoftProgress.loading();
              if (documents.isEmpty) {
                return const Text(
                  'Noch keine Dokumente abgelegt.',
                  style: AppText.small,
                );
              }
              return Material(
                type: MaterialType.transparency,
                child: Column(
                  children: [
                    for (final kind in employeeDocumentKinds.keys)
                      ..._group(
                        kind,
                        documents.where((d) => d.kind == kind).toList()
                          ..sort((a, b) => b.checkedOn.compareTo(a.checkedOn)),
                      ),
                  ],
                ),
              );
            },
          ),
        ],
      ),
    );
  }

  List<Widget> _group(String kind, List<EmployeeDocument> documents) {
    if (documents.isEmpty) return const [];
    return [
      Padding(
        padding: const EdgeInsets.only(top: AppSpacing.sm),
        child: Align(
          alignment: Alignment.centerLeft,
          child: Text(documentKindLabel(kind), style: AppText.h3),
        ),
      ),
      for (final document in documents) _row(document, documents.length > 1),
    ];
  }

  Widget _row(EmployeeDocument document, bool inHistory) {
    final parts = [
      'geprüft am ${dateDe(document.checkedOn)}',
      if (document.validUntil != null)
        'gültig bis ${dateDe(document.validUntil!)}',
      if (document.current && document.dueOn != null)
        'Wiedervorlage ${dateDe(document.dueOn!)}',
      if (document.hasFile) document.filename else 'nur eingesehen',
      if (document.note.isNotEmpty) document.note,
    ];
    return ListTile(
      key: Key('document-${document.id}'),
      contentPadding: EdgeInsets.zero,
      leading: Icon(
        document.hasFile
            ? Icons.description_outlined
            : Icons.visibility_outlined,
      ),
      title: Text(
        parts.join(' · '),
        maxLines: 3,
        overflow: TextOverflow.ellipsis,
      ),
      subtitle: inHistory && document.current
          ? const Text('maßgeblich', style: AppText.small)
          : null,
      onTap: document.hasFile
          ? () => runApiAction(
              context,
              () => widget.state.downloadEmployeeDocument(
                widget.employee.id,
                document.id,
              ),
            )
          : null,
      trailing: widget.state.can('personalakte.bearbeiten')
          ? IconButton(
              tooltip: 'Löschen',
              icon: const Icon(Icons.delete_outline, size: AppIconSize.md),
              onPressed: () => _delete(document),
            )
          : document.hasFile
          ? const Icon(Icons.download_outlined, size: AppIconSize.md)
          : null,
    );
  }
}

class _DocumentDialog extends StatefulWidget {
  const _DocumentDialog({
    required this.employee,
    required this.state,
    required this.pickDocument,
  });

  final Employee employee;
  final AppState state;
  final DocumentPicker pickDocument;

  @override
  State<_DocumentDialog> createState() => _DocumentDialogState();
}

class _DocumentDialogState extends State<_DocumentDialog>
    with SaveFlow<_DocumentDialog> {
  late final kinds = documentKindsFor(widget.employee.qualifications);
  final note = TextEditingController();
  String kind = employeeDocumentKinds.keys.first;
  DateTime checkedOn = DateTime.now();
  DateTime? validUntil;
  bool inspectionOnly = false;
  PickedDocument? file;

  @override
  void dispose() {
    note.dispose();
    super.dispose();
  }

  bool get withoutFile => kind == inspectionOnlyKind && inspectionOnly;

  Future<void> pick() async {
    final picked = await widget.pickDocument();
    if (picked != null && mounted) setState(() => file = picked);
  }

  Future<void> save() => submit(
    {
      if (!withoutFile && file == null)
        'file': 'Wähle eine Datei (PDF, JPEG oder PNG).',
    },
    () => widget.state.uploadEmployeeDocument(
      widget.employee.id,
      kind: kind,
      checkedOn: checkedOn,
      validUntil: validUntil,
      note: note.text.trim(),
      filename: withoutFile ? null : file?.name,
      bytes: withoutFile ? null : file?.bytes,
    ),
  );

  @override
  Widget build(BuildContext context) {
    return FormDialog(
      title: 'Dokument ablegen',
      saveLabel: 'Ablegen',
      saving: saving,
      onSave: save,
      error: error,
      children: [
        SearchSelect<String>(
          label: 'Art',
          value: kind,
          options: kinds,
          errorText: fieldError('kind'),
          onChanged: (v) => setState(() {
            kind = v ?? kind;
            // The app suggests "nur eingesehen" for the police certificate.
            inspectionOnly = kind == inspectionOnlyKind;
          }),
        ),
        DateField(
          label: 'Geprüft am',
          value: checkedOn,
          errorText: fieldError('checkedOn'),
          onChanged: (v) => setState(() => checkedOn = v ?? checkedOn),
          firstDate: DateTime(2000),
          lastDate: DateTime.now(),
        ),
        DateField(
          clearable: true,
          label: 'Gültig bis',
          value: validUntil,
          errorText: fieldError('validUntil'),
          onChanged: (v) => setState(() => validUntil = v),
          firstDate: DateTime(2000),
          lastDate: DateTime(2100),
          initialDate: DateTime.now(),
        ),
        if (kind == inspectionOnlyKind)
          SwitchListTile(
            contentPadding: EdgeInsets.zero,
            title: const Text('Nur eingesehen, ohne Datei'),
            value: inspectionOnly,
            onChanged: (v) => setState(() => inspectionOnly = v),
          ),
        if (!withoutFile)
          Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              OutlinedButton.icon(
                onPressed: pick,
                icon: const Icon(Icons.attach_file, size: AppIconSize.sm),
                label: Text(file?.name ?? 'Datei auswählen'),
              ),
              if (fieldError('file') case final message?)
                Padding(
                  padding: const EdgeInsets.only(top: AppSpacing.xs),
                  child: Text(
                    message,
                    style: AppText.small.copyWith(color: NahbarColors.rose),
                  ),
                ),
            ],
          ),
        textField(note, 'Notiz', errorText: fieldError('note')),
      ],
    );
  }
}

/// The reminders and missing proofs of [employee] as chips, in the look of
/// expiring qualifications. Everyone who sees the employee gets them, with kind
/// and date but without any file.
class DocumentWarningChips extends StatelessWidget {
  const DocumentWarningChips({super.key, required this.employee});
  final Employee employee;

  @override
  Widget build(BuildContext context) => Wrap(
    spacing: 6,
    runSpacing: 6,
    children: [
      for (final reminder in employee.documentReminders)
        StatusChip(
          reminder.label,
          NahbarColors.amber,
          key: Key('reminder-${employee.id}-${reminder.kind}'),
        ),
      for (final kind in employee.missingProofs)
        StatusChip(
          missingProofLabel(kind),
          NahbarColors.amber,
          key: Key('missing-proof-${employee.id}-$kind'),
        ),
    ],
  );
}
