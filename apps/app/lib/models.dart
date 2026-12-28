import 'package:intl/intl.dart';

import 'care_demand_model.dart';
import 'client_intake_model.dart';
import 'employee_document_model.dart' show DocumentReminder;
import 'personnel_model.dart';
import 'series_pattern.dart';

export 'client_intake_model.dart'
    show ChoiceEntry, ChoiceKind, ClientIntake, VisitIntake;
export 'series_pattern.dart' show SeriesRhythm;

final _euro = NumberFormat.currency(
  locale: 'de_DE',
  symbol: '€',
  decimalDigits: 0,
);
final _euro2 = NumberFormat.currency(
  locale: 'de_DE',
  symbol: '€',
  decimalDigits: 2,
);
final _date = DateFormat('dd.MM.yyyy', 'de_DE');
final _dateShort = DateFormat('dd.MM.', 'de_DE');
final _day = DateFormat('dd.', 'de_DE');
final _month = DateFormat('MMMM yyyy', 'de_DE');
final _monthName = DateFormat('MMMM', 'de_DE');
final _weekday = DateFormat('EEEE', 'de_DE');
final _weekdayShort = DateFormat('EEE', 'de_DE');
final _time = DateFormat('HH:mm', 'de_DE');

String euro(int cents, {bool precise = false}) =>
    (precise ? _euro2 : _euro).format(cents / 100);
String dateDe(DateTime d) => _date.format(d);

/// Counts visits in German: "1 Einsatz", "2 Einsätze".
String einsaetze(int n) => n == 1 ? '1 Einsatz' : '$n Einsätze';

/// Counts clients in German: "1 Kunde", "2 Kunden".
String kunden(int n) => n == 1 ? '1 Kunde' : '$n Kunden';
String antworten(int n) => n == 1 ? '1 Antwort' : '$n Antworten';
String dateShort(DateTime d) => _dateShort.format(d);

/// A span of days with the year once: "01.–30.11.2026" within a month,
/// "30.11.–06.12.2026" within a year, "30.12.2026 – 05.01.2027" across years.
String dateRangeDe(DateTime start, DateTime end) {
  if (start.year != end.year) return '${dateDe(start)} – ${dateDe(end)}';
  if (start.month != end.month) {
    return '${dateShort(start)}–${dateDe(end)}';
  }
  return start.day == end.day
      ? dateDe(end)
      : '${_day.format(start)}–${dateDe(end)}';
}

String monthDe(DateTime d) => _month.format(d);

/// The month's name alone, "März".
String monthNameDe(DateTime d) => _monthName.format(d);
String weekdayDe(DateTime d) => _weekday.format(d);

/// Monday first, to index with `DateTime.weekday - 1`.
const weekdayNames = [
  'Montag',
  'Dienstag',
  'Mittwoch',
  'Donnerstag',
  'Freitag',
  'Samstag',
  'Sonntag',
];
String weekdayShort(DateTime d) => _weekdayShort.format(d);
String timeDe(DateTime d) => _time.format(d);

/// „Do., 17.12.“
String weekdayDateShort(DateTime d) => '${weekdayShort(d)}, ${dateShort(d)}';

/// The time of a chat message in a list: the clock today, „Gestern“, „Fr.,
/// 11.12.“ earlier this year, the full date before that.
String chatTimeDe(DateTime at, DateTime now) {
  bool isOn(int day) =>
      DateTime(at.year, at.month, at.day) == DateTime(now.year, now.month, day);
  if (isOn(now.day)) return timeDe(at);
  if (isOn(now.day - 1)) return 'Gestern';
  if (at.year == now.year) return weekdayDateShort(at);
  return dateDe(at);
}

String minutesDe(int minutes) => '$minutes Min.';

/// The first word of a full name, e.g. „Petra“ for „Petra Beispiel“.
String firstNameOf(String name) => name.trim().split(RegExp(r'\s+')).first;

String dateTimeDe(DateTime d) => '${dateDe(d)}, ${timeDe(d)}';

/// The ISO week number of the week that contains [day].
int isoWeekNumber(DateTime day) {
  final thursday = DateTime(day.year, day.month, day.day + 4 - day.weekday);
  return 1 + thursday.difference(DateTime(thursday.year)).inDays ~/ 7;
}

String hours(double h) => '${h.toStringAsFixed(1).replaceAll('.', ',')} h';

/// Name of the qualification the employee dialog ticks as one checkbox.
const basicQualification = 'Basisqualifikation (§ 53b oder vergleichbar)';

/// Full-time weekly hours of a tenant that never set its own.
const defaultFullTimeHours = 39.5;

/// [value] with at most two decimals and no trailing zeros, German comma.
String plainNumber(double value) {
  final text = value.toStringAsFixed(2);
  final trimmed = text.contains('.')
      ? text.replaceFirst(RegExp(r'\.?0+$'), '')
      : text;
  return trimmed.replaceAll('.', ',');
}

/// Weekly hours as stored: [percent] of [fullTime], two decimals at most.
double hoursFromPercent(double percent, double fullTime) =>
    (percent * fullTime).round() / 100;

/// The share of [fullTime] that [weekly] hours are, in percent.
double percentOfFullTime(double weekly, double fullTime) =>
    fullTime <= 0 ? 0 : weekly / fullTime * 100;

/// „20 h (50 %)“: weekly hours with their share of the full-time hours.
String weeklyHoursWithShare(double weekly, double fullTime) =>
    '${plainNumber(weekly)} h (${plainNumber(percentOfFullTime(weekly, fullTime))} %)';

/// The employment type the API derives: the flags win, otherwise the hours
/// decide between full and part time.
String employmentTypeFor({
  required bool honorary,
  required bool minijob,
  required double weeklyHours,
  required double fullTimeHours,
}) {
  if (honorary) return 'honorary';
  if (minijob) return 'minijob';
  return weeklyHours >= fullTimeHours ? 'full_time' : 'part_time';
}

/// [h] with its sign, for a difference between two hour counts.
String signedHours(double h) => '${h < 0 ? '−' : '+'}${hours(h.abs())}';
String percent(double p) => '${p.toStringAsFixed(0)} %';
String initials(String first, String last) =>
    '${first.isEmpty ? '' : first[0]}${last.isEmpty ? '' : last[0]}'
        .toUpperCase();

/// Labels of [Client.reliefKey], also the options of the client filter.
const reliefUseLabels = {
  'true': 'genutzt',
  'false': 'nicht genutzt',
  'unknown': 'nicht erfasst',
};

/// The business area Nahbar covers today; the client's one status is the status
/// in this area.
const clientArea = 'Seniorenservice';

/// Whether the position of an address is known and, if not, why.
enum PositionStatus {
  open(
    'open',
    'Position noch nicht ermittelt',
    'Die Anschrift ist unvollständig oder wurde noch nicht gesucht.',
  ),
  found('found', 'Automatisch gefunden', ''),
  manual('manual', 'Von Hand gesetzt', ''),
  notFound(
    'not_found',
    'Position nicht gefunden',
    'Die Anschrift steht nicht im Adressverzeichnis.',
  ),
  ambiguous(
    'ambiguous',
    'Position mehrdeutig',
    'Die Anschrift kommt in der Gemeinde mehrfach vor.',
  ),
  outside(
    'outside',
    'Position außerhalb von NRW',
    'Das Adressverzeichnis enthält nur Nordrhein-Westfalen.',
  );

  const PositionStatus(this.key, this.label, this.hint);

  /// The value of the API.
  final String key;
  final String label;

  /// Why the position is unknown; empty for a known one.
  final String hint;

  bool get known => this == found || this == manual;

  /// Null for a missing or unknown value.
  static PositionStatus? parse(Object? key) =>
      values.where((status) => status.key == key).firstOrNull;
}

/// Whose address a position belongs to.
enum PositionOwner {
  client(
    'klienten.bearbeiten',
    'Fahrten zu dieser Adresse bleiben unvollständig.',
  ),
  employee(
    'mitarbeitende.bearbeiten',
    'Die erste und die letzte Fahrt des Tages bleiben unvollständig.',
  ),
  tenant(
    'mandant.verwalten',
    'Die erste und die letzte Fahrt des Tages bleiben bei allen '
        'Mitarbeitenden unvollständig.',
  );

  const PositionOwner(this.permission, this.consequence);

  /// The permission to set the position by hand.
  final String permission;

  /// What an unknown position does to the trips.
  final String consequence;
}

class Client {
  Client({
    required this.id,
    required this.firstName,
    required this.lastName,
    required this.birthDate,
    required this.careLevel,
    this.careLevelSince,
    required this.street,
    required this.zip,
    required this.city,
    required this.phone,
    required this.payer,
    required this.billingMode,
    this.budgetCents,
    required this.usedCents,
    this.budget,
    required this.status,
    this.plannedHours = 0,
    this.actualHours = 0,
    this.notes = '',
    this.careHints = '',
    this.payerId,
    this.assignmentSigned = false,
    this.contacts = const [],
    this.insuranceNumber = '',
    this.identifier = '',
    this.endDate,
    this.assignmentValidFrom,
    this.assignmentValidUntil,
    this.substituteWanted = true,
    this.preferredEmployeeIds = const [],
    this.excludedEmployeeIds = const [],
    this.careDemand,
    this.careSlots = const [],
    this.reliefInUse,
    this.reliefEntitlementCents,
    this.intake = const ClientIntake(),
    this.hasPhoto = false,
    this.photoVersion = '',
    this.positionStatus,
  });

