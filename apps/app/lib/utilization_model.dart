import 'models.dart';

/// Warning thresholds shared with the API: below [underUtilizedBelow] percent an
/// employee is under-utilized, above [overUtilizedAbove] over-utilized.
const underUtilizedBelow = 70.0;
const overUtilizedAbove = 100.0;

/// Status of [hours] against [target] as the API reports it: `unterausgelastet`,
/// `ok`, `ueberausgelastet` or `informativ` when there is no target.
String utilizationStatus(double hours, double target) {
  if (target <= 0) return 'informativ';
  final percent = hours / target * 100;
  if (percent < underUtilizedBelow) return 'unterausgelastet';
  if (percent > overUtilizedAbove) return 'ueberausgelastet';
  return 'ok';
}

/// Filters of the utilization view; empty strings mean "all".
class UtilizationQuery {
  const UtilizationQuery({
    required this.month,
    this.team = '',
    this.employmentType = '',
    this.location = '',
    this.to,
  });

  /// First day of the month.
  final DateTime month;

  /// First day of the last month of a range that starts at [month]; null for
  /// a single month.
  final DateTime? to;
  final String team;
  final String employmentType;
  final String location;

  UtilizationQuery copyWith({
    DateTime? month,
    String? team,
    String? employmentType,
    String? location,
    DateTime? to,
    bool singleMonth = false,
  }) => UtilizationQuery(
    to: singleMonth ? null : to ?? this.to,
    month: month ?? this.month,
    team: team ?? this.team,
    employmentType: employmentType ?? this.employmentType,
    location: location ?? this.location,
  );
}

class UtilizationRow {
  const UtilizationRow({
    required this.employeeId,
    required this.name,
    required this.team,
    required this.employmentType,
    required this.targetHours,
    required this.plannedHours,
    required this.actualHours,
    required this.utilization,
    required this.status,
    this.location = '',
  });

  final String employeeId;
  final String name;
  final String team;
  final String location;
  final String employmentType;
  final double targetHours;
  final double plannedHours;
  final double actualHours;
  final double utilization;
  final String status;

  String get firstName => name.split(' ').first;
  String get lastName => name.split(' ').last;
  double get variance => actualHours - targetHours;

  /// Planned against target hours.
  double get planVariance => plannedHours - targetHours;
  bool get under => status == 'unterausgelastet';
  bool get over => status == 'ueberausgelastet';
  String get statusLabel => switch (status) {
    'unterausgelastet' => 'Unterausgelastet',
    'ueberausgelastet' => 'Überausgelastet',
    'ok' => 'Im Ziel',
    _ => 'Ohne Soll',
  };
}

class UtilizationReport {
  const UtilizationReport({
    required this.rows,
    required this.totalTarget,
    required this.totalPlanned,
    required this.totalActual,
    required this.average,
    this.teams = const [],
    this.locations = const [],
    this.calculatedAt,
  });

  final List<UtilizationRow> rows;
  final double totalTarget;
  final double totalPlanned;
  final double totalActual;
  final double average;

  /// Filter options the caller may choose from.
  final List<String> teams;
  final List<String> locations;
  final DateTime? calculatedAt;
}

class UtilizationVisit {
  const UtilizationVisit({
    required this.clientName,
    required this.serviceName,
    required this.start,
    required this.status,
    required this.plannedHours,
    required this.actualHours,
  });

  final String clientName;
  final String serviceName;
  final DateTime start;
  final String status;
  final double plannedHours;
  final double actualHours;
}

/// The visits and absences behind one employee's monthly numbers.
class UtilizationDetail {
  const UtilizationDetail({required this.visits, required this.absences});
  final List<UtilizationVisit> visits;
  final List<Absence> absences;
}

/// Builds the report from locally held employees, used in demo mode.
UtilizationReport demoUtilization(
  List<Employee> employees,
  UtilizationQuery query,
) {
  bool wanted(Employee e) =>
      e.active &&
      (query.team.isEmpty || e.team == query.team) &&
      (query.employmentType.isEmpty ||
          e.employmentType == query.employmentType) &&
      (query.location.isEmpty || e.location == query.location);
  final rows = [
    for (final e in employees.where(wanted))
      UtilizationRow(
        employeeId: e.id,
        name: e.name,
        team: e.team,
        location: e.location,
        employmentType: e.employmentType,
        targetHours: e.targetHours,
        plannedHours: e.plannedHours,
        actualHours: e.actualHours,
        utilization: e.utilization,
        status: utilizationStatus(e.actualHours, e.targetHours),
      ),
  ];
  double sum(double Function(UtilizationRow) of) =>
      rows.fold(0, (total, r) => total + of(r));
  final target = sum((r) => r.targetHours);
  final actual = sum((r) => r.actualHours);
  List<String> options(String Function(Employee) of) => {
    for (final e in employees.where((e) => e.active))
      if (of(e).isNotEmpty) of(e),
  }.toList()..sort();
  return UtilizationReport(
    rows: rows,
    totalTarget: target,
    totalPlanned: sum((r) => r.plannedHours),
    totalActual: actual,
    average: target == 0 ? 0 : actual / target * 100,
    teams: options((e) => e.team),
    locations: options((e) => e.location),
  );
}
