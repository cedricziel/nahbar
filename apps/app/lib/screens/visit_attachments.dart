import 'dart:typed_data';

import 'package:flutter/material.dart';

import '../api_client.dart';
import '../app_state.dart';
import '../buttons.dart';
import '../models.dart';
import '../theme.dart';
import '../voice_memo_player.dart';
import '../widgets.dart';

/// Shows the photos and voice memos the field staff stored with a visit.
void showVisitAttachments(
  BuildContext context, {
  required String visitId,
  required String title,
  AppState? state,
}) {
  showDialog(
    context: context,
    builder: (dialogContext) => AlertDialog(
      title: Text(title, style: const TextStyle(fontSize: 15)),
      scrollable: true,
      content: SizedBox(
        width: 460,
        child: VisitAttachmentList(visitId: visitId, state: state ?? appState),
      ),
      actions: [
        AppButton.tertiary(
          label: 'Schließen',
          onPressed: () => Navigator.pop(dialogContext),
        ),
      ],
    ),
  );
}

/// Lists a visit's attachments read-only: photos with a thumbnail that opens
/// a preview, voice memos with a player; both can be downloaded.
class VisitAttachmentList extends StatefulWidget {
  const VisitAttachmentList({
    super.key,
    required this.visitId,
    required this.state,
  });

  final String visitId;
  final AppState state;

  @override
  State<VisitAttachmentList> createState() => _VisitAttachmentListState();
}

class _VisitAttachmentListState extends State<VisitAttachmentList> {
  late final Future<void> _loaded = widget.state.loadAttachments(
    widget.visitId,
  );
  final _photos = <String, Future<Uint8List>>{};

  Future<Uint8List> _photo(AttachmentInfo a) => _photos.putIfAbsent(
    a.id,
    () => widget.state.attachmentBytes(widget.visitId, a.id),
  );

  @override
  Widget build(BuildContext context) => FutureBuilder<void>(
    future: _loaded,
    builder: (context, snapshot) {
      if (snapshot.connectionState != ConnectionState.done) {
        return const Padding(
          padding: EdgeInsets.all(16),
          child: Center(child: CircularProgressIndicator()),
        );
      }
      if (snapshot.error case final error?) {
        return Text(
          error is ApiError
              ? error.message
              : 'Die Anhänge konnten nicht geladen werden.',
          style: const TextStyle(color: NahbarColors.rose),
        );
      }
      final items = widget.state.attachmentsOf(widget.visitId);
      if (items.isEmpty) {
        return const Text(
          'Zu diesem Einsatz gibt es keine Fotos oder Sprachmemos.',
          style: AppText.small,
        );
      }
      return Column(
        mainAxisSize: MainAxisSize.min,
        children: [for (final a in items) _row(context, a)],
      );
    },
  );

  Widget _row(BuildContext context, AttachmentInfo a) {
    final live = widget.state.connected;
    final isPhoto = a.kind == AttachmentKind.photo;
    return Column(
      key: ValueKey(a.id),
      mainAxisSize: MainAxisSize.min,
      children: [
        ListTile(
          contentPadding: EdgeInsets.zero,
          leading: isPhoto && live
              ? _Thumbnail(bytes: _photo(a))
              : SizedBox.square(
                  dimension: 48,
                  child: Icon(
                    isPhoto ? Icons.photo_outlined : Icons.mic_none,
                    color: NahbarColors.muted,
                  ),
                ),
          title: Text(a.filename, overflow: TextOverflow.ellipsis),
          subtitle: Text(
            [
              isPhoto ? 'Foto' : 'Sprachmemo',
              fileSize(a.sizeBytes),
              if (a.createdAt case final at?) '${dateShort(at)} ${timeDe(at)}',
            ].join(' · '),
            style: AppText.small,
          ),
          onTap: isPhoto && live ? () => _preview(context, a) : null,
          trailing: live
              ? AppIconButton(
                  icon: Icons.download_outlined,
                  tooltip: 'Herunterladen',
                  onPressed: () => runApiAction(
                    context,
                    () => widget.state.download(
                      '/visits/${widget.visitId}/attachments/${a.id}',
                    ),
                  ),
                  size: ButtonSize.small,
                )
              : null,
        ),
        if (!isPhoto && live)
          VoiceMemoPlayer(
            load: () => widget.state.attachmentFile(widget.visitId, a.id),
          ),
      ],
    );
  }

  void _preview(BuildContext context, AttachmentInfo a) {
    showDialog(
      context: context,
      builder: (dialogContext) => Dialog(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            Flexible(
              child: FutureBuilder<Uint8List>(
                future: _photo(a),
                builder: (context, snapshot) => switch (snapshot.data) {
                  final bytes? => InteractiveViewer(
                    child: Image.memory(bytes, semanticLabel: a.filename),
                  ),
                  null when snapshot.hasError => const Padding(
                    padding: EdgeInsets.all(24),
                    child: Text('Das Foto konnte nicht geladen werden.'),
                  ),
                  null => const Padding(
                    padding: EdgeInsets.all(24),
                    child: CircularProgressIndicator(),
                  ),
                },
              ),
            ),
            AppButton.tertiary(
              label: 'Schließen',
              onPressed: () => Navigator.pop(dialogContext),
            ),
          ],
        ),
      ),
    );
  }
}

class _Thumbnail extends StatelessWidget {
  const _Thumbnail({required this.bytes});

  final Future<Uint8List> bytes;

  @override
  Widget build(BuildContext context) => ClipRRect(
    borderRadius: BorderRadius.circular(6),
    child: SizedBox.square(
      dimension: 48,
      child: FutureBuilder<Uint8List>(
        future: bytes,
        builder: (context, snapshot) => switch (snapshot.data) {
          final data? => Image.memory(
            data,
            fit: BoxFit.cover,
            errorBuilder: (_, _, _) => const Icon(Icons.broken_image_outlined),
          ),
          null when snapshot.hasError => const Icon(
            Icons.broken_image_outlined,
          ),
          null => const ColoredBox(color: NahbarColors.border),
        },
      ),
    ),
  );
}

/// A file size the way people read it, e.g. "820 KB" or "1,4 MB".
String fileSize(int bytes) {
  if (bytes < 1024) return '$bytes B';
  if (bytes < 1024 * 1024) return '${(bytes / 1024).round()} KB';
  return '${(bytes / (1024 * 1024)).toStringAsFixed(1).replaceAll('.', ',')} MB';
}
