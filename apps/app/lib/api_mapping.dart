import 'package:intl/intl.dart';

import 'care_demand_model.dart';
import 'client_absence_model.dart';
import 'care_level_model.dart';
import 'client_addon_price_model.dart';
import 'client_intake_model.dart';
import 'contract_decision_model.dart';
import 'models.dart';
import 'notice_model.dart';
import 'personnel_model.dart';
import 'series_pattern.dart';
import 'open_demand_model.dart';
import 'dashboard_model.dart';
import 'employee_document_model.dart';
import 'planning_board_model.dart';
import 'two_weeks_model.dart';
import 'utilization_model.dart';
import 'work_day_model.dart';

typedef Json = Map<String, dynamic>;

List<Json> jsonRows(Object? value) =>
    (value as List<dynamic>? ?? const []).cast<Json>();

String apiDate(DateTime date) => DateFormat('yyyy-MM-dd').format(date);
String? _optionalDate(DateTime? date) => date == null ? null : apiDate(date);

String apiMonth(DateTime date) => DateFormat('yyyy-MM').format(date);

/// The first day of the month the API names as `YYYY-MM`.
DateTime monthOfApi(String key) {
  final parts = key.split('-');
  return parts.length == 2
      ? DateTime(int.parse(parts[0]), int.parse(parts[1]))
      : DateTime(1970);
}

extension _Fields on Json {
  String text(String key) => this[key] as String? ?? '';
  String? optionalText(String key) {
    final value = text(key);
    return value.isEmpty ? null : value;
  }

  int integer(String key) => (this[key] as num?)?.toInt() ?? 0;
  double decimal(String key) => (this[key] as num?)?.toDouble() ?? 0;
  DateTime day(String key) => DateTime.parse(text(key).split('T').first);
  DateTime? optionalDay(String key) => text(key).isEmpty ? null : day(key);
  DateTime? timestamp(String key) => DateTime.tryParse(text(key))?.toLocal();
  List<Json> rows(String key) => jsonRows(this[key]);
}

Client clientFromJson(Json row) => Client(
  id: row.text('id'),
  firstName: row.text('firstName'),
  lastName: row.text('lastName'),
  birthDate: row.day('birthDate'),
  careLevel: row.integer('careLevel'),
  careLevelSince: row.optionalDay('careLevelSince'),
  street: row.text('street'),
  zip: row.text('zip'),
  city: row.text('city'),
  phone: row.text('phone'),
  payerId: row['payerId'] as String?,
  payer: row.text('payerName'),
  billingMode: row.text('billingMode') == 'assignment'
      ? 'Abtretung'
      : 'Privatrechnung',
  assignmentSigned: row['assignmentSigned'] == true,
  budgetCents: (row['budgetCents'] as num?)?.toInt(),
  usedCents: row.integer('budgetUsedCents'),
  budget: row['budget'] is Json
      ? budgetSummaryFromJson(row['budget'] as Json)
      : null,
  status: row.text('status'),
  plannedHours: row.decimal('plannedHours'),
  actualHours: row.decimal('actualHours'),
  notes: row.text('notes'),
  careHints: row.text('careHints'),
  insuranceNumber: row.text('insuranceNumber'),
  identifier: row.text('identifier'),
  clientNumber: row.text('clientNumber'),
  endDate: row.optionalDay('endDate'),
  assignmentValidFrom: row.optionalDay('assignmentValidFrom'),
  assignmentValidUntil: row.optionalDay('assignmentValidUntil'),
  substituteWanted: row['substituteWanted'] != false,
  preferredEmployeeIds: _stringList(row['preferredEmployeeIds']),
  excludedEmployeeIds: _stringList(row['excludedEmployeeIds']),
  contacts: row.rows('contacts').map(_contactFromJson).toList(),
  careDemand: careDemandFromJson(row['careDemand']),
  careSlots: row.rows('careSlots').map(careSlotFromJson).toList(),
  reliefInUse: row['reliefInUse'] as bool?,
  reliefEntitlementCents: (row['reliefEntitlementCents'] as num?)?.toInt(),
  intake: ClientIntake.fromJson(row),
  hasPhoto: row['hasPhoto'] == true,
  photoVersion: row.text('photoVersion'),
);

ChoiceEntry choiceEntryFromJson(Json row) => ChoiceEntry(
  id: row.text('id'),
  label: row.text('label'),
  active: row['active'] != false,
);

/// The care demand of a client answer; null while none is recorded.
CareDemand? careDemandFromJson(Object? value) {
  if (value is! Json) return null;
  final demand = CareDemand(
    visits: (value['visits'] as num?)?.toInt(),
    intervalWeeks: (value['intervalWeeks'] as num?)?.toInt(),
    minutes: (value['minutes'] as num?)?.toInt(),
    staff: (value['staff'] as num?)?.toInt() == 2 ? 2 : 1,
    serviceTypeId: value['serviceTypeId'] as String?,
    serviceTypeName: value['serviceTypeName'] as String?,
    serviceTypeActive: value['serviceTypeActive'] != false,
    pattern: _patternText(value['pattern']),
    weekdays: _intList(value['weekdays']),
    dailyKind: value['dailyKind'] as String? ?? '',
    intervalDays: (value['intervalDays'] as num?)?.toInt(),
    monthOrdinal: (value['monthOrdinal'] as num?)?.toInt(),
    weekday: (value['weekday'] as num?)?.toInt(),
    skipHolidays: value['skipHolidays'] == true,
  );
  return demand.isEmpty ? null : demand;
}

/// One Einsatz of a client answer: the demand fields plus label, time and
/// regular carer.
CareSlot careSlotFromJson(Json row) => CareSlot(
  id: row.text('id'),
  position: row.integer('position') == 0 ? 1 : row.integer('position'),
  label: row.text('label'),
  demand: careDemandFromJson(row) ?? const CareDemand(),
  timeFrom: row.optionalText('timeFrom'),
  timeTo: row.optionalText('timeTo'),
  employeeId: row.optionalText('employeeId'),
  employeeName: row.optionalText('employeeName'),
  employeeActive: row['employeeActive'] != false,
);

/// The body that creates or changes an Einsatz.
Json careSlotToJson(CareSlot slot) => {
  ...careDemandToJson(slot.demand),
  'label': slot.label,
  'timeFrom': slot.timeFrom,
  'timeTo': slot.timeTo,
  'employeeId': slot.employeeId,
};