  /// Null in the offline demo.
  PositionStatus? positionStatus;

  final String id;
  final String firstName;
  final String lastName;
  final DateTime birthDate;
  final int careLevel;

  /// First day of the care level; null while not recorded.
  final DateTime? careLevelSince;
  final String street;
  final String zip;
  final String city;
  final String phone;
  final String payer;
  final String billingMode;

  /// The client's own monthly Entlastungsbetrag; null follows the tenant's
  /// and the legal amount.
  final int? budgetCents;

  /// Completed visits that are not billed yet.
  final int usedCents;

  /// This year's budget account from the API; null in the offline demo.
  final BudgetSummary? budget;
  final String status;
  final double plannedHours;
  final double actualHours;
  final String notes;
  final String careHints;

  /// The answers of the Erstgespräch; empty for logins that may not read them.
  final ClientIntake intake;

  /// Whether a photo is stored, and its version for the image cache; both stay
  /// empty for a client's own login, which gets no photo.
  final bool hasPhoto;
  final String photoVersion;

  /// Whether the client uses the Entlastungsbetrag for this service; null
  /// while it is not recorded.
  final bool? reliefInUse;

  /// The monthly Entlastungsbetrag the API reports; null in the offline demo.
  final int? reliefEntitlementCents;

  /// The monthly entitlement, 0 without a care level.
  int get reliefEntitlement =>
      reliefEntitlementCents ?? (careLevel > 0 ? account.monthlyRateCents : 0);

  /// Filter key of the client list: `true`, `false` or `unknown`.
  String get reliefKey => reliefInUse == null ? 'unknown' : '$reliefInUse';

  /// "genutzt", "nicht genutzt" or "nicht erfasst".
  String get reliefUseLabel => reliefUseLabels[reliefKey]!;

  /// The client page line: "Anspruch 131,00 €/Monat, genutzt" or "kein Anspruch".
  String get reliefLabel => reliefEntitlement == 0
      ? 'kein Anspruch'
      : 'Anspruch ${euro(reliefEntitlement, precise: true)}/Monat, $reliefUseLabel';

  String get name => '$firstName $lastName';
  BudgetSummary get account =>
      budget ??
      BudgetSummary.estimate(budgetCents ?? demoMonthlyCents, DateTime.now());

  /// Share of the available Entlastungsbetrag that unbilled visits take.
  double get usedPercent => usagePercent(usedCents, account.availableCents);

  /// [usedPercent] for warnings, colours and the status; at least 100 when
  /// some visits exceed what was released in their service month.
  double get budgetPercent =>
      account.overdrawnCents > 0 && usedPercent < 100 ? 100 : usedPercent;

  int get remainingCents => account.availableCents - usedCents;

  String get budgetLabel => budgetUsageLabel(budgetPercent);
  final String? payerId;
  final bool assignmentSigned;
  final List<ClientContact> contacts;

  /// Krankenversichertennummer; empty for self-payers.
  final String insuranceNumber;

  /// The office's own free text for the client („Kennung“).
  final String identifier;

  /// Last day of the care contract (Vertragsende); null while it runs on.
  final DateTime? endDate;

  /// Period the Abtretungserklärung covers; null is open on that side.
  final DateTime? assignmentValidFrom;
  final DateTime? assignmentValidUntil;

  /// Whether the client wants a substitute at all; the API hides all three
  /// wishes from a login that may not edit clients.
  final bool substituteWanted;
  final List<String> preferredEmployeeIds;
  final List<String> excludedEmployeeIds;

  /// How often and how long the client is cared for; null while neither is
  /// recorded.
  final CareDemand? careDemand;

  /// The Einsätze of the care demand, in order; empty while none is recorded.
  /// [careDemand] is the demand of the first one.
  final List<CareSlot> careSlots;

  /// The slots to show: the stored ones, or one without label, time and
  /// carer made from [careDemand] for a client that has only that.
  List<CareSlot> get slots => careSlots.isNotEmpty
      ? careSlots
      : [if (careDemand != null) CareSlot(id: 'slot1', demand: careDemand!)];

  /// This client with another care demand: it becomes the only Einsatz, with
  /// the label, time and carer the first one had.
  Client withCareDemand(CareDemand? demand) {
    final first = careSlots.firstOrNull;
    return _copy(
      careDemand: demand,
      careSlots: demand == null
          ? const []
          : [
              if (first != null)
                first.copyWith(demand: demand)
              else
                CareSlot(id: 'slot1', demand: demand),
              ...careSlots.skip(1),
            ],
      hasPhoto: hasPhoto,
      photoVersion: photoVersion,
    );
  }

  /// This client with other Einsätze; [careDemand] follows the first one.
  Client withCareSlots(List<CareSlot> slots) => _copy(
    careDemand: slots.isEmpty || slots.first.demand.isEmpty
        ? null
        : slots.first.demand,
    careSlots: slots,
    hasPhoto: hasPhoto,
    photoVersion: photoVersion,
  );

  /// This client after its photo was stored or removed.
  Client withPhoto({required bool hasPhoto, required String photoVersion}) =>
      _copy(
        careDemand: careDemand,
        careSlots: careSlots,
        hasPhoto: hasPhoto,
        photoVersion: photoVersion,
      );

  Client _copy({
    required CareDemand? careDemand,
    required List<CareSlot> careSlots,
    required bool hasPhoto,
    required String photoVersion,
  }) => Client(
    id: id,
    firstName: firstName,
    lastName: lastName,
    birthDate: birthDate,
    careLevel: careLevel,
    careLevelSince: careLevelSince,
    street: street,
    zip: zip,
    city: city,
    phone: phone,
    payer: payer,
    billingMode: billingMode,
    budgetCents: budgetCents,
    usedCents: usedCents,
    budget: budget,
    status: status,
    plannedHours: plannedHours,
    actualHours: actualHours,
    notes: notes,
    careHints: careHints,
    payerId: payerId,
    assignmentSigned: assignmentSigned,
    contacts: contacts,
    insuranceNumber: insuranceNumber,
    identifier: identifier,
    endDate: endDate,
    assignmentValidFrom: assignmentValidFrom,
    assignmentValidUntil: assignmentValidUntil,
    substituteWanted: substituteWanted,
    preferredEmployeeIds: preferredEmployeeIds,
    excludedEmployeeIds: excludedEmployeeIds,
    careDemand: careDemand,
    careSlots: careSlots,
    reliefInUse: reliefInUse,
    reliefEntitlementCents: reliefEntitlementCents,
    intake: intake,
    hasPhoto: hasPhoto,
    photoVersion: photoVersion,
    positionStatus: positionStatus,
  );

  String get address => '$street, $zip $city';

  /// Pflegegrad 1 keeps the Entlastungsbetrag from 2027 on only when it was
  /// held before, so its first day must be recorded.
  bool get lacksCareLevelSince => careLevel == 1 && careLevelSince == null;

  /// „Pflegegrad 1 seit 01.09.2026“
  String get careLevelLabel => [
    'Pflegegrad $careLevel',
    if (careLevelSince case final day?) 'seit ${dateDe(day)}',
  ].join(' ');

  String get statusLabel => switch (status) {
    'active' => 'Aktiv',
    'paused' => 'Pausiert',
    _ => 'Beendet',
  };

  int get age {
    final now = DateTime.now();
    var years = now.year - birthDate.year;
    if (now.month < birthDate.month ||
        (now.month == birthDate.month && now.day < birthDate.day)) {
      years--;
    }
    return years;
  }
}

class ClientContact {
  const ClientContact({
    required this.name,
    required this.relation,
    required this.phone,
    required this.email,
    required this.authorized,
    this.street = '',
    this.zip = '',
    this.city = '',
  });

  final String name;
  final String relation;
  final String phone;
  final String email;
  final String street;
  final String zip;
  final String city;
  final bool authorized;

  /// The postal address on one line, empty when none is recorded.
  String get address =>
      [street, '$zip $city'.trim()].where((part) => part.isNotEmpty).join(', ');
}

/// One entry of an employee's wage history, amounts in cents.
class EmployeeWage {
  const EmployeeWage({
    this.id = '',
    required this.validFrom,
    this.hourlyCents,
    this.allowance45bCents,
    this.monthlyCents,
  });

  final String id;
  final DateTime validFrom;

  /// The base wage per hour; the § 45b allowance comes on top of it.
  final int? hourlyCents;
  final int? allowance45bCents;
  final int? monthlyCents;

  /// Base wage plus allowance per hour; null without an hourly wage.
  int? get totalHourlyCents =>
      hourlyCents == null ? null : hourlyCents! + (allowance45bCents ?? 0);

