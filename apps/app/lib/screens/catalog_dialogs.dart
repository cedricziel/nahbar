import 'package:flutter/material.dart';

import '../app_state.dart';
import '../models.dart';
import '../theme.dart';
import 'form_dialog.dart';

/// Create ([existing] null) or edit a service type of the Leistungskatalog.
/// A changed price takes effect on the chosen date; earlier visits keep theirs.
Future<bool> showServiceTypeDialog(
  BuildContext context, {
  ServiceType? existing,
}) async =>
    await showDialog<bool>(
      context: context,
      builder: (_) => ServiceTypeDialog(existing: existing),
    ) ??
    false;

/// Create ([existing] null) or edit a payer (Kostenträger).
Future<bool> showPayerDialog(BuildContext context, {Payer? existing}) async =>
    await showDialog<bool>(
      context: context,
      builder: (_) => PayerDialog(existing: existing),
    ) ??
    false;

/// Asks for confirmation, then deletes the entry. The server deactivates
/// entries that visits or invoices still reference; the snackbar says which.
Future<void> confirmRemoval(
  BuildContext context, {
  required String label,
  required Future<bool> Function() remove,
}) async {
  final confirmed = await showDialog<bool>(
    context: context,
    builder: (dialog) => AlertDialog(
      title: Text('$label entfernen?'),
      content: const Text(
        'Wird der Eintrag noch verwendet, wird er stattdessen deaktiviert.',
      ),
      actions: [
        TextButton(
          onPressed: () => Navigator.pop(dialog, false),
          child: const Text('Abbrechen'),
        ),
        FilledButton(
          onPressed: () => Navigator.pop(dialog, true),
          child: const Text('Entfernen'),
        ),
      ],
    ),
  );
  if (confirmed != true || !context.mounted) return;
  final messenger = ScaffoldMessenger.of(context);
  final error = await tryApi(() async {
    final removed = await remove();
    messenger.showSnackBar(
      SnackBar(
        content: Text(
          removed
              ? '$label wurde entfernt.'
              : '$label wird noch verwendet und wurde deaktiviert.',
        ),
      ),
    );
  });
  if (error != null) {
    messenger.showSnackBar(SnackBar(content: Text(error.message)));
  }
}

class ServiceTypeDialog extends StatefulWidget {
  const ServiceTypeDialog({super.key, this.existing});
  final ServiceType? existing;

  @override
  State<ServiceTypeDialog> createState() => _ServiceTypeDialogState();
}

class _ServiceTypeDialogState extends State<ServiceTypeDialog>
    with SaveFlow<ServiceTypeDialog> {
  late final code = TextEditingController(text: widget.existing?.code);
  late final name = TextEditingController(text: widget.existing?.name);
  late final price = TextEditingController(
    text: decimalText((widget.existing?.priceCents ?? 3500) / 100),
  );
  late String category =
      ServiceType.categories.containsKey(widget.existing?.category)
      ? widget.existing!.category
      : ServiceType.categories.keys.first;
  late bool active = widget.existing?.active ?? true;
  DateTime validFrom = DateTime.now();

  bool get editing => widget.existing != null;

  @override
  void dispose() {
    code.dispose();
    name.dispose();
    price.dispose();
    super.dispose();
  }

  Future<void> save() {
    final amount = parseDecimal(price.text);
    return submit(
      {
        if (code.text.trim().isEmpty) 'code': 'Pflichtfeld',
        if (name.text.trim().isEmpty) 'name': 'Pflichtfeld',
        if (amount == null || amount < 0)
          'priceCents': 'Gib einen Betrag in Euro an.',
      },
      () {
        final existing = widget.existing;
        final service = ServiceType(
          existing?.id ?? 's${DateTime.now().microsecondsSinceEpoch}',
          name.text.trim(),
          category,
          (amount! * 100).round(),
          active: active,
          code: code.text.trim(),
          unit: existing?.unit ?? 'hour',
        );
        return appState.saveServiceType(service, validFrom: validFrom);
      },
    );
  }

  @override
  Widget build(BuildContext context) {
    final upcoming = widget.existing?.nextPriceCents;
    final upcomingFrom = widget.existing?.nextValidFrom;
    return FormDialog(
      title: editing ? 'Leistung bearbeiten' : 'Neue Leistung',
      saveLabel: editing ? 'Speichern' : 'Anlegen',
      saving: saving,
      onSave: save,
      error: error,
      children: [
        textField(code, 'Code', errorText: fieldError('code')),
        textField(name, 'Bezeichnung', errorText: fieldError('name')),
        dropdownField<String>(
          label: 'Kategorie',
          value: category,
          options: ServiceType.categories,
          errorText: fieldError('category'),
          onChanged: (v) => setState(() => category = v ?? category),
        ),
        textField(
          price,
          'Preis pro Stunde in €',
          errorText: fieldError('priceCents'),
          keyboard: const TextInputType.numberWithOptions(decimal: true),
        ),
        OutlinedButton.icon(
          onPressed: () async {
            final picked = await showDatePicker(
              context: context,
              initialDate: validFrom,
              firstDate: DateTime(2020),
              lastDate: DateTime(2100),
            );
            if (picked != null) setState(() => validFrom = picked);
          },
          icon: const Icon(Icons.calendar_today_outlined, size: 16),
          label: Text('Preis gültig ab ${dateDe(validFrom)}'),
        ),
        if (upcoming != null && upcomingFrom != null)
          Text(
            'Bereits geplant: ${euro(upcoming, precise: true)} ab ${dateDe(upcomingFrom)}',
            style: AppText.small,
          ),
        const Text(
          'Eine Preisänderung gilt nur für Einsätze ab diesem Datum. Bereits erfasste Einsätze behalten ihren Preis.',
          style: AppText.small,
        ),
        SwitchListTile(
          contentPadding: EdgeInsets.zero,
          title: const Text('Aktiv'),
          value: active,
          onChanged: (value) => setState(() => active = value),
        ),
      ],
    );
  }
}

