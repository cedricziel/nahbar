/// Shortest and longest duration of one visit the API accepts, in minutes.
const minCareMinutes = 15;
const maxCareMinutes = 600;

/// Most visits per week the API accepts for a weekly rhythm.
const maxCareVisits = 7;

/// How often and how long a client is cared for. A missing part is null; the
/// rhythm is the pair of [visits] per [intervalWeeks]: "wöchentlich 2x" is
/// (2, 1) and "14-tägig" is (1, 2). The service type is an entry of the
/// catalog; its name and whether it is still active come with the answer.
class CareDemand {
  const CareDemand({
    this.visits,
    this.intervalWeeks,
    this.minutes,
    this.staff = 1,
    this.serviceTypeId,
    this.serviceTypeName,
    this.serviceTypeActive = true,
  });

  final int? visits;
  final int? intervalWeeks;
  final int? minutes;
  final String? serviceTypeId;
  final String? serviceTypeName;
  final bool serviceTypeActive;

  /// How many carers a visit needs, 1 or 2.
  final int staff;

  bool get needsTwo => staff == 2;

  bool get isEmpty =>
      visits == null &&
      intervalWeeks == null &&
      minutes == null &&
      staff == 1 &&
      serviceTypeId == null;

  /// "Alltagsbegleitung", with "(inaktiv)" once the catalog entry is off.
  String? get serviceLabel => serviceTypeName == null
      ? null
      : serviceTypeActive
      ? serviceTypeName
      : '$serviceTypeName (inaktiv)';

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
    final service = serviceLabel;
    if (rhythm == null && duration == null && service == null) {
      return 'Kein Betreuungsbedarf erfasst';
    }
    final text = [
      rhythm ?? 'Rhythmus fehlt',
      duration ?? 'Dauer fehlt',
      ?service,
    ].join(', ');
    return needsTwo ? '$text, 2 Kräfte' : text;
  }

  @override
  bool operator ==(Object other) =>
      other is CareDemand &&
      other.visits == visits &&
      other.intervalWeeks == intervalWeeks &&
      other.minutes == minutes &&
      other.staff == staff &&
      other.serviceTypeId == serviceTypeId &&
      other.serviceTypeName == serviceTypeName &&
      other.serviceTypeActive == serviceTypeActive;

  @override
  int get hashCode => Object.hash(
    visits,
    intervalWeeks,
    minutes,
    staff,
    serviceTypeId,
    serviceTypeName,
    serviceTypeActive,
  );
}
