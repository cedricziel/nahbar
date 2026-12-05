import 'package:dio/dio.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/screens/change_log.dart';
import 'package:nahbar/screens/history.dart';
import 'package:nahbar/theme.dart';

import 'support/me.dart';

const _clientId = '11111111-1111-4111-8111-111111111111';

Map<String, dynamic> _entry({
  String id = 'a1',
  String? userName = 'Anna Muster',
  String? userId = 'u1',
  String? apiKeyName,
  String? apiKeyId,
  String? role = 'buero',
  String channel = 'app',
  String method = 'GET',
  String route = '/api/v1/clients/{id}',
  List<String> entityIds = const [_clientId],
  String? tool,
  int status = 200,
  String? clientIp = '203.0.113.7',
}) => {
  'id': id,
  'at': '2026-12-03T10:30:00Z',
  'userId': userId,
  'userName': userName,
  'apiKeyId': apiKeyId,
  'apiKeyName': apiKeyName,
  'role': role,
  'channel': channel,
  'method': method,
  'route': route,
  'entity': 'kern',
  'entityIds': entityIds,
  'tool': tool,
  'status': status,
  'durationMs': 12,
  'requestId': 'req-1',
  'clientIp': clientIp,
};

Map<String, dynamic> _viewer(String id, String name, int count, String at) => {
  'userId': id,
  'name': name,
  'count': count,
  'lastAt': at,
};