/// One row of the open care demand answer.
OpenDemand openDemandFromJson(Json row) => OpenDemand(
  clientId: row.text('clientId'),
  clientName: row.text('clientName'),
  city: row.text('city'),
  demand: CareDemand(
    visits: row.integer('visits'),
    intervalWeeks: row.integer('intervalWeeks'),
    minutes: (row['minutes'] as num?)?.toInt(),
    staff: row.integer('staff') == 2 ? 2 : 1,
    serviceTypeId: row['serviceTypeId'] as String?,
    serviceTypeName: row['serviceTypeName'] as String?,
    pattern: _patternText(row['pattern']),
    weekdays: _intList(row['weekdays']),
    dailyKind: row['dailyKind'] as String? ?? '',
    intervalDays: (row['intervalDays'] as num?)?.toInt(),
    monthOrdinal: (row['monthOrdinal'] as num?)?.toInt(),
    weekday: (row['weekday'] as num?)?.toInt(),
    skipHolidays: row['skipHolidays'] == true,
  ),
  incompletePairs: row.integer('incompletePairs'),
  slotId: row.optionalText('slotId'),
  slotLabel: row.text('slotLabel'),
  timeFrom: row.optionalText('timeFrom'),
  timeTo: row.optionalText('timeTo'),
  employeeId: row.optionalText('employeeId'),
  employeeName: row.optionalText('employeeName'),
  employeeActive: row['employeeActive'] != false,
  unassignedSeries: row.integer('unassignedSeries'),
  lat: (row['lat'] as num?)?.toDouble(),
  lng: (row['lng'] as num?)?.toDouble(),
  neededVisits: row.decimal('neededVisitsPerWeek'),
  plannedVisits: row.decimal('plannedVisitsPerWeek'),
  neededMinutes: (row['neededMinutesPerWeek'] as num?)?.toDouble(),
  plannedMinutes: row.decimal('plannedMinutesPerWeek'),
);

/// The pattern of a demand answer: empty for weekly, which the API omits.
String _patternText(Object? value) {
  final text = value as String? ?? '';
  return text == 'weekly' ? '' : text;
}

List<int> _intList(Object? value) => [
  if (value is List)
    for (final item in value)
      if (item is num) item.toInt(),
];

Json careDemandToJson(CareDemand? demand) => {
  'visits': demand?.visits,
  'intervalWeeks': demand?.intervalWeeks,
  'minutes': demand?.minutes,
  'staff': demand?.staff ?? 1,
  'serviceTypeId': demand?.serviceTypeId,
  if (demand != null && demand.pattern.isNotEmpty) 'pattern': demand.pattern,
  if (demand != null && demand.weekdays.isNotEmpty)
    'weekdays': [...demand.weekdays]..sort(),
  if (demand != null && demand.dailyKind.isNotEmpty)
    'dailyKind': demand.dailyKind,
  if (demand?.intervalDays != null) 'intervalDays': demand!.intervalDays,
  if (demand?.monthOrdinal != null) 'monthOrdinal': demand!.monthOrdinal,
  if (demand?.weekday != null) 'weekday': demand!.weekday,
  if (demand != null && demand.skipHolidays) 'skipHolidays': true,
};

ClientContact _contactFromJson(Json row) => ClientContact(
  name: row.text('name'),
  relation: row.text('relation'),
  phone: row.text('phone'),
  email: row.text('email'),
  street: row.text('street'),
  zip: row.text('zip'),
  city: row.text('city'),
  authorized: row['authorized'] == true,
);

BudgetSummary budgetSummaryFromJson(Json row) => BudgetSummary(
  year: row.integer('year'),
  monthlyRateCents: row.integer('monthlyRateCents'),
  accruedCents: row.integer('accruedCents'),
  billedCents: row.integer('billedCents'),
  availableCents: row.integer('availableCents'),
  carryOverRemainingCents: row.integer('carryOverRemainingCents'),
  carryOverExpiresOn: row.optionalDay('carryOverExpiresOn'),
  verhinderungYearlyCents: row.integer('verhinderungYearlyCents'),
  verhinderungAvailableCents: row.integer('verhinderungAvailableCents'),
  quarter: switch (row['quarter']) {
    final Json quarter => BudgetQuarter(
      cents: quarter.integer('cents'),
      availableCents: quarter.integer('availableCents'),
      lapsedCents: quarter.integer('lapsedCents'),
      expiresOn: quarter.day('expiresOn'),
    ),
    _ => null,
  },
  overdrawnCents: row.integer('overdrawnCents'),
  forecast: row['forecast'] is Json
      ? _budgetForecastFromJson(row['forecast'] as Json)
      : null,
);

BudgetForecast _budgetForecastFromJson(Json row) => BudgetForecast(
  plannedCents: row.integer('plannedCents'),
  restCents: row.integer('restCents'),
  exhaustedOn: row.optionalDay('exhaustedOn'),
);

BudgetAdjustment _budgetAdjustmentFromJson(Json row) => BudgetAdjustment(
  id: row.text('id'),
  kind: row.text('kind'),
  fund: row.text('fund'),
  year: row.integer('year'),
  date: row.optionalDay('date'),
  amountCents: row.integer('amountCents'),
  note: row.text('note'),
);

/// The adjustments of a budget account answer.
List<BudgetAdjustment> budgetAdjustmentsFromJson(Json account) =>
    account.rows('adjustments').map(_budgetAdjustmentFromJson).toList();

Json clientToJson(Client client) => {
  'firstName': client.firstName,
  'lastName': client.lastName,
  'birthDate': apiDate(client.birthDate),
  'careLevel': client.careLevel,
  'careLevelSince': _optionalDate(client.careLevelSince),
  'street': client.street,
  'zip': client.zip,
  'city': client.city,
  'phone': client.phone,
  'payerId': client.payerId,
  'billingMode': client.billingMode == 'Abtretung' ? 'assignment' : 'private',
  'assignmentSigned': client.assignmentSigned,
  'budgetCents': client.budgetCents,
  'reliefInUse': client.reliefInUse,
  'status': client.status,
  'notes': client.notes,
  'careHints': client.careHints,
  'insuranceNumber': client.insuranceNumber,
  'identifier': client.identifier,
  'endDate': _optionalDate(client.endDate),
  'assignmentValidFrom': _optionalDate(client.assignmentValidFrom),
  'assignmentValidUntil': _optionalDate(client.assignmentValidUntil),
  'substituteWanted': client.substituteWanted,
  'preferredEmployeeIds': client.preferredEmployeeIds,
  'excludedEmployeeIds': client.excludedEmployeeIds,
  'careDemand': client.careDemand == null
      ? null
      : careDemandToJson(client.careDemand),
  ...client.intake.toJson(),
  'contacts': [
    for (final contact in client.contacts)
      {
        'name': contact.name,
        'relation': contact.relation,
        'phone': contact.phone,
        'email': contact.email,
        'street': contact.street,
        'zip': contact.zip,
        'city': contact.city,
        'authorized': contact.authorized,
      },
  ],
};

