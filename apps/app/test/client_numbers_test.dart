import 'package:dio/dio.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:go_router/go_router.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:material_ui/material_ui.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/palette/palette_index.dart';
import 'package:nahbar/screens/client_numbers.dart';
import 'package:nahbar/screens/clients.dart';
import 'package:nahbar/theme.dart';

import 'support/csv_capture.dart';
import 'support/me.dart';

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  late AppState original;
  setUp(() => original = demoSavingFiles().original);
  tearDown(() => appState = original);

  void sizeTo(WidgetTester tester, Size size) {
    tester.view.physicalSize = size;
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
  }

  for (final size in const [Size(320, 1600), Size(1280, 1000)]) {
    final at = '${size.width.toInt()} px';

    // Story: kundennummer: Nummer im Kundenkopf
    testWidgets('the client header names the number at $at', (tester) async {
      sizeTo(tester, size);
      final client = appState.clients.first;
      final router = GoRouter(
        initialLocation: '/clients/${client.id}',
        routes: [
          GoRoute(
            path: '/clients/:id',
            builder: (_, state) =>
                ClientDetailPage(clientId: state.pathParameters['id']!),
          ),
        ],
      );
      addTearDown(router.dispose);
      await tester.pumpWidget(
        MaterialApp.router(theme: buildNahbarTheme(), routerConfig: router),
      );
      await tester.pumpAndSettle();

      expect(
        find.textContaining('Kd.-Nr.\u00a0${client.clientNumber}'),
        findsOneWidget,
      );
      expect(tester.takeException(), isNull);
    });

    testWidgets('the number format is changed or refused at $at', (
      tester,
    ) async {
      sizeTo(tester, size);
      final puts = <Map<String, dynamic>>[];
      var format = <String, dynamic>{
        'prefix': '',
        'nextNumber': 10241,
        'digits': 5,
      };
      const taken = 'Bereits vergeben, der kleinste mögliche Wert ist 10241';
      final dio = Dio();
      dio.interceptors.add(
        InterceptorsWrapper(
          onRequest: (request, handler) {
            Response<dynamic> answer(dynamic data, [int status = 200]) =>
                Response(
                  requestOptions: request,
                  data: data,
                  statusCode: status,
                );
            final path = request.uri.path.replaceFirst('/api/v1', '');
            if (path == '/tenant/client-numbers' && request.method == 'PUT') {
              final body = Map<String, dynamic>.from(request.data as Map);
              puts.add(body);
              if (body['nextNumber'] == 10100) {
                return handler.reject(
                  DioException(
                    requestOptions: request,
                    response: answer({
                      'error': 'validation failed',
                      'fields': {'nextNumber': 'out_of_range'},
                      'messages': {'nextNumber': taken},
                    }, 422),
                    type: DioExceptionType.badResponse,
                  ),
                );
              }
              format = body;
            }
            handler.resolve(switch (path) {
              '/auth/login' => answer({'token': 'token'}),
              '/me' => answer({
                'id': 'user',
                'name': 'Büro',
                'email': 'buero@example.de',
                ...meAccess('office'),
                'tenantId': 'tenant',
                'tenantName': 'Testbetrieb',
                'team': '',
              }),
              '/tenant/client-numbers' => answer(format),
              _ => answer({'items': []}),
            });
          },
        ),
      );
      final state = AppState(
        api: ApiClient(dio: dio, baseUrl: 'http://localhost:8080/api/v1'),
      );
      addTearDown(state.dispose);
      await tester.runAsync(() => state.connect('buero@example.de', 'x'));
      await tester.pumpWidget(
        MaterialApp(
          theme: buildNahbarTheme(),
          home: Scaffold(
            body: SingleChildScrollView(child: ClientNumbersCard(state: state)),
          ),
        ),
      );
      Future<void> settle() async {
        await tester.runAsync(
          () => Future<void>.delayed(const Duration(milliseconds: 80)),
        );
        await tester.pumpAndSettle();
      }

      Future<void> enter(String label, String value) =>
          tester.enterText(find.widgetWithText(TextField, label), value);

      await settle();
      expect(find.text('10241'), findsOneWidget);

      await tester.tap(find.byIcon(Icons.edit_outlined));
      await tester.pumpAndSettle();
      await enter('Nächste Zahl', '10100');
      await tester.tap(find.text('Speichern'));
      await settle();
      expect(find.text(taken), findsWidgets);

      await enter('Vorsatz (freiwillig)', 'K-');
      await enter('Nächste Zahl', '500');
      await tester.pump();
      expect(find.text('Der nächste Kunde erhält K-00500.'), findsOneWidget);
      await tester.tap(find.text('Speichern'));
      await settle();
      expect(puts.last, {'prefix': 'K-', 'nextNumber': 500, 'digits': 5});
      expect(find.text('K-00500'), findsOneWidget);
      expect(tester.takeException(), isNull);
    });
  }

  // Story: kundennummer: Kunde über die Nummer finden
  test('demo mode offers a number no demo client has', () async {
    final state = AppState();
    final next = (await state.clientNumberFormat()).example;
    expect(state.clients.map((c) => c.clientNumber), isNot(contains(next)));
    expect(next, '10015');
  });

  test('the search finds a client by number, first of all hits', () {
    final client = appState.clients[2];
    final groups = PaletteIndex(appState).query(client.clientNumber);
    expect(groups.first.hits.first.item.title, client.name);
  });

  testWidgets('the client list shows and finds the number', (tester) async {
    await pumpDesktopPage(tester, const ClientsPage());
    final client = appState.clients[2];
    expect(find.textContaining('Kd.-Nr.'), findsWidgets);

    await tester.enterText(
      find.widgetWithText(TextField, 'Name, Ort oder Kd.-Nr.'),
      client.clientNumber,
    );
    await tester.pumpAndSettle();
    expect(find.text(client.name), findsOneWidget);
    expect(find.text(appState.clients.first.name), findsNothing);
  });
}
