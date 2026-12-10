import 'package:flutter/material.dart';

import '../api_client.dart';
import '../app_state.dart';
import '../models.dart';
import '../theme.dart';
import '../widgets.dart';
import 'care_demand_dialog.dart';
import 'form_dialog.dart';

/// Create ([existing] null) or edit a client: master data, contacts, payer,
/// assignment of benefits (Abtretung) and an own monthly Entlastungsbetrag.
Future<bool> showClientDialog(BuildContext context, {Client? existing}) async {
  final saved = await showDialog<bool>(
    context: context,
    builder: (_) => ClientDialog(existing: existing),
  );
  return saved ?? false;
}

const birthDateFutureMessage =
    'Das Geburtsdatum darf nicht in der Zukunft liegen';

class _ContactDraft {
  _ContactDraft([ClientContact? contact])
    : name = TextEditingController(text: contact?.name),
      relation = TextEditingController(text: contact?.relation),
      phone = TextEditingController(text: contact?.phone),
      email = TextEditingController(text: contact?.email),
      authorized = contact?.authorized ?? false;

  final TextEditingController name;
  final TextEditingController relation;
  final TextEditingController phone;
  final TextEditingController email;
  bool authorized;

  void dispose() {
    for (final controller in [name, relation, phone, email]) {
      controller.dispose();
    }
  }
}

class ClientDialog extends StatefulWidget {
  const ClientDialog({super.key, this.existing});
  final Client? existing;

  @override
  State<ClientDialog> createState() => _ClientDialogState();
}

