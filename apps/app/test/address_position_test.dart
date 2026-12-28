import 'package:dio/dio.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:material_ui/material_ui.dart';
import 'package:nahbar/address_position.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/theme.dart';

import 'support/me.dart';

const _client = {
  'id': 'c1',
  'firstName': 'Erika',
  'lastName': 'Beispiel',
  'birthDate': '1940-01-01',
  'positionStatus': 'ambiguous',
};

/// A signed-in state whose API answers a new position with [answer] and
/// records what it was sent.
Future<AppState> _connected(
  WidgetTester tester, {
  required (int, Map<String, Object?>) answer,
  List<(String, Object?)>? sent,
  String role = 'office',
}) async {
  final dio = Dio();
  dio.interceptors.add(
    InterceptorsWrapper(
      onRequest: (request, handler) {
        if (request.path.endsWith('/position')) {
          sent?.add((request.path, request.data));
          final response = Response(
            requestOptions: request,
            statusCode: answer.$1,
            data: answer.$2,
          );
          return answer.$1 < 400
              ? handler.resolve(response)
              : handler.reject(
                  DioException.badResponse(
                    statusCode: answer.$1,
                    requestOptions: request,
                    response: response,
                  ),
                );
        }
        handler.resolve(
          Response(
            requestOptions: request,
            data: switch ('${request.method} ${request.path}') {
              'POST /auth/login' => {'token': 'token'},
              'GET /me' => {
                'id': 'user',
                'name': 'Sabine Weber',
                'email': 'office@example.test',
                ...meAccess(role),
                'tenantId': 'tenant',
                'tenantName': 'Beispiel Betreuung',
                'team': 'Team A',
              },
              'GET /clients' => {
                'items': [_client],
              },
              'GET /schedule' => {'assignments': []},
              _ => {'items': []},
            },
          ),
        );
      },
    ),
  );
  final state = AppState(
    api: ApiClient(dio: dio, baseUrl: 'http://localhost:8080/api/v1'),
  );
  addTearDown(state.dispose);
  await tester.runAsync(() => state.connect('office@example.test', 'pw'));
  return state;
}

Future<void> _pump(WidgetTester tester, AppState state, double width) async {
  tester.view.physicalSize = Size(width, 900);
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.reset);
  await tester.pumpWidget(
    MaterialApp(
      theme: buildNahbarTheme(),
      home: Scaffold(
        body: ListenableBuilder(
          listenable: state,
          builder: (_, _) => AddressPosition(
            owner: PositionOwner.client,
            id: 'c1',
            status: state.clients.single.positionStatus,
            state: state,
          ),
        ),
      ),
    ),
  );
}

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  test('coordinates are read as map services copy them', () {
    expect(parseCoordinates('51.3951, 8.0641'), (lat: 51.3951, lng: 8.0641));
    expect(parseCoordinates('51,3951 8,0641'), (lat: 51.3951, lng: 8.0641));
    expect(parseCoordinates('51.3951'), isNull);
    expect(parseCoordinates('Musterstraße 12'), isNull);
  });

  for (final width in const [320.0, 1280.0]) {
    // Story: adresskoordinaten: Fehlende Position fällt auf
    testWidgets('an unknown position warns and can be set at $width px', (
      tester,
    ) async {
      final sent = <(String, Object?)>[];
      final state = await _connected(
        tester,
        answer: (200, {'positionStatus': 'manual'}),
        sent: sent,
      );
      await _pump(tester, state, width);
      expect(find.text('Position mehrdeutig'), findsOneWidget);
      expect(
        find.textContaining('Fahrten zu dieser Adresse bleiben unvollständig'),
        findsOneWidget,
      );

      await tester.tap(find.text('Position setzen'));
      await tester.pumpAndSettle();
      await tester.enterText(
        find.widgetWithText(TextField, 'Straße und Hausnummer'),
        'Beispielweg 3',
      );
      await tester.enterText(find.widgetWithText(TextField, 'PLZ'), '59821');
      await tester.enterText(find.widgetWithText(TextField, 'Ort'), 'Arnsberg');
      await tester.tap(find.text('Speichern'));
      await tester.pumpAndSettle();

      expect(sent.single.$1, '/clients/c1/position');
      expect(sent.single.$2, {
        'street': 'Beispielweg 3',
        'zip': '59821',
        'city': 'Arnsberg',
      });
      expect(find.text('Von Hand gesetzt'), findsOneWidget);
      expect(find.text('Position mehrdeutig'), findsNothing);
    });
  }

  testWidgets('coordinates are checked before they are sent', (tester) async {
    final sent = <(String, Object?)>[];
    final state = await _connected(
      tester,
      answer: (200, {'positionStatus': 'manual'}),
      sent: sent,
    );
    await _pump(tester, state, 400);
    await tester.tap(find.text('Position setzen'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Adresse in der Nähe'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Koordinaten').last);
    await tester.pumpAndSettle();
    final field = find.widgetWithText(TextField, 'Breite, Länge');
    await tester.enterText(field, 'dort');
    await tester.tap(find.text('Speichern'));
    await tester.pumpAndSettle();
    expect(find.textContaining('Gib Breite und Länge an'), findsOneWidget);
    expect(sent, isEmpty);

    await tester.enterText(field, '51.3951, 8.0641');
    await tester.tap(find.text('Speichern'));
    await tester.pumpAndSettle();
    expect(sent.single.$2, {'lat': 51.3951, 'lng': 8.0641});
  });

  testWidgets('an address nearby that is unknown too keeps the dialog open', (
    tester,
  ) async {
    final state = await _connected(
      tester,
      answer: (
        422,
        {
          'error': 'validation failed',
          'fields': {'street': 'not_found'},
        },
      ),
    );
    await _pump(tester, state, 400);
    await tester.tap(find.text('Position setzen'));
    await tester.pumpAndSettle();
    await tester.enterText(
      find.widgetWithText(TextField, 'Straße und Hausnummer'),
      'Nirgendweg 1',
    );
    await tester.enterText(find.widgetWithText(TextField, 'Ort'), 'Arnsberg');
    await tester.tap(find.text('Speichern'));
    await tester.pumpAndSettle();
    expect(
      find.text('Diese Adresse steht nicht im Verzeichnis.'),
      findsOneWidget,
    );
    expect(find.byType(AddressPositionDialog), findsOneWidget);
  });

  testWidgets('without the permission there is a warning but no action', (
    tester,
  ) async {
    final state = await _connected(tester, answer: (200, {}), role: 'field');
    await tester.pumpWidget(
      MaterialApp(
        theme: buildNahbarTheme(),
        home: Scaffold(
          body: AddressPosition(
            owner: PositionOwner.client,
            id: 'c1',
            status: PositionStatus.ambiguous,
            state: state,
          ),
        ),
      ),
    );
    expect(find.text('Position mehrdeutig'), findsOneWidget);
    expect(find.text('Position setzen'), findsNothing);
  });
}
