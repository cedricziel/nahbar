import 'package:flutter/foundation.dart' show listEquals;

import 'series_pattern.dart';

/// Shortest and longest duration of one visit the API accepts, in minutes.
const minCareMinutes = 15;
const maxCareMinutes = 600;

/// Most visits per week the API accepts for a weekly rhythm.
const maxCareVisits = 7;

/// How often and how long a client is cared for. A missing part is null; the
/// weekly rhythm (the default [pattern], an empty string) is the pair of
/// [visits] per [intervalWeeks]: "wöchentlich 2x" is (2, 1) and "14-tägig" is
/// (1, 2), optionally with [weekdays] as wish days, as many as visits. The
/// patterns 'daily' (with [dailyKind] and [intervalDays]) and 'monthly' (the
/// [monthOrdinal]-th [weekday]) and 'on_demand' carry their own fields;
/// [skipHolidays] drops the holidays of NRW. The service type is an entry of
/// the catalog; its name and whether it is still active come with the answer.
class CareDemand {
  const CareDemand({
    this.visits,
    this.intervalWeeks,
    this.minutes,
    this.staff = 1,
    this.serviceTypeId,
    this.serviceTypeName,
    this.serviceTypeActive = true,
    this.pattern = '',
    this.weekdays = const [],
    this.dailyKind = '',
    this.intervalDays,
    this.monthOrdinal,
    this.weekday,
    this.skipHolidays = false,
  });

  final int? visits;
  final int? intervalWeeks;
  final int? minutes;

  /// '' (weekly), 'daily', 'monthly' or 'on_demand'.
  final String pattern;
  final List<int> weekdays;
  final String dailyKind;
  final int? intervalDays;
  final int? monthOrdinal;
  final int? weekday;
  final bool skipHolidays;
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
      serviceTypeId == null &&
      pattern.isEmpty &&
      weekdays.isEmpty &&
      !skipHolidays;

  bool get onDemand => pattern == 'on_demand';

  /// The daily or monthly pattern as a series rhythm; null for the others.
  SeriesRhythm? get _seriesRhythm => switch (pattern) {
    'daily' => SeriesRhythm(
      1,
      null,
      pattern: 'daily',
      dailyKind: dailyKind.isEmpty ? dailyEveryN : dailyKind,
      intervalDays: intervalDays ?? 1,
      skipHolidays: skipHolidays,
    ),
    'monthly' when monthOrdinal != null && weekday != null => SeriesRhythm(
      1,
      null,
      pattern: 'monthly',
      monthOrdinal: monthOrdinal!,
      monthWeekday: weekday!,
      skipHolidays: skipHolidays,
    ),
    _ => null,
  };

  /// Visits per week on average; null for "nach Bedarf" or an incomplete
  /// rhythm. A weekly demand of n visits every N-th week is n/N.
  double? get visitsPerWeek {
    if (pattern.isEmpty) {
      final count = visits;
      final weeks = intervalWeeks;
      return count == null || weeks == null ? null : count / weeks;
    }
    return _seriesRhythm?.visitsPerWeek;
  }

  /// "Alltagsbegleitung", with "(inaktiv)" once the catalog entry is off.
  String? get serviceLabel => serviceTypeName == null
      ? null
      : serviceTypeActive
      ? serviceTypeName
      : '$serviceTypeName (inaktiv)';

  /// "wöchentlich 2x (Mo, Do)", "14-tägig", "werktags, ohne Feiertage",
  /// "nach Bedarf" …; null while no rhythm is recorded.
  String? get rhythmLabel {
    if (onDemand) return 'nach Bedarf';
    if (pattern.isNotEmpty) return _seriesRhythm?.shortText;
    final count = visits;
    final weeks = intervalWeeks;
    if (count == null || weeks == null) return null;
    var text = switch (weeks) {
      2 when count == 1 => '14-tägig',
      1 => 'wöchentlich ${count}x',
      _ => 'jede $weeks. Woche ${count}x',
    };
    if (weekdays.isNotEmpty) {
      final days = [...weekdays]..sort();
      text += ' (${days.map((d) => weekdayAbbreviations[d - 1]).join(', ')})';
    }
    return skipHolidays ? '$text, ohne Feiertage' : text;
  }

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
      other.serviceTypeActive == serviceTypeActive &&
      other.pattern == pattern &&
      listEquals(other.weekdays, weekdays) &&
      other.dailyKind == dailyKind &&
      other.intervalDays == intervalDays &&
      other.monthOrdinal == monthOrdinal &&
      other.weekday == weekday &&
      other.skipHolidays == skipHolidays;

