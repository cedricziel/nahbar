import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/access.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/app_state.dart';

import 'support/corrections_backend.dart';
import 'support/fake_api.dart';

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  final start = DateTime.utc(2026, 12, 1, 8);
  final end = DateTime.utc(2026, 12, 1, 9, 30);

  test(
    'cancelling sends who and when and keeps the answer of the API',
    () async {
      final backend = CorrectionsBackend();
      final state = await backend.signIn();
      final at = DateTime.utc(2026, 12, 1, 7, 30);

      await state.cancelVisit(
        state.visits.single,
        status: 'cancelled',
        reason: 'Arzttermin',
        cancelledBy: 'client',
        cancelledAt: at.toLocal(),
      );

      expect(backend.sent['POST /visits/v1/cancel'], {
        'status': 'cancelled',
        'reason': 'Arzttermin',
        'cancelledBy': 'client',
        'cancelledAt': at.toIso8601String(),
      });
      final visit = state.visits.single;
      expect(visit.status, 'cancelled');
      expect(visit.statusReason, 'Arzttermin');
      expect(visit.cancelledBy, 'client');
      expect(visit.cancelledAt?.toUtc(), at);
      expect(visit.shortNotice, isTrue, reason: 'same day as the visit');
    },
  );

  test('a missed visit names neither who nor when', () async {
    final backend = CorrectionsBackend();
    final state = await backend.signIn();

    await state.cancelVisit(
      state.visits.single,
      status: 'missed',
      reason: 'Kunde nicht angetroffen',
      cancelledBy: 'client',
      cancelledAt: DateTime.utc(2026, 12, 1, 7),
    );

    expect(backend.sent['POST /visits/v1/cancel'], {
      'status': 'missed',
      'reason': 'Kunde nicht angetroffen',
    });
  });

  test(
    'correcting times sends UTC timestamps and completes the visit',
    () async {
      final backend = CorrectionsBackend();
      final state = await backend.signIn();

      await state.correctVisitTimes(
        state.visits.single,
        start: start.toLocal(),
        end: end.toLocal(),
        reason: 'Check-out vergessen',
      );

      expect(backend.sent['PUT /visits/v1/actual-times'], {
        'actualStart': start.toIso8601String(),
        'actualEnd': end.toIso8601String(),
        'reason': 'Check-out vergessen',
      });
      final visit = state.visits.single;
      expect(visit.status, 'completed');
      expect(visit.correctionReason, 'Check-out vergessen');
      expect(visit.actualEnd?.toUtc(), end);
    },
  );

  test('adding a visit after the fact lists the new completed visit', () async {
    final backend = CorrectionsBackend();
    final state = await backend.signIn();

    await state.addVisitAfterTheFact(
      client: state.clients.single,
      employee: state.employees.single,
      service: state.serviceTypes.single,
      start: start.toLocal(),
      end: end.toLocal(),
      reason: 'Papierzettel nachgereicht',
    );

    expect(backend.sent['POST /visits'], {
      'clientId': 'c1',
      'employeeId': 'e1',
      'serviceTypeId': 's1',
      'actualStart': start.toIso8601String(),
      'actualEnd': end.toIso8601String(),
      'reason': 'Papierzettel nachgereicht',
    });
    expect(state.visits.map((v) => v.id), ['v1', 'v2']);
    expect(state.visits.last.manualEntry, isTrue);
    expect(state.visits.last.status, 'completed');
  });

  test('a refusal reaches the caller and leaves the visit alone', () async {
    final backend = CorrectionsBackend(
      refusal: const FakeHttpError(409, {
        'error': 'visit is invoiced',
        'message': 'Der Einsatz ist bereits abgerechnet.',
        'reason': 'invoiced',
      }),
    );
    final state = await backend.signIn();

    await expectLater(
      state.cancelVisit(state.visits.single, status: 'missed', reason: 'x'),
      throwsA(
        isA<ApiError>()
            .having((e) => e.message, 'message', contains('abgerechnet'))
            .having((e) => e.reason, 'reason', 'invoiced'),
      ),
    );
    expect(state.visits.single.status, 'in_progress');
  });

  group('demo mode', () {
    late AppState state;
    setUp(() {
      state = AppState()
        ..openDemo(
          name: 'Test Person',
          demoRole: 'office',
          access: Access.systemRole('buero'),
        );
      addTearDown(state.dispose);
    });

    test('cancelling and correcting update the local visit', () async {
      final planned = state.visits.firstWhere((v) => v.status == 'planned');

      await state.cancelVisit(
        planned,
        status: 'missed',
        reason: 'Kunde nicht angetroffen',
      );
      expect(
        state.visits.firstWhere((v) => v.id == planned.id).status,
        'missed',
      );

      final other = state.visits.firstWhere((v) => v.status == 'in_progress');
      await state.correctVisitTimes(
        other,
        start: DateTime(2026, 12, 1, 8),
        end: DateTime(2026, 12, 1, 9),
        reason: 'Akku leer',
      );
      final corrected = state.visits.firstWhere((v) => v.id == other.id);
      expect(corrected.status, 'completed');
      expect(corrected.correctionReason, 'Akku leer');
    });

    test('adding a visit appends a manual entry', () async {
      final before = state.visits.length;

      await state.addVisitAfterTheFact(
        client: state.clients.first,
        employee: state.employees.first,
        service: state.serviceTypes.first,
        start: DateTime(2026, 12, 1, 8),
        end: DateTime(2026, 12, 1, 9),
        reason: 'Nachtrag',
      );

      expect(state.visits.length, before + 1);
      expect(state.visits.last.manualEntry, isTrue);
      expect(state.visits.last.clientName, state.clients.first.name);
    });
  });
}
