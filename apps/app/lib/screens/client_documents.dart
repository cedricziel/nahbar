import 'dart:typed_data';

import 'package:file_picker/file_picker.dart';
import 'package:flutter/material.dart';

import '../app_state.dart';
import '../models.dart';
import '../theme.dart';
import '../widgets.dart';

/// A file the user picked to upload.
typedef PickedDocument = ({String name, Uint8List bytes});

/// Lets the user pick a PDF or scan; null when they cancel.
typedef DocumentPicker = Future<PickedDocument?> Function();

Future<PickedDocument?> pickDocumentFile() async {
  final file = await FilePicker.pickFile(
    type: FileType.custom,
    allowedExtensions: const ['pdf', 'jpg', 'jpeg', 'png'],
  );
  if (file == null) return null;
  return (name: file.name, bytes: await file.readAsBytes());
}

/// The client's contract documents (Betreuungsvertrag, Abtretung, Vollmacht,
/// Datenschutzeinwilligung): list, download and upload.
class ClientDocumentsCard extends StatefulWidget {
  const ClientDocumentsCard({
    super.key,
    required this.clientId,
    required this.state,
    this.pickDocument = pickDocumentFile,
  });

  final String clientId;
  final AppState state;
  final DocumentPicker pickDocument;

  @override
  State<ClientDocumentsCard> createState() => _ClientDocumentsCardState();
}

class _ClientDocumentsCardState extends State<ClientDocumentsCard> {
  late Future<List<ClientDocument>> _documents = _load();

  Future<List<ClientDocument>> _load() =>
      widget.state.clientDocuments(widget.clientId);

  Future<void> _upload() async {
    final kind = await showDialog<String>(
      context: context,
      builder: (_) => const _KindDialog(),
    );
    if (kind == null || !mounted) return;
    final file = await widget.pickDocument();
    if (file == null || !mounted) return;
    final uploaded = await runApiAction(
      context,
      () => widget.state.uploadClientDocument(
        widget.clientId,
        kind,
        file.name,
        file.bytes,
      ),
    );
    if (uploaded && mounted) {
      setState(() {
        _documents = _load();
      });
    }
  }

  @override
  Widget build(BuildContext context) {
    return SectionCard(
      title: 'Vertragsdokumente',
      subtitle: 'PDF oder Scan, höchstens 10 MB',
      action: TextButton.icon(
        onPressed: _upload,
        icon: const Icon(Icons.upload_file_outlined, size: 16),
        label: const Text('Hochladen'),
      ),
      child: FutureBuilder<List<ClientDocument>>(
        future: _documents,
        builder: (context, snapshot) {
          if (snapshot.hasError) {
            return const Text(
              'Die Dokumente konnten nicht geladen werden.',
              style: AppText.small,
            );
          }
          final documents = snapshot.data;
          if (documents == null) return const LinearProgressIndicator();
          if (documents.isEmpty) {
            return const Text(
              'Noch keine Dokumente hinterlegt.',
              style: AppText.small,
            );
          }
          // ListTile paints its ink on the nearest Material.
          return Material(
            type: MaterialType.transparency,
            child: Column(
              children: [
                for (final document in documents)
                  ListTile(
                    contentPadding: EdgeInsets.zero,
                    leading: const Icon(Icons.description_outlined),
                    title: Text(document.kindLabel),
                    subtitle: Text(
                      '${document.filename} · ${dateDe(document.createdAt)}',
                      maxLines: 2,
                      overflow: TextOverflow.ellipsis,
                    ),
                    trailing: const Icon(Icons.download_outlined, size: 18),
                    onTap: () => runApiAction(
                      context,
                      () => widget.state.downloadClientDocument(
                        widget.clientId,
                        document.id,
                      ),
                    ),
                  ),
              ],
            ),
          );
        },
      ),
    );
  }
}

class _KindDialog extends StatefulWidget {
  const _KindDialog();

  @override
  State<_KindDialog> createState() => _KindDialogState();
}

class _KindDialogState extends State<_KindDialog> {
  String kind = documentKinds.keys.first;

  @override
  Widget build(BuildContext context) => AlertDialog(
    title: const Text('Dokument hochladen'),
    content: DropdownButtonFormField<String>(
      initialValue: kind,
      isExpanded: true,
      decoration: const InputDecoration(labelText: 'Art'),
      items: [
        for (final entry in documentKinds.entries)
          DropdownMenuItem(value: entry.key, child: Text(entry.value)),
      ],
      onChanged: (value) => setState(() => kind = value ?? kind),
    ),
    actions: [
      TextButton(
        onPressed: () => Navigator.pop(context),
        child: const Text('Abbrechen'),
      ),
      FilledButton(
        onPressed: () => Navigator.pop(context, kind),
        child: const Text('Datei auswählen'),
      ),
    ],
  );
}
