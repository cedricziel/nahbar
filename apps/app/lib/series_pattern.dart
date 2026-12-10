import 'package:flutter/foundation.dart' show listEquals;

/// Easter Sunday of [year] (anonymous Gregorian algorithm).
DateTime easterSunday(int year) {
  final a = year % 19;
  final b = year ~/ 100;
  final c = year % 100;
  final d = b ~/ 4;
  final e = b % 4;
  final f = (b + 8) ~/ 25;
  final g = (b - f + 1) ~/ 3;
  final h = (19 * a + b - d - g + 15) % 30;
  final i = c ~/ 4;
  final k = c % 4;
  final l = (32 + 2 * e + 2 * i - h - k) % 7;
  final m = (a + 11 * h + 22 * l) ~/ 451;
  final month = (h + l - 7 * m + 114) ~/ 31;
  final day = (h + l - 7 * m + 114) % 31 + 1;
  return DateTime(year, month, day);
}

/// The name of the statutory public holiday [day] is in North Rhine-Westphalia,
/// the same calendar as the API, or null.
String? nrwHolidayName(DateTime day) {
  const fixed = {
    (1, 1): 'Neujahr',
    (5, 1): 'Tag der Arbeit',
    (10, 3): 'Tag der Deutschen Einheit',
    (11, 1): 'Allerheiligen',
    (12, 25): '1. Weihnachtstag',
    (12, 26): '2. Weihnachtstag',
  };
  final named = fixed[(day.month, day.day)];
  if (named != null) return named;
  final easter = easterSunday(day.year);
  const moveable = {
    -2: 'Karfreitag',
    1: 'Ostermontag',
    39: 'Christi Himmelfahrt',
    50: 'Pfingstmontag',
    60: 'Fronleichnam',
  };
  for (final MapEntry(key: offset, value: name) in moveable.entries) {
    final holiday = DateTime(easter.year, easter.month, easter.day + offset);
    if (holiday.month == day.month && holiday.day == day.day) return name;
  }
  return null;
}

/// Whether [day] is a statutory public holiday in North Rhine-Westphalia.
bool isNrwHoliday(DateTime day) => nrwHolidayName(day) != null;

/// Two-letter names of the weekdays, Monday first.
const weekdayAbbreviations = ['Mo', 'Di', 'Mi', 'Do', 'Fr', 'Sa', 'So'];

/// The variants of a daily pattern (`dailyKind` of the API).
const dailyEveryN = 'every_n';
const dailyWorkdays = 'workdays';
const dailySundaysHolidays = 'sundays_holidays';
const dailyWeekendHolidays = 'weekend_holidays';

/// On which days a series runs, as the dialog edits it and the API stores it:
/// weekly (every [intervalWeeks]-th week from the Monday [anchorWeek], on
/// [weekdays] 1 = Monday … 7 = Sunday), daily ([dailyKind], with
/// [intervalDays] for every_n) or monthly ([monthOrdinal] 1 to 4 or -1 for the
/// last [monthWeekday]). [skipHolidays] makes a visit on a holiday of NRW
/// unplanned instead of binding: the office decides about it.
class SeriesRhythm {
  const SeriesRhythm(
    this.intervalWeeks,
    this.anchorWeek, {
    this.pattern = 'weekly',
    this.weekdays = const [],
    this.dailyKind = dailyEveryN,
    this.intervalDays = 1,
    this.monthOrdinal = 1,
    this.monthWeekday = 1,
    this.skipHolidays = false,
  });
  const SeriesRhythm.weekly() : this(1, null);

  final String pattern;
  final int intervalWeeks;
  final DateTime? anchorWeek;
  final List<int> weekdays;
  final String dailyKind;
  final int intervalDays;
  final int monthOrdinal;
  final int monthWeekday;
  final bool skipHolidays;

  bool get isWeekly => pattern == 'weekly';
  bool get isDaily => pattern == 'daily';
  bool get isMonthly => pattern == 'monthly';

