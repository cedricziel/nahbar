/// The start places of a work day with their labels.
const startPlaceLabels = {'home': 'Zuhause', 'office': 'Büro'};

/// The working time of a carer from the start at home or in the office until
/// she ends it, over every visit and the drives between them.
class WorkDay {
  const WorkDay({
    required this.id,
    required this.startedAt,
    required this.startOrt,
    this.endedAt,
    this.backfilled = false,
  });

  final String id;
  final DateTime startedAt;
  final DateTime? endedAt;

  /// `home` or `office`.
  final String startOrt;

  /// The carer entered the start afterwards.
  final bool backfilled;

  bool get open => endedAt == null;

  String get startOrtLabel => startPlaceLabels[startOrt] ?? startOrt;

  WorkDay endedOn(DateTime end) => WorkDay(
    id: id,
    startedAt: startedAt,
    endedAt: end.isBefore(startedAt) ? startedAt : end,
    startOrt: startOrt,
    backfilled: backfilled,
  );
}