Employee employeeFromJson(Json row) => Employee(
  id: row.text('id'),
  firstName: row.text('firstName'),
  lastName: row.text('lastName'),
  team: row.text('team'),
  employmentType: row.text('employmentType'),
  weeklyHours: row.decimal('weeklyHours'),
  targetHours: row.decimal('targetHours'),
  plannedHours: row.decimal('plannedHours'),
  actualHours: row.decimal('actualHours'),
  vacationDays: row.decimal('vacationDays'),
  vacationEntitlement: (row['vacationEntitlement'] as num?)?.toDouble(),
  vacationCarryoverLapsing: row.decimal('vacationCarryoverLapsing'),
  vacationCarryoverLapsed: row['vacationCarryoverLapsed'] == true,
  vacationCarryoverExpires: row.optionalDay('vacationCarryoverExpires'),
  vacationCarryover: row.decimal('vacationCarryover'),
  vacationUsed: row.decimal('vacationUsed'),
  qualifications: row
      .rows('qualifications')
      .map((q) => q.text('name'))
      .toList(),
  active: row['active'] == true,
  email: row.text('email'),
  location: row.text('location'),
  exitDate: row.optionalDay('exitDate'),
  contractEnd: row.optionalDay('contractEnd'),
  unavailableWeekdays: _intList(row['unavailableWeekdays']),
  planningNote: row.text('planningNote'),
  maxWeeklyHours: (row['maxWeeklyHours'] as num?)?.toDouble(),
  personnel: row['personnel'] is Map
      ? personnelFromJson(Json.from(row['personnel'] as Map))
      : null,
  qualificationValidUntil: {
    for (final q in row.rows('qualifications'))
      if (q.text('validUntil').isNotEmpty) q.text('name'): q.text('validUntil'),
  },
  documentReminders: [
    for (final r in row.rows('documentReminders')) documentReminderFromJson(r),
  ],
  missingProofs: [
    for (final p in row['missingProofs'] as List? ?? const []) '$p',
  ],
);

DocumentReminder documentReminderFromJson(Json row) => DocumentReminder(
  kind: row.text('kind'),
  dueOn: row.day('dueOn'),
  daysLeft: row.integer('daysLeft'),
);

EmployeeDocument employeeDocumentFromJson(Json row) => EmployeeDocument(
  id: row.text('id'),
  kind: row.text('kind'),
  checkedOn: row.day('checkedOn'),
  validUntil: row.optionalDay('validUntil'),
  dueOn: row.optionalDay('dueOn'),
  current: row['current'] == true,
  hasFile: row['hasFile'] == true,
  seenOnly: row['seenOnly'] == true,
  filename: row.text('filename'),
  sizeBytes: row.integer('sizeBytes'),
  note: row.text('note'),
);

DocumentInterval documentIntervalFromJson(Json row) => DocumentInterval(
  kind: row.text('kind'),
  months: (row['months'] as num?)?.toInt(),
  defaultMonths: (row['defaultMonths'] as num?)?.toInt(),
  custom: row['custom'] == true,
);

ClientNumberFormat clientNumberFormatFromJson(Json row) => ClientNumberFormat(
  prefix: row.text('prefix'),
  nextNumber: (row['nextNumber'] as num).toInt(),
  digits: (row['digits'] as num).toInt(),
);

Personnel personnelFromJson(Json row) {
  final emergency =
      row['emergencyContact'] as Map<String, dynamic>? ?? const {};
  final degree = (row['disabilityDegree'] as num?)?.toInt();
  return Personnel(
    birthName: row.text('birthName'),
    gender: row.text('gender'),
    maritalStatus: row.text('maritalStatus'),
    birthDate: row.optionalDay('birthDate'),
    birthPlace: row.text('birthPlace'),
    nationality: row.text('nationality'),
    street: row.text('street'),
    zip: row.text('zip'),
    city: row.text('city'),
    privatePhone: row.text('privatePhone'),
    privateEmail: row.text('privateEmail'),
    emergencyName: emergency.text('name'),
    emergencyRelation: emergency.text('relation'),
    emergencyPhone: emergency.text('phone'),
    severelyDisabled: row['severelyDisabled'] == true,
    disabilityDegree: degree,
    previouslyEmployed: row['previouslyEmployed'] == true,
    previousEmploymentUntil: row.optionalDay('previousEmploymentUntil'),
    healthInsurance: row.text('healthInsurance'),
    socialSecurityNumber: row.text('socialSecurityNumber'),
    taxId: row.text('taxId'),
    iban: row.text('iban'),
    accountHolder: row.text('accountHolder'),
    otherMinijob: row['otherMinijob'] == true,
    pensionInsuranceWaiver: row['pensionInsuranceWaiver'] == true,
  );
}

Json personnelToJson(Personnel p) => {
  'birthName': p.birthName,
  'gender': p.gender,
  'maritalStatus': p.maritalStatus,
  'birthDate': _optionalDate(p.birthDate) ?? '',
  'birthPlace': p.birthPlace,
  'nationality': p.nationality,
  'street': p.street,
  'zip': p.zip,
  'city': p.city,
  'privatePhone': p.privatePhone,
  'privateEmail': p.privateEmail,
  'emergencyContact': {
    'name': p.emergencyName,
    'relation': p.emergencyRelation,
    'phone': p.emergencyPhone,
  },
  'severelyDisabled': p.severelyDisabled,
  'disabilityDegree': p.severelyDisabled ? p.disabilityDegree : null,
  'previouslyEmployed': p.previouslyEmployed,
  'previousEmploymentUntil': p.previouslyEmployed
      ? _optionalDate(p.previousEmploymentUntil) ?? ''
      : '',
  'healthInsurance': p.healthInsurance,
  'socialSecurityNumber': p.socialSecurityNumber,
  'taxId': p.taxId,
  'iban': p.iban,
  'accountHolder': p.accountHolder,
  'otherMinijob': p.otherMinijob,
  'pensionInsuranceWaiver': p.pensionInsuranceWaiver,
};

