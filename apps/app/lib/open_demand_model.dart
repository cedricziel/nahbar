import 'api_mapping.dart' show apiDate;
import 'care_demand_model.dart';
import 'models.dart';

/// A client whose series do not cover the care demand in one week. All figures
/// are per week: a 14-day series counts half its visits and minutes in every
/// week, also in the one it does not run in.
class OpenDemand {
  const OpenDemand({
    required this.clientId,
    required this.clientName,
    required this.city,
    required this.demand,
    required this.neededVisits,
    required this.plannedVisits,
    required this.neededMinutes,
    required this.plannedMinutes,
    this.incompletePairs = 0,
    this.slotId,
    this.slotLabel = '',
    this.timeFrom,
    this.timeTo,
    this.employeeId,
    this.employeeName,
    this.employeeActive = true,
    this.unassignedSeries = 0,
    this.lat,
    this.lng,
  });

  final String clientId;
  final String clientName;
  final String city;
  final CareDemand demand;
  final double neededVisits;
  final double plannedVisits;

  /// Null while the client's demand has no duration.
  final double? neededMinutes;
  final double plannedMinutes;

  /// Double-staffed series of the week that lost one of their two carers.
  final int incompletePairs;

  /// The Einsatz this entry is about; null in the demo, which has none.
  final String? slotId;
  final String slotLabel;
  final String? timeFrom;
  final String? timeTo;

  /// The regular carer of the Einsatz.
  final String? employeeId;
  final String? employeeName;
  final bool employeeActive;

  /// Series of the client that belong to none of its Einsätze.
  final int unassignedSeries;

  /// Where the client lives, for planning by distance.
  final double? lat;
  final double? lng;

  /// "morgens", or a dash while the Einsatz has no label of its own.
  String get slotName => slotLabel.isEmpty ? '–' : slotLabel;

  /// "ab 08:00", "17:30–19:00", or an empty string without a time.
  String get timeText => timeLabelOf(timeFrom, timeTo) ?? '';

  /// The regular carer, with "(ausgeschieden)" once they left; empty if none.
  String get regularCarer => employeeName == null
      ? ''
      : employeeActive
      ? employeeName!
      : '$employeeName (ausgeschieden)';

  bool get durationKnown => neededMinutes != null;

  double get missingVisits =>
      (neededVisits - plannedVisits).clamp(0, double.infinity);

  /// Null without a duration, else what the series still lack.
  double? get missingMinutes => neededMinutes == null
      ? null
      : (neededMinutes! - plannedMinutes).clamp(0, double.infinity);

  /// The service type of the demand, or "Nicht erfasst".
  String get serviceType => demand.serviceTypeName ?? 'Nicht erfasst';

  /// "wöchentlich 2x", "14-tägig", or "Rhythmus fehlt".
  String get rhythm => demand.rhythmLabel ?? 'Rhythmus fehlt';
}

/// Rounds to two decimals, as open demand compares and shows its figures.
double round2(double value) => (value * 100).roundToDouble() / 100;

/// A count of visits or minutes as the list shows it: rounded to two
/// decimals, without trailing zeros ("2,33", "0,5", "140").
String amountDe(double value) {
  final text = round2(value).toStringAsFixed(2);
  final trimmed = text.contains('.')
      ? text.replaceFirst(RegExp(r'\.?0+$'), '')
      : text;
  return trimmed.replaceAll('.', ',');
}

/// "1 von 2 Besuchen je Woche" as the spec words it.
String visitsCoverage(OpenDemand d) {
  final needed = amountDe(d.neededVisits);
  return '${amountDe(d.plannedVisits)} von $needed '
      '${needed == '1' ? 'Besuch' : 'Besuchen'} je Woche';
}

/// "90 von 180 Minuten je Woche", or null while the duration is unknown.
String? minutesCoverage(OpenDemand d) => d.neededMinutes == null
    ? null
    : '${amountDe(d.plannedMinutes)} von ${amountDe(d.neededMinutes!)} '
          'Minuten je Woche';

