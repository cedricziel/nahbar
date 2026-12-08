import 'dart:async';

import 'package:dio/dio.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/app_state.dart';
import 'package:shared_preferences/shared_preferences.dart';

import 'support/me.dart';

/// A field-app backend whose network can be switched off and that, like the
/// real API, answers a repeated Idempotency-Key without processing it again.
class FakeBackend {
  bool up = true;
  bool loseNextAnswer = false;
  String? conflictReason;
  final requests = <RequestOptions>[];
  final _answers = <String, Map<String, dynamic>>{};
  int processed = 0;
  String status = 'planned';

  /// While set, visit lists are answered only once it completes.
  Future<void>? holdVisits;
  int heldVisits = 0;

  Map<String, dynamic> visit() => {
    'id': 'v1',
    'clientName': 'Anna Müller',
    'clientStreet': 'Weg 1',
    'serviceName': 'Einzelbetreuung',
    'employeeName': 'Sabine Vogt',
    'plannedStart': '2026-12-07T09:00:00Z',
    'plannedEnd': '2026-12-07T10:00:00Z',
    'status': status,
  };

  void handle(RequestOptions request, RequestInterceptorHandler handler) {
    if (!up) {
      return handler.reject(
        DioException(
          requestOptions: request,
          type: DioExceptionType.connectionError,
        ),
      );
    }
    Map<String, dynamic> body;
    if (request.path == '/auth/login') {
      body = {'token': 'token'};
    } else if (request.path == '/me') {
      body = {
        'id': 'user-1',
        'name': 'Sabine Vogt',
        'email': 'vogt@example.test',
        ...meAccess('field'),
        'tenantId': 't',
        'tenantName': 'Testbetrieb',
        'team': 'Team A',
        'employeeId': 'e1',
      };
    } else if (request.path == '/visits') {
      body = {
        'items': [visit()],
      };
    } else if (request.path.startsWith('/visits/') && request.method == 'GET') {
      body = visit();
    } else if (request.path.startsWith('/visits/')) {
      requests.add(request);
      final key = request.headers['Idempotency-Key'] as String?;
      if (conflictReason case final reason?) {
        return handler.reject(
          DioException(
            requestOptions: request,
            response: Response(
              requestOptions: request,
              statusCode: 409,
              data: {'error': 'visit is already invoiced', 'reason': reason},
            ),
            type: DioExceptionType.badResponse,
          ),
        );
      }
      if (!_answers.containsKey(key)) {
        processed++;
        status = request.path.endsWith('checkin') ? 'in_progress' : 'completed';
        _answers[key!] = visit();
      }
      if (loseNextAnswer) {
        loseNextAnswer = false;
        return handler.reject(
          DioException(
            requestOptions: request,
            type: DioExceptionType.receiveTimeout,
          ),
        );
      }
      body = _answers[key]!;
    } else {
      body = {'items': []};
    }
    final answer = Response(requestOptions: request, data: body);
    if (request.path == '/visits' && holdVisits != null) {
      heldVisits++;
      holdVisits!.then((_) => handler.resolve(answer));
      return;
    }
    handler.resolve(answer);
  }
}

AppState fieldApp(FakeBackend backend) {
  final dio = Dio()
    ..interceptors.add(InterceptorsWrapper(onRequest: backend.handle));
  return AppState(
    api: ApiClient(dio: dio, baseUrl: 'http://localhost:8080/api/v1'),
  );
}

