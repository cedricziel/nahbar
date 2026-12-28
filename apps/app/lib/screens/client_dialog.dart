import 'package:material_ui/material_ui.dart';

import '../api_client.dart';
import '../app_state.dart';
import '../models.dart';
import '../search_select.dart';
import '../buttons.dart';
import '../theme.dart';
import '../widgets.dart';
import 'care_demand_dialog.dart';
import 'client_intake_fields.dart';
import '../form_dialog.dart';

/// Create ([existing] null) or edit a client: master data, contacts, payer,
/// assignment of benefits (Abtretung) and an own monthly Entlastungsbetrag.
Future<bool> showClientDialog(
  BuildContext context, {
  Client? existing,
  bool openIntake = false,
}) async {
  final saved = await showDialog<bool>(
    context: context,
    builder: (_) => ClientDialog(existing: existing, openIntake: openIntake),
  );
  return saved ?? false;
}

const birthDateFutureMessage =
    'Das Geburtsdatum darf nicht in der Zukunft liegen';

/// A postal code and the place belonging to it, with the lookup between them.
class _PostcodeDraft {
  _PostcodeDraft(String? zip, String? city)
    : zip = TextEditingController(text: zip),
      city = TextEditingController(text: city);

  final TextEditingController zip;
  final TextEditingController city;

  /// The places of the postal code last typed, from the API.
  List<String> places = const [];

  /// The place the dialog wrote into "Ort" itself; typed text is never
  /// replaced, a place the dialog filled follows the next postal code.
  String? filledCity;

  bool _disposed = false;

  Future<void> lookUp(String text, VoidCallback changed) async {
    final plz = text.trim();
    if (!RegExp(r'^\d{5}$').hasMatch(plz)) {
      if (places.isNotEmpty) {
        places = const [];
        changed();
      }
      return;
    }
    List<String> found;
    try {
      found = await appState.postcodePlaces(plz);
    } on ApiError {
      found = const [];
    }
    if (_disposed || zip.text.trim() != plz) return;
    places = found;
    final current = city.text.trim();
    if (found.length == 1 && (current.isEmpty || current == filledCity)) {
      city.text = filledCity = found.single;
    }
    changed();
  }

  Widget zipField(String label, VoidCallback changed, {String? errorText}) =>
      textField(
        zip,
        label,
        errorText: errorText,
        keyboard: TextInputType.number,
        onChanged: (text) => lookUp(text, changed),
      );

  /// "Ort" with what the postal code says: a choice among several places, or
  /// the one place when the typed one differs.
  Widget placeField(String label, VoidCallback changed, {String? errorText}) {
    final current = city.text.trim();
    final fits = places.any((p) => p.toLowerCase() == current.toLowerCase());
    void choose(String place) {
      city.text = filledCity = place;
      changed();
    }

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        textField(
          city,
          label,
          errorText: errorText,
          onChanged: (_) => changed(),
        ),
        if (places.length > 1)
          Padding(
            padding: const EdgeInsets.only(top: AppSpacing.sm),
            child: SearchSelect<String>(
              key: const Key('postcode-places'),
              label: 'Ort zur Postleitzahl wählen',
              value: fits
                  ? places.firstWhere(
                      (p) => p.toLowerCase() == current.toLowerCase(),
                    )
                  : null,
              options: {for (final place in places) place: place},
              onChanged: (place) {
                if (place != null) choose(place);
              },
            ),
          ),
        if (places.length == 1 && current.isNotEmpty && !fits)
          Align(
            alignment: Alignment.centerLeft,
            child: AppButton.tertiary(
              onPressed: () => choose(places.single),
              label: 'Zur Postleitzahl gehört: ${places.single}',
              size: ButtonSize.small,
            ),
          ),
      ],
    );
  }

  void dispose() {
    _disposed = true;
    zip.dispose();
    city.dispose();
  }
}

