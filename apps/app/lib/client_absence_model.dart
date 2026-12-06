/// Why a client is away.
const absenceReasons = {
  'krankenhaus': 'Krankenhaus',
  'reha': 'Reha',
  'urlaub': 'Urlaub',
  'sonstiges': 'Sonstiges',
};

/// A planned absence of a client: from [start] to [end], both days included.
class ClientAbsence {
  ClientAbsence({
    required this.id,
    required this.start,
    required this.end,
    required this.reason,
  });

  final String id;
  final DateTime start;
  final DateTime end;

  /// A key of [absenceReasons].
  final String reason;

  String get reasonLabel => absenceReasons[reason] ?? reason;
}

/// What capturing, changing or lifting an absence did to the client's visits.
class ClientAbsenceResult {
  ClientAbsenceResult({
    required this.absence,
    required this.suspended,
    required this.undecided,
    this.reinstated = 0,
  });

  final ClientAbsence absence;

  /// Visits the absence suspended.
  final int suspended;

  /// Visits planned again because an absence no longer covers them.
  final int reinstated;

  /// Starts of today's and earlier visits the office still has to decide on.
  final List<DateTime> undecided;
}
