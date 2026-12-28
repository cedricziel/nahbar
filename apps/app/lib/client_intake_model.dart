/// The Erstgespräch of a client (openspec capability `erstgespraech`): the
/// optional answers Matthias collects at the first talk. Choices are stored as
/// text, so renaming or deactivating a list entry never changes a client.
library;

/// Answers of "Ambulanter Dienst im Haus" and "Patientenverfügung vorhanden".
const yesNoUnknownLabels = {'unknown': 'Unbekannt', 'no': 'Nein', 'yes': 'Ja'};

/// Answers of "Versicherungsart"; empty is "nicht erfasst".
const insuranceKindLabels = {'statutory': 'Gesetzlich', 'private': 'Privat'};

/// The insurance kind the type of a payer stands for, or null when it says
/// nothing about it, like the Sozialamt.
String? insuranceKindOfPayer(String? payerType) => switch (payerType) {
  'pflegekasse' => 'statutory',
  'private_insurance' => 'private',
  _ => null,
};

/// The entry of the referral list that opens the free text.
const referralOther = 'Sonstiges';

/// The three lists of a tenant the Erstgespräch chooses from.
enum ChoiceKind {
  task('task', 'Aufgaben'),
  health('health', 'Gesundheitliche Besonderheiten'),
  referral('referral', 'Herkunft');

  const ChoiceKind(this.key, this.label);
  final String key;
  final String label;
}

class ChoiceEntry {
  const ChoiceEntry({this.id = '', required this.label, this.active = true});

  /// Empty for an entry that is not saved yet.
  final String id;
  final String label;
  final bool active;

  ChoiceEntry copyWith({String? label, bool? active}) => ChoiceEntry(
    id: id,
    label: label ?? this.label,
    active: active ?? this.active,
  );
}

class ClientIntake {
  const ClientIntake({
    this.billingEmail = '',
    this.directions = '',
    this.homeCareService = 'unknown',
    this.homeCareServiceName = '',
    this.gpName = '',
    this.gpPhone = '',
    this.tasks = const [],
    this.tasksNote = '',
    this.agreements = '',
    this.healthNotes = const [],
    this.healthNote = '',
    this.referral = '',
    this.referralNote = '',
    this.insuranceKind = '',
    this.advanceDirective = 'unknown',
    this.advanceDirectivePlace = '',
  });

  final String billingEmail;
  final String directions;
  final String homeCareService;
  final String homeCareServiceName;
  final String gpName;
  final String gpPhone;
  final List<String> tasks;
  final String tasksNote;
  final String agreements;
  final List<String> healthNotes;
  final String healthNote;
  final String referral;
  final String referralNote;
  final String insuranceKind;

  /// Whether there is a Patientenverfügung and, with "yes", where it is kept;
  /// the document itself is never stored.
  final String advanceDirective;
  final String advanceDirectivePlace;

  /// Whether nothing is recorded; the client page then says so.
  bool get isEmpty =>
      billingEmail.isEmpty &&
      directions.isEmpty &&
      homeCareService == 'unknown' &&
      homeCareServiceName.isEmpty &&
      gpName.isEmpty &&
      gpPhone.isEmpty &&
      tasks.isEmpty &&
      tasksNote.isEmpty &&
      agreements.isEmpty &&
      healthNotes.isEmpty &&
      healthNote.isEmpty &&
      referral.isEmpty &&
      referralNote.isEmpty &&
      insuranceKind.isEmpty &&
      advanceDirective == 'unknown' &&
      advanceDirectivePlace.isEmpty;

  factory ClientIntake.fromJson(Map<String, dynamic> row) {
    String text(String key) => row[key] as String? ?? '';
    List<String> list(String key) => [
      for (final value in row[key] as List<dynamic>? ?? const [])
        if (value is String) value,
    ];
    String answer(String key) => text(key).isEmpty ? 'unknown' : text(key);
    return ClientIntake(
      billingEmail: text('billingEmail'),
      directions: text('directions'),
      homeCareService: answer('homeCareService'),
      homeCareServiceName: text('homeCareServiceName'),
      gpName: text('gpName'),
      gpPhone: text('gpPhone'),
      tasks: list('tasks'),
      tasksNote: text('tasksNote'),
      agreements: text('agreements'),
      healthNotes: list('healthNotes'),
      healthNote: text('healthNote'),
      referral: text('referral'),
      referralNote: text('referralNote'),
      insuranceKind: text('insuranceKind'),
      advanceDirective: answer('advanceDirective'),
      advanceDirectivePlace: text('advanceDirectivePlace'),
    );
  }

  Map<String, dynamic> toJson() => {
    'billingEmail': billingEmail,
    'directions': directions,
    'homeCareService': homeCareService,
    'homeCareServiceName': homeCareService == 'yes' ? homeCareServiceName : '',
    'gpName': gpName,
    'gpPhone': gpPhone,
    'tasks': tasks,
    'tasksNote': tasksNote,
    'agreements': agreements,
    'healthNotes': healthNotes,
    'healthNote': healthNote,
    'referral': referral,
    'referralNote': referral.toLowerCase() == referralOther.toLowerCase()
        ? referralNote
        : '',
    'insuranceKind': insuranceKind,
    'advanceDirective': advanceDirective,
    'advanceDirectivePlace': advanceDirective == 'yes'
        ? advanceDirectivePlace
        : '',
  };
}

/// What the field app shows of the Erstgespräch before "Einsatz starten":
/// only the six answers a carer needs, never doctor, referral or billing.
class VisitIntake {
  const VisitIntake({
    this.directions = '',
    this.tasks = const [],
    this.tasksNote = '',
    this.agreements = '',
    this.healthNotes = const [],
    this.healthNote = '',
  });

  final String directions;
  final List<String> tasks;
  final String tasksNote;
  final String agreements;
  final List<String> healthNotes;
  final String healthNote;

  bool get isEmpty =>
      directions.isEmpty &&
      tasks.isEmpty &&
      tasksNote.isEmpty &&
      agreements.isEmpty &&
      healthNotes.isEmpty &&
      healthNote.isEmpty;

  factory VisitIntake.fromJson(Map<String, dynamic> row) {
    final intake = ClientIntake.fromJson(row);
    return VisitIntake(
      directions: intake.directions,
      tasks: intake.tasks,
      tasksNote: intake.tasksNote,
      agreements: intake.agreements,
      healthNotes: intake.healthNotes,
      healthNote: intake.healthNote,
    );
  }
}

/// The lists the client dialog offers when none are loaded (offline demo);
/// the same defaults a new tenant gets from the API.
const defaultChoices = {
  ChoiceKind.task: ['Saugen', 'Wischen', 'Bad', 'Fenster', 'Küche'],
  ChoiceKind.health: [
    'insulinpflichtig / Unterzuckerung möglich',
    'immobil',
    'dement',
  ],
  ChoiceKind.referral: [
    'Pflegekasse',
    'Pflegeberatung',
    'Hausarzt',
    'Angehörige oder Bekannte',
    'Internet',
    'Zeitung',
    referralOther,
  ],
};

/// The lists of the offline demo: the defaults, all active.
Map<ChoiceKind, List<ChoiceEntry>> demoChoiceLists() => {
  for (final kind in ChoiceKind.values)
    kind: [
      for (final (index, label) in defaultChoices[kind]!.indexed)
        ChoiceEntry(id: 'demo-${kind.key}-$index', label: label),
    ],
};
