import 'package:flutter_test/flutter_test.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/schedule_conflicts.dart';

Employee _employee(String id, String first, String last) => Employee(
  id: id,
  firstName: first,
  lastName: last,
  team: 'A',
  employmentType: 'full_time',
  weeklyHours: 38,
  targetHours: 160,
  plannedHours: 0,
  actualHours: 0,
  vacationDays: 30,
  vacationUsed: 0,
  qualifications: const [],
);

Assignment _slot(
  String id,
  String employeeId,
  int weekday, {
  String start = '09:00',
  String validFrom = '',
  String validTo = '',
}) => Assignment(
  id: id,
  clientName: 'Kunde $id',
  employeeId: employeeId,
  weekday: weekday,
  start: start,
  end: '11:00',
  serviceName: 'Betreuung',
  color: 0xFF0F766E,
  validFrom: validFrom,
  validTo: validTo,
);

Absence _absence(
  String id,
  String employeeId,
  DateTime start,
  DateTime end, {
  String type = 'vacation',
  String status = 'approved',
}) => Absence(
  id: id,
  employeeId: employeeId,
  employeeName: 'egal',
  type: type,
  start: start,
  end: end,
  days: 1,
  status: status,
);

void main() {
  final monday = DateTime(2026, 12, 7);
  final julia = _employee('e1', 'Julia', 'Sommer');
  final sabine = _employee('e2', 'Sabine', 'Vogt');
  final staff = [julia, sabine];

  List<ScheduleConflict> conflicts(
    List<Assignment> slots,
    List<Absence> absences, {
    DateTime? week,
  }) => scheduleConflicts(
    monday: week ?? monday,
    assignments: slots,
    absences: absences,
    employees: staff,
  );

  test('a sick note over planned visits is a conflict with those visits', () {
    final result = conflicts(
      [
        _slot('a', 'e1', 2),
        _slot('b', 'e1', 3, start: '08:00'),
        _slot('c', 'e1', 5),
        _slot('d', 'e2', 2),
      ],
      [
        _absence(
          'x',
          'e1',
          DateTime(2026, 12, 8),
          DateTime(2026, 12, 9),
          type: 'sick',
        ),
      ],
    );

    expect(result, hasLength(1));
    expect(result.single.employee, julia);
    expect(result.single.slots.map((s) => s.id), ['a', 'b']);
    expect(result.single.title, 'Julia Sommer ist krankgemeldet');
    expect(
      result.single.detail,
      '2 Einsätze am Dienstag und Mittwoch brauchen eine Vertretung.',
    );
    expect(result.single.needsReview, isFalse);
  });

  test('an open vacation request is a conflict that needs review', () {
    final result = conflicts(
      [_slot('a', 'e2', 1)],
      [
        _absence(
          'x',
          'e2',
          DateTime(2026, 12, 7),
          DateTime(2026, 12, 11),
          status: 'requested',
        ),
      ],
    );

    expect(result.single.title, 'Sabine Vogt hat Urlaub beantragt');
    expect(result.single.detail, '1 Einsatz am Montag ist betroffen.');
    expect(result.single.needsReview, isTrue);
  });

  test('approved vacation is a conflict, rejected or cancelled is not', () {
    final slots = [_slot('a', 'e1', 1)];
    DateTime day(int d) => DateTime(2026, 12, d);

    expect(
      conflicts(slots, [_absence('x', 'e1', day(7), day(7))]).single.title,
      'Julia Sommer hat Urlaub',
    );
    expect(
      conflicts(slots, [
        _absence('x', 'e1', day(7), day(7), status: 'rejected'),
      ]),
      isEmpty,
    );
    expect(
      conflicts(slots, [
        _absence('x', 'e1', day(7), day(7), status: 'cancelled'),
      ]),
      isEmpty,
    );
  });

  test('an absence outside the displayed week or days is no conflict', () {
    final slots = [_slot('a', 'e1', 1)];

    expect(
      conflicts(slots, [
        _absence('x', 'e1', DateTime(2026, 12, 14), DateTime(2026, 12, 18)),
      ]),
      isEmpty,
      reason: 'next week',
    );
    expect(
      conflicts(slots, [
        _absence('x', 'e1', DateTime(2026, 12, 8), DateTime(2026, 12, 9)),
      ]),
      isEmpty,
      reason: 'the visit is on the Monday',
    );
  });

  test('staff without planned visits cause no conflict', () {
    expect(
      conflicts(
        [_slot('a', 'e2', 1)],
        [_absence('x', 'e1', DateTime(2026, 12, 7), DateTime(2026, 12, 11))],
      ),
      isEmpty,
    );
  });

  test('a series that ends before the day is not affected', () {
    expect(
      conflicts(
        [_slot('a', 'e1', 1, validTo: '2026-12-04')],
        [_absence('x', 'e1', DateTime(2026, 12, 7), DateTime(2026, 12, 7))],
      ),
      isEmpty,
    );
  });

  test('absences without an employee id are matched by name', () {
    final result = conflicts(
      [_slot('a', 'e1', 1)],
      [
        Absence(
          id: 'x',
          employeeName: 'Julia Sommer',
          type: 'sick',
          start: DateTime(2026, 12, 7),
          end: DateTime(2026, 12, 7),
          days: 1,
          status: 'approved',
        ),
      ],
    );

    expect(result.single.employee, julia);
  });

  test('conflicts are ordered by their first affected visit', () {
    final result = conflicts(
      [_slot('a', 'e1', 4), _slot('b', 'e2', 2)],
      [
        _absence('x', 'e1', DateTime(2026, 12, 7), DateTime(2026, 12, 11)),
        _absence('y', 'e2', DateTime(2026, 12, 7), DateTime(2026, 12, 11)),
      ],
    );

    expect(result.map((c) => c.employee.id), ['e2', 'e1']);
  });
}
