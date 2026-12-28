import 'dart:typed_data';

import 'package:file_picker/file_picker.dart';
import 'package:material_ui/material_ui.dart';

import '../api_client.dart' show ApiError;
import '../app_state.dart';
import '../buttons.dart';
import '../csv_export.dart';
import '../download.dart';
import '../import_model.dart';
import '../theme.dart';
import '../widgets.dart';

/// A file the user picked for an import.
typedef PickedImportFile = ({String name, Uint8List bytes});
typedef ImportFilePicker = Future<PickedImportFile?> Function();

Future<PickedImportFile?> pickImportFile() async {
  final file = await FilePicker.pickFile(
    type: FileType.custom,
    allowedExtensions: const ['csv', 'txt', 'xlsx'],
  );
  if (file == null) return null;
  return (name: file.name, bytes: await file.readAsBytes());
}

/// Opens the import wizard for [kind]. The caller passes the page's state so
/// the wizard previews through the real API and refreshes the lists afterwards.
Future<void> showImportWizard(
  BuildContext context,
  ImportKind kind, {
  AppState? state,
  ImportFilePicker pickFile = pickImportFile,
}) {
  final app = state ?? appState;
  return showDialog<void>(
    context: context,
    builder: (_) => Dialog(
      insetPadding: const EdgeInsets.all(12),
      child: ConstrainedBox(
        constraints: const BoxConstraints(maxWidth: 820, maxHeight: 760),
        child: Padding(
          padding: const EdgeInsets.all(20),
          child: ImportWizard(
            kind: kind,
            service: app,
            pickFile: pickFile,
            saveFile: app.saveFile,
          ),
        ),
      ),
    ),
  );
}

/// The three steps of one import: choose the file, map and preview, then
/// import and show the result.
class ImportWizard extends StatefulWidget {
  const ImportWizard({
    super.key,
    required this.kind,
    required this.service,
    required this.saveFile,
    this.pickFile = pickImportFile,
    this.onImported,
  });

  final ImportKind kind;
  final ImportService service;
  final Future<void> Function(Download) saveFile;
  final ImportFilePicker pickFile;
  final VoidCallback? onImported;

  @override
  State<ImportWizard> createState() => _ImportWizardState();
}

class _ImportWizardState extends State<ImportWizard> {
  PickedImportFile? _file;
  ImportPreview? _preview;
  String? _sheet;
  List<ImportPreset> _presets = const [];
  String? _presetId;
  Map<String, String> _mapping = const {};
  ImportResult? _result;
  bool _busy = false;
  String? _error;

  Future<void> _pick() async {
    final file = await widget.pickFile();
    if (file == null || !mounted) return;
    setState(() {
      _file = file;
      _result = null;
      _preview = null;
      _error = null;
      _presetId = null;
      _sheet = null;
      _mapping = const {};
    });
    await _refresh();
    await _loadPresets();
  }

  Future<void> _loadPresets() async {
    try {
      final presets = await widget.service.importPresets(widget.kind);
      if (mounted) setState(() => _presets = presets);
    } on ApiError {
      // A missing preset list must not keep the import from working.
    }
  }

