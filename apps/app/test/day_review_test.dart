import 'package:dio/dio.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/screens/day_review.dart';
import 'package:nahbar/theme.dart';

import 'support/me.dart';

String _at(String hhmm) => '2026-11-04T$hhmm:00Z';

Map<String, dynamic> _visit(
  String id,
  String client,
  String status,
  String plan, {
  String? actual,
  String statusReason = '',
  String deviationComment = '',
  List<String> highlights = const [],
}) {
  final planned = plan.split('-');
  final done = actual?.split('-');
  return {
    'id': id,
    'clientName': client,
    'employeeName': 'Petra Beispiel',
    'serviceName': 'Einzelbetreuung',
    'status': status,
    'plannedStart': _at(planned[0]),
    'plannedEnd': _at(planned[1]),
    'actualStart': done == null ? null : _at(done[0]),
    'actualEnd': done == null || done.length < 2 ? null : _at(done[1]),
    'statusReason': statusReason,
    'deviationComment': deviationComment,
    'correctionReason': '',
    'signed': false,
    'highlights': highlights,
    'reviewedAt': null,
    'reviewedByName': '',
  };
}

class _Backend {
  _Backend()
    : visits = [
        _visit(
          'v1',
          'Maria Fischer',
          'completed',
          '08:00-09:00',
          actual: '08:02-09:58',
          deviationComment: 'Kundin wollte reden',
          highlights: ['deviation'],
        ),
        _visit(
            'v2',
            'Karl Ohnenummer',
            'completed',
            '09:00-10:00',
            actual: '09:00-10:05',
          )
          ..['reviewedAt'] = '2026-11-05T07:00:00Z'
          ..['reviewedByName'] = 'Nicole Neumann',
        _visit(
          'v3',
          'Frau Meier',
          'cancelled',
          '10:00-11:00',
          statusReason: 'Arzttermin',
          highlights: ['cancelled'],
        ),
        _visit(
          'v4',
          'Herr Becker',
          'in_progress',
          '11:00-12:00',
          actual: '11:01',
        ),
      ];

  final List<Map<String, dynamic>> visits;
  final requests = <RequestOptions>[];

  /// Whether the month of the visits was released for billing, which makes the
  /// API ask for a justification of every correction.
  bool lockedMonth = false;