  /// "15,00 €/Std. seit 01.01.2027", "14,50 € + 0,50 € Zulage § 45b =
  /// 15,00 €/Std. seit 01.02.2025" or "556,00 €/Monat seit 01.01.2027".
  String get label {
    final parts = [
      if (hourlyCents != null)
        allowance45bCents == null
            ? '${euro(hourlyCents!, precise: true)}/Std.'
            : '${euro(hourlyCents!, precise: true)} + '
                  '${euro(allowance45bCents!, precise: true)} Zulage § 45b = '
                  '${euro(totalHourlyCents!, precise: true)}/Std.',
      if (monthlyCents != null) '${euro(monthlyCents!, precise: true)}/Monat',
    ];
    return '${parts.join(' · ')} seit ${dateDe(validFrom)}';
  }
}

const planningNoteMaxLength = 80;

/// What the form and the API say when the maximum is below the weekly hours.
const maxBelowWeeklyHoursMessage =
    'Höchststunden dürfen nicht unter den Wochenstunden liegen';

class Employee {
  Employee({
    required this.id,
    required this.firstName,
    required this.lastName,
    required this.team,
    required this.employmentType,
    required this.weeklyHours,
    required this.targetHours,
    required this.plannedHours,
    required this.actualHours,
    required this.vacationDays,
    required this.vacationUsed,
    required this.qualifications,
    this.active = true,
    this.vacationCarryover = 0,
    double? vacationEntitlement,
    this.vacationCarryoverLapsing = 0,
    this.vacationCarryoverLapsed = false,
    this.vacationCarryoverExpires,
    this.email = '',
    this.location = '',
    this.qualificationValidUntil = const {},
    this.vacationPending = 0,
    this.exitDate,
    this.contractEnd,
    this.unavailableWeekdays = const [],
    this.planningNote = '',
    this.maxWeeklyHours,
    this.personnel,
    this.documentReminders = const [],
    this.missingProofs = const [],
    this.positionStatus,
  }) : _vacationEntitlement = vacationEntitlement;

  final String email;

  /// Null in the offline demo.
  PositionStatus? positionStatus;

  /// The personnel record; null for callers without `personalakte.lesen`.
  Personnel? personnel;

  /// Documents that come up for resubmission within 60 days or are overdue,
  /// soonest first. Everyone who sees the employee gets them.
  final List<DocumentReminder> documentReminders;

  /// Proof kinds the employee's flags call for and no document covers.
  final List<String> missingProofs;

  /// End of a fixed-term contract; null for an open-ended one. Unlike
  /// [exitDate] it does not stop planning.
  final DateTime? contractEnd;

  /// Weekdays (1 = Monday to 7 = Sunday) on which the carer cannot be planned.
  final List<int> unavailableWeekdays;

  /// A short note for the planner such as „ganzer Tag“; at most
  /// [planningNoteMaxLength] characters.
  final String planningNote;

  /// Most hours per week the carer may be planned for; null for no limit.
  final double? maxWeeklyHours;

  /// Whether the contract ends within the next [days] days of [today].
  bool contractEndsSoon(DateTime today, {int days = 30}) {
    final end = contractEnd;
    if (end == null) return false;
    final from = DateTime(today.year, today.month, today.day);
    return !end.isBefore(from) &&
        !end.isAfter(DateTime(from.year, from.month, from.day + days));
  }

  /// The qualifications that run out within [days] days of [today], or have
  /// run out already, soonest first.
  List<ExpiringQualification> expiringQualifications(
    DateTime today, {
    int days = 60,
  }) {
    final from = DateTime(today.year, today.month, today.day);
    final limit = DateTime(from.year, from.month, from.day + days);
    return [
      for (final entry in qualificationValidUntil.entries)
        if (DateTime.tryParse(entry.value) case final until?
            when !until.isAfter(limit))
          ExpiringQualification(
            entry.key,
            until,
            DateTime.utc(
              until.year,
              until.month,
              until.day,
            ).difference(DateTime.utc(from.year, from.month, from.day)).inDays,
          ),
    ]..sort((a, b) => a.daysLeft.compareTo(b.daysLeft));
  }

  /// Last working day of an employee who leaves; null when no exit is planned.
  final DateTime? exitDate;

  /// Whether the employee is still employed on [day] or later.
  bool employedFrom(DateTime day) {
    final exit = exitDate;
    return exit == null ||
        !exit.isBefore(DateTime(day.year, day.month, day.day));
  }

  final String location;

  /// Expiry date (`yyyy-MM-dd`) per qualification name, as stored on the server.
  final Map<String, String> qualificationValidUntil;

  final String id;
  final String firstName;
  final String lastName;
  final String team;
  final String employmentType;
  final double weeklyHours;
  final double targetHours;
  final double plannedHours;
  final double actualHours;
  double vacationDays;
  double vacationUsed;
  final List<String> qualifications;
  final bool active;

  String get name => '$firstName $lastName';
  double get utilization =>
      targetHours == 0 ? 0 : actualHours / targetHours * 100;
  double get planPercent =>
      targetHours == 0 ? 0 : plannedHours / targetHours * 100;
  double vacationCarryover;
  double? _vacationEntitlement;

  /// The days the employee is entitled to in the year shown: [vacationDays],
  /// the contractual days per year, prorated by the API for an entry or exit
  /// during the year. Until the API says otherwise it is [vacationDays].
  double get vacationEntitlement => _vacationEntitlement ?? vacationDays;

  /// The carried-over days not taken or reserved by the cutoff, which is
  /// [vacationCarryoverExpires]. Once [vacationCarryoverLapsed] they are gone.
  double vacationCarryoverLapsing;
  bool vacationCarryoverLapsed;
  DateTime? vacationCarryoverExpires;

  /// Days of open requests; they reserve vacation without reducing the balance.
  double vacationPending;
  double get vacationRemaining =>
      vacationEntitlement +
      vacationCarryover -
      vacationUsed -
      (vacationCarryoverLapsed ? vacationCarryoverLapsing : 0);

  void applyBalance(VacationBalance balance) {
    _vacationEntitlement = balance.entitlement;
    vacationCarryover = balance.carryover;
    vacationUsed = balance.approved;
    vacationPending = balance.pending;
    vacationCarryoverLapsing = balance.carryoverLapsing;
    vacationCarryoverLapsed = balance.carryoverLapsed;
    vacationCarryoverExpires = balance.carryoverExpires;
  }

  String get employmentLabel => switch (employmentType) {
    'full_time' => 'Vollzeit',
    'part_time' => 'Teilzeit',
    'minijob' => 'Minijob',
    'honorary' => 'Ehrenamt',
    _ => employmentType,
  };
}

/// One employee's vacation figures for a calendar year, as the API computes them.
class VacationBalance {
  const VacationBalance({
    required this.entitlement,
    required this.carryover,
    required this.approved,
    required this.pending,
    this.carryoverLapsing = 0,
    this.carryoverLapsed = false,
    this.carryoverExpires,
  });

  final double entitlement;
  final double carryover;
  final double approved;
  final double pending;

  /// Carried-over days neither taken nor reserved by the cutoff, which is
  /// [carryoverExpires]; they no longer count once [carryoverLapsed].
  final double carryoverLapsing;
  final bool carryoverLapsed;
  final DateTime? carryoverExpires;
}

class ServiceType {
  ServiceType(
    this.id,
    this.name,
    this.category,
    this.priceCents, {
    this.active = true,
    this.code = '',
    this.unit = 'hour',
    this.nextPriceCents,
    this.nextValidFrom,
    this.perVisit = false,
    this.addonServiceTypeId,
    this.addonServiceTypeName,
  });
  final String id;
  final String name;
  final String category;
  final int priceCents;
  final bool active;
  final String code;
  final String unit;

  /// Billed as a flat amount per visit instead of by time.
  final bool perVisit;

  /// The flat service every billed visit of this service adds, if any.
  final String? addonServiceTypeId;
  final String? addonServiceTypeName;

  /// Scheduled price change, if one is already recorded.
  final int? nextPriceCents;
  final DateTime? nextValidFrom;

  static const categories = {
    'einzelbetreuung': 'Einzelbetreuung',
    'gruppenbetreuung': 'Gruppenbetreuung',
    'hauswirtschaft': 'Hauswirtschaft',
    'begleitung': 'Begleitung',
    'entlastung': 'Entlastung Angehöriger',
    'individuelle_hilfe': 'Individuelle Hilfe',
    'verhinderungspflege': 'Verhinderungspflege',
  };

  String get categoryLabel => categories[category] ?? category;

  ServiceType deactivated() => ServiceType(
    id,
    name,
    category,
    priceCents,
    active: false,
    code: code,
    unit: unit,
    nextPriceCents: nextPriceCents,
    nextValidFrom: nextValidFrom,
    perVisit: perVisit,
    addonServiceTypeId: addonServiceTypeId,
    addonServiceTypeName: addonServiceTypeName,
  );
}