Future<AppState> signedIn(FakeBackend backend) async {
  final state = fieldApp(backend);
  addTearDown(state.dispose);
  expect(await state.connect('vogt@example.test', 'secret'), isTrue);
  return state;
}

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));
  setUp(() => SharedPreferences.setMockInitialValues({}));

  // Story: feldapp: Verbindung kehrt zurück
  test('a visit captured without network is kept and synced later', () async {
    final backend = FakeBackend();
    final state = await signedIn(backend);

    backend.up = false;
    await state.startVisit('v1');
    await state.completeVisit('v1', notes: 'Spaziergang', signatureData: 'sig');

    expect(state.pendingSync, 2);
    expect(state.online, isFalse);
    final local = state.visits.single;
    expect(local.status, 'completed');
    expect(local.notes, 'Spaziergang');
    expect(backend.processed, 0);

    backend.up = true;
    await state.syncNow();

    expect(state.pendingSync, 0);
    expect(state.online, isTrue);
    expect(backend.processed, 2);
    expect(state.visits.single.status, 'completed');
    final keys = backend.requests.map((r) => r.headers['Idempotency-Key']);
    expect(keys.toSet().length, 2, reason: 'one key per queued change');
    expect(backend.requests.map((r) => r.path.split('/').last), [
      'checkin',
      'checkout',
    ], reason: 'sent in the order they were captured');
  });

  // Story: feldapp: Lokale Warteschlange nach Neustart
  test('the queue survives an app restart', () async {
    final backend = FakeBackend();
    final first = await signedIn(backend);
    backend.up = false;
    await first.startVisit('v1');
    final queuedKey = first.queue.single.key;

    final restarted = await signedIn(backend..up = true);

    expect(backend.processed, 1);
    expect(restarted.pendingSync, 0);
    expect(
      backend.requests.last.headers['Idempotency-Key'],
      queuedKey,
      reason: 'a restart must not mint a new key for the same change',
    );
  });

  test('a lost answer is retried with the same key and counted once', () async {
    final backend = FakeBackend()..loseNextAnswer = true;
    final state = await signedIn(backend);

    await state.startVisit('v1');
    expect(state.pendingSync, 1, reason: 'unanswered change stays queued');
    await state.syncNow();

    expect(state.pendingSync, 0);
    expect(backend.requests, hasLength(2));
    expect(
      backend.requests[0].headers['Idempotency-Key'],
      backend.requests[1].headers['Idempotency-Key'],
    );
    expect(backend.processed, 1);
  });

  // Story: feldapp: Konflikt nach Rechnungsstellung
  test(
    'a rejected change becomes a conflict instead of blocking the queue',
    () async {
      final backend = FakeBackend();
      final state = await signedIn(backend);
      backend.up = false;
      await state.completeVisit('v1', notes: 'Notiz');

      backend
        ..up = true
        ..conflictReason = 'invoiced';
      await state.syncNow();

      expect(state.pendingSync, 0);
      final conflict = state.conflicts.single;
      expect(conflict.reason, 'invoiced');
      expect(conflict.mutation.visitId, 'v1');
      expect(conflict.mutation.payload['notes'], 'Notiz');

      state.discardConflict(conflict);
      expect(state.conflicts, isEmpty);
      final restarted = await signedIn(backend..conflictReason = null);
      expect(restarted.conflicts, isEmpty, reason: 'discarding is persisted');
    },
  );

  test('a conflict is persisted until the user discards it', () async {
    final backend = FakeBackend();
    final state = await signedIn(backend);
    backend.up = false;
    await state.startVisit('v1');
    backend
      ..up = true
      ..conflictReason = 'cancelled';
    await state.syncNow();

    final restarted = await signedIn(backend);
    expect(restarted.conflicts.single.reason, 'cancelled');
  });

  test(
    'a change submitted while online reports a conflict right away',
    () async {
      final backend = FakeBackend()..conflictReason = 'invoiced';
      final state = await signedIn(backend);

      await expectLater(
        state.startVisit('v1'),
        throwsA(isA<ApiError>().having((e) => e.status, 'status', 409)),
      );
      expect(state.pendingSync, 0);
      expect(state.conflicts, isEmpty, reason: 'the user saw it already');
    },
  );

  test('a position-less check-in is queued without coordinates', () async {
    final backend = FakeBackend();
    final state = await signedIn(backend);
    backend.up = false;
    await state.startVisit('v1');

    final payload = state.queue.single.payload;
    expect(payload.containsKey('lat'), isFalse);
    expect(payload['timestamp'], isA<String>());
  });

  test('network changes drive the online flag and trigger the sync', () async {
    final backend = FakeBackend();
    final state = await signedIn(backend);
    final network = StreamController<bool>();
    addTearDown(network.close);
    state.watchConnectivity(network.stream);

    backend.up = false;
    network.add(false);
    await Future<void>.delayed(Duration.zero);
    expect(state.online, isFalse);
    await state.startVisit('v1');
    expect(state.pendingSync, 1);

    backend.up = true;
    network.add(true);
    await Future<void>.delayed(const Duration(milliseconds: 50));
    expect(state.online, isTrue);
    expect(state.pendingSync, 0);
    expect(backend.processed, 1);
  });

  test('refresh sends queued changes before reloading', () async {
    final backend = FakeBackend();
    final state = await signedIn(backend);
    backend.up = false;
    await state.startVisit('v1');

    backend.up = true;
    await state.refresh();

    expect(state.pendingSync, 0);
    expect(backend.processed, 1);
    expect(state.visits.single.status, 'in_progress');
  });

  test('refresh shows changes made elsewhere since sign-in', () async {
    final backend = FakeBackend();
    final state = await signedIn(backend);

    backend.status = 'completed';
    await state.refresh();

    expect(state.visits.single.status, 'completed');
  });

  test(
    'an earlier refresh answering last does not replace newer data',
    () async {
      final backend = FakeBackend();
      final state = await signedIn(backend);
      final slow = Completer<void>();
      backend.holdVisits = slow.future;
      final earlier = state.refresh();
      while (backend.heldVisits == 0) {
        await Future<void>.delayed(Duration.zero);
      }

      backend.holdVisits = null;
      backend.status = 'completed';
      await state.refresh();
      slow.complete();
      await earlier;

      expect(state.visits.single.status, 'completed');
    },
  );

  test('a failed refresh keeps the loaded data and reports it', () async {
    final backend = FakeBackend();
    final state = await signedIn(backend);
    backend.up = false;

    await expectLater(state.refresh(), throwsA(isA<ApiError>()));

    expect(state.visits.single.id, 'v1');
  });
}