/// The open demand computed from local data, for the demo session. A series
/// counts when it is active, touches the week of [monday] and belongs to the
/// client; one running every second week counts half.
List<OpenDemand> demoOpenDemand(
  List<Client> clients,
  List<Assignment> series,
  DateTime monday,
) {
  final weekEnd = DateTime(monday.year, monday.month, monday.day + 6);
  bool touches(Assignment a) =>
      (a.validFrom.isEmpty ||
          DateTime.parse(a.validFrom).compareTo(weekEnd) <= 0) &&
      (a.validTo.isEmpty || DateTime.parse(a.validTo).compareTo(monday) >= 0);
  int minutesOf(Assignment a) => _clock(a.end) - _clock(a.start);

  final open = <OpenDemand>[];
  for (final client in clients) {
    if (client.status != 'active') continue;
    final slots = client.slots;
    for (final slot in slots) {
      final demand = slot.demand;
      final rate = demand.visitsPerWeek;
      if (demand.isEmpty || rate == null) continue;
      // With several Einsätze a series counts for the one whose start time or
      // window holds its start; a single Einsatz takes them all.
      bool belongs(Assignment a) =>
          slots.length == 1 || _startsIn(slot, a.start);
      final mine = series.where(
        (a) => a.clientId == client.id && touches(a) && belongs(a),
      );
      final plannedVisits = round2(
        mine.fold<double>(0, (sum, a) => sum + a.rhythm.visitsPerWeek),
      );
      final plannedMinutes = round2(
        mine.fold<double>(
          0,
          (sum, a) => sum + minutesOf(a) * a.rhythm.visitsPerWeek,
        ),
      );
      final neededVisits = round2(rate);
      final minutes = demand.minutes;
      final neededMinutes = minutes == null ? null : round2(rate * minutes);
      if (plannedVisits < neededVisits ||
          (neededMinutes != null && plannedMinutes < neededMinutes)) {
        open.add(
          OpenDemand(
            clientId: client.id,
            clientName: client.name,
            city: client.city,
            demand: demand,
            neededVisits: neededVisits,
            plannedVisits: plannedVisits,
            neededMinutes: neededMinutes,
            plannedMinutes: plannedMinutes,
            slotId: slot.id.isEmpty ? null : slot.id,
            slotLabel: slots.length == 1 && slot.isPlain
                ? ''
                : slot.displayLabel,
            timeFrom: slot.timeFrom,
            timeTo: slot.timeTo,
            employeeId: slot.employeeId,
            employeeName: slot.employeeName,
            employeeActive: slot.employeeActive,
          ),
        );
      }
    }
  }
  open.sort((a, b) => a.clientName.compareTo(b.clientName));
  return open;
}

bool _startsIn(CareSlot slot, String start) {
  final from = slot.timeFrom;
  if (from == null) return false;
  final to = slot.timeTo;
  return to == null
      ? from == start
      : from.compareTo(start) <= 0 && start.compareTo(to) <= 0;
}

int _clock(String time) {
  final parts = time.split(':');
  return int.parse(parts[0]) * 60 + int.parse(parts[1]);
}

/// What the office chooses when it plans a care demand into series: weekdays
/// 1 (Monday) to 7, the start (`HH:MM`), the end only for a demand without a
/// duration, the first day and, for a 14-day demand, the start week.
class CareSeriesChoice {
  const CareSeriesChoice({
    required this.weekdays,
    required this.start,
    required this.validFrom,
    this.end,
    this.anchorWeek,
    this.employeeId,
    this.serviceTypeId,
    this.secondEmployeeId,
    this.excludeEmployeeId,
    this.slotId,
    this.intervalWeeks,
  });

  final List<int> weekdays;
  final String start;
  final String? end;
  final DateTime validFrom;
  final DateTime? anchorWeek;
  final String? employeeId;
  final String? serviceTypeId;