EmployeeWage employeeWageFromJson(Json row) => EmployeeWage(
  id: row.text('id'),
  validFrom: row.day('validFrom'),
  hourlyCents: (row['hourlyCents'] as num?)?.toInt(),
  allowance45bCents: (row['allowance45bCents'] as num?)?.toInt(),
  monthlyCents: (row['monthlyCents'] as num?)?.toInt(),
);

Json employeeToJson(Employee employee) => {
  'firstName': employee.firstName,
  'lastName': employee.lastName,
  'email': employee.email,
  'employmentType': employee.employmentType,
  'honorary': employee.employmentType == 'honorary',
  'minijob': employee.employmentType == 'minijob',
  'weeklyHours': employee.weeklyHours,
  'vacationDays': employee.vacationDays,
  'vacationCarryover': employee.vacationCarryover,
  'team': employee.team,
  'location': employee.location,
  'exitDate': employee.exitDate == null ? null : apiDate(employee.exitDate!),
  'contractEnd': _optionalDate(employee.contractEnd),
  'unavailableWeekdays': [...employee.unavailableWeekdays]..sort(),
  'planningNote': employee.planningNote,
  'maxWeeklyHours': employee.maxWeeklyHours,
  'active': employee.active,
  'qualifications': [
    for (final name in employee.qualifications)
      {'name': name, 'validUntil': ?employee.qualificationValidUntil[name]},
  ],
};

ServiceType serviceTypeFromJson(Json row) => ServiceType(
  row.text('id'),
  row.text('name'),
  row.text('category'),
  row.integer('priceCents'),
  active: row['active'] == true,
  code: row.text('code'),
  unit: row.text('unit'),
  nextPriceCents: (row['nextPriceCents'] as num?)?.toInt(),
  nextValidFrom: row.optionalDay('nextValidFrom'),
  perVisit: row['billingUnit'] == 'per_visit',
  addonServiceTypeId: row['addonServiceTypeId'] as String?,
  addonServiceTypeName: row['addonServiceTypeName'] as String?,
);

/// A price change takes effect on [validFrom] (today when omitted).
Json serviceTypeToJson(ServiceType service, DateTime? validFrom) => {
  'code': service.code,
  'name': service.name,
  'category': service.category,
  'unit': service.unit,
  'priceCents': service.priceCents,
  'active': service.active,
  'billingUnit': service.perVisit ? 'per_visit' : 'minutes',
  'addonServiceTypeId': service.addonServiceTypeId,
  if (validFrom != null) 'validFrom': apiDate(validFrom),
};

Payer payerFromJson(Json row) => Payer(
  row.text('id'),
  row.text('name'),
  row.text('type'),
  row.text('ikNumber'),
  email: row.text('email'),
  phone: row.text('phone'),
  street: row.text('street'),
  zip: row.text('zip'),
  city: row.text('city'),
  active: row['active'] != false,
);

Json payerToJson(Payer payer) => {
  'name': payer.name,
  'type': payer.type,
  'ikNumber': payer.ik,
  'email': payer.email,
  'phone': payer.phone,
  'street': payer.street,
  'zip': payer.zip,
  'city': payer.city,
  'active': payer.active,
};

Assignment assignmentFromJson(Json row, {int color = 0xFF0F766E}) => Assignment(
  id: row.text('id'),
  careSlotId: row.optionalText('careSlotId'),
  clientId: row.text('clientId'),
  clientName: row.text('clientName'),
  employeeId: row.text('employeeId'),
  weekday: row.integer('weekday'),
  start: row.text('startTime'),
  end: row.text('endTime'),
  serviceTypeId: row.text('serviceTypeId'),
  serviceName: row.text('serviceName'),
  color: color,
  visitId: row.text('visitId').isEmpty ? null : row.text('visitId'),
  publishState: switch (row.text('publishState')) {
    '' => 'none',
    final state => state,
  },
  originalEmployeeId: row.text('originalEmployeeId').isEmpty
      ? null
      : row.text('originalEmployeeId'),
  replanReason: row.text('replanReason'),
  validFrom: row.text('validFrom'),
  validTo: row.text('validTo'),
  intervalWeeks: row.integer('intervalWeeks').clamp(1, 12),
  anchorWeek: row.text('anchorWeek'),
  pattern: row.text('pattern').isEmpty ? 'weekly' : row.text('pattern'),
  weekdays: [
    for (final day in row['weekdays'] as List? ?? const [])
      (day as num).toInt(),
  ],
  dailyKind: row.text('dailyKind').isEmpty ? 'every_n' : row.text('dailyKind'),
  intervalDays: row.integer('intervalDays') == 0
      ? 1
      : row.integer('intervalDays'),
  monthOrdinal: row.integer('monthOrdinal') == 0
      ? 1
      : row.integer('monthOrdinal'),
  skipHolidays: row['skipHolidays'] == true,
  notes: row.text('notes'),
  needsSubstitute: row['needsSubstitute'] == true,
  clientPhone: row.text('clientPhone'),
  teamHint: row.text('teamHint'),
  clientHasApp: row['clientHasApp'] != false,
  clientInformed: row['clientInformed'] == true,
  staffingPairId: row.optionalText('staffingPairId'),
  partnerEmployeeId: row.optionalText('partnerEmployeeId'),
  partnerName: row.text('partnerEmployeeName'),
  partnerMissing: row['partnerMissing'] == true,
);

SubstituteSuggestions substituteSuggestionsFromJson(Json row) =>
    SubstituteSuggestions(
      items: [
        for (final item in row.rows('items'))
          SubstituteSuggestion(
            employeeId: item.text('employeeId'),
            employeeName: item.text('employeeName'),
            reasons: _stringList(item['reasons']),
            warnings: _stringList(item['warnings']),
          ),
      ],
      hint: row.text('hint'),
      preselectedEmployeeId: row.optionalText('preselectedEmployeeId'),
      preselectHint: row.text('preselectHint'),
      warnings: _stringList(row['warnings']),
    );

List<String> _stringList(Object? raw) => raw is List
    ? [
        for (final value in raw)
          if (value is String) value,
      ]
    : const [];

/// The `exitPlanning` summary of a saved employee; null when absent.
ExitPlanning? exitPlanningFromJson(Object? raw) => raw is Json
    ? ExitPlanning(
        seriesEnded: raw.integer('seriesEnded'),
        visitsNeedingSubstitute: raw.integer('visitsNeedingSubstitute'),
      )
    : null;