  /// Every second week on one weekday: the 14-day series of before.
  bool get fortnightly => isWeekly && intervalWeeks == 2;

  /// The pattern counts holidays in, so skipping them makes no sense.
  bool get includesHolidays =>
      isDaily &&
      (dailyKind == dailySundaysHolidays || dailyKind == dailyWeekendHolidays);

  SeriesRhythm copyWith({
    String? pattern,
    int? intervalWeeks,
    DateTime? anchorWeek,
    List<int>? weekdays,
    String? dailyKind,
    int? intervalDays,
    int? monthOrdinal,
    int? monthWeekday,
    bool? skipHolidays,
  }) => SeriesRhythm(
    intervalWeeks ?? this.intervalWeeks,
    anchorWeek ?? this.anchorWeek,
    pattern: pattern ?? this.pattern,
    weekdays: weekdays ?? this.weekdays,
    dailyKind: dailyKind ?? this.dailyKind,
    intervalDays: intervalDays ?? this.intervalDays,
    monthOrdinal: monthOrdinal ?? this.monthOrdinal,
    monthWeekday: monthWeekday ?? this.monthWeekday,
    skipHolidays: skipHolidays ?? this.skipHolidays,
  );

  /// Whether the series runs on [day]; [validFrom] is where "jeden N. Tag"
  /// starts counting. A holiday does not stop it: see [unplannedOn].
  bool runsOn(DateTime day, DateTime validFrom) {
    final date = DateTime.utc(day.year, day.month, day.day);
    if (isDaily) {
      return switch (dailyKind) {
        dailyEveryN =>
          date
                      .difference(
                        DateTime.utc(
                          validFrom.year,
                          validFrom.month,
                          validFrom.day,
                        ),
                      )
                      .inDays %
                  (intervalDays < 1 ? 1 : intervalDays) ==
              0,
        dailyWorkdays => day.weekday <= DateTime.friday,
        dailySundaysHolidays =>
          day.weekday == DateTime.sunday || isNrwHoliday(day),
        dailyWeekendHolidays =>
          day.weekday >= DateTime.saturday || isNrwHoliday(day),
        _ => false,
      };
    }
    if (isMonthly) {
      if (day.weekday != monthWeekday) return false;
      final last =
          DateTime(day.year, day.month, day.day + 7).month != day.month;
      return monthOrdinal == -1 ? last : (day.day - 1) ~/ 7 + 1 == monthOrdinal;
    }
    if (!weekdays.contains(day.weekday)) return false;
    final anchor = anchorWeek;
    if (intervalWeeks <= 1 || anchor == null) return true;
    final monday = DateTime.utc(
      day.year,
      day.month,
      day.day - (day.weekday - 1),
    );
    final weeks =
        monday
            .difference(DateTime.utc(anchor.year, anchor.month, anchor.day))
            .inDays ~/
        7;
    return weeks % intervalWeeks == 0;
  }

  /// Visits per week on average, as the open demand counts them: a weekly
  /// pattern one per weekday every N-th week, "jeden N. Tag" 7/N, workdays 5,
  /// Sundays and holidays 1, weekend and holidays 2, monthly 12/52. Holidays
  /// and [skipHolidays] do not change it.
  double get visitsPerWeek {
    if (isDaily) {
      return switch (dailyKind) {
        dailyEveryN => 7 / (intervalDays < 1 ? 1 : intervalDays),
        dailyWorkdays => 5,
        dailySundaysHolidays => 1,
        _ => 2,
      };
    }
    if (isMonthly) return 12 / 52;
    return (weekdays.isEmpty ? 1 : weekdays.length) / intervalWeeks;
  }

  /// The weekday the API keeps with the series: the first one of a weekly
  /// pattern, the one of a monthly pattern and the one of the first day of a
  /// daily pattern.
  int weekdayFor(DateTime validFrom) {
    if (isMonthly) return monthWeekday;
    if (isDaily || weekdays.isEmpty) return validFrom.weekday;
    return weekdays.reduce((a, b) => a < b ? a : b);
  }