  /// The second carer of a client who needs two.
  final String? secondEmployeeId;

  /// A carer to leave out of the suggestions: the first carer, when the
  /// suggestions are for the second.
  final String? excludeEmployeeId;

  /// The Einsatz of the client this plans; null for the first one.
  final String? slotId;

  /// 1 or 2 weeks, to override the rhythm of a weekly or 14-day demand; null
  /// keeps the rhythm of the demand.
  final int? intervalWeeks;

  /// The query of the candidates request.
  Map<String, String> toQuery() => {
    'excludeEmployeeId': ?excludeEmployeeId,
    'slotId': ?slotId,
    'weekdays': (weekdays.toList()..sort()).join(','),
    'start': start,
    'end': ?end,
    'validFrom': apiDate(validFrom),
    if (anchorWeek != null) 'anchorWeek': apiDate(anchorWeek!),
  };

  /// The body of the request that creates the series.
  Map<String, Object?> toJson() => {
    'slotId': ?slotId,
    'employeeId': employeeId,
    'secondEmployeeId': ?secondEmployeeId,
    'serviceTypeId': serviceTypeId,
    'weekdays': weekdays.toList()..sort(),
    'startTime': start,
    'endTime': end,
    'validFrom': apiDate(validFrom),
    if (anchorWeek != null) 'anchorWeek': apiDate(anchorWeek!),
    'intervalWeeks': ?intervalWeeks,
  };

  CareSeriesChoice withEmployee(
    String? employee,
    String? service, {
    String? second,
  }) => CareSeriesChoice(
    weekdays: weekdays,
    start: start,
    end: end,
    validFrom: validFrom,
    anchorWeek: anchorWeek,
    employeeId: employee,
    serviceTypeId: service,
    secondEmployeeId: second,
    slotId: slotId,
    intervalWeeks: intervalWeeks,
  );

  /// The same choice, asking for suggestions without [employee].
  CareSeriesChoice excluding(String? employee) => CareSeriesChoice(
    weekdays: weekdays,
    start: start,
    end: end,
    validFrom: validFrom,
    anchorWeek: anchorWeek,
    excludeEmployeeId: employee,
    slotId: slotId,
  );
}

/// The end of a visit that starts at [start] (`HH:MM`) and lasts [minutes],
/// or null when it would pass midnight or [start] is not a time.
String? careSeriesEnd(String start, int minutes) {
  final parts = start.split(':');
  if (parts.length != 2) return null;
  final from = (int.tryParse(parts[0]), int.tryParse(parts[1]));
  if (from.$1 == null || from.$2 == null) return null;
  final total = from.$1! * 60 + from.$2! + minutes;
  if (total >= 24 * 60) return null;
  return '${(total ~/ 60).toString().padLeft(2, '0')}:${(total % 60).toString().padLeft(2, '0')}';
}

/// Whether the demand becomes exactly one series with its own pattern (daily
/// or monthly), so the office is not asked for weekdays.
bool careSeriesIsSingle(OpenDemand demand) =>
    demand.demand.pattern == 'daily' || demand.demand.pattern == 'monthly';

/// Whether the series start counting from a start week: every N-th week from
/// the second.
bool careSeriesNeedsAnchor(OpenDemand demand) =>
    demand.demand.pattern.isEmpty && (demand.demand.intervalWeeks ?? 1) >= 2;

/// How many weekdays the office may choose for [demand]: as many as visits
/// miss per N weeks (a series counts one visit per N weeks); for a daily or
/// monthly demand one series while nothing of it is planned.
int careSeriesWeekdayLimit(OpenDemand demand) {
  final rate = demand.demand.visitsPerWeek ?? 0;
  if (careSeriesIsSingle(demand)) {
    return demand.missingVisits + 0.01 >= rate ? 1 : 0;
  }
  final weeks = demand.demand.intervalWeeks ?? 1;
  return ((demand.missingVisits + 0.01) * weeks + 1e-9).floor();
}
