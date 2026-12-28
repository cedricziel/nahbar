import 'package:material_ui/material_ui.dart';

import '../address_position.dart';
import '../app_state.dart';
import '../buttons.dart';
import '../models.dart';
import '../personnel_model.dart';
import '../theme.dart';
import '../widgets.dart';
import '../form_dialog.dart';

/// Whether the employee page shows the section „Personalangaben“: the API
/// sends the record only to callers with `personalakte.lesen`.
bool showsPersonnel(Employee employee) =>
    employee.personnel != null ||
    (!appState.connected && appState.can('personalakte.lesen'));

/// The personnel form of [employee] on the employee page. Whoever has
/// `personalakte.bearbeiten` edits it; the section of a Minijob employee also
/// shows „Weiterer Minijob“ and „Befreiung von der Rentenversicherung“.
class EmployeePersonnelSection extends StatelessWidget {
  const EmployeePersonnelSection({super.key, required this.employee});
  final Employee employee;

  @override
  Widget build(BuildContext context) {
    final p = employee.personnel ?? const Personnel();
    final minijob = employee.employmentType == 'minijob';
    String yesNo(bool value) => value ? 'ja' : 'nein';
    final rows = <(String, String)>[
      ('Geburtsname', p.birthName),
      ('Geschlecht', personnelGenders[p.gender] ?? ''),
      ('Familienstand', personnelStatuses[p.maritalStatus] ?? ''),
      ('Geburtsdatum', p.birthDate == null ? '' : dateDe(p.birthDate!)),
      ('Geburtsort', p.birthPlace),
      ('Staatsangehörigkeit', p.nationality),
      (
        'Private Anschrift',
        [
          p.street,
          [p.zip, p.city].where((part) => part.isNotEmpty).join(' '),
        ].where((part) => part.isNotEmpty).join(', '),
      ),
      ('Privates Telefon', p.privatePhone),
      ('Private E-Mail', p.privateEmail),
      (
        'Notfallkontakt',
        [
          p.emergencyName,
          p.emergencyRelation,
          p.emergencyPhone,
        ].where((part) => part.isNotEmpty).join(' · '),
      ),
      (
        'Schwerbehinderung',
        p.severelyDisabled ? 'ja, Grad ${p.disabilityDegree ?? '–'}' : 'nein',
      ),
      (
        'Früher im Betrieb beschäftigt',
        p.previouslyEmployed
            ? 'ja${p.previousEmploymentUntil == null ? '' : ', bis ${dateDe(p.previousEmploymentUntil!)}'}'
            : 'nein',
      ),
      ('Krankenkasse', p.healthInsurance),
      ('Sozialversicherungsnummer', p.socialSecurityNumber),
      ('Steuer-ID', p.taxId),
      ('IBAN', ibanInBlocks(p.iban)),
      ('Kontoinhaber', p.accountHolder),
      if (minijob) ('Weiterer Minijob', yesNo(p.otherMinijob)),
      if (minijob)
        (
          'Befreiung von der Rentenversicherung',
          yesNo(p.pensionInsuranceWaiver),
        ),
    ];
    final filled = rows.where((row) => row.$2.isNotEmpty).toList();
    return SectionCard(
      title: 'Personalangaben',
      subtitle: 'Nur mit Recht zur Personalakte sichtbar.',
      action: appState.can('personalakte.bearbeiten')
          ? AppButton.tertiary(
              label: 'Bearbeiten',
              onPressed: () => showPersonnelDialog(context, employee),
            )
          : null,
      child: Column(
        children: [
          for (final row in filled) InfoRow(label: row.$1, value: row.$2),
          AddressPosition(
            owner: PositionOwner.employee,
            id: employee.id,
            status: employee.positionStatus,
          ),
          if (p.isEmpty)
            Padding(
              padding: EdgeInsets.all(AppSpacing.lg),
              child: Text('Noch keine Angaben.', style: context.smallText),
            ),
        ],
      ),
    );
  }
}

