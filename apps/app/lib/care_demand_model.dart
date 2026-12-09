/// Shortest and longest duration of one visit the API accepts, in minutes.
const minCareMinutes = 15;
const maxCareMinutes = 600;

/// Most visits per week the API accepts for a weekly rhythm.
const maxCareVisits = 7;

/// How often and how long a client is cared for. A missing part is null; the
/// rhythm is the pair of [visits] per [intervalWeeks]: "wöchentlich 2x" is
/// (2, 1) and "14-tägig" is (1, 2).
class CareDemand {
  const CareDemand({
    this.visits,
    this.intervalWeeks,
    this.minutes,
    this.staff = 1,
  });

  final int? visits;
  final int? intervalWeeks;
  final int? minutes;

  /// How many carers a visit needs, 1 or 2.
  final int staff;

  bool get needsTwo => staff == 2;

  bool get isEmpty =>
      visits == null && intervalWeeks == null && minutes == null && staff == 1;

  /// "wöchentlich 2x" or "14-tägig"; null while no rhythm is recorded.
  String? get rhythmLabel => switch ((visits, intervalWeeks)) {
    (_, 2) => '14-tägig',
    (final count?, 1) => 'wöchentlich ${count}x',
    _ => null,
  };

  /// What the client page shows, e.g. "wöchentlich 2x, je 90 Minuten".
  String get label {
    final rhythm = rhythmLabel;
    final duration = minutes == null ? null : 'je $minutes Minuten';
    if (rhythm == null && duration == null) {
      return 'Kein Betreuungsbedarf erfasst';
    }
    final text = '${rhythm ?? 'Rhythmus fehlt'}, ${duration ?? 'Dauer fehlt'}';
    return needsTwo ? '$text, 2 Kräfte' : text;
  }

  @override
  bool operator ==(Object other) =>
      other is CareDemand &&
      other.visits == visits &&
      other.intervalWeeks == intervalWeeks &&
      other.minutes == minutes &&
      other.staff == staff;

  @override
  int get hashCode => Object.hash(visits, intervalWeeks, minutes, staff);
}
