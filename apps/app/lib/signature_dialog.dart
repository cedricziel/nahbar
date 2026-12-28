import 'dart:convert';

import 'package:material_ui/material_ui.dart';
import 'package:signature/signature.dart';

import 'theme.dart';

/// Asks for a signature and answers it as a PNG data URL, or null when the
/// dialog is dismissed. [choice] holds what the person decides with the
/// signature; it stands between [message] and the pad.
Future<String?> showSignatureDialog(
  BuildContext context, {
  required String title,
  required String message,
  Widget? choice,
}) => showDialog<String>(
  context: context,
  builder: (_) =>
      SignatureDialog(title: title, message: message, choice: choice),
);

/// The dialog [showSignatureDialog] opens. The pad stays light with dark ink
/// in both themes: the signature is embedded in the light proof documents.
/// [initialStroke] pre-draws a line, for the widgetbook catalog.
class SignatureDialog extends StatefulWidget {
  const SignatureDialog({
    super.key,
    required this.title,
    required this.message,
    this.choice,
    this.initialStroke = const [],
  });
  final String title;
  final String message;
  final Widget? choice;
  final List<Offset> initialStroke;

  @override
  State<SignatureDialog> createState() => _SignatureDialogState();
}

class _SignatureDialogState extends State<SignatureDialog> {
  late final _pad = SignatureController(
    penStrokeWidth: 3,
    penColor: SignaturePalette.ink,
    points: [
      for (final (i, offset) in widget.initialStroke.indexed)
        Point(offset, i == 0 ? PointType.tap : PointType.move, 1),
    ],
  );
  bool _encoding = false;

  @override
  void initState() {
    super.initState();
    _pad.addListener(() => setState(() {}));
  }

  @override
  void dispose() {
    _pad.dispose();
    super.dispose();
  }

  Future<void> _confirm() async {
    setState(() => _encoding = true);
    final png = await _pad.toPngBytes();
    if (!mounted) return;
    Navigator.pop(
      context,
      png == null ? null : 'data:image/png;base64,${base64Encode(png)}',
    );
  }

  @override
  Widget build(BuildContext context) => AlertDialog(
    title: Text(widget.title),
    content: SizedBox(
      width: 400,
      child: SingleChildScrollView(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(widget.message),
            ?widget.choice,
            const SizedBox(height: 12),
            Container(
              height: 150,
              decoration: BoxDecoration(
                color: SignaturePalette.paper,
                borderRadius: BorderRadius.circular(10),
                border: Border.all(color: context.colors.border),
              ),
              child: Signature(
                controller: _pad,
                backgroundColor: Colors.transparent,
              ),
            ),
            Align(
              alignment: Alignment.centerLeft,
              child: TextButton.icon(
                onPressed: _pad.clear,
                icon: const Icon(Icons.refresh, size: 14),
                label: const Text('Löschen'),
              ),
            ),
          ],
        ),
      ),
    ),
    actions: [
      TextButton(
        onPressed: () => Navigator.pop(context),
        child: const Text('Abbrechen'),
      ),
      FilledButton(
        onPressed: _pad.isEmpty || _encoding ? null : _confirm,
        child: const Text('Unterschreiben'),
      ),
    ],
  );
}