/// The reminder the API gives a planner about drafts of the week, e.g.
/// "3 Einsätze noch im Entwurf, Frist: Donnerstag"; empty when there is none.
String planReminderFromSchedule(Json row) =>
    (row['publication'] as Json?)?.text('reminder') ?? '';

List<Assignment> assignmentsFromSchedule(Json row) {
  final colors = {
    for (final employee in row.rows('employees'))
      employee.text('id'): int.tryParse(
        employee.text('color').replaceFirst('#', 'FF'),
        radix: 16,
      ),
  };
  return row
      .rows('assignments')
      .map(
        (assignment) => assignmentFromJson(
          assignment,
          color: colors[assignment.text('employeeId')] ?? 0xFF0F766E,
        ),
      )
      .toList();
}

Json assignmentToJson(
  Assignment assignment,
  DateTime validFrom, {
  String? secondEmployeeId,
}) => {
  'clientId': assignment.clientId,
  'employeeId': assignment.employeeId,
  'secondEmployeeId': ?secondEmployeeId,
  'careSlotId': ?assignment.careSlotId,
  'serviceTypeId': assignment.serviceTypeId,
  'weekday': assignment.weekday,
  'startTime': assignment.start,
  'endTime': assignment.end,
  'validFrom': apiDate(validFrom),
  'active': true,
  'intervalWeeks': assignment.intervalWeeks,
  'anchorWeek': assignment.anchorWeek.isEmpty ? null : assignment.anchorWeek,
  ..._patternToJson(assignment.rhythm),
};

Json _patternToJson(SeriesRhythm rhythm) => {
  'pattern': rhythm.pattern,
  'weekdays': rhythm.isWeekly ? ([...rhythm.weekdays]..sort()) : null,
  'dailyKind': rhythm.isDaily ? rhythm.dailyKind : null,
  'intervalDays': rhythm.isDaily && rhythm.dailyKind == dailyEveryN
      ? rhythm.intervalDays
      : null,
  'monthOrdinal': rhythm.isMonthly ? rhythm.monthOrdinal : null,
  'skipHolidays': rhythm.skipHolidays,
};

/// The rhythm fields of a request. Requests leave them out while the rhythm
/// stays as it is, and the server keeps the stored one.
Json seriesRhythmToJson(SeriesRhythm rhythm) => {
  'intervalWeeks': rhythm.isWeekly ? rhythm.intervalWeeks : 1,
  'anchorWeek':
      rhythm.isWeekly && rhythm.intervalWeeks > 1 && rhythm.anchorWeek != null
      ? apiDate(rhythm.anchorWeek!)
      : null,
  ..._patternToJson(rhythm),
};

/// The whole series as the update endpoint expects it. [rhythm] is given when
/// the user changed it.
Json assignmentUpdateToJson(Assignment assignment, {SeriesRhythm? rhythm}) => {
  'clientId': assignment.clientId,
  'employeeId': assignment.employeeId,
  'serviceTypeId': assignment.serviceTypeId,
  'weekday': assignment.weekday,
  'startTime': assignment.start,
  'endTime': assignment.end,
  'validFrom': assignment.validFrom.isEmpty ? null : assignment.validFrom,
  'validTo': assignment.validTo.isEmpty ? null : assignment.validTo,
  'active': true,
  'notes': assignment.notes,
  if (rhythm != null) ...seriesRhythmToJson(rhythm),
};

Absence absenceFromJson(Json row) => Absence(
  id: row.text('id'),
  employeeId: row['employeeId'] as String?,
  employeeName: row.text('employeeName'),
  type: row.text('type'),
  start: row.day('startDate'),
  end: row.day('endDate'),
  days: row.decimal('days'),
  status: row.text('status'),
  note: row.text('note'),
);

VacationBalance vacationBalanceFromJson(Json row) => VacationBalance(
  entitlement: row.decimal('entitlement'),
  carryover: row.decimal('carryover'),
  approved: row.decimal('approved'),
  pending: row.decimal('pending'),
  carryoverLapsing: row.decimal('carryoverLapsing'),
  carryoverLapsed: row['carryoverLapsed'] == true,
  carryoverExpires: row.optionalDay('carryoverExpires'),
);

Map<String, String> holidaysFromJson(Json row) => {
  for (final item in row.rows('items')) item.text('date'): item.text('name'),
};

AffectedVisit affectedVisitFromJson(Json row) => AffectedVisit(
  id: row.text('id'),
  clientName: row.text('clientName'),
  serviceName: row.text('serviceName'),
  start: DateTime.parse(row.text('plannedStart')).toLocal(),
  end: DateTime.parse(row.text('plannedEnd')).toLocal(),
  employeeName: row.text('employeeName'),
);

/// The `contractEnd` summary of a saved client or a preview; null when absent.
ContractEnd? contractEndFromJson(Object? raw) => raw is Json
    ? ContractEnd(
        endDate: raw.day('endDate'),
        seriesEnded: raw.integer('seriesEnded'),
        removedVisits: raw
            .rows('removedVisits')
            .map(affectedVisitFromJson)
            .toList(),
        visitsToReview: raw
            .rows('visitsToReview')
            .map(affectedVisitFromJson)
            .toList(),
      )
    : null;

InvoiceLine _invoiceLineFromJson(Json line) => InvoiceLine(
  line.text('description'),
  line.integer('quantityMinutes'),
  line.integer('unitPriceCents'),
  serverAmountCents: line.integer('amountCents'),
  carryover: line['carryover'] == true,
  visits: (line['quantity'] as num?)?.toInt(),
);

BillablePreview billablePreviewFromJson(Json row) => BillablePreview(
  lines: row.rows('lines').map(_invoiceLineFromJson).toList(),
  visitCount: row.integer('visitCount'),
  totalCents: row.integer('totalCents'),
  unsignedVisitCount: row.integer('unsignedVisitCount'),
);