class Payer {
  Payer(
    this.id,
    this.name,
    this.type,
    this.ik, {
    this.email = '',
    this.phone = '',
    this.street = '',
    this.zip = '',
    this.city = '',
    this.active = true,
  });
  final String id;
  final String name;
  final String type;
  final String ik;
  final String email;
  final String phone;
  final String street;
  final String zip;
  final String city;
  final bool active;

  static const types = {
    'pflegekasse': 'Pflegekasse',
    'private_insurance': 'Private Pflegeversicherung',
    'social_welfare': 'Sozialamt',
    'municipality': 'Kommune',
    'self_payer': 'Selbstzahler',
    'other': 'Sonstiger',
  };
  String get typeLabel => types[type] ?? 'Sonstiger';

  Payer deactivated() => _copy(active: false);
  Payer withId(String id) => _copy(id: id);

  Payer _copy({String? id, bool? active}) => Payer(
    id ?? this.id,
    name,
    type,
    ik,
    email: email,
    phone: phone,
    street: street,
    zip: zip,
    city: city,
    active: active ?? this.active,
  );
}

class Assignment {
  Assignment({
    required this.id,
    required this.clientName,
    required this.employeeId,
    required this.weekday,
    required this.start,
    required this.end,
    required this.serviceName,
    required this.color,
    this.clientId,
    this.serviceTypeId,
    this.visitId,
    this.publishState = 'draft',
    this.teamHint = '',
    this.replanReason = '',
    this.originalEmployeeId,
    this.validFrom = '',
    this.validTo = '',
    this.intervalWeeks = 1,
    this.anchorWeek = '',
    this.pattern = 'weekly',
    this.weekdays = const [],
    this.dailyKind = 'every_n',
    this.intervalDays = 1,
    this.monthOrdinal = 1,
    this.skipHolidays = false,
    this.notes = '',
    this.needsSubstitute = false,
    this.clientPhone = '',
    this.clientHasApp = true,
    this.clientInformed = false,
    this.staffingPairId,
    this.partnerEmployeeId,
    this.partnerName = '',
    this.partnerMissing = false,
    this.careSlotId,
  });
  final String id;
  final String clientName;
  String employeeId;

  /// The Einsatz of the client's care demand this series was planned for;
  /// null while it belongs to none by assignment.
  final String? careSlotId;

  /// Shared by the two series of a double staffing.
  final String? staffingPairId;

  /// The other carer of a double staffing; null while the seat is open.
  final String? partnerEmployeeId;
  final String partnerName;

  /// A running double staffing whose second seat is open.
  final bool partnerMissing;

  bool get doubleStaffed => staffingPairId != null;

  /// First name of the other carer, for the chip „2 Kräfte · Sandra“.
  String get partnerFirstName => partnerName.split(' ').first;
  final int weekday;
  final String start;
  final String end;
  final String serviceName;
  final int color;
  final String? clientId;
  final String? serviceTypeId;

  /// Validity of the series (`yyyy-MM-dd`, [validTo] empty while open-ended).
  final String validFrom;
  final String validTo;

  /// 1 for a weekly series, 2 for one that runs every second week, counted
  /// from the Monday [anchorWeek] (`yyyy-MM-dd`, empty when weekly).
  final int intervalWeeks;
  final String anchorWeek;

  /// Which days the series runs on, see [SeriesRhythm]. [weekdays] is empty for
  /// series saved before patterns existed; they run on [weekday] only.
  final String pattern;
  final List<int> weekdays;
  final String dailyKind;
  final int intervalDays;
  final int monthOrdinal;
  final bool skipHolidays;
  final String notes;

  bool get fortnightly => intervalWeeks == 2;

  SeriesRhythm get rhythm => SeriesRhythm(
    intervalWeeks,
    DateTime.tryParse(anchorWeek),
    pattern: pattern,
    weekdays: weekdays.isEmpty ? [weekday] : weekdays,
    dailyKind: dailyKind,
    intervalDays: intervalDays,
    monthOrdinal: monthOrdinal,
    monthWeekday: weekday,
    skipHolidays: skipHolidays,
  );

  /// The visit this series produces in the loaded week (live mode only).
  final String? visitId;

  /// 'draft', 'published', 'changed' (edited since the last publish) or 'none'
  /// when no visit exists yet for the loaded week.
  String publishState;
  String teamHint;

  /// 'holiday' for a visit on a holiday its series skips: unplanned until the
  /// office resolves it, empty while the visit is binding.
  final String replanReason;

  /// An unplanned visit: not published, not counted, waiting for a decision.
  bool get unplanned => replanReason.isNotEmpty;

  /// Set while a substitute covers for the employee in [originalEmployeeId].
  String? originalEmployeeId;

  /// The visit falls on a day after its employee's exit and nobody covers it.
  bool needsSubstitute;

  /// The client's phone and whether their app login receives notices.
  final String clientPhone;
  bool clientHasApp;

  /// The office already marked a client without app access as informed.
  bool clientInformed;

  /// A covered visit whose client has no app login still needs a phone call.
  bool get clientNeedsCall =>
      !clientHasApp && !clientInformed && originalEmployeeId != null;

  bool get needsPublishing =>
      publishState == 'draft' || publishState == 'changed';

  /// Rows from older data carry no client id, only the name.
  bool belongsTo(Client client) =>
      clientId == null ? clientName == client.name : clientId == client.id;

  /// This series as one of a double staffing with [partnerId]. The copy keeps
  /// the id, so it replaces the series in the demo plan.
  Assignment pairedWith(
    String pairId,
    String partnerId,
    String partnerName, {
    String? id,
  }) => Assignment(
    id: id ?? this.id,
    clientName: clientName,
    employeeId: employeeId,
    weekday: weekday,
    start: start,
    end: end,
    serviceName: serviceName,
    color: color,
    clientId: clientId,
    serviceTypeId: serviceTypeId,
    visitId: visitId,
    publishState: publishState,
    teamHint: teamHint,
    replanReason: replanReason,
    originalEmployeeId: originalEmployeeId,
    validFrom: validFrom,
    validTo: validTo,
    intervalWeeks: intervalWeeks,
    anchorWeek: anchorWeek,
    pattern: pattern,
    weekdays: weekdays,
    dailyKind: dailyKind,
    intervalDays: intervalDays,
    monthOrdinal: monthOrdinal,
    skipHolidays: skipHolidays,
    notes: notes,
    needsSubstitute: needsSubstitute,
    clientPhone: clientPhone,
    clientHasApp: clientHasApp,
    clientInformed: clientInformed,
    staffingPairId: pairId,
    partnerEmployeeId: partnerId,
    partnerName: partnerName,
  );

  /// The same slot on another day, time or employee.
  Assignment movedTo({
    required int weekday,
    required String start,
    required String end,
    required String employeeId,
  }) => Assignment(
    id: id,
    clientName: clientName,
    employeeId: employeeId,
    weekday: weekday,
    start: start,
    end: end,
    serviceName: serviceName,
    color: color,
    clientId: clientId,
    serviceTypeId: serviceTypeId,
    visitId: visitId,
    publishState: publishState,
    teamHint: teamHint,
    replanReason: replanReason,
    originalEmployeeId: originalEmployeeId,
    validFrom: validFrom,
    validTo: validTo,
    intervalWeeks: intervalWeeks,
    anchorWeek: anchorWeek,
    pattern: pattern,
    weekdays: weekdays,
    dailyKind: dailyKind,
    intervalDays: intervalDays,
    monthOrdinal: monthOrdinal,
    skipHolidays: skipHolidays,
    notes: notes,
    needsSubstitute: needsSubstitute,
    clientPhone: clientPhone,
    clientHasApp: clientHasApp,
    clientInformed: clientInformed,
    staffingPairId: staffingPairId,
    partnerEmployeeId: partnerEmployeeId,
    partnerName: partnerName,
    partnerMissing: partnerMissing,
  );
}

/// What saving an exit date did to the employee's existing planning.
class ExitPlanning {
  const ExitPlanning({
    required this.seriesEnded,
    required this.visitsNeedingSubstitute,
  });
  final int seriesEnded;
  final int visitsNeedingSubstitute;

  /// A German summary for the planner; null when nothing changed.
  String? get message {
    final lines = [
      if (visitsNeedingSubstitute == 1)
        '1 Einsatz nach dem Austritt braucht eine Vertretung.'
      else if (visitsNeedingSubstitute > 1)
        '$visitsNeedingSubstitute Einsätze nach dem Austritt brauchen eine Vertretung.',
      if (seriesEnded == 1)
        '1 Serie endet am Austrittstag.'
      else if (seriesEnded > 1)
        '$seriesEnded Serien enden am Austrittstag.',
    ];
    return lines.isEmpty ? null : lines.join('\n');
  }
}

