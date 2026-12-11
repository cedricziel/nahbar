import 'dart:convert';

import 'package:flutter/material.dart';
import 'package:signature/signature.dart';

import '../theme.dart';

/// Asks for a signature and answers it as a PNG data URL, or null when the
/// dialog is dismissed.
Future<String?> showSignatureDialog(
  BuildContext context, {
  required String title,
  required String message,
}) => showDialog<String>(
  context: context,
  builder: (_) => _SignatureDialog(title: title, message: message),
);

class _SignatureDialog extends StatefulWidget {
  const _SignatureDialog({required this.title, required this.message});
  final String title;
  final String message;

  @override
  State<_SignatureDialog> createState() => _SignatureDialogState();
}

class _SignatureDialogState extends State<_SignatureDialog> {
  final _pad = SignatureController(
    penStrokeWidth: 3,
    penColor: SignaturePalette.ink,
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