Invoice invoiceFromJson(Json row) => Invoice(
  id: row.text('id'),
  number: row.text('number').isEmpty ? '—' : row.text('number'),
  clientId: row.text('clientId'),
  clientName: row.text('clientName'),
  payerName: row.text('payerName'),
  periodStart: row.day('periodStart'),
  periodEnd: row.day('periodEnd'),
  status: row.text('status'),
  serverTotalCents: row.integer('totalCents'),
  issuedAt: row.timestamp('issuedAt'),
  serverDueDate: row.optionalDay('dueDate'),
  originalDueDate: row.optionalDay('originalDueDate'),
  dunningBlock: _dunningBlockFromJson(row['dunningBlock']),
  paidAt: row.timestamp('paidAt'),
  lines: row.rows('lines').map(_invoiceLineFromJson).toList(),
  unsignedVisitCount: row.integer('unsignedVisitCount'),
  payments: row.rows('payments').map(_paymentFromJson).toList(),
  serverPaidCents: row.integer('paidCents'),
  serverCutCents: row.integer('cutCents'),
  serverCarriedCents: row.integer('carriedCents'),
  splitInvoiceId: row.optionalText('splitInvoiceId'),
  splitInvoiceNumber: row.optionalText('splitInvoiceNumber'),
  splitFromInvoiceId: row.optionalText('splitFromInvoiceId'),
  contractBasis: _strings(row['contractBasis']),
);

DunningBlock? _dunningBlockFromJson(Object? raw) {
  if (raw is! Map) return null;
  final row = Json.from(raw);
  return DunningBlock(
    reason: row.text('reason'),
    until: row.optionalDay('until'),
    active: row['active'] != false,
  );
}

InvoicePayment _paymentFromJson(Json row) => InvoicePayment(
  id: row.text('id'),
  kind: row.text('kind'),
  date: row.day('date'),
  amountCents: row.integer('amountCents'),
  method: row.text('method'),
  reference: row.text('reference'),
  reason: row.text('reason'),
);

DatevSettings datevSettingsFromJson(Json row) => DatevSettings(
  consultantNumber: row.integer('consultantNumber'),
  clientNumber: row.integer('clientNumber'),
  revenueAccount: row.integer('revenueAccount'),
  debtorAccount: row.integer('debtorAccount'),
);

DunningItem dunningItemFromJson(Json row) => DunningItem(
  invoiceId: row.text('invoiceId'),
  number: row.text('number'),
  clientName: row.text('clientName'),
  payerName: row.text('payerName'),
  dueDate: row.day('dueDate'),
  daysOverdue: row.integer('daysOverdue'),
  totalCents: row.integer('totalCents'),
  feesCents: row.integer('feesCents'),
  level: row.integer('level'),
  nextFeeCents: row.integer('nextFeeCents'),
  lastSentAt: row.timestamp('lastSentAt'),
  publicPayer: row['publicPayer'] == true,
  block: _dunningBlockFromJson(row['dunningBlock']),
);

Visit visitFromJson(Json row) => Visit(
  id: row.text('id'),
  clientId: row.text('clientId'),
  clientName: row.text('clientName'),
  address: [
    row.text('clientStreet'),
    "${row.text('clientZip')} ${row.text('clientCity')}".trim(),
  ].where((part) => part.isNotEmpty).join(', '),
  serviceName: row.text('serviceName'),
  employeeName: row.text('employeeName'),
  start: DateTime.parse(row.text('plannedStart')).toLocal(),
  end: DateTime.parse(row.text('plannedEnd')).toLocal(),
  actualStart: row.timestamp('actualStart'),
  actualEnd: row.timestamp('actualEnd'),
  status: row.text('status'),
  signature: row['signed'] == true || row.text('signatureData').isNotEmpty,
  signatureData: row.text('signatureData'),
  notes: row.text('notes'),
  publishState: row.text('publishState').isEmpty
      ? 'published'
      : row.text('publishState'),
  statusReason: row.text('statusReason'),
  shortNotice: row['shortNotice'] == true,
  cancelledBy: row.text('cancelledBy'),
  cancelledAt: row.timestamp('cancelledAt'),
  correctionReason: row.text('correctionReason'),
  manualEntry: row['manualEntry'] == true,
  deviationComment: row.text('deviationComment'),
  publishedAt: row.timestamp('publishedAt'),
  clientPhone: row.text('clientPhone'),
  teamHint: row.text('teamHint'),
  careHints: row.text('careHints'),
  notesBy: row.text('notesBy'),
  notesAt: row.timestamp('notesAt'),
  teamHintBy: row.text('teamHintBy'),
  teamHintAt: row.timestamp('teamHintAt'),
  reviewedAt: row.timestamp('reviewedAt'),
  reviewedBy: row.text('reviewedBy'),
  clientContacts: row.rows('clientContacts').map(_contactFromJson).toList(),
  clientHasApp: row['clientHasApp'] != false,
  clientInformedAt: row.timestamp('clientInformedAt'),
  staffingPairKey: row.optionalText('staffingPairKey'),
  partnerName: _partnerName(row['partner']),
  partnerMissing: row['partnerMissing'] == true,
  intake: VisitIntake.fromJson(row),
  clientHasPhoto: row['clientHasPhoto'] == true,
  clientPhotoVersion: row.text('clientPhotoVersion'),
);

String _partnerName(Object? partner) => partner is Json
    ? '${partner.text('firstName')} ${partner.text('lastName')}'.trim()
    : '';

ContractQuestion contractQuestionFromJson(Json row) => ContractQuestion(
  employeeId: row.text('employeeId'),
  firstName: row.text('firstName'),
  lastName: row.text('lastName'),
  team: row.text('team'),
  contractEnd: row.day('contractEnd'),
  dueSince: row.day('dueSince'),
);

ContractDecision contractDecisionFromJson(Json row) => ContractDecision(
  answer: ContractAnswer.of(row.text('decision')) ?? ContractAnswer.takeOn,
  contractEnd: row.day('contractEnd'),
  newContractEnd: row.optionalDay('newContractEnd'),
  note: row.text('note'),
  decidedBy: row.text('decidedBy'),
  decidedAt: row.timestamp('decidedAt') ?? DateTime(1970),
);

Notice noticeFromJson(Json row) => Notice(
  id: row.text('id'),
  kind: row.text('kind'),
  text: row.text('text'),
  createdAt: row.timestamp('createdAt') ?? DateTime(1970),
  visitId: row.optionalText('visitId'),
  employeeId: row.optionalText('employeeId'),
  read: row.text('readAt').isNotEmpty,
);

WorkDay workDayFromJson(Json row) => WorkDay(
  id: row.text('id'),
  startedAt: row.timestamp('startedAt') ?? DateTime(1970),
  endedAt: row.timestamp('endedAt'),
  startOrt: row.text('startOrt'),
  backfilled: row['backfilled'] == true,
);

