import 'package:dio/dio.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:go_router/go_router.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/access.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/changes_model.dart';
import 'package:nahbar/screens/change_log.dart';
import 'package:nahbar/screens/settings.dart';
import 'package:nahbar/theme.dart';

import 'support/me.dart';
import 'support/search_select.dart';

Map<String, dynamic> _change({
  int seq = 10,
  String tx = '500',
  String op = 'update',
  String entity = 'client',
  int version = 2,
  List<String> fields = const ['phone'],
  String? actor = 'Anna Muster',
  String channel = 'app',
}) => {
  'kind': 'change',
  'seq': seq,
  'txId': tx,
  'at': '2026-12-02T09:15:00Z',
  'op': op,
  'entity': entity,
  'entityId': '11111111-1111-4111-8111-111111111111',
  'version': version,
  'changedFields': fields,
  'actorUserId': actor == null ? null : 'u1',
  'actorName': actor,
  'apiKeyId': null,
  'channel': channel,
  'requestId': 'req-1',
};

Map<String, dynamic> _event({
  int seq = 20,
  String action = 'issue',
  String entity = 'invoice',
  List<Map<String, dynamic>>? changes,
  int? total,
  Map<String, dynamic>? after,
}) {
  final nested =
      changes ??
      [
        _change(
          seq: 18,
          entity: 'invoice',
          fields: ['status', 'issued_at', 'unknown_column'],
          tx: '600',
        ),
        _change(
          seq: 19,
          entity: 'invoice_line',
          op: 'create',
          version: 1,
          fields: ['amount_cents'],
          tx: '600',
        ),
      ];
  return {
    'kind': 'event',
    'seq': seq,
    'txId': '600',
    'at': '2026-12-03T10:30:00Z',
    'action': action,
    'entity': entity,
    'entityId': '22222222-2222-4222-8222-222222222222',
    'actorUserId': 'u1',
    'actorName': 'Anna Muster',
    'apiKeyId': null,
    'channel': 'app',
    'requestId': 'req-2',
    'before': null,
    'after': after,
    'changes': nested,
    'changesTotal': total ?? nested.length,
  };
}

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  late AppState original;
  late List<RequestOptions> requests;
  late Map<String, dynamic> Function(RequestOptions) changes;
  late bool failing;

  setUp(() {
    original = appState;
    requests = [];
    failing = false;
    changes = (_) => {
      'items': [_event(), _change(seq: 9, op: 'create', version: 1)],
      'nextCursor': null,
    };
  });
  tearDown(() => appState = original);

  AppState live({String role = 'office'}) {
    final dio = Dio();
    dio.interceptors.add(
      InterceptorsWrapper(
        onRequest: (request, handler) {
          final route = '${request.method} ${request.path}';
          if (route == 'GET /changes') requests.add(request);
          if (route == 'GET /changes' && failing) {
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
            'GET /changes' => changes(request),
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

  Finder dropdown(String label) => find.descendant(
    of: find.widgetWithText(InputDecorator, label),
    matching: find.byType(DropdownButton<String>),
  );

  void resize(WidgetTester tester, double width) {
    tester.view.physicalSize = Size(width, 900);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
  }

  Future<void> pumpPage(WidgetTester tester, AppState state) async {
    await tester.pumpWidget(
      MaterialApp(
        theme: buildNahbarTheme(),
        home: Scaffold(body: ChangeLogPage(state: state)),
      ),
    );
    await tester.pumpAndSettle();
  }

  group('page', () {
    testWidgets('shows an event with its row changes nested under it', (
      tester,
    ) async {
      resize(tester, 1200);
      await pumpPage(tester, await connected(tester));

      expect(find.text('Änderungsprotokoll'), findsOneWidget);
      expect(find.text('Rechnung gestellt'), findsOneWidget);
      expect(find.textContaining('Anna Muster'), findsWidgets);
      expect(find.textContaining('03.12.2026'), findsOneWidget);
      // German field labels, the technical name as fallback.
      expect(
        find.text('Status, Rechnung gestellt am, unknown_column'),
        findsOneWidget,
      );
      // A creation lists no fields: every column would be named.
      expect(find.textContaining('Betrag'), findsNothing);
      expect(find.text('Rechnungsposition angelegt'), findsOneWidget);
      // A data change outside any event stands on its own.
      expect(find.text('Kunde angelegt'), findsOneWidget);
    });

    testWidgets('says how many nested changes are not shown', (tester) async {
      changes = (_) => {
        'items': [_event(total: 120)],
        'nextCursor': null,
      };
      resize(tester, 1200);
      await pumpPage(tester, await connected(tester));

      expect(find.text('… und 118 weitere Änderungen'), findsOneWidget);
    });

    testWidgets('shows the reason of a rejected action', (tester) async {
      changes = (_) => {
        'items': [
          _event(
            action: 'discard',
            entity: 'trip',
            changes: const [],
            after: {'status': 'discarded', 'reason': 'Doppelt erfasst'},
          ),
        ],
        'nextCursor': null,
      };
      resize(tester, 1200);
      await pumpPage(tester, await connected(tester));

      expect(find.text('Fahrt verworfen'), findsOneWidget);
      expect(find.textContaining('Doppelt erfasst'), findsOneWidget);
    });

    testWidgets('names the key or the system when no person acted', (
      tester,
    ) async {
      changes = (_) => {
        'items': [
          {..._change(actor: null, channel: 'api'), 'apiKeyId': 'k1'},
          _change(seq: 8, actor: null, channel: 'system'),
        ],
        'nextCursor': null,
      };
      resize(tester, 1200);
      await pumpPage(tester, await connected(tester));

      expect(find.textContaining('API-Schlüssel'), findsWidgets);
      expect(find.textContaining('System'), findsWidgets);
    });

    testWidgets('pages with the cursor', (tester) async {
      changes = (request) => request.queryParameters['cursor'] == '9'
          ? {
              'items': [_change(seq: 5, entity: 'payer', op: 'delete')],
              'nextCursor': null,
            }
          : {
              'items': [_change(seq: 9)],
              'nextCursor': '9',
            };
      resize(tester, 1200);
      await pumpPage(tester, await connected(tester));
      expect(find.text('Kostenträger gelöscht'), findsNothing);

      await tester.tap(find.text('Mehr laden'));
      await tester.pumpAndSettle();

      expect(find.text('Kostenträger gelöscht'), findsOneWidget);
      expect(find.text('Mehr laden'), findsNothing);
    });

    testWidgets('filters by entity, person, operation and channel', (
      tester,
    ) async {
      resize(tester, 1200);
      await pumpPage(tester, await connected(tester));
      expect(requests.single.queryParameters, isNot(contains('entity')));

      Future<void> choose(String label, String option) async {
        if (label == 'Datensatz' || label == 'Person') {
          return searchAndSelect(
            tester,
            find.widgetWithText(TextField, label),
            option,
          );
        }
        await tester.tap(dropdown(label));
        await tester.pumpAndSettle();
        await tester.tap(find.text(option).last);
        await tester.pumpAndSettle();
      }

      await choose('Datensatz', 'Abwesenheit');
      await choose('Person', 'Ben Beispiel');
      await choose('Vorgang', 'Änderung');
      await choose('Kanal', 'MCP');

      expect(requests.last.queryParameters, {
        'entity': 'absence',
        'actorUserId': 'u2',
        'op': 'update',
        'channel': 'mcp',
        'limit': 50,
      });
    });

    testWidgets('filters by period', (tester) async {
      resize(tester, 1200);
      await pumpPage(tester, await connected(tester));

      await tester.tap(find.text('Von festlegen'));
      await tester.pumpAndSettle();
      await tester.tap(find.text('1').first);
      await tester.tap(find.text('OK'));
      await tester.pumpAndSettle();

      expect(
        requests.last.queryParameters['from'],
        matches(r'^\d{4}-\d{2}-01$'),
      );
    });

    testWidgets('shows an empty state', (tester) async {
      changes = (_) => {'items': [], 'nextCursor': null};
      resize(tester, 1200);
      await pumpPage(tester, await connected(tester));

      expect(find.text('Keine Einträge'), findsOneWidget);
    });

    testWidgets('shows an error and retries', (tester) async {
      failing = true;
      resize(tester, 1200);
      await pumpPage(tester, await connected(tester));
      expect(
        find.text('Das Änderungsprotokoll konnte nicht geladen werden.'),
        findsOneWidget,
      );

      failing = false;
      await tester.tap(find.text('Erneut versuchen'));
      await tester.pumpAndSettle();

      expect(find.text('Rechnung gestellt'), findsOneWidget);
    });

    testWidgets('fits 320 px', (tester) async {
      resize(tester, 320);
      await pumpPage(tester, await connected(tester));

      expect(find.text('Rechnung gestellt'), findsOneWidget);
      expect(tester.takeException(), isNull);

      await tester.tap(dropdown('Kanal'));
      await tester.pumpAndSettle();
      expect(tester.takeException(), isNull);
    });
  });

  group('access', () {
    test('office and pdl open the page, other roles do not', () {
      expect(mayOpen(Access.systemRole('buero'), '/settings/changes'), isTrue);
      expect(mayOpen(Access.systemRole('pdl'), '/settings/changes'), isTrue);
      expect(
        mayOpen(Access.systemRole('teamleitung'), '/settings/changes'),
        isFalse,
      );
      expect(
        mayOpen(Access.systemRole('betreuungskraft'), '/settings/changes'),
        isFalse,
      );
      expect(mayOpen(Access.systemRole('kunde'), '/settings/changes'), isFalse);
    });

    testWidgets('settings link the page for pdl and hide it for teamlead', (
      tester,
    ) async {
      resize(tester, 1200);
      final router = GoRouter(
        routes: [
          GoRoute(
            path: '/',
            builder: (_, _) => const Scaffold(body: SettingsPage()),
          ),
          GoRoute(
            path: '/settings/changes',
            builder: (_, _) => const Text('Protokollseite'),
          ),
        ],
      );
      Future<void> open(String role) async {
        appState = await connected(tester, role: role);
        await tester.pumpWidget(
          MaterialApp.router(theme: buildNahbarTheme(), routerConfig: router),
        );
        await tester.pumpAndSettle();
      }

      await open('pdl');
      await tester.tap(find.text('Änderungsprotokoll'));
      await tester.pumpAndSettle();
      expect(find.text('Protokollseite'), findsOneWidget);

      router.go('/');
      await open('teamlead');
      expect(find.text('Änderungsprotokoll'), findsNothing);
    });
  });

  group('model', () {
    test('labels and fallbacks', () {
      expect(fieldLabel('first_name'), 'Vorname');
      expect(fieldLabel('notes'), 'Notizen');
      expect(
        fieldLabel('notes', entity: 'visit'),
        'Besonderheit der Betreuungskraft',
      );
      expect(fieldLabel('team_hint'), 'Besonderheit vom Büro');
      expect(fieldLabel('care_hints'), 'Besonderheiten des Kunden');
      expect(fieldLabel('some_new_column'), 'some_new_column');
      expect(entityLabel('service_type'), 'Leistungsart');
      expect(entityLabel('thing'), 'thing');
      expect(channelLabel('mcp'), 'MCP');
    });
  });
}