  AppState state() {
    final dio = Dio();
    dio.interceptors.add(
      InterceptorsWrapper(
        onRequest: (request, handler) {
          Response<dynamic> ok(dynamic data) =>
              Response(requestOptions: request, data: data);
          switch ('${request.method} ${request.path}') {
            case 'POST /auth/login':
              return handler.resolve(ok({'token': 'token'}));
            case 'GET /me':
              return handler.resolve(
                ok({
                  'id': 'user',
                  'name': 'Nicole Neumann',
                  'email': 'nicole@matthias.de',
                  ...meAccess('teamleitung'),
                  'tenantId': 'tenant',
                  'tenantName': 'Testbetrieb',
                  'team': 'Nord',
                }),
              );
            case 'GET /visit-review':
              requests.add(request);
              return handler.resolve(
                ok({'date': '2026-11-04', 'items': visits}),
              );
            case 'POST /visit-review/release':
              requests.add(request);
              final ids = (request.data['visitIds'] as List).cast<String>();
              final released = <String>[];
              final refused = <Map<String, String>>[];
              for (final v in visits.where((v) => ids.contains(v['id']))) {
                if (v['status'] == 'in_progress') {
                  refused.add({
                    'visitId': v['id'] as String,
                    'reason': 'not_finished',
                    'message': 'Der Einsatz ist noch nicht abgeschlossen.',
                  });
                } else {
                  v['reviewedAt'] = '2026-11-05T07:00:00Z';
                  v['reviewedByName'] = 'Nicole Neumann';
                  released.add(v['id'] as String);
                }
              }
              return handler.resolve(
                ok({'released': released, 'refused': refused}),
              );
            case 'PUT /visits/v1/review-times':
              requests.add(request);
              if (lockedMonth && request.data['lockedMonthReason'] == null) {
                return handler.reject(
                  DioException(
                    requestOptions: request,
                    response: Response(
                      requestOptions: request,
                      statusCode: 409,
                      data: {
                        'error': 'month is locked, a justification is required',
                        'message': 'Der Monat ist gesperrt. Bitte gib eine Begründung an.',
                        'reason': 'locked_justification_required',
                      },
                    ),
                  ),
                );
              }
              visits.first['reviewedAt'] = null;
              return handler.resolve(ok({'id': 'v1'}));
          }
          handler.resolve(ok({'items': []}));
        },
      ),
    );
    return AppState(
      api: ApiClient(dio: dio, baseUrl: 'http://localhost:8080/api/v1'),
    );
  }
}

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  Future<_Backend> pump(WidgetTester tester, double width) async {
    tester.view.physicalSize = Size(width, 2400);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    final backend = _Backend();
    final state = backend.state();
    addTearDown(state.dispose);
    await tester.runAsync(() => state.connect('nicole@matthias.de', 'pw'));
    await tester.pumpWidget(
      MaterialApp(
        theme: buildNahbarTheme(),
        home: Scaffold(
          body: DayReviewPage(state: state, initialDay: DateTime(2026, 11, 4)),
        ),
      ),
    );
    await tester.pumpAndSettle();
    return backend;
  }

  String hm(String hhmm) => timeDe(DateTime.parse(_at(hhmm)).toLocal());

  final releaseAll = find.byKey(const Key('release-all'));

  for (final width in [320.0, 1280.0]) {
    group('at ${width.toInt()} px', () {
      testWidgets('shows plan and actual times and what stands out', (
        tester,
      ) async {
        final backend = await pump(tester, width);

        expect(backend.requests.single.queryParameters, {'date': '2026-11-04'});
        expect(find.text('Maria Fischer'), findsOneWidget);
        expect(
          find.text('Plan ${hm('08:00')}–${hm('09:00')} (60 Min.)'),
          findsOneWidget,
        );
        expect(
          find.text('Ist ${hm('08:02')}–${hm('09:58')} (116 Min.)'),
          findsOneWidget,
        );
        expect(find.text('Abweichung +56 Min.'), findsOneWidget);
        expect(find.text('„Kundin wollte reden“'), findsOneWidget);
        expect(find.text('Abgesagt'), findsOneWidget);
        expect(find.text('„Arzttermin“'), findsOneWidget);
        expect(find.text('Geprüft'), findsOneWidget);
        expect(find.text('Freigegeben von Nicole Neumann'), findsOneWidget);
        expect(find.text('1 von 4 Einsätzen geprüft'), findsOneWidget);
        expect(find.text('Abweichung +5 Min.'), findsNothing);
        expect(tester.takeException(), isNull);
      });

      testWidgets('releases one visit', (tester) async {
        final backend = await pump(tester, width);

        await tester.tap(find.byKey(const Key('release-v1')));
        await tester.pumpAndSettle();

        final post = backend.requests.firstWhere((r) => r.method == 'POST');
        expect(post.data, {
          'visitIds': ['v1'],
        });
        expect(find.text('2 von 4 Einsätzen geprüft'), findsOneWidget);
        expect(find.byKey(const Key('release-v1')), findsNothing);
      });

      testWidgets('releases the finished visits together, not a running one', (
        tester,
      ) async {
        final backend = await pump(tester, width);

        expect(find.text('Alle freigeben (2)'), findsOneWidget);
        expect(find.byKey(const Key('release-v4')), findsNothing);
        await tester.tap(releaseAll);
        await tester.pumpAndSettle();

        final post = backend.requests.firstWhere((r) => r.method == 'POST');
        expect(post.data, {
          'visitIds': ['v1', 'v3'],
        });
        expect(find.text('Alle freigeben (0)'), findsOneWidget);
        expect(tester.widget<FilledButton>(releaseAll).onPressed, isNull);
        expect(find.text('3 von 4 Einsätzen geprüft'), findsOneWidget);
      });

      testWidgets('corrects times with a reason and takes the release back', (
        tester,
      ) async {
        final backend = await pump(tester, width);
        await tester.tap(find.byKey(const Key('release-v1')));
        await tester.pumpAndSettle();

        await tester.tap(find.byKey(const Key('correct-v1')));
        await tester.pumpAndSettle();
        final save = find.widgetWithText(FilledButton, 'Speichern');
        expect(tester.widget<FilledButton>(save).onPressed, isNull);
        await tester.enterText(
          find.widgetWithText(TextField, 'Grund'),
          'Check-out zu spät gedrückt',
        );
        await tester.pump();
        await tester.tap(save);
        await tester.pumpAndSettle();

        final put = backend.requests.firstWhere((r) => r.method == 'PUT');
        expect(put.data['reason'], 'Check-out zu spät gedrückt');
        expect(put.data.keys, containsAll(['actualStart', 'actualEnd']));
        expect(find.byKey(const Key('release-v1')), findsOneWidget);
        expect(tester.takeException(), isNull);
      });

      testWidgets('asks for a justification when the month is released', (
        tester,
      ) async {
        final backend = await pump(tester, width);
        backend.lockedMonth = true;

        await tester.tap(find.byKey(const Key('correct-v1')));
        await tester.pumpAndSettle();
        expect(find.byKey(const Key('lock-reason')), findsNothing);
        await tester.enterText(
          find.widgetWithText(TextField, 'Grund'),
          'Check-out zu spät gedrückt',
        );
        await tester.pump();
        final save = find.widgetWithText(FilledButton, 'Speichern');
        await tester.tap(save);
        await tester.pumpAndSettle();

        expect(
          find.text('Der Monat ist gesperrt. Bitte gib eine Begründung an.'),
          findsOneWidget,
        );
        expect(find.byKey(const Key('lock-reason')), findsOneWidget);
        expect(tester.widget<FilledButton>(save).onPressed, isNull);

        await tester.enterText(
          find.byKey(const Key('lock-reason')),
          'Kundin hat den Fehler gemeldet',
        );
        await tester.pump();
        await tester.tap(save);
        await tester.pumpAndSettle();

        final put = backend.requests.where((r) => r.method == 'PUT').last;
        expect(put.data['lockedMonthReason'], 'Kundin hat den Fehler gemeldet');
        expect(find.byKey(const Key('lock-reason')), findsNothing);
        expect(tester.takeException(), isNull);
      });

      testWidgets('steps to the day before', (tester) async {
        final backend = await pump(tester, width);

        await tester.tap(find.byKey(const Key('day-prev')));
        await tester.pumpAndSettle();

        expect(backend.requests.last.queryParameters, {'date': '2026-11-03'});
        expect(find.text('03.11.2026'), findsOneWidget);
      });
    });
  }
}