/// Edits the personnel record of [employee]; true when it was saved.
Future<bool> showPersonnelDialog(
  BuildContext context,
  Employee employee,
) async {
  final saved = await showDialog<bool>(
    context: context,
    builder: (_) => PersonnelDialog(employee: employee),
  );
  return saved ?? false;
}

class PersonnelDialog extends StatefulWidget {
  const PersonnelDialog({super.key, required this.employee});
  final Employee employee;

  @override
  State<PersonnelDialog> createState() => _PersonnelDialogState();
}

class _PersonnelDialogState extends State<PersonnelDialog>
    with SaveFlow<PersonnelDialog> {
  late final Personnel start = widget.employee.personnel ?? const Personnel();
  late final birthName = TextEditingController(text: start.birthName);
  late final birthPlace = TextEditingController(text: start.birthPlace);
  late final nationality = TextEditingController(text: start.nationality);
  late final street = TextEditingController(text: start.street);
  late final zip = TextEditingController(text: start.zip);
  late final city = TextEditingController(text: start.city);
  late final phone = TextEditingController(text: start.privatePhone);
  late final email = TextEditingController(text: start.privateEmail);
  late final emergencyName = TextEditingController(text: start.emergencyName);
  late final emergencyRelation = TextEditingController(
    text: start.emergencyRelation,
  );
  late final emergencyPhone = TextEditingController(text: start.emergencyPhone);
  late final insurance = TextEditingController(text: start.healthInsurance);
  late final ssn = TextEditingController(text: start.socialSecurityNumber);
  late final taxId = TextEditingController(text: start.taxId);
  late final iban = TextEditingController(text: ibanInBlocks(start.iban));
  late final holder = TextEditingController(text: start.accountHolder);
  late String gender = start.gender;
  late String status = start.maritalStatus;
  late DateTime? birthDate = start.birthDate;
  late bool disabled = start.severelyDisabled;
  late int? degree = start.disabilityDegree;
  late bool previous = start.previouslyEmployed;
  late DateTime? previousUntil = start.previousEmploymentUntil;
  late bool otherMinijob = start.otherMinijob;
  late bool waiver = start.pensionInsuranceWaiver;

  bool get minijob => widget.employee.employmentType == 'minijob';

  @override
  void dispose() {
    for (final controller in [
      birthName,
      birthPlace,
      nationality,
      street,
      zip,
      city,
      phone,
      email,
      emergencyName,
      emergencyRelation,
      emergencyPhone,
      insurance,
      ssn,
      taxId,
      iban,
      holder,
    ]) {
      controller.dispose();
    }
    super.dispose();
  }

  Personnel get record => Personnel(
    birthName: birthName.text.trim(),
    gender: gender,
    maritalStatus: status,
    birthDate: birthDate,
    birthPlace: birthPlace.text.trim(),
    nationality: nationality.text.trim(),
    street: street.text.trim(),
    zip: zip.text.trim(),
    city: city.text.trim(),
    privatePhone: phone.text.trim(),
    privateEmail: email.text.trim(),
    emergencyName: emergencyName.text.trim(),
    emergencyRelation: emergencyRelation.text.trim(),
    emergencyPhone: emergencyPhone.text.trim(),
    severelyDisabled: disabled,
    disabilityDegree: disabled ? degree : null,
    previouslyEmployed: previous,
    previousEmploymentUntil: previous ? previousUntil : null,
    healthInsurance: insurance.text.trim(),
    socialSecurityNumber: ssn.text.trim(),
    taxId: taxId.text.trim(),
    iban: iban.text.trim(),
    accountHolder: holder.text.trim(),
    otherMinijob: minijob && otherMinijob,
    pensionInsuranceWaiver: minijob && waiver,
  );

  Future<void> save() => submit({
    if (disabled && degree == null)
      'personnel.disabilityDegree': 'Wähle den Grad der Behinderung.',
  }, () => appState.saveEmployeePersonnel(widget.employee.id, record));

  Widget switchTile(String title, bool value, ValueChanged<bool> onChanged) =>
      SwitchListTile(
        contentPadding: EdgeInsets.zero,
        title: Text(title),
        value: value,
        onChanged: onChanged,
      );

  @override
  Widget build(BuildContext context) {
    return FormDialog(
      title: 'Personalangaben',
      saveLabel: 'Speichern',
      saving: saving,
      onSave: save,
      error: error,
      history: (entity: 'employee_personnel', id: widget.employee.id),
      children: [
        textField(
          birthName,
          'Geburtsname',
          errorText: fieldError('personnel.birthName'),
        ),
        dropdownField<String>(
          label: 'Geschlecht',
          value: gender,
          options: personnelGenders,
          errorText: fieldError('personnel.gender'),
          onChanged: (v) => setState(() => gender = v ?? ''),
        ),
        SearchSelect<String>(
          label: 'Familienstand',
          value: status,
          options: personnelStatuses,
          errorText: fieldError('personnel.maritalStatus'),
          onChanged: (v) => setState(() => status = v ?? ''),
        ),
        DateField(
          clearable: true,
          value: birthDate,
          label: 'Geburtsdatum',
          errorText: fieldError('personnel.birthDate'),
          onChanged: (value) => setState(() => birthDate = value),
          firstDate: DateTime(1900),
          lastDate: DateTime.now(),
          initialDate: DateTime(1980),
        ),
        textField(
          birthPlace,
          'Geburtsort',
          errorText: fieldError('personnel.birthPlace'),
        ),
        textField(
          nationality,
          'Staatsangehörigkeit',
          errorText: fieldError('personnel.nationality'),
        ),
        textField(
          street,
          'Straße und Hausnummer',
          errorText: fieldError('personnel.street'),
        ),
        textField(
          zip,
          'PLZ',
          errorText: fieldError('personnel.zip'),
          keyboard: TextInputType.number,
        ),
        textField(city, 'Ort', errorText: fieldError('personnel.city')),
        textField(
          phone,
          'Privates Telefon',
          errorText: fieldError('personnel.privatePhone'),
          keyboard: TextInputType.phone,
        ),
        textField(
          email,
          'Private E-Mail',
          errorText: fieldError('personnel.privateEmail'),
          keyboard: TextInputType.emailAddress,
        ),
        textField(emergencyName, 'Notfallkontakt: Name'),
        textField(emergencyRelation, 'Notfallkontakt: Beziehung'),
        textField(
          emergencyPhone,
          'Notfallkontakt: Telefon',
          keyboard: TextInputType.phone,
        ),
        switchTile(
          'Schwerbehinderung',
          disabled,
          (v) => setState(() => disabled = v),
        ),
        if (disabled)
          SearchSelect<int>(
            label: 'Grad der Behinderung',
            value: degree,
            options: {for (final d in disabilityDegrees) d: '$d'},
            errorText: fieldError('personnel.disabilityDegree'),
            onChanged: (v) => setState(() => degree = v),
          ),
        switchTile(
          'Früher im Betrieb beschäftigt',
          previous,
          (v) => setState(() => previous = v),
        ),
        if (previous)
          DateField(
            clearable: true,
            value: previousUntil,
            label: 'Beschäftigt bis',
            errorText: fieldError('personnel.previousEmploymentUntil'),
            onChanged: (value) => setState(() => previousUntil = value),
          ),
        textField(
          insurance,
          'Krankenkasse',
          errorText: fieldError('personnel.healthInsurance'),
        ),
        textField(
          ssn,
          'Sozialversicherungsnummer',
          errorText: fieldError('personnel.socialSecurityNumber'),
        ),
        textField(
          taxId,
          'Steuer-ID',
          errorText: fieldError('personnel.taxId'),
          keyboard: TextInputType.number,
        ),
        textField(iban, 'IBAN', errorText: fieldError('personnel.iban')),
        textField(
          holder,
          'Kontoinhaber',
          errorText: fieldError('personnel.accountHolder'),
        ),
        if (minijob) ...[
          switchTile(
            'Weiterer Minijob',
            otherMinijob,
            (v) => setState(() => otherMinijob = v),
          ),
          switchTile(
            'Befreiung von der Rentenversicherung',
            waiver,
            (v) => setState(() => waiver = v),
          ),
        ],
      ],
    );
  }
}
