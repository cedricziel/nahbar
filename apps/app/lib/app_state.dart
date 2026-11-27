import 'package:flutter/foundation.dart';

import 'demo_data.dart';
import 'models.dart';

class AppState extends ChangeNotifier {
  final List<Client> clients = demoClients();
  final List<Employee> employees = demoEmployees();
  final List<ServiceType> serviceTypes = demoServiceTypes();
  final List<Payer> payers = demoPayers();
  late final List<Assignment> assignments = demoAssignments(clients);
  final List<Visit> visits = demoVisits();
  final List<Absence> absences = demoAbsences();
  late final List<Invoice> invoices = demoInvoices(clients);
  final List<Trip> trips = demoTrips();
  final List<TravelStatement> statements = demoStatements();

  String userName = 'Sabine Weber';
  String role = 'Büro / Verwaltung';
  String tenant = 'Lebensnah Betreuung Düsseldorf';
  int pendingSync = 2;
  bool online = true;

  int get openInvoices => invoices.where((i) => i.status == 'issued').length;
  int get openInvoiceCents => invoices
      .where((i) => i.status == 'issued')
      .fold(0, (sum, i) => sum + i.totalCents);
  int get pendingAbsences =>
      absences.where((a) => a.status == 'requested').length;
  List<BudgetWarning> get budgetWarnings =>
      clients
          .where((c) => c.status == 'active' && c.budgetPercent >= 80)
          .map((c) => BudgetWarning(c.name, c.budgetCents, c.usedCents))
          .toList()
        ..sort((a, b) => b.percent.compareTo(a.percent));
  double get averageUtilization {
    final active = employees.where((e) => e.targetHours > 0).toList();
    if (active.isEmpty) return 0;
    return active.fold<double>(0, (sum, e) => sum + e.utilization) /
        active.length;
  }

  void approveAbsence(String id) {
    final a = absences.firstWhere((x) => x.id == id);
    a.status = 'approved';
    notifyListeners();
  }

  void rejectAbsence(String id) {
    final a = absences.firstWhere((x) => x.id == id);
    a.status = 'rejected';
    notifyListeners();
  }

  void issueInvoice(String id) {
    final inv = invoices.firstWhere((x) => x.id == id);
    if (inv.status != 'draft') return;
    inv.issuedAt = DateTime.now();
    inv.status = 'issued';
    if (inv.number == '—') {
      final count = invoices.where((i) => i.number.startsWith('RE-')).length;
      inv.number =
          'RE-${DateTime.now().year}-${(count + 1).toString().padLeft(4, '0')}';
    }
    notifyListeners();
  }

  void payInvoice(String id) {
    final inv = invoices.firstWhere((x) => x.id == id);
    inv.status = 'paid';
    inv.paidAt = DateTime.now();
    notifyListeners();
  }

  void startVisit(String id) {
    final v = visits.firstWhere((x) => x.id == id);
    v.status = 'in_progress';
    notifyListeners();
  }

  void completeVisit(String id, {String notes = ''}) {
    final v = visits.firstWhere((x) => x.id == id);
    v.status = 'completed';
    v.signature = true;
    v.notes = notes;
    notifyListeners();
  }

  void addAssignment(Assignment a) {
    assignments.add(a);
    notifyListeners();
  }

  void addClient(Client c) {
    clients.add(c);
    notifyListeners();
  }

  void setOnline(bool value) {
    online = value;
    notifyListeners();
  }

  void syncNow() {
    pendingSync = 0;
    notifyListeners();
  }

  void setTenant(String name) {
    tenant = name;
    notifyListeners();
  }

  /// Public refresh hook for widgets that mutate a list in place.
  void refresh() => notifyListeners();
}

final appState = AppState();
