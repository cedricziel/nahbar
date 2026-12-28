import 'package:dio/dio.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/screens/tenant_profile.dart';
import 'package:nahbar/theme.dart';

import 'support/me.dart';

typedef _Handler = Object? Function(RequestOptions request);

const _stored = {
  'id': 'tenant',
  'name': 'Nahbar Betreuung',
  'slug': 'nahbar-betreuung',
  'street': 'Aachener Straße 12',
  'zip': '40223',
  'city': 'Düsseldorf',
  'phone': '0211 334 8800',
  'email': 'kontakt@nahbar.example',
};

AppState _live(Map<String, _Handler> routes, {String role = 'office'}) {
  final dio = Dio();
  final client = ApiClient(dio: dio, baseUrl: 'http://localhost:8080/api/v1');
  dio.interceptors.add(
    InterceptorsWrapper(
      onRequest: (request, handler) {
        final data = switch ('${request.method} ${request.path}') {
          'POST /auth/login' => {'token': 'token'},
          'GET /me' => {
            'id': 'user',
            'name': 'Sabine Weber',
            'email': 'office@matthias.de',
            ...meAccess(role),
            'tenantId': 'tenant',
            'tenantName': 'Nahbar Betreuung',
            'team': 'Team A',
          },
          'GET /schedule' => {'assignments': []},
          final key => routes[key]?.call(request) ?? {'items': []},
        };
        handler.resolve(Response(requestOptions: request, data: data));
      },
    ),
  );
  return AppState(api: client);
}

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  Future<AppState> connected(
    WidgetTester tester,
    Map<String, _Handler> routes, {
    String role = 'office',
  }) async {
    final state = _live(routes, role: role);
    addTearDown(state.dispose);
    await tester.runAsync(() => state.connect('office@matthias.de', 'pw'));
    return state;
  }

  Future<void> pump(WidgetTester tester, AppState state, Size size) async {
    tester.view.physicalSize = size;
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    await tester.pumpWidget(
      MaterialApp(
        theme: buildNahbarTheme(),
        home: Scaffold(
          body: SingleChildScrollView(child: TenantProfileCard(state: state)),
        ),
      ),
    );
  }

  String textOf(WidgetTester tester, String label) => tester
      .widget<TextField>(find.widgetWithText(TextField, label))
      .controller!
      .text;

  for (final size in const [Size(320, 900), Size(1280, 900)]) {
    testWidgets('office edits the master data at ${size.width.toInt()} px', (
      tester,
    ) async {
      Object? sent;
      final state = await connected(tester, {
        'GET /tenant': (_) => _stored,
        'PUT /tenant/profile': (request) {
          sent = request.data;
          return {..._stored, 'city': 'Köln'};
        },
      });
      await pump(tester, state, size);

      expect(textOf(tester, 'Name des Trägers'), 'Nahbar Betreuung');
      expect(textOf(tester, 'PLZ'), '40223');
      expect(find.textContaining('nahbar-betreuung'), findsOneWidget);
      await tester.enterText(find.widgetWithText(TextField, 'Ort'), 'Köln');
      await tester.ensureVisible(
        find.widgetWithText(FilledButton, 'Speichern'),
      );
      await tester.tap(find.widgetWithText(FilledButton, 'Speichern'));
      await tester.pumpAndSettle();

      expect(sent, {
        'name': 'Nahbar Betreuung',
        'street': 'Aachener Straße 12',
        'zip': '40223',
        'city': 'Köln',
        'phone': '0211 334 8800',
        'email': 'kontakt@nahbar.example',
      });
      expect(state.tenantProfile.city, 'Köln');
      expect(find.text('Stammdaten gespeichert.'), findsOneWidget);
      expect(tester.takeException(), isNull);
    });
  }

  // Story: mandanten-einrichtung: Leerer Name
  testWidgets('a field error from the server appears under its field', (
    tester,
  ) async {
    final state = await connected(tester, {
      'GET /tenant': (_) => _stored,
      'PUT /tenant/profile': (request) => throw DioException(
        requestOptions: request,
        response: Response(
          requestOptions: request,
          statusCode: 422,
          data: {
            'error': 'validation failed',
            'fields': {'name': 'required'},
          },
        ),
      ),
    });
    await pump(tester, state, const Size(1280, 900));

    await tester.enterText(
      find.widgetWithText(TextField, 'Name des Trägers'),
      ' ',
    );
    await tester.tap(find.widgetWithText(FilledButton, 'Speichern'));
    await tester.pumpAndSettle();

    expect(find.text('Pflichtfeld'), findsOneWidget);
    expect(state.tenantProfile.name, 'Nahbar Betreuung');
  });

  // Story: mandanten-einrichtung: Ohne Berechtigung
  testWidgets('without mandant.verwalten the fields are read-only', (
    tester,
  ) async {
    final state = await connected(tester, {
      'GET /tenant': (_) => _stored,
    }, role: 'pdl');
    await pump(tester, state, const Size(320, 900));

    expect(textOf(tester, 'Straße'), 'Aachener Straße 12');
    expect(find.widgetWithText(FilledButton, 'Speichern'), findsNothing);
    expect(
      tester
          .widgetList<TextField>(find.byType(TextField))
          .every((field) => field.enabled == false),
      isTrue,
    );
  });
}
