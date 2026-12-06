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

  String get startOrtLabel => startOrt == 'office' ? 'Büro' : 'Zuhause';
}
