import 'package:flutter/foundation.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter/services.dart';
import 'package:url_launcher/url_launcher.dart';

import '../buttons.dart';
import '../models.dart';
import '../theme.dart';
import '../widgets.dart';

class VisitContacts extends StatelessWidget {
  const VisitContacts(this.visit, {super.key});

  final Visit visit;

  @override
  Widget build(BuildContext context) {
    final contacts = [
      ClientContact(
        name: visit.clientName,
        relation: 'Kundenkontakt',
        phone: visit.clientPhone,
        email: '',
        authorized: false,
      ),
      ...visit.clientContacts,
    ];
    return Card(
      margin: const EdgeInsets.only(bottom: 12),
      child: Padding(
        padding: const EdgeInsets.all(14),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text('Kontakte', style: context.labelText),
            for (final (index, contact) in contacts.indexed) ...[
              if (index > 0) const Divider(),
              Padding(
                padding: const EdgeInsets.only(top: 6),
                child: Text(contact.name),
              ),
              Wrap(
                spacing: 8,
                children: [
                  if (contact.relation.isNotEmpty)
                    Text(contact.relation, style: context.smallText),
                  if (contact.authorized)
                    Text('Bevollmächtigt', style: context.smallText),
                ],
              ),
              if (contact.phone.trim().isNotEmpty)
                _ContactNumber(
                  contact.phone,
                  key: ValueKey((index, contact.phone)),
                ),
            ],
          ],
        ),
      ),
    );
  }
}

class _ContactNumber extends StatefulWidget {
  const _ContactNumber(this.phone, {super.key});
  final String phone;

  @override
  State<_ContactNumber> createState() => _ContactNumberState();
}

class _ContactNumberState extends State<_ContactNumber> {
  static final _separators = RegExp(r'[\s()/.-]');
  static final _dialableNumber = RegExp(r'^\+?[0-9]{3,15}$');
  bool _dialerUnavailable = false;

  Uri? get _callUri {
    if (kIsWeb ||
        _dialerUnavailable ||
        (defaultTargetPlatform != TargetPlatform.android &&
            defaultTargetPlatform != TargetPlatform.iOS)) {
      return null;
    }
    final phone = widget.phone.trim();
    final international = phone.startsWith('+') || phone.startsWith('00');
    final digits = (international ? phone.replaceFirst('(0)', '') : phone)
        .replaceAll(_separators, '');
    if (!_dialableNumber.hasMatch(digits)) return null;
    return Uri(scheme: 'tel', path: '#31#$digits');
  }

  Future<void> _callOrCopy(Uri? uri) async {
    if (uri != null) {
      try {
        if (await launchUrl(uri, mode: LaunchMode.externalApplication)) return;
      } on PlatformException {
        // A missing or rejecting dialer leaves the number available to copy.
      }
      if (!mounted) return;
      setState(() => _dialerUnavailable = true);
    }
    await Clipboard.setData(ClipboardData(text: widget.phone));
    if (mounted) {
      showNotice(context, 'Nummer kopiert', kind: NoticeKind.success);
    }
  }

  @override
  Widget build(BuildContext context) {
    final uri = _callUri;
    return Tooltip(
      message: uri == null
          ? 'Nummer kopieren'
          : 'Mit unterdrückter Nummer anrufen',
      child: AppButton.tertiary(
        label: widget.phone,
        onPressed: () => _callOrCopy(uri),
        icon: uri == null ? Icons.copy : Icons.phone_outlined,
        size: ButtonSize.small,
      ),
    );
  }
}