  @override
  int get hashCode => Object.hash(
    visits,
    intervalWeeks,
    minutes,
    staff,
    serviceTypeId,
    serviceTypeName,
    serviceTypeActive,
    pattern,
    Object.hashAll(weekdays),
    dailyKind,
    intervalDays,
    monthOrdinal,
    weekday,
    skipHolidays,
  );
}

/// Most slots ("Einsätze") a client can have.
const maxCareSlots = 4;

/// One Einsatz of a client's care demand: a demand of its own with a label,
/// an optional start time or time window and a regular carer (Stammkraft).
/// A client with one slot without label, time and carer looks as before.
class CareSlot {
  const CareSlot({
    this.id = '',
    this.position = 1,
    this.label = '',
    this.demand = const CareDemand(),
    this.timeFrom,
    this.timeTo,
    this.employeeId,
    this.employeeName,
    this.employeeActive = true,
  });

  /// Empty for a slot that is not stored yet.
  final String id;
  final int position;
  final String label;
  final CareDemand demand;

  /// `HH:MM`; with [timeTo] a window, alone the start time. Null for none.
  final String? timeFrom;
  final String? timeTo;
  final String? employeeId;
  final String? employeeName;
  final bool employeeActive;

  /// The label, or "Einsatz 2" while none is set.
  String get displayLabel => label.isEmpty ? 'Einsatz $position' : label;

  /// "ab 08:00", "17:30–19:00", or null without a time.
  String? get timeLabel => timeLabelOf(timeFrom, timeTo);

  /// "Petra Kaiser", with "(ausgeschieden)" once the carer left.
  String? get employeeLabel => employeeName == null
      ? null
      : employeeActive
      ? employeeName
      : '$employeeName (ausgeschieden)';

  /// Whether the slot says nothing beyond its demand: no label of its own, no
  /// time, no regular carer. The client page then shows it like a plain demand.
  bool get isPlain =>
      (label.isEmpty || label == 'Einsatz $position') &&
      timeFrom == null &&
      timeTo == null &&
      employeeId == null;

  /// What the client page shows: the demand plus time and regular carer.
  String get summary {
    final extras = [
      ?timeLabel,
      if (employeeLabel != null) 'Stammkraft $employeeLabel',
    ];
    return [demand.label, ...extras].join(', ');
  }

  CareSlot copyWith({
    String? label,
    CareDemand? demand,
    Object? timeFrom = _keep,
    Object? timeTo = _keep,
    Object? employeeId = _keep,
    Object? employeeName = _keep,
  }) => CareSlot(
    id: id,
    position: position,
    label: label ?? this.label,
    demand: demand ?? this.demand,
    timeFrom: identical(timeFrom, _keep) ? this.timeFrom : timeFrom as String?,
    timeTo: identical(timeTo, _keep) ? this.timeTo : timeTo as String?,
    employeeId: identical(employeeId, _keep)
        ? this.employeeId
        : employeeId as String?,
    employeeName: identical(employeeName, _keep)
        ? this.employeeName
        : employeeName as String?,
    employeeActive: employeeActive,
  );

  @override
  bool operator ==(Object other) =>
      other is CareSlot &&
      other.id == id &&
      other.position == position &&
      other.label == label &&
      other.demand == demand &&
      other.timeFrom == timeFrom &&
      other.timeTo == timeTo &&
      other.employeeId == employeeId &&
      other.employeeName == employeeName &&
      other.employeeActive == employeeActive;

  @override
  int get hashCode => Object.hash(
    id,
    position,
    label,
    demand,
    timeFrom,
    timeTo,
    employeeId,
    employeeName,
    employeeActive,
  );
}

const Object _keep = Object();

/// "ab 08:00" for a start time, "17:30–19:00" for a window, else null.
String? timeLabelOf(String? from, String? to) => from == null
    ? null
    : to == null
    ? 'ab $from'
    : '$from–$to';
