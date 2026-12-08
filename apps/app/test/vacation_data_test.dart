import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';

import 'support/fake_api.dart';
import 'support/me.dart';

Map<String, dynamic> _employee(double used) => {
  'id': 'emp-1',
  'firstName': 'Sabine',
  'lastName': 'Vogt',
  'team': 'Team A',
  'employmentType': 'part_time',
  'weeklyHours': 20,
  'vacationDays': 28,
  'vacationCarryover': 0,
  'vacationUsed': used,
};

Map<String, dynamic> _absence(String status) => {
  'id': 'absence',
  'employeeId': 'emp-1',
  'employeeName': 'Sabine Vogt',
  'type': 'vacation',
  'startDate': '2026-12-14',
  'endDate': '2026-12-18',
  'days': 5,
  'status': status,
  'note': '',
};

FakeApi _office({double usedAfterApproval = 15}) {
  late FakeApi api;
  api = FakeApi((request) {
    switch (request.uri.path) {
      case '/api/v1/auth/login':
        return {'token': 'token'};
      case '/api/v1/me':
        return {
          'id': 'u',
          'name': 'Büro',
          'email': 'b@x.de',
          ...meAccess('office'),
          'tenantId': 't',
          'tenantName': 'Betrieb',
          'team': '',
        };
      case '/api/v1/employees':
        return {
          'items': [_employee(10)],
        };
      case '/api/v1/absences':
        return {
          'items': [_absence('requested')],
        };
      case '/api/v1/absences/absence/approve':
        return _absence('approved');
      case '/api/v1/absences/absence/reject':
        return _absence('rejected');
      case '/api/v1/absences/absence/cancel':
        return _absence('cancelled');
      case '/api/v1/absences/balance':
        return {
          'employeeId': 'emp-1',
          'year': 2026,
          'entitlement': 28,
          'carryover': 3,
          'approved': usedAfterApproval,
          'pending': 4,
          'remaining': 16,
          'available': 12,
        };
      case '/api/v1/holidays':
        return {
          'year': 2027,
          'items': [
            {'date': '2027-01-01', 'name': 'Neujahr'},
            {'date': '2027-03-26', 'name': 'Karfreitag'},
          ],
        };
    }
    return {'items': []};
  });
  return api;
}

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  // Story: urlaubsplanung: Saldo nach einer Änderung aktualisieren
  test(
    'a decision refreshes only that employee through the balance endpoint',
    () async {
      final api = _office();
      final state = api.state();
      addTearDown(state.dispose);
      await state.connect('b@x.de', 'pw');
      api.calls.clear();

      await state.approveAbsence('absence');

      expect(api.calls, [
        'POST /api/v1/absences/absence/approve',
        'GET /api/v1/absences/balance?employeeId=emp-1',
      ]);
      final employee = state.employees.single;
      expect(employee.vacationUsed, 15);
      expect(employee.vacationCarryover, 3);
      expect(employee.vacationPending, 4);
      expect(employee.vacationRemaining, 16);
    },
  );

  // Story: urlaubsplanung: Saldo nach einer Änderung aktualisieren
  test('rejecting and cancelling also reload only that balance', () async {
    final api = _office();
    final state = api.state();
    addTearDown(state.dispose);
    await state.connect('b@x.de', 'pw');
    api.calls.clear();

    await state.rejectAbsence('absence');
    await state.cancelAbsence('absence');

    expect(api.calls, [
      'POST /api/v1/absences/absence/reject',
      'GET /api/v1/absences/balance?employeeId=emp-1',
      'POST /api/v1/absences/absence/cancel',
      'GET /api/v1/absences/balance?employeeId=emp-1',
    ]);
    expect(state.employees.single.vacationPending, 4);
  });

  test(
    'a failing balance reload leaves the finished decision intact',
    () async {
      var failBalance = false;
      final api = FakeApi((request) {
        if (failBalance && request.uri.path.endsWith('/absences/balance')) {
          throw StateError('boom');
        }
        return _office().respond(request);
      });
      final state = api.state();
      addTearDown(state.dispose);
      await state.connect('b@x.de', 'pw');
      failBalance = true;

      await state.approveAbsence('absence');

      expect(state.absences.single.status, 'approved');
      expect(state.employees.single.vacationUsed, 10);
    },
  );

  test('holidays are loaded once per year and looked up by date', () async {
    final api = _office();
    final state = api.state();
    addTearDown(state.dispose);
    await state.connect('b@x.de', 'pw');
    api.calls.clear();

    await state.loadHolidays(2027);
    await state.loadHolidays(2027);

    expect(api.calls, ['GET /api/v1/holidays?year=2027']);
    expect(state.holidayName(DateTime(2027, 3, 26)), 'Karfreitag');
    expect(state.holidayName(DateTime(2027, 3, 25)), isNull);
    expect(state.holidayName(DateTime(2028, 1, 1)), isNull);
  });

  test('affected visits come from the absence endpoint', () async {
    final api = FakeApi((request) {
      if (request.uri.path == '/api/v1/absences/absence/affected-visits') {
        return {
          'total': 1,
          'items': [
            {
              'id': 'v1',
              'clientName': 'Karl Kunde',
              'serviceName': 'Einzelbetreuung',
              'plannedStart': '2026-12-14T08:00:00Z',
              'plannedEnd': '2026-12-14T09:30:00Z',
              'status': 'planned',
            },
          ],
        };
      }
      return _office().respond(request);
    });
    final state = api.state();
    addTearDown(state.dispose);
    await state.connect('b@x.de', 'pw');

    final visits = await state.affectedVisits(state.absences.single);

    expect(visits.single.clientName, 'Karl Kunde');
    expect(visits.single.serviceName, 'Einzelbetreuung');
    expect(visits.single.end.difference(visits.single.start).inMinutes, 90);
    expect(api.calls.last, 'GET /api/v1/absences/absence/affected-visits');
  });
}
