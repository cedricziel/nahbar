import 'dart:typed_data';

import 'package:file_picker/file_picker.dart';
import 'package:material_ui/material_ui.dart';

import '../app_state.dart';
import '../models.dart';
import '../buttons.dart';
import '../theme.dart';
import '../widgets.dart';

/// A photo the user picked to upload.
typedef PickedPhoto = ({String name, Uint8List bytes});

/// Lets the user pick a JPEG or PNG; null when they cancel.
typedef PhotoPicker = Future<PickedPhoto?> Function();

Future<PickedPhoto?> pickPhotoFile() async {
  final file = await FilePicker.pickFile(
    type: FileType.custom,
    allowedExtensions: const ['jpg', 'jpeg', 'png'],
  );
  if (file == null) return null;
  return (name: file.name, bytes: await file.readAsBytes());
}

/// The avatar in the header of a client page. With the right to upload client
/// documents it opens the photo dialog.
class ClientPhotoAvatar extends StatelessWidget {
  const ClientPhotoAvatar({
    super.key,
    required this.client,
    this.state,
    this.pick = pickPhotoFile,
    this.size = 44,
  });

  final Client client;
  final double size;

  /// Defaults to the global app state.
  final AppState? state;
  final PhotoPicker pick;

  @override
  Widget build(BuildContext context) {
    final app = state ?? appState;
    final avatar = Avatar.client(
      clientId: client.id,
      initials: initials(client.firstName, client.lastName),
      hasPhoto: client.hasPhoto,
      photoVersion: client.photoVersion,
      size: size,
      round: true,
      state: app,
    );
    if (!app.can('kundendokumente.hochladen')) return avatar;
    return Tooltip(
      message: client.hasPhoto
          ? 'Foto ändern oder entfernen'
          : 'Foto hinzufügen',
      child: Semantics(
        button: true,
        label: client.hasPhoto
            ? 'Foto ändern oder entfernen'
            : 'Foto hinzufügen',
        excludeSemantics: true,
        child: InkResponse(
          onTap: () =>
              showClientPhotoDialog(context, client, state: app, pick: pick),
          child: Stack(
            clipBehavior: Clip.none,
            children: [
              avatar,
              Positioned(
                right: -AppSpacing.xs,
                bottom: -AppSpacing.xs,
                child: DecoratedBox(
                  decoration: BoxDecoration(
                    color: context.colors.surface,
                    shape: BoxShape.circle,
                    border: Border.fromBorderSide(
                      BorderSide(color: context.colors.border),
                    ),
                  ),
                  child: Padding(
                    padding: EdgeInsets.all(AppSpacing.xs),
                    child: Icon(
                      Icons.photo_camera_outlined,
                      size: AppIconSize.sm,
                      color: context.colors.muted,
                    ),
                  ),
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}

/// Upload, replace or remove the photo of [client]. Saving needs a picked file
/// and the confirmed consent of the client.
Future<void> showClientPhotoDialog(
  BuildContext context,
  Client client, {
  AppState? state,
  PhotoPicker pick = pickPhotoFile,
}) => showDialog<void>(
  context: context,
  builder: (_) =>
      _ClientPhotoDialog(client: client, state: state ?? appState, pick: pick),
);

class _ClientPhotoDialog extends StatefulWidget {
  const _ClientPhotoDialog({
    required this.client,
    required this.state,
    required this.pick,
  });

  final Client client;
  final AppState state;
  final PhotoPicker pick;

  @override
  State<_ClientPhotoDialog> createState() => _ClientPhotoDialogState();
}

class _ClientPhotoDialogState extends State<_ClientPhotoDialog> {
  PickedPhoto? _file;
  bool _consent = false;
  bool _busy = false;

  Client get _client => widget.client;

  Future<void> _choose() async {
    final file = await widget.pick();
    if (file != null && mounted) setState(() => _file = file);
  }

  Future<void> _run(Future<void> Function() action, String done) async {
    final messenger = ScaffoldMessenger.maybeOf(context);
    final navigator = Navigator.of(context);
    setState(() => _busy = true);
    final ok = await runApiAction(context, action);
    if (!mounted) return;
    if (!ok) {
      setState(() => _busy = false);
      return;
    }
    navigator.pop();
    showNotice(context, done, kind: NoticeKind.success, messenger: messenger);
  }

  Future<void> _remove() async {
    final confirmed = await confirmAction(
      context,
      title: 'Foto entfernen?',
      message:
          '${_client.name} hat danach wieder nur die Initialen als Avatar.',
      confirmLabel: 'Entfernen',
    );
    if (!confirmed || !mounted) return;
    await _run(
      () => widget.state.removeClientPhoto(_client.id),
      'Foto entfernt.',
    );
  }

  @override
  Widget build(BuildContext context) {
    final file = _file;
    const size = 96.0;
    return AlertDialog(
      title: Text(_client.hasPhoto ? 'Foto ändern' : 'Foto hinzufügen'),
      scrollable: true,
      content: ConstrainedBox(
        constraints: const BoxConstraints(maxWidth: 420),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Center(
              child: file == null
                  ? Avatar.client(
                      clientId: _client.id,
                      initials: initials(_client.firstName, _client.lastName),
                      hasPhoto: _client.hasPhoto,
                      photoVersion: _client.photoVersion,
                      size: size,
                      state: widget.state,
                    )
                  : Avatar(
                      initials: initials(_client.firstName, _client.lastName),
                      size: size,
                      photo: Future.value(file.bytes),
                    ),
            ),
            const SizedBox(height: AppSpacing.md),
            Text(
              'JPEG oder PNG, höchstens 5 MB. Das Foto sehen das Büro und '
              'Einsatzkräfte mit eigenem Einsatz bei diesem Kunden.',
              style: context.smallText,
            ),
            const SizedBox(height: AppSpacing.md),
            AppButton.secondary(
              onPressed: _busy ? null : _choose,
              icon: Icons.image_outlined,
              label: file == null ? 'Foto auswählen' : 'Anderes Foto',
            ),
            if (file != null) ...[
              const SizedBox(height: AppSpacing.sm),
              Text(file.name, style: context.smallText),
              CheckboxListTile(
                value: _consent,
                onChanged: _busy
                    ? null
                    : (value) => setState(() => _consent = value ?? false),
                contentPadding: EdgeInsets.zero,
                controlAffinity: ListTileControlAffinity.leading,
                title: Text(
                  'Die Einwilligung von ${_client.name} zur Speicherung '
                  'des Fotos liegt vor.',
                  style: AppText.body,
                ),
              ),
            ],
          ],
        ),
      ),
      actions: [
        if (_client.hasPhoto)
          AppButton.tertiary(
            onPressed: _busy ? null : _remove,
            label: 'Foto entfernen',
            tone: ButtonTone.destructive,
          ),
        AppButton.tertiary(
          onPressed: _busy ? null : () => Navigator.pop(context),
          label: 'Abbrechen',
        ),
        AppButton.primary(
          onPressed: file == null || !_consent || _busy
              ? null
              : () => _run(
                  () => widget.state.uploadClientPhoto(
                    _client.id,
                    file.name,
                    file.bytes,
                  ),
                  'Foto gespeichert.',
                ),
          label: 'Speichern',
        ),
      ],
    );
  }
}
