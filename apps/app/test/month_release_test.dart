import 'package:dio/dio.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/screens/month_release.dart';
import 'package:nahbar/theme.dart';

import 'support/me.dart';

Map<String, dynamic> _proof(String id, String name, String status) => {
  'clientId': id,
  'clientName': name,
  'month': '2026-11',
  'status': status,
  'visitCount': 3,
  'unsignedVisits': status == 'offen'
      ? [
          {'id': '$id-a'},
          {'id': '$id-b'},
        ]
      : [],
};

Map<String, dynamic> _open(String id, String client, String reason) => {
  'visitId': id,
  'clientId': 'c1',
  'clientName': client,
  'plannedStart': '2026-11-04T09:00:00Z',
  'reason': reason,
};

class _Backend {
  _Backend({this.ready = false}) {
    if (!ready) {
      openVisits.addAll([
        _open('v2', 'Karl Ohnenummer', 'not_reviewed'),
        _open('v3', 'Herr Becker', 'not_completed'),
      ]);
    }
    proofs.addAll([
      _proof('c1', 'Maria Fischer', ready ? 'freigegeben' : 'offen'),
      _proof('c2', 'Karl Ohnenummer', 'freigegeben'),
    ]);
  }

  /// Nothing open and every signature in.
  final bool ready;

  /// The release is refused as if someone entered a visit meanwhile.
  bool refuseRelease = false;
  bool locked = false;
  final openVisits = <Map<String, dynamic>>[];
  final proofs = <Map<String, dynamic>>[];
  final requests = <RequestOptions>[];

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
            case 'GET /care-proofs/overview':
              requests.add(request);
              return handler.resolve(
                ok({
                  'month': request.queryParameters['month'],
                  'visitCount': 6,
                  'reviewedCount': 6 - openVisits.length,
                  'locked': locked,
                  'proofs': proofs,
                  'openVisits': openVisits,
                }),
              );
            case 'PUT /clients/c1/care-proof/paper':
              requests.add(request);
              proofs.first['status'] = 'freigegeben';
              return handler.resolve(ok(proofs.first));
            case 'POST /care-proofs/release':
              requests.add(request);
              if (refuseRelease) {
                openVisits.add(_open('v9', 'Frau Meier', 'not_reviewed'));
                return handler.reject(
                  DioException(
                    requestOptions: request,
                    response: Response(
                      requestOptions: request,
                      statusCode: 409,
                      data: {
                        'error': 'month is open',
                        'message': 'Der Monat November 2026 lässt sich noch nicht freigeben: 1 Einsatz noch nicht geprüft oder abgeschlossen.',
                        'reason': 'month_open',
                      },
                    ),
                  ),
                );
              }
              locked = true;
              return handler.resolve(
                ok({'month': '2026-11', 'lockedCount': 2, 'waitingCount': 0}),
              );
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

  Future<void> pump(WidgetTester tester, double width, _Backend backend) async {
    tester.view.physicalSize = Size(width, 2400);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    final state = backend.state();
    addTearDown(state.dispose);
    await tester.runAsync(() => state.connect('nicole@matthias.de', 'pw'));
    await tester.pumpWidget(
      MaterialApp(
        theme: buildNahbarTheme(),
        home: Scaffold(
          body: MonthReleasePage(
            state: state,
            initialMonth: DateTime(2026, 11),
          ),
        ),
      ),
    );
    await tester.pumpAndSettle();
  }

  final release = find.byKey(const Key('release-month'));
  final confirm = find.descendant(
    of: find.byType(AlertDialog),
    matching: find.widgetWithText(FilledButton, 'Monat freigeben'),
  );

  for (final width in [320.0, 1280.0]) {
    group('at ${width.toInt()} px', () {
      testWidgets('names what keeps the month from release', (tester) async {
        final backend = _Backend();
        await pump(tester, width, backend);

        expect(backend.requests.single.queryParameters, {'month': '2026-11'});
        expect(find.text('4 von 6 Einsätzen geprüft'), findsOneWidget);
        expect(
          find.text('Bei 1 Kunde fehlt die Unterschrift.'),
          findsOneWidget,
        );
        expect(find.text('2 Einsätze noch nicht geprüft'), findsOneWidget);
        expect(find.byKey(const Key('open-v2')), findsOneWidget);
        expect(find.text('Nicht geprüft'), findsOneWidget);
        expect(find.text('Nicht abgeschlossen'), findsOneWidget);
        expect(find.text('Maria Fischer'), findsOneWidget);
        expect(
          find.text('2 von 3 Einsätzen ohne Unterschrift'),
          findsOneWidget,
        );
        expect(tester.widget<FilledButton>(release).onPressed, isNull);
        expect(tester.takeException(), isNull);
      });

      testWidgets('notes a signature on paper and reloads', (tester) async {
        final backend = _Backend();
        await pump(tester, width, backend);

        await tester.tap(find.text('Unterschrift liegt in Papierform vor'));
        await tester.pumpAndSettle();

        final put = backend.requests.firstWhere((r) => r.method == 'PUT');
        expect(put.queryParameters, {'month': '2026-11'});
        expect(find.text('Alle Unterschriften liegen vor.'), findsOneWidget);
        expect(find.text('Unterschrift fehlt'), findsNothing);
      });

      testWidgets('releases the month after a confirmation', (tester) async {
        final backend = _Backend(ready: true);
        await pump(tester, width, backend);

        expect(find.text('Einsätze offen'), findsNothing);
        expect(tester.widget<FilledButton>(release).onPressed, isNotNull);
        await tester.tap(release);
        await tester.pumpAndSettle();
        expect(
          find.text('${monthDe(DateTime(2026, 11))} freigeben?'),
          findsOne,
        );
        await tester.tap(confirm);
        await tester.pumpAndSettle();

        final post = backend.requests.firstWhere((r) => r.method == 'POST');
        expect(post.data, {'month': '2026-11'});
        expect(
          find.text(
            '${monthDe(DateTime(2026, 11))} freigegeben, 2 Kunden gesperrt.',
          ),
          findsOneWidget,
        );
        expect(find.byKey(const Key('month-locked')), findsOneWidget);
        expect(tester.widget<FilledButton>(release).onPressed, isNull);
        expect(tester.takeException(), isNull);
      });

      testWidgets('shows the refusal and the new open visit when the month '
          'changed meanwhile', (tester) async {
        final backend = _Backend(ready: true)..refuseRelease = true;
        await pump(tester, width, backend);

        await tester.tap(release);
        await tester.pumpAndSettle();
        await tester.tap(confirm);
        await tester.pumpAndSettle();

        expect(
          find.textContaining('lässt sich noch nicht freigeben'),
          findsOneWidget,
        );
        expect(find.byKey(const Key('open-v9')), findsOneWidget);
        expect(tester.widget<FilledButton>(release).onPressed, isNull);
        expect(tester.takeException(), isNull);
      });

      testWidgets('shows a released month as locked', (tester) async {
        final backend = _Backend(ready: true)..locked = true;
        await pump(tester, width, backend);

        expect(find.byKey(const Key('month-locked')), findsOneWidget);
        expect(find.textContaining('nur mit Begründung'), findsOneWidget);
        expect(tester.widget<FilledButton>(release).onPressed, isNull);
      });

      testWidgets('steps to the month before', (tester) async {
        final backend = _Backend(ready: true);
        await pump(tester, width, backend);

        await tester.tap(find.byKey(const Key('month-prev')));
        await tester.pumpAndSettle();

        expect(backend.requests.last.queryParameters, {'month': '2026-10'});
      });
    });
  }
}