Map<String, dynamic> _history(List<Map<String, dynamic>> viewedBy) => {
  'entity': 'client',
  'entityId': _clientId,
  'since': '2026-12-01T08:00:00Z',
  'complete': true,
  'versions': [
    {
      'seq': 1,
      'txId': '1',
      'at': '2026-12-01T08:00:00Z',
      'op': 'create',
      'entity': 'client',
      'entityId': _clientId,
      'version': 1,
      'changedFields': ['first_name'],
      'actorUserId': 'u1',
      'actorName': 'Anna Muster',
      'apiKeyId': null,
      'channel': 'app',
      'requestId': 'req',
    },
  ],
  'viewedBy': viewedBy,
};

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  late AppState original;
  late List<RequestOptions> accessRequests;
  late List<String> historyPaths;
  late Map<String, dynamic> Function(RequestOptions) access;
  late Map<String, dynamic> Function() history;
  late bool failing;

  setUp(() {
    original = appState;
    accessRequests = [];
    historyPaths = [];
    failing = false;
    access = (_) => {
      'items': [
        _entry(),
        _entry(
          id: 'a2',
          apiKeyName: 'Abrechnungs-Export',
          apiKeyId: 'k1',
          role: null,
          channel: 'api',
          method: 'POST',
          route: '/api/v1/clients',
          entityIds: const [],
          status: 403,
        ),
        _entry(
          id: 'a3',
          userName: null,
          userId: null,
          role: null,
          channel: 'public',
          method: 'POST',
          route: '/api/v1/auth/login',
          entityIds: const [],
          status: 401,
        ),
      ],
      'nextCursor': null,
    };
    history = () => _history([
      _viewer('u2', 'Ben Beispiel', 3, '2026-12-04T09:00:00Z'),
      _viewer('u1', 'Anna Muster', 1, '2026-12-02T15:45:00Z'),
    ]);
  });
  tearDown(() => appState = original);

  AppState live({String role = 'office'}) {
    final dio = Dio();
    dio.interceptors.add(
      InterceptorsWrapper(
        onRequest: (request, handler) {
          final route = '${request.method} ${request.path}';
          if (route == 'GET /access') accessRequests.add(request);
          if (request.path.startsWith('/history/')) {
            historyPaths.add(request.path);
          }
          if (failing &&
              (route == 'GET /access' ||
                  request.path.startsWith('/history/'))) {
            return handler.reject(
              DioException(
                requestOptions: request,
                response: Response(
                  requestOptions: request,
                  statusCode: 500,
                  data: {'error': 'kaputt'},
                ),
                type: DioExceptionType.badResponse,
              ),
              true,
            );
          }
          final data = switch (route) {
            'POST /auth/login' => {'token': 'token'},
            'GET /me' => {
              'id': 'u1',
              'name': 'Anna Muster',
              'email': 'office@example.org',
              ...meAccess(role),
              'tenantId': 'tenant',
              'tenantName': 'Testbetrieb',
              'team': 'Team A',
            },
            'GET /users' => {
              'items': [
                {
                  'id': 'u1',
                  'email': 'anna@example.org',
                  'name': 'Anna Muster',
                  'role': 'office',
                  'active': true,
                  'hasPassword': true,
                },
                {
                  'id': 'u2',
                  'email': 'ben@example.org',
                  'name': 'Ben Beispiel',
                  'role': 'pdl',
                  'active': true,
                  'hasPassword': true,
                },
              ],
            },
            'GET /access' => access(request),
            _ when request.path.startsWith('/history/') => history(),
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

  Future<AppState> connected(
    WidgetTester tester, {
    String role = 'office',
  }) async {
    final state = live(role: role);
    addTearDown(state.dispose);
    await tester.runAsync(() => state.connect('office@example.org', 'pw'));
    return state;
  }

  void resize(WidgetTester tester, double width) {
    tester.view.physicalSize = Size(width, 1400);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
  }

  Future<void> pumpHome(WidgetTester tester, Widget home) async {
    await tester.pumpWidget(MaterialApp(theme: buildNahbarTheme(), home: home));
    await tester.pumpAndSettle();
  }

  Future<void> openAccess(WidgetTester tester, AppState state) async {
    await pumpHome(tester, Scaffold(body: ChangeLogPage(state: state)));
    await tester.tap(find.text('Zugriffe'));
    await tester.pumpAndSettle();
  }

  Finder dropdown(String label) => find.descendant(
    of: find.widgetWithText(InputDecorator, label),
    matching: find.byType(DropdownButton<String>),
  );

  group('Zugriffe in the change log', () {
    testWidgets('start on the changes and load nothing until chosen', (
      tester,
    ) async {
      resize(tester, 1200);
      await pumpHome(
        tester,
        Scaffold(body: ChangeLogPage(state: await connected(tester))),
      );

      expect(find.text('Änderungen'), findsOneWidget);
      expect(find.text('Zugriffe'), findsOneWidget);
      expect(accessRequests, isEmpty);
    });

    testWidgets('list who requested what, with the status', (tester) async {
      resize(tester, 1200);
      await openAccess(tester, await connected(tester));

      expect(accessRequests, hasLength(1));
      expect(find.textContaining('Anna Muster'), findsWidgets);
      expect(find.textContaining('Büro / Verwaltung'), findsOneWidget);
      expect(find.textContaining('03.12.2026'), findsWidgets);
      expect(find.text('GET /api/v1/clients/{id}'), findsOneWidget);
      expect(find.text('200'), findsOneWidget);
      // The record is named by a shortened id, not by the module.
      expect(find.textContaining('11111111'), findsOneWidget);
      // The address is a secondary detail.
      expect(find.textContaining('203.0.113.7'), findsWidgets);
    });

    testWidgets('name the key, or say that nobody was signed in', (
      tester,
    ) async {
      resize(tester, 1200);
      await openAccess(tester, await connected(tester));

      // A key acts as its owner, so the entry names both.
      expect(
        find.textContaining('Abrechnungs-Export (Anna Muster)'),
        findsOneWidget,
      );
      expect(find.text('POST /api/v1/clients'), findsOneWidget);
      expect(find.text('403'), findsOneWidget);
      expect(find.textContaining('Nicht angemeldet'), findsOneWidget);
      expect(find.text('401'), findsOneWidget);
    });

    testWidgets('translate each role of a person with several', (tester) async {
      access = (_) => {
        'items': [_entry(role: 'betreuungskraft,teamleitung,eigene_rolle')],
        'nextCursor': null,
      };
      resize(tester, 1200);
      await openAccess(tester, await connected(tester));

      expect(
        find.textContaining('Betreuungskraft, Teamleitung, eigene_rolle'),
        findsOneWidget,
      );
    });

    testWidgets('name the tool of an assistant call', (tester) async {
      access = (_) => {
        'items': [
          _entry(
            channel: 'mcp',
            method: 'POST',
            route: '/mcp',
            tool: 'get_client',
          ),
        ],
        'nextCursor': null,
      };
      resize(tester, 1200);
      await openAccess(tester, await connected(tester));

      expect(find.textContaining('get_client'), findsOneWidget);
      expect(find.textContaining('MCP'), findsOneWidget);
    });

    testWidgets('filter by period, person, status, route and record', (
      tester,
    ) async {
      resize(tester, 1200);
      await openAccess(tester, await connected(tester));
      expect(accessRequests.single.queryParameters, {'limit': 50});

      Future<void> choose(String label, String option) async {
        await tester.tap(dropdown(label));
        await tester.pumpAndSettle();
        await tester.tap(find.text(option).last);
        await tester.pumpAndSettle();
      }

      await choose('Person', 'Ben Beispiel');
      await choose('Status', '403 Verboten');
      await tester.enterText(
        find.widgetWithText(TextField, 'Route'),
        '/api/v1/clients/{id}',
      );
      await tester.testTextInput.receiveAction(TextInputAction.done);
      await tester.pumpAndSettle();
      await tester.enterText(
        find.widgetWithText(TextField, 'Datensatz-ID'),
        _clientId,
      );
      await tester.testTextInput.receiveAction(TextInputAction.done);
      await tester.pumpAndSettle();

      expect(accessRequests.last.queryParameters, {
        'userId': 'u2',
        'status': '403',
        'route': '/api/v1/clients/{id}',
        'entityId': _clientId,
        'limit': 50,
      });

      await tester.tap(find.text('Von festlegen'));
      await tester.pumpAndSettle();
      await tester.tap(find.text('1').first);
      await tester.tap(find.text('OK'));
      await tester.pumpAndSettle();
      expect(
        accessRequests.last.queryParameters['from'],
        matches(r'^\d{4}-\d{2}-01$'),
      );

      await tester.tap(find.text('Filter zurücksetzen'));
      await tester.pumpAndSettle();
      expect(accessRequests.last.queryParameters, {'limit': 50});
    });

    testWidgets('refuse a record id that is no UUID without asking', (
      tester,
    ) async {
      resize(tester, 1200);
      await openAccess(tester, await connected(tester));

      await tester.enterText(
        find.widgetWithText(TextField, 'Datensatz-ID'),
        'Muster',
      );
      await tester.testTextInput.receiveAction(TextInputAction.done);
      await tester.pumpAndSettle();

      expect(accessRequests, hasLength(1));
      expect(
        find.text('Bitte eine Datensatz-ID wie 1111… eingeben.'),
        findsOneWidget,
      );
    });

    testWidgets('page with the cursor', (tester) async {
      access = (request) => request.queryParameters['cursor'] == 'c1'
          ? {
              'items': [_entry(id: 'a9', route: '/api/v1/payers')],
              'nextCursor': null,
            }
          : {
              'items': [_entry()],
              'nextCursor': 'c1',
            };
      resize(tester, 1200);
      await openAccess(tester, await connected(tester));
      expect(find.text('GET /api/v1/payers'), findsNothing);

      await tester.tap(find.text('Mehr laden'));
      await tester.pumpAndSettle();

      expect(find.text('GET /api/v1/payers'), findsOneWidget);
      expect(find.text('GET /api/v1/clients/{id}'), findsOneWidget);
      expect(find.text('Mehr laden'), findsNothing);
    });

    testWidgets('show an empty state', (tester) async {
      access = (_) => {'items': [], 'nextCursor': null};
      resize(tester, 1200);
      await openAccess(tester, await connected(tester));

      expect(find.text('Keine Zugriffe'), findsOneWidget);
    });

    testWidgets('show an error and retry', (tester) async {
      failing = true;
      resize(tester, 1200);
      await openAccess(tester, await connected(tester));
      expect(
        find.text('Das Zugriffsprotokoll konnte nicht geladen werden.'),
        findsOneWidget,
      );

      failing = false;
      await tester.tap(find.text('Erneut versuchen'));
      await tester.pumpAndSettle();

      expect(find.text('GET /api/v1/clients/{id}'), findsOneWidget);
    });

    testWidgets('switch back to the changes', (tester) async {
      resize(tester, 1200);
      await openAccess(tester, await connected(tester));

      await tester.tap(find.text('Änderungen'));
      await tester.pumpAndSettle();

      expect(find.text('GET /api/v1/clients/{id}'), findsNothing);
      expect(find.text('Datensatz'), findsOneWidget);
    });

    testWidgets('fit 320 px', (tester) async {
      resize(tester, 320);
      await openAccess(tester, await connected(tester));

      expect(find.text('GET /api/v1/clients/{id}'), findsOneWidget);
      expect(tester.takeException(), isNull);

      await tester.tap(dropdown('Status'));
      await tester.pumpAndSettle();
      expect(tester.takeException(), isNull);
    });

    testWidgets('disappear when the session loses access', (tester) async {
      resize(tester, 1200);
      final state = await connected(tester);
      await openAccess(tester, state);
      expect(find.text('GET /api/v1/clients/{id}'), findsOneWidget);

      await tester.runAsync(state.signOut);
      await tester.pumpAndSettle();

      expect(find.text('GET /api/v1/clients/{id}'), findsNothing);
      expect(find.text('Zugriffe'), findsNothing);
    });

    testWidgets('offer validation failures and timeouts as status', (
      tester,
    ) async {
      resize(tester, 1200);
      await openAccess(tester, await connected(tester));

      await tester.tap(dropdown('Status'));
      await tester.pumpAndSettle();

      expect(find.text('422 Nicht verarbeitbar'), findsWidgets);
      expect(find.text('504 Zeitüberschreitung'), findsWidgets);
    });

    testWidgets('are not offered to a field worker', (tester) async {
      resize(tester, 1200);
      await pumpHome(
        tester,
        Scaffold(
          body: ChangeLogPage(
            state: await connected(tester, role: 'betreuungskraft'),
          ),
        ),
      );

      expect(find.text('Zugriffe'), findsNothing);
      expect(accessRequests, isEmpty);
    });
  });

  group('Eingesehen von in the history', () {
    Future<void> pumpView(WidgetTester tester, AppState state) => pumpHome(
      tester,
      Scaffold(
        body: SingleChildScrollView(
          child: EntityHistoryView(
            entity: 'client',
            entityId: _clientId,
            state: state,
          ),
        ),
      ),
    );

    testWidgets('lists each person with count and last access', (tester) async {
      resize(tester, 1000);
      await pumpView(tester, await connected(tester));

      expect(find.text('Eingesehen von'), findsOneWidget);
      expect(find.text('Ben Beispiel'), findsOneWidget);
      expect(find.textContaining('3 Zugriffe'), findsOneWidget);
      expect(find.textContaining('04.12.2026'), findsOneWidget);
      expect(find.text('Anna Muster'), findsOneWidget);
      expect(find.textContaining('1 Zugriff ·'), findsOneWidget);
      expect(find.textContaining('02.12.2026'), findsWidgets);
      // The version list is still there.
      expect(find.textContaining('Version 1'), findsOneWidget);
    });

    testWidgets('say so when nobody opened the record', (tester) async {
      history = () => _history(const []);
      resize(tester, 1000);
      await pumpView(tester, await connected(tester));

      expect(find.text('Eingesehen von'), findsOneWidget);
      expect(
        find.text('Noch niemand hat diesen Datensatz eingesehen.'),
        findsOneWidget,
      );
    });

    testWidgets('treat a server without viewedBy as nobody', (tester) async {
      history = () =>
          {..._history(const []), 'viewedBy': null}..remove('viewedBy');
      resize(tester, 1000);
      await pumpView(tester, await connected(tester));

      expect(
        find.text('Noch niemand hat diesen Datensatz eingesehen.'),
        findsOneWidget,
      );
    });

    testWidgets('name a viewer whose name is gone', (tester) async {
      history = () => _history([_viewer('u3', '', 2, '2026-12-04T09:00:00Z')]);
      resize(tester, 1000);
      await pumpView(tester, await connected(tester));

      expect(find.text('Unbekannte Person'), findsOneWidget);
    });

    testWidgets('fit 320 px', (tester) async {
      resize(tester, 320);
      await pumpView(tester, await connected(tester));

      expect(find.text('Ben Beispiel'), findsOneWidget);
      expect(tester.takeException(), isNull);
    });

    testWidgets('are not asked for a field worker', (tester) async {
      resize(tester, 1000);
      await pumpHome(
        tester,
        Scaffold(
          body: HistoryTabs(
            entity: 'client',
            entityId: _clientId,
            overview: const Text('Übersicht des Kunden'),
            state: await connected(tester, role: 'betreuungskraft'),
          ),
        ),
      );

      expect(find.text('Übersicht des Kunden'), findsOneWidget);
      expect(find.text('Verlauf'), findsNothing);
      expect(find.text('Eingesehen von'), findsNothing);
      expect(historyPaths, isEmpty);
    });
  });
}