class PayerDialog extends StatefulWidget {
  const PayerDialog({super.key, this.existing});
  final Payer? existing;

  @override
  State<PayerDialog> createState() => _PayerDialogState();
}

class _PayerDialogState extends State<PayerDialog> with SaveFlow<PayerDialog> {
  late final name = TextEditingController(text: widget.existing?.name);
  late final ik = TextEditingController(text: widget.existing?.ik);
  late final email = TextEditingController(text: widget.existing?.email);
  late final phone = TextEditingController(text: widget.existing?.phone);
  late final street = TextEditingController(text: widget.existing?.street);
  late final zip = TextEditingController(text: widget.existing?.zip);
  late final city = TextEditingController(text: widget.existing?.city);
  late String type = Payer.types.containsKey(widget.existing?.type)
      ? widget.existing!.type
      : 'pflegekasse';
  late bool active = widget.existing?.active ?? true;

  bool get editing => widget.existing != null;

  @override
  void dispose() {
    for (final controller in [name, ik, email, phone, street, zip, city]) {
      controller.dispose();
    }
    super.dispose();
  }

  Future<void> save() =>
      submit({if (name.text.trim().isEmpty) 'name': 'Pflichtfeld'}, () {
        final payer = Payer(
          widget.existing?.id ?? 'p${DateTime.now().microsecondsSinceEpoch}',
          name.text.trim(),
          type,
          ik.text.trim(),
          email: email.text.trim(),
          phone: phone.text.trim(),
          street: street.text.trim(),
          zip: zip.text.trim(),
          city: city.text.trim(),
          active: active,
        );
        return appState.savePayer(payer);
      });

  @override
  Widget build(BuildContext context) {
    return FormDialog(
      title: editing ? 'Kostenträger bearbeiten' : 'Neuer Kostenträger',
      saveLabel: editing ? 'Speichern' : 'Anlegen',
      saving: saving,
      onSave: save,
      error: error,
      children: [
        textField(name, 'Name', errorText: fieldError('name')),
        dropdownField<String>(
          label: 'Art',
          value: type,
          options: Payer.types,
          errorText: fieldError('type'),
          onChanged: (v) => setState(() => type = v ?? type),
        ),
        textField(
          ik,
          'IK-Nummer (9 Ziffern)',
          errorText: fieldError('ikNumber'),
          keyboard: TextInputType.number,
        ),
        textField(
          email,
          'E-Mail für die Abrechnung',
          errorText: fieldError('email'),
          keyboard: TextInputType.emailAddress,
        ),
        textField(phone, 'Telefon', keyboard: TextInputType.phone),
        textField(street, 'Straße und Hausnummer'),
        textField(
          zip,
          'Postleitzahl',
          errorText: fieldError('zip'),
          keyboard: TextInputType.number,
        ),
        textField(city, 'Ort'),
        SwitchListTile(
          contentPadding: EdgeInsets.zero,
          title: const Text('Aktiv'),
          subtitle: const Text(
            'Inaktive Kostenträger sind bei neuen Kunden nicht wählbar.',
          ),
          value: active,
          onChanged: (value) => setState(() => active = value),
        ),
      ],
    );
  }
}
