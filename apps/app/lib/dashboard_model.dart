import 'models.dart';
import 'utilization_model.dart';

/// Period and scope of the dashboard; empty strings mean "all".
class DashboardQuery {
  const DashboardQuery({
    required this.month,
    this.team = '',
    this.location = '',
  });

  /// First day of the month.
  final DateTime month;
  final String team;
  final String location;

  DashboardQuery copyWith({DateTime? month, String? team, String? location}) =>
      DashboardQuery(
        month: month ?? this.month,
        team: team ?? this.team,
        location: location ?? this.location,
      );

  /// The same scope for the utilization view the tiles drill down into.
  UtilizationQuery get utilization =>
      UtilizationQuery(month: month, team: team, location: location);
}

/// An employee whose approved absence covers today.
class AbsentEmployee {
  const AbsentEmployee(this.name, this.type);
  final String name;
  final String type;
  String get typeLabel => absenceTypeLabel(type);
}

/// The figures of GET /dashboard.
class DashboardSummary {
  const DashboardSummary({
    this.activeClients = 0,
    this.activeEmployees = 0,
    this.plannedHours = 0,
    this.actualHours = 0,
    this.averageUtilization = 0,
    this.openInvoices = 0,
    this.openInvoiceCents = 0,
    this.pendingAbsences = 0,
    this.absentEmployees = const [],
    this.budgetWarnings = const [],
    this.teams = const [],
    this.locations = const [],
    this.calculatedAt,
  });

  final int activeClients;
  final int activeEmployees;
  final double plannedHours;
  final double actualHours;
  final double averageUtilization;
  final int openInvoices;
  final int openInvoiceCents;
  final int pendingAbsences;

  /// Who is absent today, by name.
  final List<AbsentEmployee> absentEmployees;
  final List<BudgetWarning> budgetWarnings;
  final List<String> teams;
  final List<String> locations;
  final DateTime? calculatedAt;
}
