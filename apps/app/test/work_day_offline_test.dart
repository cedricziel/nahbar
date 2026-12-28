import 'package:dio/dio.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/app_state.dart';
import 'package:shared_preferences/shared_preferences.dart';

import 'support/me.dart';

/// The work days of one carer behind a network that can be switched off.
/// Like the real API it answers a repeated Idempotency-Key without processing
/// it again, takes a device time of the same day and refuses a second open day.
class WorkDayBackend {
  WorkDayBackend(this.now);

  DateTime now;
  bool up = true;
  bool loseNextAnswer = false;
  final requests = <RequestOptions>[];
  final days = <Map<String, dynamic>>[];
  final _answers = <String, Map<String, dynamic>>{};

  DateTime _time(Object? claimed, DateTime fallback) =>
      claimed == null ? fallback : DateTime.parse(claimed as String).toLocal();

  Map<String, dynamic>? _process(RequestOptions request) {
    final body = Map<String, dynamic>.from(request.data as Map);
    if (request.path == '/work-days/start') {
      if (days.any((d) => d['endedAt'] == null)) return null;
      final at = _time(body['startedAt'] ?? body['timestamp'], now);
      days.add({
        'id': 'wd-${days.length + 1}',
        'employeeId': 'e1',
        'startedAt': at.toUtc().toIso8601String(),
        'endedAt': null,
        'startOrt': body['startOrt'],
        'backfilled': body['startedAt'] != null,
      });
      return days.last;
    }
    final id = request.path.split('/')[2];
    final day = days.firstWhere((d) => d['id'] == id);
    day['endedAt'] ??= _time(body['timestamp'], now).toUtc().toIso8601String();
    return day;
  }

  void handle(RequestOptions request, RequestInterceptorHandler handler) {
    void fail(DioExceptionType type, [int? status, Object? data]) =>
        handler.reject(
          DioException(
            requestOptions: request,
            type: type,
            response: status == null
                ? null
                : Response(
                    requestOptions: request,
                    statusCode: status,
                    data: data,
                  ),
          ),
        );
    if (!up) return fail(DioExceptionType.connectionError);
    Map<String, dynamic> body = {'items': []};
    if (request.path == '/auth/login') {
      body = {'token': 'token'};
    } else if (request.path == '/me') {
      body = {
        'id': 'user-1',
        'name': 'Petra Beispiel',
        'email': 'petra@example.test',
        ...meAccess('field'),
        'tenantId': 't',
        'tenantName': 'Testbetrieb',
        'team': 'Team A',
        'employeeId': 'e1',
      };
    } else if (request.path == '/work-days') {
      body = {
        'items': [
          for (final d in days)
            if (DateTime.parse(d['startedAt'] as String).toLocal().day ==
                now.day)
              d,
        ],
      };
    } else if (request.path.startsWith('/work-days/')) {
      requests.add(request);
      final key = request.headers['Idempotency-Key'] as String;
      final answer = _answers[key] ?? _process(request);
      if (answer == null) {
        return fail(DioExceptionType.badResponse, 409, {
          'error': 'the work day has already started',
          'message': 'Dein Arbeitstag läuft bereits.',
          'reason': 'already_started',
        });
      }
      body = _answers[key] = Map.of(answer);
      if (loseNextAnswer) {
        loseNextAnswer = false;
        return fail(DioExceptionType.receiveTimeout);
      }
    }
    handler.resolve(Response(requestOptions: request, data: body));
  }

  Future<AppState> open() async {
    final dio = Dio()..interceptors.add(InterceptorsWrapper(onRequest: handle));
    final state = AppState(
      api: ApiClient(dio: dio, baseUrl: 'http://localhost:8080/api/v1'),
      now: () => now,
    );
    addTearDown(state.dispose);
    expect(await state.connect('petra@example.test', 'secret'), isTrue);
    return state;
  }