class _ClientDialogState extends State<ClientDialog>
    with SaveFlow<ClientDialog> {
  late final first = TextEditingController(text: widget.existing?.firstName);
  late final last = TextEditingController(text: widget.existing?.lastName);
  late final street = TextEditingController(text: widget.existing?.street);
  late final zip = TextEditingController(text: widget.existing?.zip);
  late final city = TextEditingController(text: widget.existing?.city);
  late final phone = TextEditingController(text: widget.existing?.phone);
  late final careHints = TextEditingController(
    text: widget.existing?.careHints,
  );
  late final notes = TextEditingController(text: widget.existing?.notes);
  late final insuranceNumber = TextEditingController(
    text: widget.existing?.insuranceNumber,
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

  late final careDemand = CareDemandDraft(widget.existing?.careDemand);
  late String reliefKey = widget.existing?.reliefKey ?? 'unknown';
  late DateTime? birthDate = widget.existing?.birthDate;
  late int careLevel = widget.existing?.careLevel ?? 2;
  late String status = widget.existing?.status ?? 'active';
  late DateTime? endDate = widget.existing?.endDate;
  late DateTime? assignmentFrom = widget.existing?.assignmentValidFrom;
  late DateTime? assignmentUntil = widget.existing?.assignmentValidUntil;
  late bool assignment = widget.existing?.billingMode != 'Privatrechnung';
  late bool signed = widget.existing?.assignmentSigned ?? false;
  late bool substituteWanted = widget.existing?.substituteWanted ?? true;
  late List<String> preferredStaff = [
    ...?widget.existing?.preferredEmployeeIds,
  ];
  late List<String> excludedStaff = [...?widget.existing?.excludedEmployeeIds];
  late String? payerId = editing
      ? widget.existing!.payerId
      : appState.payers.where((p) => p.active).firstOrNull?.id;

  bool get editing => widget.existing != null;

  /// The places of the postal code last typed, from the API.
  List<String> places = const [];

  /// The place this dialog wrote into "Ort" itself; typed text is never
  /// replaced, a place the dialog filled follows the next postal code.
  String? filledCity;

  Future<void> lookUpPlaces(String text) async {
    final plz = text.trim();
    if (!RegExp(r'^\d{5}$').hasMatch(plz)) {
      if (places.isNotEmpty) setState(() => places = const []);
      return;
    }
    List<String> found;
    try {
      found = await appState.postcodePlaces(plz);
    } on ApiError {
      found = const [];
    }
    if (!mounted || zip.text.trim() != plz) return;
    setState(() {
      places = found;
      final current = city.text.trim();
      if (found.length == 1 && (current.isEmpty || current == filledCity)) {
        city.text = filledCity = found.single;
      }
    });
  }

  /// "Ort" with what the postal code says: a choice among several places, or
  /// the one place when the typed one differs.
  Widget placeField() {
    final current = city.text.trim();
    final fits = places.any((p) => p.toLowerCase() == current.toLowerCase());
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        textField(
          city,
          'Ort',
          errorText: fieldError('city'),
          onChanged: (_) => setState(() {}),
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
              onChanged: (place) => setState(() {
                if (place != null) city.text = filledCity = place;
              }),
            ),
          ),
        if (places.length == 1 && current.isNotEmpty && !fits)
          Align(
            alignment: Alignment.centerLeft,
            child: TextButton(
              onPressed: () => setState(() {
                city.text = filledCity = places.single;
              }),
              child: Text('Zur Postleitzahl gehört: ${places.single}'),
            ),
          ),
      ],
    );
  }

  @override
  void dispose() {
    for (final controller in [
      first,
      last,
      street,
      zip,
      city,
      phone,
      notes,
      careHints,
      budget,
      insuranceNumber,
    ]) {
      controller.dispose();
    }
    for (final contact in contacts) {
      contact.dispose();
    }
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
      zip: zip.text.trim(),
      city: city.text.trim(),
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
      usedCents: widget.existing?.usedCents ?? 0,
      status: status,
      plannedHours: widget.existing?.plannedHours ?? 0,
      actualHours: widget.existing?.actualHours ?? 0,
      notes: notes.text.trim(),
      careHints: careHints.text.trim(),
      insuranceNumber: normalizedInsuranceNumber,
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
    final staff = appState.employees.where((e) => e.active).toList();
    final options = {
      for (final employee in staff)
        if (!selected.contains(employee.id)) employee.id: employee.name,
    };
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        SearchSelect<String>(
          label: label,
          value: null,
          options: options,
          onChanged: options.isEmpty
              ? null
              : (id) {
                  if (id == null) return;
                  setState(() {
                    selected.add(id);
                    other.remove(id);
                  });
                },
        ),
        if (selected.isNotEmpty)
          Wrap(
            spacing: 6,
            runSpacing: 4,
            children: [
              for (final employee in staff)
                if (selected.contains(employee.id))
                  InputChip(
                    label: Text(employee.name),
                    onDeleted: () =>
                        setState(() => selected.remove(employee.id)),
                    deleteButtonTooltipMessage: '${employee.name} entfernen',
                  ),
            ],
          ),
      ],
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
        textField(
          zip,
          'Postleitzahl',
          errorText: fieldError('zip'),
          keyboard: TextInputType.number,
          onChanged: lookUpPlaces,
        ),
        placeField(),
        textField(
          phone,
          'Telefon',
          errorText: fieldError('phone'),
          keyboard: TextInputType.phone,
        ),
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
        if (assignment)
          CheckboxListTile(
            contentPadding: EdgeInsets.zero,
            controlAffinity: ListTileControlAffinity.leading,
            title: const Text('Abtretungserklärung liegt unterschrieben vor'),
            subtitle: fieldError('assignmentSigned') == null
                ? const Text('Ohne Abtretung wird privat abgerechnet.')
                : Text(
                    'Für die Abtretung ist die Erklärung Pflicht.',
                    style: const TextStyle(color: NahbarColors.rose),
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
        if (!editing) ...careDemand.fields(() => setState(() {}), fieldError),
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
            onChanged: () => setState(() {}),
            onRemove: () => setState(() => contacts.removeAt(i).dispose()),
          ),
        Align(
          alignment: Alignment.centerLeft,
          child: TextButton.icon(
            onPressed: () => setState(() => contacts.add(_ContactDraft())),
            icon: const Icon(Icons.add, size: 16),
            label: const Text('Kontakt hinzufügen'),
          ),
        ),
        TextField(
          controller: careHints,
          minLines: 2,
          maxLines: 4,
          maxLength: hintMaxLength,
          decoration: InputDecoration(
            labelText: 'Kundenhinweis',
            helperText: 'Für Betreuungskräfte am Einsatz sichtbar.',
            helperMaxLines: 2,
            errorText: fieldError('careHints'),
          ),
        ),
        textField(notes, 'Notizen'),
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
  });

  final _ContactDraft draft;
  final VoidCallback onChanged;
  final VoidCallback onRemove;
  final String? nameError;
  final String? emailError;

  @override
  Widget build(BuildContext context) {
    return DecoratedBox(
      decoration: BoxDecoration(
        border: Border.all(color: NahbarColors.border),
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
              child: TextButton.icon(
                onPressed: onRemove,
                icon: const Icon(Icons.delete_outline, size: 16),
                label: const Text('Entfernen'),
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
