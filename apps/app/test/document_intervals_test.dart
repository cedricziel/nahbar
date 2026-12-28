import 'package:dio/dio.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/screens/document_intervals.dart';
import 'package:nahbar/theme.dart';

import 'support/me.dart';

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  for (final size in const [Size(320, 1600), Size(1280, 1000)]) {
    final at = '${size.width.toInt()} px';

    // Story: mitarbeiter-dokumente: Führerschein alle 18 Monate
    // Story: mitarbeiter-dokumente: Unzulässiger Prüfabstand
    testWidgets('the review interval of a kind is changed, refused and reset '
        'at $at', (tester) async {
      final puts = <Map<String, dynamic>>[];
      var firstAid = <String, dynamic>{
        'kind': 'erste_hilfe',
        'months': 24,
        'defaultMonths': 24,
        'custom': false,
      };
      final dio = Dio();
      dio.interceptors.add(
        InterceptorsWrapper(
          onRequest: (request, handler) {
            Response<dynamic> ok(dynamic data) =>
                Response(requestOptions: request, data: data);
            final path = request.uri.path.replaceFirst('/api/v1', '');
            if (path == '/tenant/document-intervals' &&
                request.method == 'PUT') {
              final body = Map<String, dynamic>.from(request.data as Map);
              puts.add(body);
              if (body['months'] == 0) {
                return handler.reject(
                  DioException(
                    requestOptions: request,
                    response: Response(
                      requestOptions: request,
                      statusCode: 422,
                      data: {
                        'error': 'validation failed',
                        'fields': {'months': 'out_of_range'},
                      },
                    ),
                    type: DioExceptionType.badResponse,
                  ),
                );
              }
              firstAid = body['reset'] == true
                  ? {...firstAid, 'months': 24, 'custom': false}
                  : {...firstAid, 'months': body['months'], 'custom': true};
              return handler.resolve(ok(firstAid));
            }
            handler.resolve(switch (path) {
              '/auth/login' => ok({'token': 'token'}),
              '/me' => ok({
                'id': 'user',
                'name': 'Büro',
                'email': 'buero@example.de',
                ...meAccess('office'),
                'tenantId': 'tenant',
                'tenantName': 'Testbetrieb',
                'team': '',
              }),
              '/tenant/document-intervals' => ok({
                'items': [
                  {
                    'kind': 'fuehrerschein',
                    'months': 24,
                    'defaultMonths': 24,
                    'custom': false,
                  },
                  firstAid,
                  {'kind': 'personalausweis', 'months': null, 'custom': false},
                ],
              }),
              _ => ok({'items': []}),
            });
          },
        ),
      );
      final state = AppState(
        api: ApiClient(dio: dio, baseUrl: 'http://localhost:8080/api/v1'),
      );
      addTearDown(state.dispose);
      await tester.runAsync(() => state.connect('buero@example.de', 'x'));
      tester.view.physicalSize = size;
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);
      await tester.pumpWidget(
        MaterialApp(
          theme: buildNahbarTheme(),
          home: Scaffold(
            body: SingleChildScrollView(
              child: DocumentIntervalsCard(state: state),
            ),
          ),
        ),
      );
      Future<void> settle() async {
        await tester.runAsync(
          () => Future<void>.delayed(const Duration(milliseconds: 80)),
        );
        await tester.pumpAndSettle();
      }

      await settle();
      expect(find.text('24 Monate · Vorgabe'), findsNWidgets(2));
      expect(find.text('kein Prüfabstand · Vorgabe'), findsOneWidget);

      Future<void> edit() async {
        await tester.tap(
          find.descendant(
            of: find.byKey(const Key('interval-erste_hilfe')),
            matching: find.byIcon(Icons.edit_outlined),
          ),
        );
        await tester.pumpAndSettle();
      }

      // 18 months is stored and shown as the own setting.
      await edit();
      await tester.enterText(find.widgetWithText(TextField, 'Monate'), '18');
      await tester.tap(find.text('Speichern'));
      await settle();
      expect(puts.last, {'kind': 'erste_hilfe', 'months': 18});
      expect(find.text('18 Monate · eigene Einstellung'), findsOneWidget);

      // 0 months is refused before it is sent; the old interval stays.
      await edit();
      await tester.enterText(find.widgetWithText(TextField, 'Monate'), '0');
      await tester.tap(find.text('Speichern'));
      await tester.pumpAndSettle();
      expect(find.text('Gib ganze Monate von 1 bis 120 an.'), findsOneWidget);
      expect(puts, hasLength(1));

      // The default comes back with the reset.
      await tester.tap(find.textContaining('Auf Vorgabe zurücksetzen'));
      await settle();
      expect(puts.last, {'kind': 'erste_hilfe', 'reset': true});
      expect(find.text('24 Monate · Vorgabe'), findsNWidgets(2));
      expect(tester.takeException(), isNull);
    });
  }
}
