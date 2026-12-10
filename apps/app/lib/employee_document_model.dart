/// Documents of an employee (Führerschein, Führungszeugnis, Nachweise) and
/// their resubmission. The API sends the list only to callers with
/// `personalakte.lesen`; the reminders of the employee reach everyone who sees
/// the employee.
library;

import 'models.dart' show basicQualification, dateDe;

/// German names of the document kinds, in display order.
const employeeDocumentKinds = {
  'fuehrerschein': 'Führerschein',
  'fuehrungszeugnis': 'Führungszeugnis',
  'erste_hilfe': 'Erste Hilfe',
  'infektionsschutz': 'Infektionsschutzbelehrung',
  'krankenversicherungskarte': 'Krankenversicherungskarte',
  'personalausweis': 'Personalausweis',
  'berufsurkunde': 'Berufsurkunde oder Fortbildungsnachweis',
  'schwerbehindertennachweis': 'Schwerbehindertennachweis',
  'rv_befreiung': 'Befreiung von der Rentenversicherung',
  'geburtsurkunde_kind': 'Geburtsurkunde eines Kindes',
  'sonstiges': 'Sonstiges',
};

/// The kinds offered when filing a document for [qualifications]: the
/// professional certificate only for a person with the basic qualification.
Map<String, String> documentKindsFor(Iterable<String> qualifications) => {
  for (final entry in employeeDocumentKinds.entries)
    if (entry.key != 'berufsurkunde' ||
        qualifications.contains(basicQualification))
      entry.key: entry.value,
};

String documentKindLabel(String kind) => employeeDocumentKinds[kind] ?? kind;

class EmployeeDocument {
  const EmployeeDocument({
    required this.id,
    required this.kind,
    required this.checkedOn,
    this.validUntil,
    this.dueOn,
    this.current = false,
    this.hasFile = false,
    this.seenOnly = false,
    this.filename = '',
    this.sizeBytes = 0,
    this.note = '',
  });

  final String id;
  final String kind;
  final DateTime checkedOn;
  final DateTime? validUntil;

  /// When the document comes up again; null without date and interval.
  final DateTime? dueOn;

  /// Whether this is the newest document of its kind, the one that decides the
  /// resubmission.
  final bool current;
  final bool hasFile;

  /// An inspection noted before every document needed a file; it has none.
  final bool seenOnly;
  final String filename;
  final int sizeBytes;
  final String note;

  String get kindLabel => documentKindLabel(kind);
}

/// A document that comes up for resubmission in [daysLeft] days; negative when
/// it is overdue.
class DocumentReminder {
  const DocumentReminder({
    required this.kind,
    required this.dueOn,
    required this.daysLeft,
  });

  final String kind;
  final DateTime dueOn;
  final int daysLeft;

  bool get overdue => daysLeft < 0;

  String get kindLabel => documentKindLabel(kind);

  /// "Führerschein: Wiedervorlage 01.03.2028", with "überfällig" once the date has passed.
  String get label =>
      '$kindLabel: Wiedervorlage ${dateDe(dueOn)}${overdue ? ' überfällig' : ''}';
}

/// "Nachweis fehlt: …" for a proof kind the employee's flags call for.
String missingProofLabel(String kind) =>
    'Nachweis fehlt: ${documentKindLabel(kind)}';

/// The review interval of one kind: [months] is null for none. [custom] says
/// the tenant set it; otherwise [defaultMonths] applies.
class DocumentInterval {
  const DocumentInterval({
    required this.kind,
    this.months,
    this.defaultMonths,
    this.custom = false,
  });

  final String kind;
  final int? months;
  final int? defaultMonths;
  final bool custom;

  String get kindLabel => documentKindLabel(kind);

  String get label => months == null ? 'kein Prüfabstand' : '$months Monate';
}
