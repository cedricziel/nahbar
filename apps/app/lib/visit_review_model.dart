import 'api_mapping.dart';
import 'work_day_model.dart';

/// One visit in the day review: what was planned, what happened and whether
/// the team lead released it.
class ReviewVisit {
  ReviewVisit({
    required this.id,
    required this.clientName,
    required this.employeeName,
    required this.serviceName,
    required this.status,
    required this.plannedStart,
    required this.plannedEnd,
    this.employeeId = '',
    this.km,
    this.staffingPairKey = '',
    this.actualStart,
    this.actualEnd,
    this.statusReason = '',
    this.deviationComment = '',
    this.correctionReason = '',
    this.signed = false,
    this.highlights = const [],
    this.reviewedAt,
    this.reviewedByName = '',
    this.notes = '',
    this.notesBy = '',
    this.teamHint = '',
    this.teamHintBy = '',
  });

  ReviewVisit.fromJson(Json data)
    : id = data['id'] as String? ?? '',
      clientName = data['clientName'] as String? ?? '',
      employeeId = data['employeeId'] as String? ?? '',
      km = (data['km'] as num?)?.toDouble(),
      staffingPairKey = data['staffingPairKey'] as String? ?? '',
      employeeName = data['employeeName'] as String? ?? '',
      serviceName = data['serviceName'] as String? ?? '',
      status = data['status'] as String? ?? 'planned',
      plannedStart = _time(data['plannedStart'])!,
      plannedEnd = _time(data['plannedEnd'])!,
      actualStart = _time(data['actualStart']),
      actualEnd = _time(data['actualEnd']),
      statusReason = data['statusReason'] as String? ?? '',
      deviationComment = data['deviationComment'] as String? ?? '',
      correctionReason = data['correctionReason'] as String? ?? '',
      signed = data['signed'] == true,
      highlights = [
        for (final h in data['highlights'] as List<dynamic>? ?? const [])
          h as String,
      ],
      reviewedAt = _time(data['reviewedAt']),
      reviewedByName = data['reviewedByName'] as String? ?? '',
      notes = data['notes'] as String? ?? '',
      notesBy = data['notesBy'] as String? ?? '',
      teamHint = data['teamHint'] as String? ?? '',
      teamHintBy = data['teamHintBy'] as String? ?? '';

  final String id;
  final String clientName;
  final String employeeId;
  final String employeeName;
  final String serviceName;
  final String status;

  /// Kilometres of the trips recorded to this visit; null without a trip.
  final double? km;

  /// Shared by the two rows of a double-staffed visit, empty otherwise.
  final String staffingPairKey;
  final DateTime plannedStart;
  final DateTime plannedEnd;
  final DateTime? actualStart;
  final DateTime? actualEnd;
  final String statusReason;
  final String deviationComment;
  final String correctionReason;
  final bool signed;

  /// What stands out against the plan: `deviation`, `cancelled`, `missed`.
  final List<String> highlights;
  final DateTime? reviewedAt;
  final String reviewedByName;

  /// The carer's Besonderheit and the office's, with who wrote them.
  final String notes;
  final String notesBy;
  final String teamHint;
  final String teamHintBy;

  bool get reviewed => reviewedAt != null;

  /// Whether the office or the carer left a Besonderheit.
  bool get hasBesonderheit => notes.isNotEmpty || teamHint.isNotEmpty;

  String get _carerFirstName =>
      _first(notesBy.isEmpty ? employeeName : notesBy);

  /// The texts with their labels, office first: „Besonderheit vom Büro
  /// (Nicole)" and „Besonderheit von Petra".
  List<({String label, String text})> get besonderheiten => [
    if (teamHint.isNotEmpty)
      (
        label: teamHintBy.isEmpty
            ? 'Besonderheit vom Büro'
            : 'Besonderheit vom Büro (${_first(teamHintBy)})',
        text: teamHint,
      ),
    if (notes.isNotEmpty)
      (label: 'Besonderheit von $_carerFirstName', text: notes),
  ];

  /// Both texts as the table shows them: the office's first, joined by „ · ".
  String get besonderheitText =>
      [teamHint, notes].where((t) => t.isNotEmpty).join(' · ');

  /// One line per text for the tooltip of the timeline mark.
  String get besonderheitTooltip => [
    if (teamHint.isNotEmpty) 'Besonderheit vom Büro: $teamHint',
    if (notes.isNotEmpty) 'Besonderheit von $_carerFirstName: $notes',
  ].join('\n');

  static String _first(String name) => name.trim().split(RegExp(r'\s+')).first;

  /// A visit that is still planned or running cannot be released yet.
  bool get finished => status != 'planned' && status != 'in_progress';

  bool get canRelease => finished && !reviewed;

  bool get deviates => highlights.contains('deviation');

  /// The comment the team lead should read first: why the visit was called
  /// off, or why it deviated.
  String get note => statusReason.isNotEmpty ? statusReason : deviationComment;

  static DateTime? _time(Object? value) =>
      DateTime.tryParse(value as String? ?? '')?.toLocal();
}

/// A carer's work day that started on the reviewed day.
class ReviewWorkDay {
  ReviewWorkDay({
    required this.employeeId,
    required this.employeeName,
    required this.start,
    this.id = '',
    this.end,
    this.startOrt = 'home',
    this.backfilled = false,
    this.corrected = false,
  });

  ReviewWorkDay.fromJson(Json data)
    : id = data['id'] as String? ?? '',
      startOrt = data['startOrt'] as String? ?? '',
      backfilled = data['backfilled'] == true,
      corrected = data['corrected'] == true,
      employeeId = data['employeeId'] as String? ?? '',
      employeeName = data['employeeName'] as String? ?? '',
      start = ReviewVisit._time(data['startedAt'])!,
      end = ReviewVisit._time(data['endedAt']);

  final String id;
  final String employeeId;
  final String employeeName;
  final DateTime start;

  /// `home` or `office`.
  final String startOrt;

  /// The carer entered the start afterwards.
  final bool backfilled;

  /// The team lead or the office changed the times or the start place.
  final bool corrected;

  String get startOrtLabel => startPlaceLabels[startOrt] ?? startOrt;

  /// Null while the work day is still running.
  final DateTime? end;
}

/// The day review of one day.
class ReviewDay {
  ReviewDay(this.day, this.visits, {this.workDays = const []});

  final DateTime day;
  final List<ReviewVisit> visits;
  final List<ReviewWorkDay> workDays;

  /// The visits of this day without those that carry no Besonderheit.
  ReviewDay onlyBesonderheit() => ReviewDay(
    day,
    visits.where((v) => v.hasBesonderheit).toList(),
    workDays: workDays,
  );

  Iterable<ReviewVisit> get releasable => visits.where((v) => v.canRelease);
  int get reviewedCount => visits.where((v) => v.reviewed).length;
}

/// What a bulk release did: how many visits it released and why it left the
/// others.
class ReleaseResult {
  ReleaseResult({required this.released, this.refusals = const []});

  ReleaseResult.fromJson(Json data)
    : released = (data['released'] as List<dynamic>? ?? const []).length,
      refusals = [
        for (final r in jsonRows(data['refused'])) r['message'] as String,
      ];

  final int released;

  /// The German reason of each refused visit.
  final List<String> refusals;
}