  Future<void> _refresh({
    String? presetId,
    Map<String, String>? mapping,
    String? sheet,
  }) async {
    final file = _file;
    if (file == null) return;
    setState(() {
      _busy = true;
      _error = null;
    });
    try {
      final preview = await widget.service.importPreview(
        widget.kind,
        fileName: file.name,
        bytes: file.bytes,
        mapping: mapping ?? _mapping,
        presetId: presetId ?? _presetId,
        sheet: sheet ?? _sheet,
      );
      if (!mounted) return;
      final sent = mapping ?? _mapping;
      setState(() {
        _preview = preview;
        _mapping = {
          for (final entry in sent.entries)
            if (entry.value.isEmpty) entry.key: '',
          ...preview.mapping,
        };
        _presetId = presetId ?? _presetId;
        _sheet = preview.sheet.isEmpty ? null : preview.sheet;
      });
    } on ApiError catch (error) {
      if (mounted) setState(() => _error = error.message);
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  /// The columns the person assigned, without the fields left out.
  Map<String, String> get _chosenMapping => {
    for (final entry in _mapping.entries)
      if (entry.value.isNotEmpty) entry.key: entry.value,
  };

  Future<void> _selectPreset(String? id) async {
    if (id == null) {
      setState(() => _presetId = null);
      await _refresh(presetId: null, mapping: const {});
      return;
    }
    final preset = _presets.where((p) => p.id == id).firstOrNull;
    setState(() {
      _presetId = id;
      _mapping = preset?.mapping ?? const {};
    });
    await _refresh(presetId: id, mapping: const {});
  }

  Future<void> _run() async {
    final file = _file;
    if (file == null) return;
    setState(() {
      _busy = true;
      _error = null;
    });
    try {
      final result = await widget.service.importRun(
        widget.kind,
        fileName: file.name,
        bytes: file.bytes,
        mapping: _mapping,
        presetId: _presetId,
        sheet: _sheet,
      );
      if (!mounted) return;
      setState(() => _result = result);
      widget.onImported?.call();
    } on ApiError catch (error) {
      if (mounted) setState(() => _error = error.message);
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _savePreset() async {
    final name = await _askName();
    if (name == null || name.trim().isEmpty || !mounted) return;
    var overwrite = false;
    while (true) {
      try {
        final saved = await widget.service.importSavePreset(
          kind: widget.kind,
          name: name.trim(),
          mapping: _chosenMapping,
          overwrite: overwrite,
        );
        if (!mounted) return;
        setState(() {
          _presets = [..._presets.where((p) => p.id != saved.id), saved]
            ..sort(
              (a, b) => a.name.toLowerCase().compareTo(b.name.toLowerCase()),
            );
          _presetId = saved.id;
        });
        return;
      } on ApiError catch (error) {
        if (error.status != 409 || overwrite) {
          if (mounted) setState(() => _error = error.message);
          return;
        }
        final replace = await confirmAction(
          context,
          title: 'Preset überschreiben?',
          message:
              '„${name.trim()}“ existiert bereits. Soll die Zuordnung ersetzt werden?',
          confirmLabel: 'Überschreiben',
        );
        if (!replace || !mounted) return;
        overwrite = true;
      }
    }
  }

  Future<String?> _askName() => showDialog<String>(
    context: context,
    builder: (dialogContext) {
      final controller = TextEditingController();
      return AlertDialog(
        title: const Text('Zuordnung speichern'),
        content: TextField(
          controller: controller,
          autofocus: true,
          decoration: const InputDecoration(labelText: 'Name des Presets'),
          onSubmitted: (value) => Navigator.pop(dialogContext, value),
        ),
        actions: [
          AppButton.tertiary(
            onPressed: () => Navigator.pop(dialogContext),
            label: 'Abbrechen',
          ),
          AppButton.primary(
            onPressed: () => Navigator.pop(dialogContext, controller.text),
            label: 'Speichern',
          ),
        ],
      );
    },
  );

  Download _linksCsv(Iterable<InvitationLink> links) {
    final base = Uri.base;
    return csvDownload('einladungslinks', [
      CsvTable(
        const ['Name', 'E-Mail-Adresse', 'Link'],
        [
          for (final link in links)
            [
              link.name,
              link.email,
              base
                  .resolveUri(
                    Uri(
                      path: '/passwort-festlegen',
                      queryParameters: {'token': link.token},
                    ),
                  )
                  .toString(),
            ],
        ],
      ),
    ]);
  }

  @override
  Widget build(BuildContext context) {
    return Column(
      mainAxisSize: MainAxisSize.min,
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Row(
          children: [
            Expanded(
              child: Text(
                '${widget.kind.title} importieren',
                style: AppText.h2,
              ),
            ),
            AppIconButton(
              tooltip: 'Schließen',
              onPressed: _busy ? null : () => Navigator.pop(context),
              icon: Icons.close,
            ),
          ],
        ),
        const SizedBox(height: 4),
        Text(
          'CSV (Semikolon oder Komma, UTF-8 oder Windows-1252) oder Excel (.xlsx) '
          'mit Kopfzeile, höchstens 5 MB und 5.000 Zeilen. '
          'Die Datei wird nicht gespeichert.',
          style: context.smallText,
        ),
        const SizedBox(height: 14),
        Flexible(
          child: SingleChildScrollView(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                _fileRow(),
                if (_error != null) ...[
                  const SizedBox(height: 12),
                  _errorBox(_error!),
                ],
                if (_file != null && _preview != null && _result == null) ...[
                  const SizedBox(height: 16),
                  if (_preview!.sheets.length > 1) ...[
                    _sheetRow(_preview!),
                    const SizedBox(height: 12),
                  ],
                  _presetRow(),
                  const SizedBox(height: 12),
                  _mappingList(),
                  const SizedBox(height: 12),
                  _previewBox(),
                ],
                if (_result != null) ...[
                  const SizedBox(height: 18),
                  _resultBox(),
                ],
              ],
            ),
          ),
        ),
        const SizedBox(height: 14),
        _actions(),
      ],
    );
  }

  Widget _fileRow() => Row(
    children: [
      Expanded(
        child: Text(
          _file == null ? 'Noch keine Datei gewählt.' : _file!.name,
          overflow: TextOverflow.ellipsis,
        ),
      ),
      const SizedBox(width: 10),
      AppButton.secondary(
        onPressed: _busy ? null : _pick,
        icon: Icons.upload_file_outlined,
        label: _file == null ? 'Datei auswählen' : 'Andere Datei',
      ),
    ],
  );

  /// Only a workbook with several visible sheets asks which one to read.
  Widget _sheetRow(ImportPreview preview) => SearchSelect<String>(
    label: 'Blatt der Arbeitsmappe',
    value: preview.sheet,
    options: {for (final name in preview.sheets) name: name},
    onChanged: _busy
        ? null
        : (name) {
            if (name == null || name == _sheet) return;
            setState(() => _mapping = const {});
            _refresh(sheet: name, mapping: const {});
          },
  );

  Widget _presetRow() {
    final value = _presets.any((p) => p.id == _presetId) ? _presetId : null;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        SearchSelect<String>(
          label: 'Preset',
          value: value,
          options: {for (final preset in _presets) preset.id: preset.name},
          clearLabel: 'Kein Preset',
          onChanged: _busy ? null : _selectPreset,
        ),
        Align(
          alignment: Alignment.centerRight,
          child: AppButton.tertiary(
            onPressed: _busy || _chosenMapping.isEmpty ? null : _savePreset,
            label: 'Als Preset speichern',
          ),
        ),
      ],
    );
  }

  Widget _mappingList() {
    final preview = _preview!;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Text('Spalten zuordnen', style: AppText.h3),
        const SizedBox(height: 6),
        for (final field in preview.fields)
          Padding(
            padding: const EdgeInsets.only(bottom: 8),
            child: SearchSelect<String>(
              label: field.required ? '${field.label} *' : field.label,
              key: ValueKey(field.key),
              value: preview.columns.contains(_mapping[field.key])
                  ? _mapping[field.key]
                  : null,
              options: {for (final column in preview.columns) column: column},
              clearLabel: 'Nicht zuordnen',
              onChanged: _busy
                  ? null
                  : (column) => setState(() {
                      final next = Map.of(_mapping);
                      if (column == null) {
                        // An empty column tells the server the field was left
                        // out; without it the header match maps it again.
                        next[field.key] = '';
                      } else {
                        next[field.key] = column;
                      }
                      _mapping = next;
                    }),
            ),
          ),
      ],
    );
  }

  Widget _previewBox() {
    final preview = _preview!;
    final labels = preview.rows.isEmpty
        ? <String>[]
        : preview.rows.first.keys.toList();
    // What happens to a row reads first.
    if (labels.remove('Status')) labels.insert(0, 'Status');
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Text('Vorschau', style: AppText.h3),
        const SizedBox(height: 4),
        Text(
          '${preview.totalRows} Zeilen · ${preview.errorRows} fehlerhaft',
          style: context.smallText,
        ),
        if (preview.message.isNotEmpty) ...[
          const SizedBox(height: 6),
          _errorBox(preview.message),
        ],
        if (preview.missingColumns.isNotEmpty) ...[
          const SizedBox(height: 6),
          _errorBox(
            'Im Preset fehlen diese Spalten in der Datei: '
            '${preview.missingColumns.join(', ')}',
          ),
        ],
        if (labels.isNotEmpty) ...[
          const SizedBox(height: 8),
          SingleChildScrollView(
            scrollDirection: Axis.horizontal,
            child: DataTable(
              columns: [
                for (final label in labels) DataColumn(label: Text(label)),
              ],
              rows: [
                for (final row in preview.rows)
                  DataRow(
                    cells: [
                      for (final label in labels)
                        DataCell(Text(row[label] ?? '')),
                    ],
                  ),
              ],
            ),
          ),
        ],
        if (preview.errors.isNotEmpty) ...[
          const SizedBox(height: 10),
          Text('Fehler', style: AppText.h3),
          const SizedBox(height: 4),
          for (final issue in preview.errors.take(50))
            Padding(
              padding: const EdgeInsets.only(bottom: 6),
              child: Text(
                'Zeile ${issue.row} · ${issue.column}: ${issue.reason}',
                style: context.smallText,
              ),
            ),
        ],
      ],
    );
  }

  Widget _resultBox() {
    final result = _result!;
    final fallbackCount = result.fallbackLinks.length;
    final deliveries = result.invitationLinks
        .where((invitation) => invitation.delivery.isNotEmpty)
        .toList();
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Text('Ergebnis', style: AppText.h3),
        const SizedBox(height: 6),
        Text('${result.imported} ${widget.kind.title} importiert.'),
        if (result.updated > 0)
          Text(
            '${result.imported - result.updated} angelegt, '
            '${result.updated} aktualisiert.',
          ),
        if (result.accounts > 0)
          Text('${result.accounts} Zugänge angelegt, je mit Einladungslink.'),
        if (fallbackCount > 0) ...[
          const SizedBox(height: 10),
          Text(
            '$fallbackCount Einladungen konnten nicht '
            'zugestellt werden. Die Linkliste gibt es nur jetzt.',
            style: context.smallText,
          ),
          const SizedBox(height: 6),
          Align(
            alignment: Alignment.centerLeft,
            child: ExportButton(
              file: () => _linksCsv(result.fallbackLinks),
              save: widget.saveFile,
              label: 'Linkliste herunterladen',
            ),
          ),
        ],
        if (deliveries.isNotEmpty) ...[
          const SizedBox(height: 12),
          Text('Versandstatus', style: AppText.h3),
          const SizedBox(height: 6),
          SizedBox(
            height: 224,
            child: ListView.builder(
              primary: false,
              itemCount: deliveries.length,
              itemBuilder: (_, index) {
                final invitation = deliveries[index];
                return ListTile(
                  contentPadding: EdgeInsets.zero,
                  title: Text(invitation.name),
                  subtitle: Text(
                    [
                      if (invitation.delivery['email'] case final status?)
                        'E-Mail · ${_deliveryStatus(status)}',
                      if (invitation.delivery['sms'] case final status?)
                        'SMS · ${_deliveryStatus(status)}',
                    ].join('\n'),
                  ),
                );
              },
            ),
          ),
        ],
      ],
    );
  }

  String _deliveryStatus(String status) => switch (status) {
    'sent' => 'Gesendet',
    'failed' => 'Fehlgeschlagen',
    'missing' => 'Nicht hinterlegt',
    _ => 'Unbekannt',
  };

  Widget _errorBox(String message) => Container(
    padding: const EdgeInsets.all(10),
    decoration: BoxDecoration(
      color: context.colors.rose.withValues(alpha: 0.08),
      borderRadius: BorderRadius.circular(10),
      border: Border.all(color: context.colors.rose.withValues(alpha: 0.4)),
    ),
    child: Text(message, style: context.smallText),
  );

  Widget _actions() {
    if (_result != null) {
      return Align(
        alignment: Alignment.centerRight,
        child: AppButton.primary(
          onPressed: () => Navigator.pop(context),
          label: 'Fertig',
        ),
      );
    }
    final preview = _preview;
    final blocked = preview == null || preview.blocked || preview.errorRows > 0;
    return Wrap(
      alignment: WrapAlignment.end,
      crossAxisAlignment: WrapCrossAlignment.center,
      spacing: 8,
      runSpacing: 8,
      children: [
        AppButton.tertiary(
          onPressed: _busy ? null : () => Navigator.pop(context),
          label: 'Abbrechen',
        ),
        AppButton.tertiary(
          onPressed: _busy || _file == null ? null : () => _refresh(),
          label: 'Vorschau',
        ),
        AppButton.primary(
          onPressed: blocked ? null : _run,
          label: 'Importieren',
          busy: _busy,
        ),
      ],
    );
  }
}