ClientAbsence clientAbsenceFromJson(Json row) => ClientAbsence(
  id: row.text('id'),
  start: row.day('startDate'),
  end: row.day('endDate'),
  reason: row.text('reason'),
);

CareLevelEntry careLevelEntryFromJson(Json row) => CareLevelEntry(
  id: row.text('id'),
  careLevel: row.integer('careLevel'),
  validFrom: row.optionalDay('validFrom'),
);

ClientAddonPrice clientAddonPriceFromJson(Json row) => ClientAddonPrice(
  id: row.text('id'),
  serviceTypeId: row.text('serviceTypeId'),
  serviceTypeName: row.text('serviceTypeName'),
  amountCents: row.integer('amountCents'),
  validFrom: row.day('validFrom'),
  validTo: row.optionalDay('validTo'),
  note: row.text('note'),
);

Json clientAddonPriceToJson({
  required String serviceTypeId,
  required int amountCents,
  required DateTime validFrom,
  DateTime? validTo,
  required String note,
}) => {
  'serviceTypeId': serviceTypeId,
  'amountCents': amountCents,
  'validFrom': apiDate(validFrom),
  'validTo': _optionalDate(validTo),
  'note': note,
};

ClientAbsenceResult clientAbsenceResultFromJson(Json row) =>
    ClientAbsenceResult(
      absence: clientAbsenceFromJson(row['absence'] as Json),
      suspended: row.integer('suspendedCount'),
      reinstated: row.integer('reinstatedCount'),
      undecided: [
        for (final v in row.rows('undecidedVisits'))
          ?v.timestamp('plannedStart'),
      ],
    );

Trip tripFromJson(Json row) => Trip(
  id: row.text('id'),
  employeeName: row.text('employeeName'),
  date: row.day('tripDate'),
  from: row.text('fromLabel'),
  to: row.text('toLabel'),
  km: row.decimal('distanceKm'),
  source: row.text('distanceSource'),
  status: row.text('status'),
  serverAmountCents: row.integer('amountCents'),
);

MileageRate mileageRateFromJson(Json row) => MileageRate(
  validFrom: row.day('validFrom'),
  rateCents: row.integer('rateCents'),
);

TenantProfile tenantProfileFromJson(Json row) => TenantProfile(
  name: row.text('name'),
  slug: row.text('slug'),
  street: row.text('street'),
  zip: row.text('zip'),
  city: row.text('city'),
  phone: row.text('phone'),
  email: row.text('email'),
  fullTimeWeeklyHours:
      (row['fullTimeWeeklyHours'] as num?)?.toDouble() ?? defaultFullTimeHours,
  vacationCarryoverCutoffMonth:
      row['vacationCarryoverCutoffMonth'] as int? ?? 3,
  vacationCarryoverCutoffDay: row['vacationCarryoverCutoffDay'] as int? ?? 31,
);

BillingDetails billingDetailsFromJson(Json row) => BillingDetails(
  taxId: row.text('taxId'),
  ikNumber: row.text('ikNumber'),
  accountHolder: row.text('accountHolder'),
  iban: row.text('iban'),
  bic: row.text('bic'),
  bankName: row.text('bankName'),
  invoiceFooter: row.text('invoiceFooter'),
  paymentTermDays: row.containsKey('paymentTermDays')
      ? row.integer('paymentTermDays')
      : 10,
  payerPaymentTermDays: row.containsKey('payerPaymentTermDays')
      ? row.integer('payerPaymentTermDays')
      : 28,
);

TripCorrection tripCorrectionFromJson(Json row) => TripCorrection(
  at: DateTime.parse(row.text('at')).toLocal(),
  userName: row.text('userName'),
  oldKm: row.decimal('oldKm'),
  newKm: row.decimal('newKm'),
  reason: row.text('reason'),
);

TravelStatement statementFromJson(Json row) => TravelStatement(
  id: row.text('id'),
  employeeId: row.text('employeeId'),
  employeeName: row.text('employeeName'),
  period: monthDe(row.day('periodStart')),
  km: row.decimal('totalKm'),
  serverAmountCents: row.integer('totalCents'),
  status: row.text('status'),
  note: row.text('note'),
  month: row.day('periodStart'),
  signatureState: row.text('signatureState'),
  signedAt: row['signedAt'] == null
      ? null
      : DateTime.parse(row.text('signedAt')).toLocal(),
);

UtilizationRow utilizationRowFromJson(Json row) => UtilizationRow(
  employeeId: row.text('employeeId'),
  name: row.text('name'),
  team: row.text('team'),
  location: row.text('location'),
  employmentType: row.text('employmentType'),
  targetHours: row.decimal('targetHours'),
  plannedHours: row.decimal('plannedHours'),
  actualHours: row.decimal('actualHours'),
  utilization: row.decimal('utilization'),
  status: row.text('status'),
);

List<String> _strings(Object? value) =>
    (value as List<dynamic>? ?? const []).cast<String>();

UtilizationReport utilizationReportFromJson(Json body) => UtilizationReport(
  rows: body.rows('items').map(utilizationRowFromJson).toList(),
  totalTarget: body.decimal('totalTarget'),
  totalPlanned: body.decimal('totalPlanned'),
  totalActual: body.decimal('totalActual'),
  average: body.decimal('average'),
  teams: _strings(body['teams']),
  locations: _strings(body['locations']),
  calculatedAt: body.timestamp('calculatedAt'),
);

WeekHours _weekHoursFromJson(Json row) => WeekHours(
  target: row.decimal('targetHours'),
  planned: row.decimal('plannedHours'),
  actual: row.decimal('actualHours'),
);

TwoWeeksReport twoWeeksReportFromJson(Json body) => TwoWeeksReport(
  weekA: (body['weekA'] as Json).day('start'),
  weekB: (body['weekB'] as Json).day('start'),
  rows: [
    for (final row in body.rows('items'))
      TwoWeeksRow(
        employeeId: row.text('employeeId'),
        name: row.text('name'),
        team: row.text('team'),
        location: row.text('location'),
        employmentType: row.text('employmentType'),
        a: _weekHoursFromJson(row['a'] as Json),
        b: _weekHoursFromJson(row['b'] as Json),
        plannedDifference: row.decimal('plannedDifference'),
        uneven: row['uneven'] == true,
      ),
  ],
  teams: _strings(body['teams']),
  locations: _strings(body['locations']),
);

