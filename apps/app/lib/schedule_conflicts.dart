import 'models.dart';

/// An approved or requested absence that takes an employee away from visits
/// planned in the displayed week.
class ScheduleConflict {
  const ScheduleConflict({
    required this.absence,
    required this.employee,
    required this.slots,
  });

  final Absence absence;
  final Employee employee;

  /// The affected visits, by day and time.
  final List<Assignment> slots;

  /// A request is still open, so a planner can decide it before arranging
  /// substitutes.
  bool get needsReview => absence.status == 'requested';

  String get title {
    final name = employee.name;
    return switch ((absence.type, needsReview)) {
      ('sick', _) => '$name ist krankgemeldet',
      ('vacation', true) => '$name hat Urlaub beantragt',
      ('vacation', false) => '$name hat Urlaub',
      (_, true) => '$name hat eine Abwesenheit beantragt',
      _ => '$name ist abwesend',
    };
  }

  String get detail {
    final days = {for (final s in slots) weekdayNames[s.weekday - 1]}.toList();
    final when = days.length == 1
        ? days.single
        : '${days.take(days.length - 1).join(', ')} und ${days.last}';
    final one = slots.length == 1;
    final outcome = absence.type == 'sick' && !needsReview
        ? '${one ? 'braucht' : 'brauchen'} eine Vertretung'
        : '${one ? 'ist' : 'sind'} betroffen';
    return '${einsaetze(slots.length)} am $when $outcome.';
  }
}

/// The absences that collide with the visits planned in the week of [monday],
/// ordered by their first affected visit.
List<ScheduleConflict> scheduleConflicts({
  required DateTime monday,
  required List<Assignment> assignments,
  required List<Absence> absences,
  required List<Employee> employees,
}) {
  final conflicts = <ScheduleConflict>[];
  for (final absence in absences) {
    if (absence.status != 'approved' && absence.status != 'requested') continue;
    final employee = employees.where(absence.isOf).firstOrNull;
    if (employee == null) continue;
    final slots = [
      for (final slot in assignments)
        if (slot.employeeId == employee.id &&
            _covers(absence, slot, monday) &&
            _inSeries(slot, _dayOf(monday, slot)))
          slot,
    ];
    if (slots.isEmpty) continue;
    slots.sort(byDayAndTime);
    conflicts.add(
      ScheduleConflict(absence: absence, employee: employee, slots: slots),
    );
  }
  conflicts.sort((a, b) => byDayAndTime(a.slots.first, b.slots.first));
  return conflicts;
}

DateTime _dayOf(DateTime monday, Assignment slot) =>
    DateTime(monday.year, monday.month, monday.day + slot.weekday - 1);

bool _covers(Absence absence, Assignment slot, DateTime monday) {
  final day = _dayOf(monday, slot);
  final start = DateTime(
    absence.start.year,
    absence.start.month,
    absence.start.day,
  );
  final end = DateTime(absence.end.year, absence.end.month, absence.end.day);
  return !day.isBefore(start) && !day.isAfter(end);
}

bool _inSeries(Assignment slot, DateTime day) {
  final from = DateTime.tryParse(slot.validFrom);
  final to = DateTime.tryParse(slot.validTo);
  return (from == null || !day.isBefore(from)) &&
      (to == null || !day.isAfter(to));
}

/// Orders slots by weekday, then by start time.
int byDayAndTime(Assignment a, Assignment b) =>
    a.weekday != b.weekday ? a.weekday - b.weekday : a.start.compareTo(b.start);