  /// Whether the visit of [day] is unplanned: the series runs there and the day
  /// is a holiday it skips.
  bool unplannedOn(DateTime day, DateTime validFrom) =>
      skipHolidays && isNrwHoliday(day) && runsOn(day, validFrom);

  /// The first [count] days from [from] the series has binding visits on.
  List<DateTime> nextDays(DateTime from, {int count = 5}) => [
    for (final p in preview(from, count: count))
      if (!p.unplanned) p.day,
  ];

  /// The first [count] binding days from [from] with the holidays between
  /// them, which become unplanned; those do not count towards [count].
  List<SeriesPreviewDay> preview(DateTime from, {int count = 5}) {
    final start = DateTime(from.year, from.month, from.day);
    final days = <SeriesPreviewDay>[];
    var binding = 0;
    for (var i = 0; i < 800 && binding < count; i++) {
      final day = DateTime(start.year, start.month, start.day + i);
      if (!runsOn(day, start)) continue;
      final unplanned = skipHolidays && isNrwHoliday(day);
      days.add(SeriesPreviewDay(day, unplanned: unplanned));
      if (!unplanned) binding++;
    }
    return days;
  }

  /// The short text the week view shows: „wöchentlich Mo, Do“, „alle 14 Tage“,
  /// „jeden 3. Tag“, „monatlich am 1. Mo“ …, with „ohne Feiertage“ when set.
  String get shortText {
    final days = [
      for (final d in [...weekdays]..sort()) weekdayAbbreviations[d - 1],
    ];
    final base = switch (pattern) {
      'daily' => switch (dailyKind) {
        dailyEveryN =>
          intervalDays <= 1 ? 'täglich' : 'jeden $intervalDays. Tag',
        dailyWorkdays => 'werktags',
        dailySundaysHolidays => 'sonn- und feiertags',
        _ => 'Sa, So und feiertags',
      },
      'monthly' =>
        'monatlich am ${monthOrdinal == -1 ? 'letzten' : '$monthOrdinal.'} ${weekdayAbbreviations[monthWeekday - 1]}',
      _ when intervalWeeks <= 1 => [
        'wöchentlich',
        days.join(', '),
      ].where((s) => s.isNotEmpty).join(' '),
      _ when intervalWeeks == 2 => [
        'alle 14 Tage',
        if (days.length > 1) days.join(', '),
      ].join(' '),
      _ => [
        'jede $intervalWeeks. Woche',
        days.join(', '),
      ].where((s) => s.isNotEmpty).join(' '),
    };
    return skipHolidays ? '$base, ohne Feiertage' : base;
  }

  @override
  bool operator ==(Object other) =>
      other is SeriesRhythm &&
      other.pattern == pattern &&
      other.intervalWeeks == intervalWeeks &&
      other.anchorWeek == anchorWeek &&
      listEquals(other.weekdays, weekdays) &&
      other.dailyKind == dailyKind &&
      other.intervalDays == intervalDays &&
      other.monthOrdinal == monthOrdinal &&
      other.monthWeekday == monthWeekday &&
      other.skipHolidays == skipHolidays;

  @override
  int get hashCode => Object.hash(
    pattern,
    intervalWeeks,
    anchorWeek,
    Object.hashAll(weekdays),
    dailyKind,
    intervalDays,
    monthOrdinal,
    monthWeekday,
    skipHolidays,
  );
}

/// One line of the preview of a series: a day it has a binding visit on, or a
/// holiday on which the visit becomes unplanned.
class SeriesPreviewDay {
  const SeriesPreviewDay(this.day, {this.unplanned = false});

  final DateTime day;
  final bool unplanned;

  /// The name of the holiday, null on a day that is none.
  String? get holidayName => nrwHolidayName(day);
}