class _ContactDraft {
  _ContactDraft([ClientContact? contact])
    : name = TextEditingController(text: contact?.name),
      relation = TextEditingController(text: contact?.relation),
      phone = TextEditingController(text: contact?.phone),
      email = TextEditingController(text: contact?.email),
      street = TextEditingController(text: contact?.street),
      place = _PostcodeDraft(contact?.zip, contact?.city),
      authorized = contact?.authorized ?? false;

  final TextEditingController name;
  final TextEditingController relation;
  final TextEditingController phone;
  final TextEditingController email;
  final TextEditingController street;
  final _PostcodeDraft place;
  bool authorized;

  void dispose() {
    for (final controller in [name, relation, phone, email, street]) {
      controller.dispose();
    }
    place.dispose();
  }
}

class ClientDialog extends StatefulWidget {
  const ClientDialog({super.key, this.existing, this.openIntake = false});
  final Client? existing;

  /// Opens the section "Erstgespräch" even on a narrow screen.
  final bool openIntake;

  @override
  State<ClientDialog> createState() => _ClientDialogState();
}

class _ClientDialogState extends State<ClientDialog>
    with SaveFlow<ClientDialog> {
  late final first = TextEditingController(text: widget.existing?.firstName);
  late final last = TextEditingController(text: widget.existing?.lastName);
  late final street = TextEditingController(text: widget.existing?.street);
  late final place = _PostcodeDraft(
    widget.existing?.zip,
    widget.existing?.city,
  );
  late final phone = TextEditingController(text: widget.existing?.phone);
  late final careHints = TextEditingController(
    text: widget.existing?.careHints,
  );
  late final notes = TextEditingController(text: widget.existing?.notes);
  late final insuranceNumber = TextEditingController(
    text: widget.existing?.insuranceNumber,
  );
  late final identifier = TextEditingController(
    text: widget.existing?.identifier,
  );
  late final budget = TextEditingController(
    text: switch (widget.existing?.budgetCents) {
      final cents? => decimalText(cents / 100),
      null => '',
    },
  );
  late final contacts = [
    for (final contact in widget.existing?.contacts ?? const <ClientContact>[])
      _ContactDraft(contact),
  ];

  late final intake = IntakeDraft(widget.existing?.intake);
  late final careDemand = CareDemandDraft(widget.existing?.careDemand);
  late String reliefKey = widget.existing?.reliefKey ?? 'unknown';
  late bool verhinderungInUse = widget.existing?.verhinderungInUse ?? false;
  late bool umwandlungInUse = widget.existing?.umwandlungInUse ?? false;
  late DateTime? birthDate = widget.existing?.birthDate;
  late int careLevel = widget.existing?.careLevel ?? 2;
  late String status = widget.existing?.status ?? 'active';
  late DateTime? endDate = widget.existing?.endDate;
  late DateTime? assignmentFrom = widget.existing?.assignmentValidFrom;
  late DateTime? assignmentUntil = widget.existing?.assignmentValidUntil;
  late bool assignment = widget.existing?.billingMode != 'Privatrechnung';
  late bool signed = widget.existing?.assignmentSigned ?? false;

  /// A declaration taken over from before the start was required.
  bool get _signedWithoutStart =>
      (widget.existing?.assignmentSigned ?? false) &&
      widget.existing?.assignmentValidFrom == null;
  late bool substituteWanted = widget.existing?.substituteWanted ?? true;
  late List<String> preferredStaff = [
    ...?widget.existing?.preferredEmployeeIds,
  ];
  late List<String> excludedStaff = [...?widget.existing?.excludedEmployeeIds];
  late String? payerId = editing
      ? widget.existing!.payerId
      : appState.payers.where((p) => p.active).firstOrNull?.id;

  bool get editing => widget.existing != null;

  void _refresh() {
    if (mounted) setState(() {});
  }

  @override
  void dispose() {
    for (final controller in [
      first,
      last,
      street,
      phone,
      notes,
      careHints,
      budget,
      insuranceNumber,
      identifier,
    ]) {
      controller.dispose();
    }
    for (final contact in contacts) {
      contact.dispose();
    }
    place.dispose();
    intake.dispose();
    careDemand.dispose();
    super.dispose();
  }

  String get normalizedInsuranceNumber =>
      insuranceNumber.text.trim().toUpperCase();

  Map<String, String> get missing {
    final kvnr = normalizedInsuranceNumber;
    return {
      if (kvnr.isNotEmpty && !_kvnrPattern.hasMatch(kvnr))
        'insuranceNumber': 'Ein Buchstabe und neun Ziffern, z. B. A123456780.',
      if (careHints.text.runes.length > hintMaxLength)
        'careHints': hintLengthError,
      if (first.text.trim().isEmpty) 'firstName': 'Pflichtfeld',
      if (last.text.trim().isEmpty) 'lastName': 'Pflichtfeld',
      if (birthDate == null) 'birthDate': 'Pflichtfeld',
      if (assignment &&
          signed &&
          assignmentFrom == null &&
          !_signedWithoutStart)
        'assignmentValidFrom': 'Pflichtfeld',
      if (assignmentFrom != null &&
          assignmentUntil != null &&
          assignmentUntil!.isBefore(assignmentFrom!))
        'assignmentValidUntil': 'Das Ende liegt vor dem Beginn.',
      if (budget.text.trim().isNotEmpty && parseCents(budget.text) == null)
        'budgetCents': 'Gib einen Betrag in Euro an.',
      if (!editing) ...careDemand.problems,
    };
  }

  /// The contract end this save sets or moves: the picked day, or today
  /// when the client is newly set to ended without one. Null when the save
  /// leaves the end as it was.
  DateTime? get newContractEnd {
    final existing = widget.existing;
    if (existing == null) return null;
    final now = DateTime.now();
    final end =
        endDate ??
        (status == 'ended' && existing.status != 'ended'
            ? DateTime(now.year, now.month, now.day)
            : null);
    return end == null || end == existing.endDate ? null : end;
  }

  Future<void> save() async {
    final end = newContractEnd;
    if (missing.isEmpty && end != null) {
      final ContractEnd? impact;
      try {
        impact = await appState.contractEndPreview(widget.existing!, end);
      } on ApiError catch (failure) {
        setState(() => error = failure.message);
        return;
      }
      if (!mounted) return;
      if (impact != null && !await confirmContractEnd(context, impact)) {
        return;
      }
    }
    await saveClient();
  }

  Future<void> saveClient() => submit(missing, () {
    final payer = appState.payers.where((p) => p.id == payerId).firstOrNull;
    final client = Client(
      id: widget.existing?.id ?? 'c${appState.clients.length + 1}',
      firstName: first.text.trim(),
      lastName: last.text.trim(),
      birthDate: birthDate!,
      careLevel: careLevel,
      street: street.text.trim(),
      zip: place.zip.text.trim(),
      city: place.city.text.trim(),
      phone: phone.text.trim(),
      payer: payer?.name ?? '',
      payerId: payerId,
      assignmentSigned: assignment && signed,
      billingMode: assignment ? 'Abtretung' : 'Privatrechnung',
      budgetCents: parseCents(budget.text),
      reliefInUse: switch (reliefKey) {
        'true' => true,
        'false' => false,
        _ => null,
      },
      verhinderungInUse: verhinderungInUse,
      umwandlungInUse: umwandlungInUse,
      usedCents: widget.existing?.usedCents ?? 0,
      status: status,
      plannedHours: widget.existing?.plannedHours ?? 0,
      actualHours: widget.existing?.actualHours ?? 0,
      notes: notes.text.trim(),
      careHints: careHints.text.trim(),
      intake: intake.intake,
      insuranceNumber: normalizedInsuranceNumber,
      identifier: identifier.text.trim(),
      endDate: endDate,
      assignmentValidFrom: assignment ? assignmentFrom : null,
      assignmentValidUntil: assignment ? assignmentUntil : null,
      substituteWanted: substituteWanted,
      preferredEmployeeIds: preferredStaff,
      excludedEmployeeIds: excludedStaff,
      careDemand: editing ? widget.existing!.careDemand : careDemand.demand,
      contacts: [
        for (final contact in contacts)
          ClientContact(
            name: contact.name.text.trim(),
            relation: contact.relation.text.trim(),
            phone: contact.phone.text.trim(),
            email: contact.email.text.trim(),
            street: contact.street.text.trim(),
            zip: contact.place.zip.text.trim(),
            city: contact.place.city.text.trim(),
            authorized: contact.authorized,
          ),
      ],
    );

    return editing ? appState.updateClient(client) : appState.addClient(client);
  });

  /// Pickers for the client's preferred and excluded carers; one person can
  /// only be on one side, so choosing there removes them from the other.
  Widget _wishPicker({
    required String label,
    required List<String> selected,
    required List<String> other,
  }) {
    final staff = {
      for (final employee in appState.employees)
        if (employee.active) employee.id: employee.name,
    };
    return MultiSearchSelect<String>(
      label: label,
      options: staff,
      selected: selected,
      labelOf: (id) =>
          appState.employees.where((e) => e.id == id).firstOrNull?.name ?? id,
      onChanged: (ids) => setState(() {
        selected
          ..clear()
          ..addAll(ids);
        other.removeWhere(ids.contains);
      }),
    );
  }

  @override
  Widget build(BuildContext context) {
    final payers = [
      for (final p in appState.payers)
        if (p.active || p.id == payerId) p,
    ];
    return FormDialog(
      title: editing ? 'Kunden bearbeiten' : 'Neuen Kunden anlegen',
      saveLabel: editing ? 'Speichern' : 'Anlegen',
      saving: saving,
      onSave: save,
      error: error,
      children: [
        textField(first, 'Vorname', errorText: fieldError('firstName')),
        textField(last, 'Nachname', errorText: fieldError('lastName')),
        DateField.typed(
          label: 'Geburtsdatum',
          value: birthDate,
          initialDate: DateTime(1940),
          firstDate: DateTime(1900),
          lastDate: DateTime.now(),
          lastDateMessage: birthDateFutureMessage,
          errorText: fieldError('birthDate'),
          onChanged: (date) => setState(() => birthDate = date),
        ),
        SearchSelect<int>(
          label: 'Pflegegrad',
          value: careLevel,
          options: {for (var i = 0; i <= 5; i++) i: 'Pflegegrad $i'},
          errorText: fieldError('careLevel'),
          onChanged: (v) => setState(() => careLevel = v ?? careLevel),
        ),
        textField(
          street,
          'Straße und Hausnummer',
          errorText: fieldError('street'),
        ),
        place.zipField('Postleitzahl', _refresh, errorText: fieldError('zip')),
        place.placeField('Ort', _refresh, errorText: fieldError('city')),
        textField(
          phone,
          'Telefon',
          errorText: fieldError('phone'),
          keyboard: TextInputType.phone,
        ),
        intake.billingEmailField(fieldError('billingEmail')),
        textField(identifier, 'Kennung', errorText: fieldError('identifier')),
        SearchSelect<String>(
          label: 'Kostenträger',
          value: payerId,
          options: {for (final p in payers) p.id: p.name},
          clearLabel: 'Kein Kostenträger',
          errorText: fieldError('payerId'),
          onChanged: (v) => setState(() => payerId = v),
        ),
        dropdownField<bool>(
          label: 'Abrechnungsart',
          value: assignment,
          options: const {true: 'Abtretung', false: 'Privatrechnung'},
          onChanged: (v) => setState(() => assignment = v ?? assignment),
        ),
        textField(
          insuranceNumber,
          'Versichertennummer',
          errorText: fieldError('insuranceNumber'),
        ),
        intake.insuranceKindField(_refresh, fieldError('insuranceKind')),
        if (assignment)
          CheckboxListTile(
            contentPadding: EdgeInsets.zero,
            controlAffinity: ListTileControlAffinity.leading,
            title: const Text('Abtretungserklärung liegt unterschrieben vor'),
            subtitle: fieldError('assignmentSigned') == null
                ? const Text('Ohne Abtretung wird privat abgerechnet.')
                : Text(
                    'Für die Abtretung ist die Erklärung Pflicht.',
                    style: TextStyle(color: context.colors.rose),
                  ),
            value: signed,
            onChanged: (value) => setState(() => signed = value ?? false),
          ),
        if (assignment) ...[
          DateField(
            clearable: true,
            value: assignmentFrom,
            label: 'Abtretung gültig ab',
            valuePrefix: 'Abtretung gültig ab',
            icon: Icons.event_available_outlined,
            errorText: fieldError('assignmentValidFrom'),
            onChanged: (value) => setState(() => assignmentFrom = value),
          ),
          DateField(
            clearable: true,
            value: assignmentUntil,
            label: 'Abtretung gültig bis',
            valuePrefix: 'Abtretung gültig bis',
            icon: Icons.event_busy_outlined,
            errorText: fieldError('assignmentValidUntil'),
            onChanged: (value) => setState(() => assignmentUntil = value),
          ),
        ],
        textField(
          budget,
          'Eigener Monatsbetrag in € (leer: gesetzlicher Betrag)',
          errorText: fieldError('budgetCents'),
          keyboard: const TextInputType.numberWithOptions(decimal: true),
        ),
        dropdownField<String>(
          label: 'Entlastungsbetrag genutzt',
          value: reliefKey,
          options: {
            'unknown': 'Nicht erfasst',
            'true': 'Genutzt',
            'false': 'Nicht genutzt',
          },
          errorText: fieldError('reliefInUse'),
          onChanged: (v) => setState(() => reliefKey = v ?? reliefKey),
        ),
        CheckboxListTile(
          contentPadding: EdgeInsets.zero,
          controlAffinity: ListTileControlAffinity.leading,
          title: const Text('Verhinderungspflege genutzt'),
          value: verhinderungInUse,
          onChanged: (v) => setState(() => verhinderungInUse = v ?? false),
        ),
        CheckboxListTile(
          contentPadding: EdgeInsets.zero,
          controlAffinity: ListTileControlAffinity.leading,
          title: const Text('Umwandlungsanspruch genutzt'),
          value: umwandlungInUse,
          onChanged: (v) => setState(() => umwandlungInUse = v ?? false),
        ),
        dropdownField<String>(
          label: 'Status',
          value: status,
          options: const {
            'active': 'Aktiv',
            'paused': 'Pausiert',
            'ended': 'Beendet',
          },
          errorText: fieldError('status'),
          onChanged: (v) => setState(() => status = v ?? status),
        ),
        if (editing)
          DateField(
            clearable: true,
            value: endDate,
            label: 'Vertragsende',
            valuePrefix: 'Vertragsende am',
            icon: Icons.event_busy_outlined,
            errorText: fieldError('endDate'),
            onChanged: (value) => setState(() => endDate = value),
          ),
        // A client that exists keeps its demand on the client page.
        if (!editing)
          ...careDemand.fields(
            context,
            _refresh,
            fieldError,
            offerTwoCarers: false,
          ),
        if (appState.can('klienten.bearbeiten')) ...[
          const Text('Vertretung', style: AppText.h3),
          SwitchListTile.adaptive(
            contentPadding: EdgeInsets.zero,
            title: const Text('Vertretung gewünscht'),
            subtitle: const Text(
              'Aus: Das System schlägt für diesen Kunden keine Vertretung vor.',
            ),
            value: substituteWanted,
            onChanged: (value) => setState(() => substituteWanted = value),
          ),
          _wishPicker(
            label: 'Bevorzugte Mitarbeitende',
            selected: preferredStaff,
            other: excludedStaff,
          ),
          _wishPicker(
            label: 'Ausgeschlossene Mitarbeitende',
            selected: excludedStaff,
            other: preferredStaff,
          ),
        ],
        const Text('Kontakte und Angehörige', style: AppText.h3),
        for (var i = 0; i < contacts.length; i++)
          _ContactForm(
            draft: contacts[i],
            nameError: fieldError('contacts[$i].name'),
            emailError: fieldError('contacts[$i].email'),
            zipError: fieldError('contacts[$i].zip'),
            onChanged: _refresh,
            onRemove: () => setState(() => contacts.removeAt(i).dispose()),
          ),
        Align(
          alignment: Alignment.centerLeft,
          child: AppButton.tertiary(
            onPressed: () => setState(() => contacts.add(_ContactDraft())),
            icon: Icons.add,
            label: 'Kontakt hinzufügen',
          ),
        ),
        TextField(
          controller: careHints,
          minLines: 2,
          maxLines: 4,
          maxLength: hintMaxLength,
          decoration: InputDecoration(
            labelText: 'Besonderheiten des Kunden',
            helperText: 'Für Betreuungskräfte am Einsatz sichtbar.',
            helperMaxLines: 2,
            errorText: fieldError('careHints'),
          ),
        ),
        textField(notes, 'Notizen'),
        intake.section(
          context,
          changed: () => setState(() {}),
          fieldError: fieldError,
          expand: widget.openIntake,
        ),
      ],
    );
  }
}

