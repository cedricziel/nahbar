import 'package:dio/dio.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/access.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/modules_model.dart';
import 'package:nahbar/screens/modules.dart';
import 'package:nahbar/screens/settings.dart';
import 'package:nahbar/screens/shell.dart';
import 'package:nahbar/theme.dart';

Map<String, dynamic> _module(ModuleState m) => {
  'key': m.key,
  'name': m.name,
  'requires': m.requires,
  'enabled': m.enabled,
  'active': m.active,
};

/// A tenant on a fake API that switches modules as the real one does, or
/// refuses every switch with [refusal].
class _Tenant {
  _Tenant({this.refusal});

  final Map<String, dynamic>? refusal;
  final disabled = <String>{};
  final requests = <String>[];

  List<Map<String, dynamic>> get modules => [
    for (final m in moduleStatesFor(disabled)) _module(m),
  ];

  AppState state() {
    final dio = Dio();
    dio.interceptors.add(
      InterceptorsWrapper(
        onRequest: (request, handler) {
          final route = '${request.method} ${request.path}';
          requests.add(route);
          if (request.method == 'PUT' && refusal != null) {
            return handler.reject(
              DioException(
                requestOptions: request,
                response: Response(
                  requestOptions: request,
                  statusCode: 409,
                  data: refusal,
                ),
                type: DioExceptionType.badResponse,
              ),
            );
          }
          if (request.method == 'PUT') {
            final key = request.path.split('/').last;
            (request.data['enabled'] as bool)
                ? disabled.remove(key)
                : disabled.add(key);
          }
          final data = switch (route) {
            'POST /auth/login' => {'token': 'token'},
            'GET /me' => {
              'id': 'user',
              'name': 'Sabine Weber',
              'email': 'office@matthias.de',
              'kind': 'personal',
              'permissions': permissionModules.keys.toList(),
              'modules': [
                for (final m in modules)
                  if (m['active'] as bool) m['key'],
              ],
              'tenantId': 'tenant',
              'tenantName': 'Testbetrieb',
              'team': 'Team A',
            },
            'GET /schedule' => {'assignments': []},
            'GET /modules' => {'items': modules},
            _ when request.method == 'PUT' => {'items': modules},
            _ => {'items': []},
          };
          handler.resolve(Response(requestOptions: request, data: data));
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

  Future<void> pump(
    WidgetTester tester,
    Widget child, {
    double width = 1280,
  }) async {
    tester.view.physicalSize = Size(width, 2400);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    await tester.pumpWidget(
      MaterialApp(
        theme: buildNahbarTheme(),
        home: Scaffold(body: SingleChildScrollView(child: child)),
      ),
    );
    await tester.pumpAndSettle();
  }

  Future<AppState> connect(WidgetTester tester, _Tenant tenant) async {
    final state = tenant.state();
    addTearDown(state.dispose);
    await tester.runAsync(() => state.connect('office@matthias.de', 'pw'));
    return state;
  }

  /// Confirms the dialog and lets the fake API answer outside fake time.
  Future<void> confirmSwitchOff(WidgetTester tester) async {
    await tester.runAsync(() async {
      await tester.tap(find.text('Ausschalten'));
      await Future<void>.delayed(const Duration(milliseconds: 50));
    });
    await tester.pumpAndSettle();
  }

  Finder tile(String key) => find.byKey(ValueKey('module-$key'));

  bool switchable(WidgetTester tester, String key) =>
      tester.widget<SwitchListTile>(tile(key)).onChanged != null;

  group('the Module tab', () {
    tearDown(() => appState.openDemo());

    Future<void> showSettings(WidgetTester tester, String role) async {
      appState.openDemo(access: Access.systemRole(role));
      await pump(
        tester,
        const SizedBox(height: 900, child: SettingsPage()),
        width: 1600,
      );
    }

    testWidgets('shows for the office, which may manage modules', (
      tester,
    ) async {
      await showSettings(tester, 'buero');
      expect(find.widgetWithText(Tab, 'Module'), findsOne);
    });

    test('has a direct link only for the office', () {
      expect(mayOpen(Access.systemRole('buero'), '/settings/modules'), isTrue);
      expect(mayOpen(Access.systemRole('pdl'), '/settings/modules'), isFalse);
    });

    testWidgets('stays hidden from the care management', (tester) async {
      await showSettings(tester, 'pdl');
      expect(find.widgetWithText(Tab, 'Module'), findsNothing);
    });
  });

  testWidgets('switching dunning off asks first and drops it from the menu', (
    tester,
  ) async {
    final tenant = _Tenant();
    final state = await connect(tester, tenant);
    await pump(tester, ModulesCard(state: state));
    expect(
      navEntriesFor(state.access).map((e) => e.label),
      contains('Mahnwesen'),
    );

    await tester.tap(tile('mahnwesen'));
    await tester.pumpAndSettle();
    expect(find.text('Mahnwesen ausschalten?'), findsOne);
    expect(find.textContaining('keine Daten gelöscht'), findsOne);
    await confirmSwitchOff(tester);

    expect(tenant.requests, contains('PUT /modules/mahnwesen'));
    expect(tenant.requests.where((r) => r == 'GET /me'), hasLength(2));
    expect(state.access.moduleActive('mahnwesen'), isFalse);
    expect(
      navEntriesFor(state.access).map((e) => e.label),
      isNot(contains('Mahnwesen')),
    );
    expect(tester.widget<SwitchListTile>(tile('mahnwesen')).value, isFalse);
  });

  testWidgets('cancelling the dialog keeps the module on', (tester) async {
    final tenant = _Tenant();
    final state = await connect(tester, tenant);
    await pump(tester, ModulesCard(state: state));

    await tester.tap(tile('webhooks'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Abbrechen'));
    await tester.pumpAndSettle();

    expect(tenant.requests, isNot(contains('PUT /modules/webhooks')));
  });

  testWidgets('a module an active one needs cannot be switched off', (
    tester,
  ) async {
    final state = await connect(tester, _Tenant());
    await pump(tester, ModulesCard(state: state));

    expect(switchable(tester, 'abrechnung'), isFalse);
    expect(
      find.text(
        'Wird gebraucht von Mahnwesen, Buchhaltungsexport; '
        'diese zuerst ausschalten',
      ),
      findsOne,
    );
    expect(switchable(tester, 'mahnwesen'), isTrue);
    expect(switchable(tester, 'kern'), isFalse);
    expect(find.text('Immer eingeschaltet'), findsOne);
  });

  testWidgets('a module whose prerequisite is off cannot be switched on', (
    tester,
  ) async {
    final tenant = _Tenant()..disabled.addAll(['abrechnung', 'mahnwesen']);
    final state = await connect(tester, tenant);
    await pump(tester, ModulesCard(state: state));

    expect(switchable(tester, 'mahnwesen'), isFalse);
    expect(find.text('Erst Abrechnung einschalten'), findsOne);
    expect(switchable(tester, 'abrechnung'), isTrue);
  });

  testWidgets('a refusal names the blocking modules and reloads the list', (
    tester,
  ) async {
    final tenant = _Tenant(
      refusal: {
        'error': 'active modules require this module',
        'message': 'Andere eingeschaltete Module setzen dieses Modul voraus.',
        'reason': 'module_in_use',
        'modules': ['mahnwesen'],
      },
    )..disabled.addAll(['mahnwesen', 'buchhaltungsexport']);
    final state = await connect(tester, tenant);
    await pump(tester, ModulesCard(state: state));
    expect(switchable(tester, 'abrechnung'), isTrue);
    // Someone else switches dunning on meanwhile.
    tenant.disabled.remove('mahnwesen');

    await tester.tap(tile('abrechnung'));
    await tester.pumpAndSettle();
    await confirmSwitchOff(tester);

    expect(
      find.text(
        'Abrechnung wird noch gebraucht von: Mahnwesen. '
        'Bitte diese Module zuerst ausschalten.',
      ),
      findsOne,
    );
    expect(switchable(tester, 'abrechnung'), isFalse);
  });

  testWidgets('the demo switches modules without a server', (tester) async {
    final state = AppState();
    addTearDown(state.dispose);
    await pump(tester, ModulesCard(state: state));

    await tester.tap(tile('mahnwesen'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Ausschalten'));
    await tester.pumpAndSettle();

    expect(state.access.moduleActive('mahnwesen'), isFalse);
    expect(
      find.text(
        'Wird gebraucht von Buchhaltungsexport; diese zuerst ausschalten',
      ),
      findsOne,
    );
  });

  for (final width in [320.0, 1280.0]) {
    testWidgets('lays out every module at $width px', (tester) async {
      final state = AppState();
      addTearDown(state.dispose);
      await pump(tester, ModulesCard(state: state), width: width);

      expect(tester.takeException(), isNull);
      expect(find.byType(SwitchListTile), findsNWidgets(allModules.length));
      expect(find.text('Setzt voraus: Abrechnung'), findsNWidgets(2));
    });
  }
}