class Visit {
  Visit({
    required this.id,
    required this.clientName,
    required this.address,
    required this.serviceName,
    required this.employeeName,
    required this.start,
    required this.end,
    this.status = 'planned',
    this.signature = false,
    this.signatureData = '',
    this.notes = '',
    this.clientId,
    this.actualStart,
    this.actualEnd,
    this.publishState = 'published',
    this.statusReason = '',
    this.shortNotice = false,
    this.cancelledBy = '',
    this.cancelledAt,
    this.correctionReason = '',
    this.manualEntry = false,
    this.deviationComment = '',
    this.publishedAt,
    this.clientPhone = '',
    this.careHints = '',
    this.teamHint = '',
    this.notesBy = '',
    this.notesAt,
    this.teamHintBy = '',
    this.teamHintAt,
    this.reviewedAt,
    this.reviewedBy = '',
    this.clientContacts = const [],
    this.clientHasApp = true,
    this.clientInformedAt,
    this.staffingPairKey,
    this.partnerName = '',
    this.partnerMissing = false,
    this.intake = const VisitIntake(),
    this.clientHasPhoto = false,
    this.clientPhotoVersion = '',
  });
  final String publishState;

  /// Whether the client's photo is shown on the visit card, and its version for
  /// the image cache; the API sets both only for an own published visit.
  final bool clientHasPhoto;
  final String clientPhotoVersion;

  /// Who wrote the carer's Besonderheit ([notes]) and when, and who wrote the
  /// office's ([teamHint]) and when; empty while the text is.
  final String notesBy;
  final DateTime? notesAt;
  final String teamHintBy;
  final DateTime? teamHintAt;

  /// When and by whom the day review released the visit; the carer's
  /// Besonderheit is locked from then on.
  final DateTime? reviewedAt;
  final String reviewedBy;

  /// Wegbeschreibung, Aufgaben, Absprachen und Besonderheiten of the client;
  /// only an own published visit carries them.
  final VisitIntake intake;

  /// Shared by the visits of a double staffing, one per carer.
  final String? staffingPairKey;

  /// Full name of the other carer of a double staffing; empty while the seat is open.
  final String partnerName;

  /// A visit of a double staffing whose second seat is open.
  final bool partnerMissing;

  bool get doubleStaffed => staffingPairKey != null;

  /// „mit Sandra Koch“, or „2. Kraft fehlt“ while the second seat is open;
  /// empty for a visit one carer serves alone.
  String get partnerNote => partnerMissing
      ? '2. Kraft fehlt'
      : partnerName.isEmpty
      ? ''
      : 'mit $partnerName';

  /// When the visit was last published; null for a draft or in the demo.
  final DateTime? publishedAt;

  /// Planned length in minutes.
  int get minutes => end.difference(start).inMinutes;

  /// What an outage of this visit bills: the planned length in started
  /// quarter hours, as the API rounds it.
  int get outageMinutes => (minutes + 14) ~/ 15 * 15;

  /// Why the office cancelled the visit or marked it as not held.
  final String statusReason;

  /// The client cancelled on the day of the visit, so it counts as an outage.
  final bool shortNotice;

  /// Who cancelled the visit: `client`, `service`, or `absence` when a planned
  /// absence of the client suspended it; empty for any other status.
  final String cancelledBy;

  /// When the cancellation reached the service.
  final DateTime? cancelledAt;

  /// A planned absence of the client suspended the visit.
  bool get suspended => status == 'cancelled' && cancelledBy == 'absence';

  /// Why the office set the actual times; empty when staff checked out.
  final String correctionReason;

  /// The office added the visit after the fact.
  final bool manualEntry;

  /// Why the visit ran more than 30 minutes over or under its plan.
  final String deviationComment;

  /// The client's phone and whether their app login can receive a notice.
  final String clientPhone;
  final String careHints;
  final String teamHint;
  final List<ClientContact> clientContacts;
  final bool clientHasApp;

  /// When the office marked a client without app access as informed.
  final DateTime? clientInformedAt;

  bool get clientNeedsCall => !clientHasApp && clientInformedAt == null;
  final String id;
  final String? clientId;

  /// Demo visits carry no client id, only the name.
  bool belongsTo(Client client) =>
      clientId == null ? clientName == client.name : clientId == client.id;

  final DateTime? actualStart;
  final DateTime? actualEnd;
  final String clientName;
  final String address;
  final String serviceName;
  final String employeeName;
  final DateTime start;
  final DateTime end;
  String status;
  bool signature;

  /// The PNG data URL the client signed at check-out, empty when unsigned.
  String signatureData;
  String notes;

  Visit copyWith({
    String? status,
    bool? signature,
    String? signatureData,
    String? notes,
    DateTime? actualStart,
    DateTime? actualEnd,
    String? statusReason,
    bool? shortNotice,
    String? cancelledBy,
    DateTime? cancelledAt,
    String? correctionReason,
    String? deviationComment,
    DateTime? notesAt,
    String? notesBy,
  }) => Visit(
    id: id,
    clientName: clientName,
    address: address,
    serviceName: serviceName,
    employeeName: employeeName,
    start: start,
    end: end,
    status: status ?? this.status,
    signature: signature ?? this.signature,
    signatureData: signatureData ?? this.signatureData,
    notes: notes ?? this.notes,
    clientId: clientId,
    actualStart: actualStart ?? this.actualStart,
    actualEnd: actualEnd ?? this.actualEnd,
    publishState: publishState,
    statusReason: statusReason ?? this.statusReason,
    shortNotice: shortNotice ?? this.shortNotice,
    cancelledBy: cancelledBy ?? this.cancelledBy,
    cancelledAt: cancelledAt ?? this.cancelledAt,
    correctionReason: correctionReason ?? this.correctionReason,
    manualEntry: manualEntry,
    deviationComment: deviationComment ?? this.deviationComment,
    publishedAt: publishedAt,
    clientPhone: clientPhone,
    clientHasApp: clientHasApp,
    clientInformedAt: clientInformedAt,
    careHints: careHints,
    teamHint: teamHint,
    notesBy: notesBy ?? this.notesBy,
    notesAt: notesAt ?? this.notesAt,
    teamHintBy: teamHintBy,
    teamHintAt: teamHintAt,
    reviewedAt: reviewedAt,
    reviewedBy: reviewedBy,
    clientContacts: clientContacts,
    staffingPairKey: staffingPairKey,
    partnerName: partnerName,
    partnerMissing: partnerMissing,
    intake: intake,
    clientHasPhoto: clientHasPhoto,
    clientPhotoVersion: clientPhotoVersion,
  );
}

/// One possible substitute for a visit, ranked by the API.
class SubstituteSuggestion {
  const SubstituteSuggestion({
    required this.employeeId,
    required this.employeeName,
    this.reasons = const [],
    this.warnings = const [],
  });

  final String employeeId;
  final String employeeName;
  final List<String> reasons;
  final List<String> warnings;
}

/// The ranked substitutes and the hint that explains an empty list.
class SubstituteSuggestions {
  const SubstituteSuggestions({
    required this.items,
    this.hint = '',
    this.preselectedEmployeeId,
    this.preselectHint = '',
    this.warnings = const [],
  });
  final List<SubstituteSuggestion> items;
  final String hint;

  /// The regular carer of an Einsatz, when free; null otherwise.
  final String? preselectedEmployeeId;

  /// Why the regular carer is not preselected ("… ist um 08:00 schon eingeplant").
  final String preselectHint;
  final List<String> warnings;
  bool get noWishes => hint == 'Kunde wünscht keine Vertretung';
}

String absenceTypeLabel(String type) => switch (type) {
  'vacation' => 'Urlaub',
  'sick' => 'Krankmeldung',
  _ => 'Sonstige Abwesenheit',
};

class Absence {
  Absence({
    required this.id,
    this.employeeId,
    required this.employeeName,
    required this.type,
    required this.start,
    required this.end,
    required this.days,
    required this.status,
    this.note = '',
  });
  final String id;
  final String? employeeId;
  final String employeeName;
  final String type;
  final DateTime start;
  final DateTime end;
  final double days;
  String status;
  final String note;

  /// Demo absences carry no employee id, only the name.
  bool isOf(Employee employee) => employeeId == null
      ? employeeName == employee.name
      : employeeId == employee.id;

  String get typeLabel => absenceTypeLabel(type);

  String get statusLabel => switch (status) {
    'approved' => 'Genehmigt',
    'requested' => 'Offen',
    'cancelled' => 'Storniert',
    _ => 'Abgelehnt',
  };

  /// Requests can be withdrawn and approved absences cancelled until they are
  /// fully over.
  bool canCancel(DateTime today) =>
      (status == 'requested' || status == 'approved') && !end.isBefore(today);
}

/// A live visit that falls into an absence and needs a substitute.
class AffectedVisit {
  const AffectedVisit({
    required this.id,
    required this.clientName,
    required this.serviceName,
    required this.start,
    required this.end,
    this.employeeName = '',
  });

  final String id;
  final String clientName;
  final String serviceName;
  final DateTime start;
  final DateTime end;
  final String employeeName;
}

/// What ending a client's contract on [endDate] does to the planning: series
/// that end, untouched visits after the end that are removed, and visits
/// changed one by one that stay for the office to settle.
class ContractEnd {
  const ContractEnd({
    required this.endDate,
    required this.seriesEnded,
    required this.removedVisits,
    required this.visitsToReview,
  });