final _kvnrPattern = RegExp(r'^[A-Z]\d{9}$');

class _ContactForm extends StatelessWidget {
  const _ContactForm({
    required this.draft,
    required this.onChanged,
    required this.onRemove,
    this.nameError,
    this.emailError,
    this.zipError,
  });

  final _ContactDraft draft;
  final VoidCallback onChanged;
  final VoidCallback onRemove;
  final String? nameError;
  final String? emailError;
  final String? zipError;

  @override
  Widget build(BuildContext context) {
    return DecoratedBox(
      decoration: BoxDecoration(
        border: Border.all(color: context.colors.border),
        borderRadius: BorderRadius.circular(10),
      ),
      child: Padding(
        padding: const EdgeInsets.all(10),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            textField(draft.name, 'Name', errorText: nameError),
            const SizedBox(height: 8),
            textField(draft.relation, 'Beziehung'),
            const SizedBox(height: 8),
            textField(draft.phone, 'Telefon', keyboard: TextInputType.phone),
            const SizedBox(height: 8),
            textField(
              draft.email,
              'E-Mail',
              errorText: emailError,
              keyboard: TextInputType.emailAddress,
            ),
            const SizedBox(height: 8),
            textField(draft.street, 'Straße (optional)'),
            const SizedBox(height: 8),
            draft.place.zipField(
              'PLZ (optional)',
              onChanged,
              errorText: zipError,
            ),
            const SizedBox(height: 8),
            draft.place.placeField('Ort (optional)', onChanged),
            SwitchListTile(
              contentPadding: EdgeInsets.zero,
              title: const Text('Bevollmächtigt'),
              value: draft.authorized,
              onChanged: (value) {
                draft.authorized = value;
                onChanged();
              },
            ),
            Align(
              alignment: Alignment.centerRight,
              child: AppButton.tertiary(
                onPressed: onRemove,
                icon: Icons.delete_outline,
                label: 'Entfernen',
                size: ButtonSize.small,
                tone: ButtonTone.destructive,
              ),
            ),
          ],
        ),
      ),
    );
  }
}

/// Asks before a contract end ends series and removes visits; lists the
/// visits changed one by one that stay and need the office's decision.
Future<bool> confirmContractEnd(BuildContext context, ContractEnd impact) =>
    confirmAction(
      context,
      title: 'Vertrag beenden?',
      scrollable: true,
      cancelLabel: 'Zurück',
      confirmLabel: 'Vertrag beenden',
      content: Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(impact.message),
          if (impact.visitsToReview.isNotEmpty) ...[
            const SizedBox(height: 12),
            const Text(
              'Diese einzeln geänderten Einsätze bleiben bestehen und müssen '
              'geklärt werden:',
            ),
            for (final visit in impact.visitsToReview)
              Padding(
                padding: const EdgeInsets.only(top: 4),
                child: Text(
                  '${dateShort(visit.start)} ${timeDe(visit.start)} · '
                  '${visit.employeeName}',
                ),
              ),
          ],
        ],
      ),
    );
