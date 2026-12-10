import 'models.dart';
import 'open_demand_model.dart' show round2;

/// A difference of planned hours above this many hours marks a carer as
/// unevenly distributed. The API holds the same limit.
const unevenAboveHours = 2.0;

/// Monday of week A, the odd calendar week, of the pair that [day] belongs to:
/// an even week leads back to the odd week before it.
DateTime weekPairStart(DateTime day) {
  final monday = DateTime(day.year, day.month, day.day - (day.weekday - 1));
  return isoWeekNumber(monday).isEven
      ? DateTime(monday.year, monday.month, monday.day - 7)
      : monday;
}

/// Week A of the pair before the one that starts on [weekA].
DateTime previousWeekPair(DateTime weekA) =>
    weekPairStart(DateTime(weekA.year, weekA.month, weekA.day - 7));

/// Week A of the pair after the one that starts on [weekA].
DateTime nextWeekPair(DateTime weekA) =>
    weekPairStart(DateTime(weekA.year, weekA.month, weekA.day + 14));

/// "KW 1" for the week that starts on [monday].
String calendarWeekLabel(DateTime monday) => 'KW ${isoWeekNumber(monday)}';

/// A difference of hours with its sign, "+3,0 Std.", "0,0 Std." or "−2,0 Std.".
String differenceHours(double difference) {
  final number = difference.abs().toStringAsFixed(1).replaceAll('.', ',');
  final sign = switch (difference) {
    > 0 => '+',
    < 0 => '−',
    _ => '',
  };
  return '$sign$number Std.';
}

/// Target, planned and worked hours of one carer in one week.
class WeekHours {
  const WeekHours({
    required this.target,
    required this.planned,
    required this.actual,
  });

  static const zero = WeekHours(target: 0, planned: 0, actual: 0);

  final double target;
  final double planned;
  final double actual;

  WeekHours operator +(WeekHours other) => WeekHours(
    target: target + other.target,
    planned: planned + other.planned,
    actual: actual + other.actual,
  );

  WeekHours get rounded => WeekHours(
    target: round2(target),
    planned: _round1(planned),
    actual: _round1(actual),
  );
}

class TwoWeeksQuery {
  const TwoWeeksQuery({
    required this.week,
    this.team = '',
    this.employmentType = '',
    this.location = '',
  });

  /// Monday of the week the pair is looked up for.
  final DateTime week;
  final String team;
  final String employmentType;
  final String location;

  TwoWeeksQuery copyWith({
    DateTime? week,
    String? team,
    String? employmentType,
    String? location,
  }) => TwoWeeksQuery(
    week: week ?? this.week,
    team: team ?? this.team,
    employmentType: employmentType ?? this.employmentType,
    location: location ?? this.location,
  );
}

class TwoWeeksRow {
  const TwoWeeksRow({
    required this.employeeId,
    required this.name,
    required this.team,
    required this.a,
    required this.b,
    required this.plannedDifference,
    required this.uneven,
    this.location = '',
    this.employmentType = '',
  });

  final String employeeId;
  final String name;
  final String team;
  final String location;
  final String employmentType;
  final WeekHours a;
  final WeekHours b;

  /// Planned hours of week A minus those of week B.
  final double plannedDifference;
  final bool uneven;
}

class TwoWeeksReport {
  const TwoWeeksReport({
    required this.weekA,
    required this.weekB,
    required this.rows,
    this.teams = const [],
    this.locations = const [],
  });

  /// Mondays of the two weeks.
  final DateTime weekA;
  final DateTime weekB;
  final List<TwoWeeksRow> rows;

  /// Filter options the caller may choose from.
  final List<String> teams;
  final List<String> locations;
}

/// The report computed from the local employees and series, for the demo
/// session: the weekly hours are the target, planned hours come from the
/// series that run in each week, and nothing has been worked yet.
TwoWeeksReport demoTwoWeeks(
  List<Employee> employees,
  List<Assignment> series,
  TwoWeeksQuery query,
) {
  final weekA = weekPairStart(query.week);
  final weekB = DateTime(weekA.year, weekA.month, weekA.day + 7);
  double plannedIn(String employeeId, DateTime monday) {
    var hours = 0.0;
    for (final slot in series.where((s) => s.employeeId == employeeId)) {
      final from = DateTime.tryParse(slot.validFrom);
      final to = DateTime.tryParse(slot.validTo);
      final length = _clockMinutes(slot.end) - _clockMinutes(slot.start);
      for (var i = 0; i < 7; i++) {
        final day = DateTime(monday.year, monday.month, monday.day + i);
        final inside =
            (from == null || !day.isBefore(from)) &&
            (to == null || !day.isAfter(to));
        if (inside && slot.rhythm.runsOn(day, from ?? monday)) {
          hours += length / 60;
        }
      }
    }
    return hours;
  }

  WeekHours weekOf(Employee e, DateTime monday) => WeekHours(
    target: e.weeklyHours,
    planned: plannedIn(e.id, monday),
    actual: 0,
  ).rounded;

  bool wanted(Employee e) =>
      e.active &&
      (query.team.isEmpty || e.team == query.team) &&
      (query.employmentType.isEmpty ||
          e.employmentType == query.employmentType) &&
      (query.location.isEmpty || e.location == query.location);
  final rows = <TwoWeeksRow>[];
  for (final e in employees.where(wanted)) {
    final a = weekOf(e, weekA);
    final b = weekOf(e, weekB);
    final difference = _round1(a.planned - b.planned);
    rows.add(
      TwoWeeksRow(
        employeeId: e.id,
        name: e.name,
        team: e.team,
        location: e.location,
        employmentType: e.employmentType,
        a: a,
        b: b,
        plannedDifference: difference,
        uneven: difference.abs() > unevenAboveHours,
      ),
    );
  }
  List<String> options(String Function(Employee) of) => {
    for (final e in employees.where((e) => e.active))
      if (of(e).isNotEmpty) of(e),
  }.toList()..sort();
  return TwoWeeksReport(
    weekA: weekA,
    weekB: weekB,
    rows: rows,
    teams: options((e) => e.team),
    locations: options((e) => e.location),
  );
}

double _round1(double value) => (value * 10).roundToDouble() / 10;

int _clockMinutes(String time) {
  final parts = time.split(':');
  return int.parse(parts[0]) * 60 + int.parse(parts[1]);
}