  final DateTime endDate;
  final int seriesEnded;
  final List<AffectedVisit> removedVisits;
  final List<AffectedVisit> visitsToReview;

  bool get changesPlanning =>
      seriesEnded > 0 || removedVisits.isNotEmpty || visitsToReview.isNotEmpty;

  /// A German summary for the confirmation; the visits to settle are listed
  /// separately.
  String get message {
    final removed = removedVisits.length;
    return [
      if (seriesEnded == 1)
        '1 Serie endet spätestens am ${dateDe(endDate)}.'
      else if (seriesEnded > 1)
        '$seriesEnded Serien enden spätestens am ${dateDe(endDate)}.',
      if (removed == 1)
        '1 geplanter Einsatz danach entfällt.'
      else if (removed > 1)
        '$removed geplante Einsätze danach entfallen.',
      if (!changesPlanning) 'Es sind keine Einsätze betroffen.',
    ].join('\n');
  }
}

class InvoiceLine {
  InvoiceLine(
    this.description,
    this.minutes,
    this.unitPriceCents, {
    this.serverAmountCents,
    this.carryover = false,
    this.visits,
  });
  final String description;
  final int minutes;
  final int unitPriceCents;
  final int? serverAmountCents;

  /// A line that carries an open rest of an earlier invoice (Übertrag).
  final bool carryover;

  /// The number of visits of a flat line, such as an Anfahrtspauschale; null
  /// on a line by time.
  final int? visits;
  int get amountCents =>
      serverAmountCents ??
      (visits != null
          ? unitPriceCents * visits!
          : (unitPriceCents * minutes / 60).round());
  double get quantity => minutes / 60;

  /// „Anzahl 4“ for a flat line, the hours otherwise.
  String get quantityLabel => visits != null
      ? 'Anzahl $visits'
      : '${quantity.toStringAsFixed(1).replaceAll('.', ',')} h';
}

/// What an invoice for one client and period would bill, before any draft exists.
class BillablePreview {
  BillablePreview({
    required this.lines,
    required this.visitCount,
    required this.totalCents,
    this.unsignedVisitCount = 0,
  });
  final List<InvoiceLine> lines;
  final int visitCount;
  final int totalCents;
  final int unsignedVisitCount;
}

/// The numbers a DATEV posting batch carries for the tenant.
class DatevSettings {
  const DatevSettings({
    required this.consultantNumber,
    required this.clientNumber,
    required this.revenueAccount,
    required this.debtorAccount,
  });

  /// Builds the settings from [values] in the order of [values].
  factory DatevSettings.fromValues(List<int> values) => DatevSettings(
    consultantNumber: values[0],
    clientNumber: values[1],
    revenueAccount: values[2],
    debtorAccount: values[3],
  );

  final int consultantNumber;
  final int clientNumber;
  final int revenueAccount;
  final int debtorAccount;

  List<int> get values => [
    consultantNumber,
    clientNumber,
    revenueAccount,
    debtorAccount,
  ];

  Map<String, int> toJson() => {
    'consultantNumber': consultantNumber,
    'clientNumber': clientNumber,
    'revenueAccount': revenueAccount,
    'debtorAccount': debtorAccount,
  };
}

/// What the API uses until the tenant saves its own numbers.
const defaultDatevSettings = DatevSettings(
  consultantNumber: 1001,
  clientNumber: 1,
  revenueAccount: 8100,
  debtorAccount: 10000,
);

/// Fee in cents for dunning levels 1..3 unless the tenant configures its own.
const defaultDunningFees = [0, 500, 1000];

/// Public payers (Pflegekasse, Sozialamt) get reminders without fees instead
/// of dunning letters.
String dunningLevelLabel(int level, {bool publicPayer = false}) =>
    switch (level) {
      1 => 'Erinnerung',
      2 => publicPayer ? '2. Erinnerung' : '1. Mahnung',
      3 => publicPayer ? '3. Erinnerung' : '2. Mahnung',
      _ => 'Überfällig',
    };

/// An overdue invoice together with its dunning state.
class DunningItem {
  const DunningItem({
    required this.invoiceId,
    required this.number,
    required this.clientName,
    required this.payerName,
    required this.dueDate,
    required this.daysOverdue,
    required this.totalCents,
    required this.feesCents,
    required this.level,
    required this.nextFeeCents,
    this.lastSentAt,
    this.publicPayer = false,
    this.block,
  });

  factory DunningItem.fromInvoice(Invoice invoice) => DunningItem(
    invoiceId: invoice.id,
    number: invoice.number,
    clientName: invoice.clientName,
    payerName: invoice.payerName,
    dueDate: invoice.dueDate ?? DateTime.now(),
    daysOverdue: invoice.daysOverdue,
    totalCents: invoice.totalCents,
    feesCents: invoice.dunningFeeCents,
    level: invoice.dunningLevel,
    nextFeeCents: invoice.dunningLevel < defaultDunningFees.length
        ? defaultDunningFees[invoice.dunningLevel]
        : 0,
    lastSentAt: invoice.lastReminderAt,
    block: invoice.dunningBlock?.active == true ? invoice.dunningBlock : null,
  );

  final String invoiceId;
  final String number;
  final String clientName;
  final String payerName;
  final DateTime dueDate;
  final int daysOverdue;
  final int totalCents;
  final int feesCents;
  final int level;
  final int nextFeeCents;
  final DateTime? lastSentAt;
  final bool publicPayer;

  /// The Mahnsperre while it holds; the list never carries its reason.
  final DunningBlock? block;
  bool get blocked => block != null;

  int get openCents => totalCents + feesCents;
  int get nextLevel => level < defaultDunningFees.length ? level + 1 : 0;
  String get levelLabel => dunningLevelLabel(level, publicPayer: publicPayer);
  String get nextLevelLabel =>
      dunningLevelLabel(nextLevel, publicPayer: publicPayer);
  String get payerLine =>
      publicPayer ? '$payerName · ohne Gebühren' : payerName;
  String get letterName => publicPayer ? 'Zahlungserinnerung' : 'Mahnung';
  String get actionLabel => publicPayer ? 'Erinnern' : 'Mahnung';
}

/// A Mahnsperre: while it holds, the invoice is not dunned. The reason can
/// name health or family circumstances and only reaches staff reading the
/// invoice, never the dunning list or a letter.
class DunningBlock {
  const DunningBlock({this.reason = '', this.until, this.active = true});
  final String reason;
  final DateTime? until;

  /// False once the end date has passed.
  final bool active;

  /// "Mahnsperre bis 31.01.2027", or just "Mahnsperre" without an end date.
  String get label =>
      until == null ? 'Mahnsperre' : 'Mahnsperre bis ${dateDe(until!)}';
}

class Invoice {
  Invoice({
    required this.id,
    required this.number,
    required this.clientName,
    required this.payerName,
    required this.periodStart,
    required this.periodEnd,
    required this.status,
    required this.lines,
    this.clientId = '',
    this.issuedAt,
    this.paidAt,
    this.dunningLevel = 0,
    this.lastReminderAt,
    this.serverTotalCents,
    this.serverDueDate,
    this.originalDueDate,
    this.dunningBlock,
    this.unsignedVisitCount = 0,
    List<InvoicePayment>? payments,
    this.serverPaidCents,
    this.serverCutCents,
    this.serverCarriedCents,
    this.splitInvoiceId,
    this.splitInvoiceNumber,
    this.splitFromInvoiceId,
    this.contractBasis = const [],
  }) : payments = payments ?? [];

  /// Billed visits the client did not sign; only the detail view knows it.
  final int unsignedVisitCount;

  /// The Vertragsgrundlage the invoice names ("§ 45b SGB XI", "Privat", …);
  /// only the detail view knows it.
  final List<String> contractBasis;
  final String id;
  String number;
  final String clientId;
  final String clientName;
  final String payerName;
  final DateTime periodStart;
  final DateTime periodEnd;
  String status;
  final List<InvoiceLine> lines;
  DateTime? issuedAt;
  DateTime? paidAt;
  int dunningLevel;
  DateTime? lastReminderAt;

  final int? serverTotalCents;
  int get totalCents =>
      serverTotalCents ?? lines.fold(0, (sum, l) => sum + l.amountCents);

  /// Bookings are only known from the detail view; lists carry the sums.
  final List<InvoicePayment> payments;
  final int? serverPaidCents;
  final int? serverCutCents;
  final int? serverCarriedCents;
  int get paidCents => serverPaidCents ?? _booked('payment');
  int get cutCents => serverCutCents ?? _booked('cut');

  /// The open rest that was moved onto the next invoice (Übertrag).
  int get carriedCents => serverCarriedCents ?? _booked('carryover');

  /// The rest of a paid invoice went onto the next invoice.
  bool get carried => status == 'paid' && carriedCents > 0;
  int _booked(String kind) => payments
      .where((p) => p.kind == kind)
      .fold(0, (sum, p) => sum + p.amountCents);

