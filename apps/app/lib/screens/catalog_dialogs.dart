import 'package:material_ui/material_ui.dart';

import '../app_state.dart';
import '../models.dart';
import '../theme.dart';
import '../widgets.dart';
import '../form_dialog.dart';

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
  final confirmed = await confirmAction(
    context,
    title: '$label entfernen?',
    message:
        'Wird der Eintrag noch verwendet, wird er stattdessen deaktiviert.',
    confirmLabel: 'Entfernen',
  );
  if (!confirmed || !context.mounted) return;
  final messenger = ScaffoldMessenger.of(context);
  final error = await tryApi(() async {
    final removed = await remove();
    showNotice(
      context,
      removed
          ? '$label wurde entfernt.'
          : '$label wird noch verwendet und wurde deaktiviert.',
      kind: NoticeKind.success,
      messenger: messenger,
    );
  });
  if (error != null) {
    showNotice(
      context,
      error.message,
      kind: NoticeKind.error,
      messenger: messenger,
    );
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
    text: decimalText(
      (widget.existing?.priceCents ?? _suggestedHourCents) / 100,
    ),
  );
  late String category =
      ServiceType.categories.containsKey(widget.existing?.category)
      ? widget.existing!.category
      : ServiceType.categories.keys.first;
  late bool active = widget.existing?.active ?? true;
  late bool perVisit = widget.existing?.perVisit ?? false;
  late String? addonId = widget.existing?.addonServiceTypeId;
  DateTime validFrom = DateTime.now();

  bool get editing => widget.existing != null;

  /// What a new service's price shows until the office types its own; the flat
  /// suggestion is the travel fee the catalogue ships with.
  static const _suggestedHourCents = 3500;
  static const _suggestedVisitCents = 500;
  late String _suggestedText;

  @override
  void initState() {
    super.initState();
    _suggestedText = price.text;
  }

  void _chooseBillingMode(bool flat) {
    if (flat == perVisit) return;
    setState(() {
      perVisit = flat;
      if (editing) return;
      if (price.text != _suggestedText) return;
      final cents = flat ? _suggestedVisitCents : _suggestedHourCents;
      price.text = decimalText(cents / 100);
      _suggestedText = price.text;
    });
  }

  /// The flat services another service may name as its add-on.
  Map<String, String> get addonOptions => {
    for (final s in appState.serviceTypes)
      if (s.perVisit && s.active && s.id != widget.existing?.id) s.id: s.name,
  };

  @override
  void dispose() {
    code.dispose();
    name.dispose();
    price.dispose();
    super.dispose();
  }

  Future<void> save() {
    final cents = parseCents(price.text);
    return submit(
      {
        if (code.text.trim().isEmpty) 'code': 'Pflichtfeld',
        if (name.text.trim().isEmpty) 'name': 'Pflichtfeld',
        if (cents == null) 'priceCents': 'Gib einen Betrag in Euro an.',
      },
      () {
        final existing = widget.existing;
        final service = ServiceType(
          existing?.id ?? 's${DateTime.now().microsecondsSinceEpoch}',
          name.text.trim(),
          category,
          cents!,
          active: active,
          code: code.text.trim(),
          unit: perVisit ? 'Einsatz' : _timedUnit(existing),
          perVisit: perVisit,
          addonServiceTypeId: perVisit ? null : addonId,
          addonServiceTypeName: perVisit ? null : addonOptions[addonId],
        );
        return appState.saveServiceType(service, validFrom: validFrom);
      },
    );
  }

  String _timedUnit(ServiceType? existing) =>
      existing == null || existing.perVisit ? 'hour' : existing.unit;

  Widget _addonField() {
    final options = addonOptions;
    if (options.isEmpty) {
      return Text(
        'Lege zuerst eine Leistung mit der Abrechnungsart „pauschal je Einsatz“ an, um sie hier als Zusatzleistung zu wählen.',
        style: context.smallText,
      );
    }
    const label = 'Zusatzleistung je Einsatz';
    final error = fieldError('addonServiceTypeId');
    void choose(String? v) => setState(() => addonId = v);
    // Up to five choices stay a dropdown; more need the search.
    if (options.length <= 5) {
      return dropdownField<String?>(
        label: label,
        value: addonId,
        options: {null: 'Keine', ...options},
        errorText: error,
        onChanged: choose,
      );
    }
    return SearchSelect<String>(
      label: label,
      value: addonId,
      options: options,
      clearLabel: 'Keine',
      errorText: error,
      onChanged: choose,
    );
  }

  @override
  Widget build(BuildContext context) {
    final upcoming = widget.existing?.nextPriceCents;
    final upcomingFrom = widget.existing?.nextValidFrom;
    return FormDialog(
      history: widget.existing == null
          ? null
          : (entity: 'service_type', id: widget.existing!.id),
      title: editing ? 'Leistung bearbeiten' : 'Neue Leistung',
      saveLabel: editing ? 'Speichern' : 'Anlegen',
      saving: saving,
      onSave: save,
      error: error,
      children: [
        textField(code, 'Code', errorText: fieldError('code')),
        textField(name, 'Bezeichnung', errorText: fieldError('name')),
        SearchSelect<String>(
          label: 'Kategorie',
          value: category,
          options: ServiceType.categories,
          errorText: fieldError('category'),
          onChanged: (v) => setState(() => category = v ?? category),
        ),
        dropdownField<bool>(
          label: 'Abrechnungsart',
          value: perVisit,
          options: const {false: 'nach Zeit', true: 'pauschal je Einsatz'},
          errorText: fieldError('billingUnit'),
          onChanged: (v) => _chooseBillingMode(v ?? perVisit),
        ),
        textField(
          price,
          perVisit ? 'Preis je Einsatz in €' : 'Preis pro Stunde in €',
          errorText: fieldError('priceCents'),
          keyboard: const TextInputType.numberWithOptions(decimal: true),
        ),
        if (!perVisit) _addonField(),
        DateField(
          label: 'Preis gültig ab',
          value: validFrom,
          valuePrefix: 'Preis gültig ab',
          firstDate: DateTime(2020),
          lastDate: DateTime(2100),
          onChanged: (picked) {
            if (picked != null) setState(() => validFrom = picked);
          },
        ),
        if (upcoming != null && upcomingFrom != null)
          Text(
            'Bereits geplant: ${euro(upcoming, precise: true)} ab ${dateDe(upcomingFrom)}',
            style: context.smallText,
          ),
        Text(
          'Eine Preisänderung gilt nur für Einsätze ab diesem Datum. Bereits erfasste Einsätze behalten ihren Preis.',
          style: context.smallText,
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
      history: widget.existing == null
          ? null
          : (entity: 'payer', id: widget.existing!.id),
      title: editing ? 'Kostenträger bearbeiten' : 'Neuer Kostenträger',
      saveLabel: editing ? 'Speichern' : 'Anlegen',
      saving: saving,
      onSave: save,
      error: error,
      children: [
        textField(name, 'Name', errorText: fieldError('name')),
        SearchSelect<String>(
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