  List<(DateTime, DateTime?)> get times => [
    for (final d in days)
      (
        DateTime.parse(d['startedAt'] as String).toLocal(),
        d['endedAt'] == null
            ? null
            : DateTime.parse(d['endedAt'] as String).toLocal(),
      ),
  ];
}

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));
  setUp(() => SharedPreferences.setMockInitialValues({}));

  DateTime at(int hour, [int minute = 0, int day = 7]) =>
      DateTime(2026, 12, day, hour, minute);

  // Story: arbeitszeit: Start ohne Netz
  test('a start without network at 08:00 reaches the server once after the '
      'app was closed and reopened at 09:00', () async {
    final backend = WorkDayBackend(at(8));
    final state = await backend.open();
    backend.up = false;
    await state.startWorkDay('home');

    expect(state.workDay!.startedAt, at(8));
    expect(state.workDay!.open, isTrue);
    expect(state.pendingSync, 1);

    backend
      ..up = true
      ..now = at(9);
    final reopened = await backend.open();

    expect(backend.times, [(at(8), null)]);
    expect(backend.days.single['backfilled'], isFalse);
    expect(reopened.workDay!.id, 'wd-1');
    expect(reopened.workDay!.startedAt, at(8));
    expect(reopened.pendingSync, 0);
  });

  test('a start whose answer got lost is not repeated', () async {
    final backend = WorkDayBackend(at(8))..loseNextAnswer = true;
    final state = await backend.open();
    await state.startWorkDay('home');
    expect(state.pendingSync, 1);

    backend.now = at(9);
    final reopened = await backend.open();

    expect(backend.times, [(at(8), null)]);
    expect(reopened.workDay!.startedAt, at(8));
    expect(
      backend.requests.map((r) => r.headers['Idempotency-Key']).toSet(),
      hasLength(1),
    );
  });

  test('start and end without network close the same day, also when the app '
      'was closed in between', () async {
    final backend = WorkDayBackend(at(8));
    final state = await backend.open();
    backend.up = false;
    await state.startWorkDay('office');
    backend.now = at(16);
    await state.endWorkDay();

    expect(state.workDay!.endedAt, at(16));
    expect(state.pendingSync, 2);

    backend
      ..up = true
      ..now = at(18);
    final reopened = await backend.open();

    expect(backend.times, [(at(8), at(16))]);
    expect(backend.requests.last.path, '/work-days/wd-1/end');
    expect(reopened.workDay!.endedAt, at(16));
    expect(reopened.pendingSync, 0);
    expect(reopened.conflicts, isEmpty);
  });

  test('an end keeps its day when only the start got through before the app '
      'was closed', () async {
    final backend = WorkDayBackend(at(8));
    final state = await backend.open();
    backend.up = false;
    await state.startWorkDay('home');
    backend.now = at(16);
    await state.endWorkDay();
    backend
      ..up = true
      ..loseNextAnswer = false;
    // The answer to the start arrives, the one to the end does not.
    final sync = state.syncNow();
    while (backend.days.isEmpty) {
      await Future<void>.delayed(Duration.zero);
    }
    backend.up = false;
    await sync;
    expect(state.pendingSync, 1);

    backend
      ..up = true
      ..now = at(18);
    await backend.open();

    expect(backend.times, [(at(8), at(16))]);
  });

  test('a start sent on a later day keeps its time and counts as '
      'backfilled', () async {
    final backend = WorkDayBackend(at(8));
    final state = await backend.open();
    backend.up = false;
    await state.startWorkDay('home');
    backend.now = at(16);
    await state.endWorkDay();

    backend
      ..up = true
      ..now = at(7, 30, 8);
    await backend.open();

    expect(backend.times, [(at(8), at(16))]);
    expect(backend.days.single['backfilled'], isTrue);
  });

  test('with network the server sets the time', () async {
    final backend = WorkDayBackend(at(8));
    final state = await backend.open();

    await state.startWorkDay('home');
    await state.endWorkDay();

    expect(backend.requests.map((r) => r.data), [
      {'startOrt': 'home'},
      <String, dynamic>{},
    ]);
  });

  test('a refused start shows the running day of the server and takes its '
      'end along', () async {
    final backend = WorkDayBackend(at(9));
    final state = await backend.open();
    backend.up = false;
    await state.startWorkDay('home');
    await state.endWorkDay();
    backend.days.add({
      'id': 'wd-other',
      'employeeId': 'e1',
      'startedAt': at(8).toUtc().toIso8601String(),
      'endedAt': null,
      'startOrt': 'office',
      'backfilled': false,
    });

    backend.up = true;
    await state.syncNow();

    expect(state.pendingSync, 0);
    expect(state.conflicts.map((c) => c.mutation.actionLabel), [
      'Arbeitstag starten',
      'Arbeitstag beenden',
    ]);
    expect(state.workDay!.id, 'wd-other');
    expect(state.workDay!.open, isTrue);
  });

  test('a refusal with network is thrown where the carer tapped', () async {
    final backend = WorkDayBackend(at(9));
    final state = await backend.open();
    backend.days.add({
      'id': 'wd-other',
      'employeeId': 'e1',
      'startedAt': at(8).toUtc().toIso8601String(),
      'endedAt': null,
      'startOrt': 'office',
      'backfilled': false,
    });

    await expectLater(
      state.startWorkDay('home'),
      throwsA(
        isA<ApiError>().having(
          (e) => e.message,
          'message',
          'Dein Arbeitstag läuft bereits.',
        ),
      ),
    );
    expect(state.conflicts, isEmpty);
    expect(state.workDay!.id, 'wd-other');
  });

  test('a backfilled start waits for the network too', () async {
    final backend = WorkDayBackend(at(10));
    final state = await backend.open();
    backend.up = false;
    await state.startWorkDay('home', startedAt: at(8, 45));
    expect(state.workDay!.startedAt, at(8, 45));
    expect(state.workDay!.backfilled, isTrue);

    backend.up = true;
    await state.syncNow();

    expect(backend.times, [(at(8, 45), null)]);
    expect(backend.days.single['backfilled'], isTrue);
  });
}