  /// What is still owed; only issued invoices with a positive total owe.
  int get openCents => status == 'issued' && totalCents > 0
      ? totalCents - paidCents - cutCents - carriedCents
      : 0;
  bool get partiallyPaid => status == 'issued' && paidCents + cutCents > 0;

  /// The private invoice for the part the budget did not cover, and the
  /// payer invoice such a private invoice belongs to.
  final String? splitInvoiceId;
  final String? splitInvoiceNumber;
  final String? splitFromInvoiceId;

  DateTime? serverDueDate;
  DateTime? get dueDate =>
      serverDueDate ?? issuedAt?.add(const Duration(days: 14));

  /// The due date the invoice was issued with, when the office moved the
  /// payment date; the frozen PDF still names this one.
  DateTime? originalDueDate;

  /// The Mahnsperre of the invoice, if one was set.
  DunningBlock? dunningBlock;

  /// Whether the invoice is blocked from dunning today.
  bool get dunningBlocked => dunningBlock?.active == true;

  /// Whether the payment date was agreed to a later day than the invoice says.
  bool get dueDateMoved =>
      originalDueDate != null && dueDate != null && originalDueDate != dueDate;

  /// "31.01.2027", with "(ursprünglich 15.12.2026)" for a moved payment date;
  /// empty for a draft.
  String get dueLabel {
    final due = dueDate;
    if (due == null) return '';
    return dueDateMoved
        ? '${dateDe(due)} (ursprünglich ${dateDe(originalDueDate!)})'
        : dateDe(due);
  }

  int get daysOverdue {
    final due = dueDate;
    if (status != 'issued' || due == null) return 0;
    final diff = DateTime.now().difference(due).inDays;
    return diff > 0 ? diff : 0;
  }

  int get dunningFeeCents => defaultDunningFees
      .take(dunningLevel.clamp(0, defaultDunningFees.length))
      .fold(0, (sum, fee) => sum + fee);

  bool get canCancel => status == 'issued' || status == 'paid';

  String get title =>
      status == 'draft' ? 'Rechnungsentwurf' : 'Rechnung $number';

  String get statusLabel => switch (status) {
    'draft' => 'Entwurf',
    'issued' when partiallyPaid => 'Teilweise bezahlt',
    'issued' => 'Offen',
    'paid' when carried => 'Übertragen',
    'paid' => 'Bezahlt',
    'cancelled' => 'Storniert',
    _ => status,
  };
}

const paymentMethodLabels = {
  'ueberweisung': 'Überweisung',
  'lastschrift': 'Lastschrift',
  'bar': 'Bar',
  'sonstige': 'Sonstige',
};

/// A payment received for an invoice, or a cut (Kürzung) by the payer.
class InvoicePayment {
  const InvoicePayment({
    required this.id,
    required this.kind,
    required this.date,
    required this.amountCents,
    this.method = '',
    this.reference = '',
    this.reason = '',
  });
  final String id;
  final String kind;
  final DateTime date;
  final int amountCents;
  final String method;
  final String reference;
  final String reason;

  bool get isCut => kind == 'cut';
  bool get isCarryover => kind == 'carryover';
  String get label => switch (kind) {
    'cut' => 'Kürzung',
    'carryover' => 'Übertrag',
    _ => 'Zahlung',
  };

  /// Method or reason, then the reference, as one line.
  String get details => [
    isCut ? reason : paymentMethodLabels[method] ?? method,
    reference,
  ].where((s) => s.isNotEmpty).join(' · ');
}

/// What the payment dialog books: a payment, a cut, or both.
class PaymentEntry {
  const PaymentEntry({
    required this.date,
    this.paymentCents = 0,
    this.method = 'ueberweisung',
    this.reference = '',
    this.cutCents = 0,
    this.cutReason = '',
  });
  final DateTime date;
  final int paymentCents;
  final String method;
  final String reference;
  final int cutCents;
  final String cutReason;

  /// The bookings to send, in order; their ids only matter in the demo.
  List<InvoicePayment> get bookings {
    final stamp = DateTime.now().microsecondsSinceEpoch;
    return [
      if (paymentCents > 0)
        InvoicePayment(
          id: 'demo-$stamp-payment',
          kind: 'payment',
          date: date,
          amountCents: paymentCents,
          method: method,
          reference: reference,
        ),
      if (cutCents > 0)
        InvoicePayment(
          id: 'demo-$stamp-cut',
          kind: 'cut',
          date: date,
          amountCents: cutCents,
          reference: reference,
          reason: cutReason,
        ),
    ];
  }
}

class Trip {
  Trip({
    required this.id,
    required this.employeeName,
    required this.date,
    required this.from,
    required this.to,
    required this.km,
    required this.source,
    this.status = 'complete',
    this.serverAmountCents,
  });
  final String id;
  final String employeeName;
  final DateTime date;
  final String from;
  final String to;
  final double km;
  final String source;
  String status;
  final int? serverAmountCents;
  int get amountCents => serverAmountCents ?? (km * 30).round();
}

/// A Kilometerpauschale in cents per km, valid from [validFrom] on.
class MileageRate {
  const MileageRate({required this.validFrom, required this.rateCents});
  final DateTime validFrom;
  final int rateCents;
}

const defaultMileageRateCents = 30;

/// The tenant's master data on letters and invoices. The slug is the
/// operator's and only shown.
class TenantProfile {
  const TenantProfile({
    this.name = '',
    this.slug = '',
    this.street = '',
    this.zip = '',
    this.city = '',
    this.phone = '',
    this.email = '',
    this.fullTimeWeeklyHours = defaultFullTimeHours,
    this.vacationCarryoverCutoffMonth = 3,
    this.vacationCarryoverCutoffDay = 31,
    this.positionStatus,
  });

  /// Position of the office; null in the offline demo.
  final PositionStatus? positionStatus;

  /// Weekly hours from which an employee without a flag counts as full time.
  final double fullTimeWeeklyHours;

  /// The day of the year by which carried-over vacation must be taken.
  final int vacationCarryoverCutoffMonth;
  final int vacationCarryoverCutoffDay;

  TenantProfile copyWith({
    double? fullTimeWeeklyHours,
    int? vacationCarryoverCutoffMonth,
    int? vacationCarryoverCutoffDay,
    PositionStatus? positionStatus,
  }) => TenantProfile(
    name: name,
    slug: slug,
    street: street,
    zip: zip,
    city: city,
    phone: phone,
    email: email,
    fullTimeWeeklyHours: fullTimeWeeklyHours ?? this.fullTimeWeeklyHours,
    vacationCarryoverCutoffMonth:
        vacationCarryoverCutoffMonth ?? this.vacationCarryoverCutoffMonth,
    vacationCarryoverCutoffDay:
        vacationCarryoverCutoffDay ?? this.vacationCarryoverCutoffDay,
    positionStatus: positionStatus ?? this.positionStatus,
  );

  final String name;
  final String slug;
  final String street;
  final String zip;
  final String city;
  final String phone;
  final String email;
}

/// What the tenant prints at the bottom of invoices and dunning letters.
/// Without account holder and IBAN the API refuses to issue invoices.
class BillingDetails {
  const BillingDetails({
    this.taxId = '',
    this.ikNumber = '',
    this.accountHolder = '',
    this.iban = '',
    this.bic = '',
    this.bankName = '',
    this.invoiceFooter = '',
    this.paymentTermDays = 10,
    this.payerPaymentTermDays = 28,
  });

  final String taxId;
  final String ikNumber;
  final String accountHolder;
  final String iban;
  final String bic;
  final String bankName;
  final String invoiceFooter;

  /// Days from the issue date to the due date of new private invoices.
  final int paymentTermDays;

  /// The same for new invoices to a payer without a term of its own.
  final int payerPaymentTermDays;

  bool get hasBankDetails => accountHolder.isNotEmpty && iban.isNotEmpty;
}

class TripCorrection {
  const TripCorrection({
    required this.at,
    required this.userName,
    required this.oldKm,
    required this.newKm,
    required this.reason,
  });
  final DateTime at;
  final String userName;
  final double oldKm;
  final double newKm;
  final String reason;
}

class TravelStatement {
  TravelStatement({
    required this.id,
    this.employeeId = '',
    required this.employeeName,
    required this.period,
    required this.km,
    required this.status,
    this.note = '',
    this.serverAmountCents,
    this.month,
    this.signatureState = 'not_required',
    this.signedAt,
  });
  final String id;
  final String employeeId;
  final String employeeName;
  final String period;
  final double km;
  String status;
  String note;
  final int? serverAmountCents;

  /// The first day of the month the statement covers.
  final DateTime? month;

  /// `not_required` until the statement is approved, then `open` until the
  /// employee signs and `signed` after.
  String signatureState;
  DateTime? signedAt;
  bool get signatureOpen => signatureState == 'open';
  String get signatureLabel => switch (signatureState) {
    'open' => 'Unterschrift offen',
    'signed' => 'Unterschrieben',
    _ => '—',
  };
  int get amountCents => serverAmountCents ?? (km * 30).round();
  String get statusLabel => switch (status) {
    'draft' => 'Entwurf',
    'submitted' => 'Eingereicht',
    'approved' => 'Genehmigt',
    'rejected' => 'Abgelehnt',
    _ => status,
  };
}