BoardVisit _boardVisitFromJson(Json row) => BoardVisit(
  clientId: row.text('clientId'),
  clientName: row.text('clientName'),
  start: row.text('start'),
  end: row.text('end'),
  hours: row.decimal('hours'),
  assignmentId: row.optionalText('assignmentId'),
  visitId: row.optionalText('visitId'),
  intervalWeeks: row.integer('intervalWeeks'),
  pairedWith: row.optionalText('pairedWith'),
);

BoardDay _boardDayFromJson(Json row) => BoardDay(
  weekday: row.integer('weekday'),
  blocked: BoardBlock.parse(row['blocked'] as String?),
  visits: row.rows('visits').map(_boardVisitFromJson).toList(),
);

BoardWeek _boardWeekFromJson(Json row) => BoardWeek(
  istHours: row.decimal('istHours'),
  overMax: row['overMax'] == true,
);

BoardRow _boardRowFromJson(Json row) {
  final days = row['days'] as Json? ?? const {};
  return BoardRow(
    employeeId: row.text('employeeId'),
    name: row.text('name'),
    team: row.text('team'),
    location: row.text('location'),
    employmentType: row.text('employmentType'),
    editable: row['editable'] == true,
    weeklyHours: row.decimal('weeklyHours'),
    maxWeeklyHours: (row['maxWeeklyHours'] as num?)?.toDouble(),
    unavailableWeekdays: _intList(row['unavailableWeekdays']),
    planningNote: row.text('planningNote'),
    a: _boardWeekFromJson(row['a'] as Json),
    b: _boardWeekFromJson(row['b'] as Json),
    plusMinus: row.decimal('plusMinus'),
    level: PlusMinusLevel.parse(row['plusMinusLevel'] as String?),
    uneven: row['uneven'] == true,
    daysA: jsonRows(days['a']).map(_boardDayFromJson).toList(),
    daysB: jsonRows(days['b']).map(_boardDayFromJson).toList(),
  );
}

BoardSuggestion boardSuggestionFromJson(Json cell) => BoardSuggestion(
  employeeId: cell.text('employeeId'),
  weekA: cell['week'] == 'a',
  weekday: cell.integer('weekday'),
  rank: cell.integer('rank'),
  start: cell.text('start'),
  end: cell.text('end'),
  fits: cell['fits'] == true,
  detourKm: (cell['detourKm'] as num?)?.toDouble(),
  detourMinutes: (cell['detourMinutes'] as num?)?.toInt(),
  remainingHours: cell.decimal('remainingHours'),
  conflicts: _strings(cell['conflicts']),
  warnings: _strings(cell['warnings']),
  reasons: _strings(cell['reasons']),
);

List<BoardCard> _boardCardsFromJson(Json body) => [
  for (final card in body.rows('demand'))
    BoardCard(
      demand: openDemandFromJson(card),
      draggable: card['draggable'] == true,
    ),
];

/// The `board` of an answer of a route that changes the plan.
BoardChanges boardChangesFromJson(Json body) => BoardChanges(
  rows: body.rows('rows').map(_boardRowFromJson).toList(),
  demand: _boardCardsFromJson(body),
);

BoardReport boardReportFromJson(Json body) => BoardReport(
  weekA: (body['weekA'] as Json).day('start'),
  weekB: (body['weekB'] as Json).day('start'),
  rows: body.rows('rows').map(_boardRowFromJson).toList(),
  demand: _boardCardsFromJson(body),
  hiddenWeekendVisits: body.integer('hiddenWeekendVisits'),
  teams: _strings(body['teams']),
  locations: _strings(body['locations']),
);

UtilizationDetail utilizationDetailFromJson(Json body) => UtilizationDetail(
  visits: [
    for (final v in body.rows('visits'))
      UtilizationVisit(
        clientName: v.text('clientName'),
        serviceName: v.text('serviceName'),
        start: v.timestamp('plannedStart') ?? DateTime.now(),
        status: v.text('status'),
        plannedHours: v.decimal('plannedHours'),
        actualHours: v.decimal('actualHours'),
      ),
  ],
  absences: body.rows('absences').map(absenceFromJson).toList(),
);

DashboardSummary dashboardSummaryFromJson(Json body) => DashboardSummary(
  activeClients: body.integer('activeClients'),
  activeEmployees: body.integer('activeEmployees'),
  plannedHours: body.decimal('plannedHours'),
  actualHours: body.decimal('actualHours'),
  averageUtilization: body.decimal('averageUtilization'),
  openInvoices: body.integer('openInvoices'),
  openInvoiceCents: body.integer('openInvoiceCents'),
  pendingAbsences: body.integer('pendingAbsences'),
  absentEmployees: [
    for (final a in body.rows('absentEmployees'))
      AbsentEmployee(a.text('name'), a.text('type')),
  ],
  budgetWarnings: [
    for (final w in body.rows('budgetWarnings'))
      BudgetWarning(
        w.text('clientName'),
        w.integer('budgetCents'),
        w.integer('usedCents'),
        w.decimal('percent'),
      ),
  ],
  teams: _strings(body['teams']),
  locations: _strings(body['locations']),
  calculatedAt: body.timestamp('calculatedAt'),
);

AttachmentInfo attachmentFromJson(Json row) => AttachmentInfo(
  id: row.text('id'),
  kind: AttachmentKind.values.byName(row.text('kind')),
  filename: row.text('filename'),
  sizeBytes: row.integer('sizeBytes'),
  createdAt: row.timestamp('createdAt'),
);

ClientDocument clientDocumentFromJson(Json row) => ClientDocument(
  id: row.text('id'),
  kind: row.text('kind'),
  filename: row.text('filename'),
  sizeBytes: row.integer('sizeBytes'),
  createdAt: row.timestamp('createdAt') ?? DateTime.now(),
);

ErasurePlan erasurePlanFromJson(Json row) => ErasurePlan(
  name: row.text('name'),
  archive: row.text('mode') == 'archive',
  blockers: [for (final b in row['blockers'] as List? ?? const []) '$b'],
  careRecordsUntil: row.optionalDay('careRecordsUntil'),
  billingRecordsUntil: row.optionalDay('billingRecordsUntil'),
);

RetentionPeriods retentionFromJson(Json row) => (
  careYears:
      row['careRecordRetentionYears'] as int? ?? defaultRetention.careYears,
  billingYears:
      row['billingRecordRetentionYears'] as int? ??
      defaultRetention.billingYears,
);