/// A qualification that runs out [daysLeft] days from today; negative when it
/// has run out.
class ExpiringQualification {
  const ExpiringQualification(this.name, this.validUntil, this.daysLeft);
  final String name;
  final DateTime validUntil;
  final int daysLeft;

  String get label => switch (daysLeft) {
    < 0 => '$name abgelaufen',
    0 => '$name läuft heute ab',
    1 => '$name läuft in 1 Tag ab',
    _ => '$name läuft in $daysLeft Tagen ab',
  };
}

/// A client whose unbilled visits ([usedCents]) reach 80 % of the
/// Entlastungsbetrag available today ([budgetCents]).
class BudgetWarning {
  BudgetWarning(
    this.clientName,
    this.budgetCents,
    this.usedCents,
    this.percent,
  );
  final String clientName;
  final int budgetCents;
  final int usedCents;
  final double percent;
}

/// The state of a budget at [percent] use, in words.
String budgetUsageLabel(double percent) => percent >= 100
    ? 'Überschritten'
    : percent >= 80
    ? 'Fast ausgeschöpft'
    : 'Im Rahmen';

/// [used] as a share of [available]; anything used of nothing counts as 100 %.
double usagePercent(int used, int available) => available > 0
    ? used / available * 100
    : used > 0
    ? 100
    : 0;

/// Monthly Entlastungsbetrag for the offline demo, which has no API to ask.
const demoMonthlyCents = 13100;

/// A client's yearly account of the Entlastungsbetrag (§ 45b SGB XI) and
/// Verhinderungspflege (§ 42a SGB XI), as of today.
class BudgetSummary {
  const BudgetSummary({
    required this.year,
    required this.monthlyRateCents,
    required this.accruedCents,
    required this.billedCents,
    required this.availableCents,
    this.carryOverRemainingCents = 0,
    this.carryOverExpiresOn,
    this.verhinderungYearlyCents = 0,
    this.verhinderungAvailableCents = 0,
    this.quarter,
    this.overdrawnCents = 0,
    this.forecast,
  });

  /// Accrual up to [today] for the offline demo, with the earlier months
  /// already billed, so the current month's amount is what is left.
  factory BudgetSummary.estimate(int monthlyCents, DateTime today) =>
      BudgetSummary(
        year: today.year,
        monthlyRateCents: monthlyCents,
        accruedCents: monthlyCents * today.month,
        billedCents: monthlyCents * (today.month - 1),
        availableCents: monthlyCents,
      );

  final int year;
  final int monthlyRateCents;
  final int accruedCents;
  final int billedCents;
  final int availableCents;

  /// Unused amount of last year, usable until [carryOverExpiresOn].
  final int carryOverRemainingCents;
  final DateTime? carryOverExpiresOn;
  final int verhinderungYearlyCents;
  final int verhinderungAvailableCents;

  /// The current quarter in years whose Entlastungsbetrag lapses at each
  /// quarter's end (from 2027); null in earlier years.
  final BudgetQuarter? quarter;

  /// The part of the unbilled visits that was not yet released in their
  /// service month; always 0 in monthly years.
  final int overdrawnCents;

  /// Outlook to 31 December; null for those who may not see it, for private
  /// clients and offline.
  final BudgetForecast? forecast;

  /// „Übertrag aus 2025“, or „Rest aus 2026“ beside the quarterly amount.
  String get carryOverLabel =>
      '${quarter == null ? 'Übertrag' : 'Rest'} aus ${year - 1}';

  /// „87,00 € Übertrag aus 2025 verfallen am 30.06.2026“, or null without one.
  String? get carryOverNotice =>
      carryOverRemainingCents > 0 && carryOverExpiresOn != null
      ? '${euro(carryOverRemainingCents, precise: true)} $carryOverLabel '
            'verfallen am ${dateDe(carryOverExpiresOn!)}'
      : null;
}

/// The Entlastungsbetrag of the current quarter, [cents], and what is released
/// so far and unused; the rest lapses on [expiresOn].
class BudgetQuarter {
  const BudgetQuarter({
    required this.cents,
    required this.availableCents,
    this.lapsedCents = 0,
    required this.expiresOn,
  });
  final int cents;
  final int availableCents;

  /// What lapsed at the ends of the year's earlier quarters.
  final int lapsedCents;
  final DateTime expiresOn;

  /// „131,00 € je Monat, 393,00 € im Quartal“
  static String releaseLabel(int monthlyCents, int quarterCents) =>
      '${euro(monthlyCents, precise: true)} je Monat, '
      '${euro(quarterCents, precise: true)} im Quartal';

  /// „verfällt am 31.03.2027“
  String get lapseLabel => 'verfällt am ${dateDe(expiresOn)}';
}

/// The Entlastungsbetrag to the end of the year: what the planned visits use
/// and the day the amount runs out, if it does.
class BudgetForecast {
  const BudgetForecast({
    required this.plannedCents,
    required this.restCents,
    this.exhaustedOn,
  });
  final int plannedCents;

  /// What is left on 31 December; negative when the plan overdraws the year.
  final int restCents;
  final DateTime? exhaustedOn;

  bool get falls => restCents < 0;
}

/// [euro] with the minus sign of German typography.
String euroSigned(int cents, {bool precise = false}) =>
    euro(cents, precise: precise).replaceFirst('-', '−');

/// German names of the budget funds an adjustment books against.
const budgetFundLabels = {
  'entlastung': 'Entlastungsbetrag',
  'verhinderung': 'Verhinderungspflege',
};

/// What the office entered by hand into a client's budget account: the
/// carry-over into [year], or budget used at another provider on [date].
class BudgetAdjustment {
  const BudgetAdjustment({
    this.id = '',
    required this.kind,
    this.fund = 'entlastung',
    required this.year,
    this.date,
    required this.amountCents,
    this.note = '',
  });
  final String id;
  final String kind;
  final String fund;
  final int year;
  final DateTime? date;
  final int amountCents;
  final String note;

  bool get isCarryOver => kind == 'carry_over';

  String get label => isCarryOver
      ? 'Übertrag aus ${year - 1}'
      : 'Fremdnutzung ${budgetFundLabels[fund] ?? fund} · ${dateDe(date!)}';
}

enum AttachmentKind { photo, voice }

/// A file stored with a visit, as the server describes it.
class AttachmentInfo {
  const AttachmentInfo({
    required this.id,
    required this.kind,
    required this.filename,
    required this.sizeBytes,
    this.createdAt,
  });

  final String id;
  final AttachmentKind kind;
  final String filename;
  final int sizeBytes;
  final DateTime? createdAt;
}

/// German names of the contract document kinds, in display order.
const documentKinds = {
  'betreuungsvertrag': 'Betreuungsvertrag',
  'abtretung': 'Abtretungserklärung',
  'vollmacht': 'Vollmacht',
  'datenschutz': 'Datenschutzeinwilligung',
  'sonstiges': 'Sonstiges',
};

/// A stored contract document of a client; the file itself is downloaded on
/// demand.
class ClientDocument {
  const ClientDocument({
    required this.id,
    required this.kind,
    required this.filename,
    required this.sizeBytes,
    required this.createdAt,
  });

  final String id;
  final String kind;
  final String filename;
  final int sizeBytes;
  final DateTime createdAt;

  String get kindLabel => documentKinds[kind] ?? kind;
}

/// Which master record a data subject request is about; the value is the
/// API path segment.
enum PersonKind {
  client('clients', 'Kunde'),
  employee('employees', 'Mitarbeiter:in');

  const PersonKind(this.path, this.label);
  final String path;
  final String label;
}

/// What an erasure request would do: delete a record without evidence, or
/// archive one that holds invoices or documented work until its retention
/// periods end.
class ErasurePlan {
  const ErasurePlan({
    required this.name,
    required this.archive,
    required this.blockers,
    this.careRecordsUntil,
    this.billingRecordsUntil,
  });

  final String name;
  final bool archive;
  final List<String> blockers;
  final DateTime? careRecordsUntil;
  final DateTime? billingRecordsUntil;

  List<String> get blockerTexts => [
    for (final b in blockers)
      switch (b) {
        'planned_visits' =>
          'Es gibt noch geplante Einsätze ab heute. Beende zuerst den Vertrag '
              'oder trage das Austrittsdatum ein.',
        'open_assignments' => 'Es laufen noch Zuordnungen. Beende sie zuerst.',
        'archived' => 'Der Datensatz ist bereits archiviert.',
        _ => 'Die Löschung ist gerade nicht möglich ($b).',
      },
  ];
}

/// Retention periods of the tenant in years.
typedef RetentionPeriods = ({int careYears, int billingYears});

const RetentionPeriods defaultRetention = (careYears: 3, billingYears: 8);
