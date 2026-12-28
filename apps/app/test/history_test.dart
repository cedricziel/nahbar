import 'package:dio/dio.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/demo_data.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/screens/catalog_dialogs.dart';
import 'package:nahbar/screens/clients.dart';
import 'package:nahbar/screens/employees.dart';
import 'package:nahbar/screens/field.dart';
import 'package:nahbar/screens/invoices.dart';
import 'package:nahbar/screens/history.dart';
import 'package:nahbar/screens/schedule.dart';
import 'package:nahbar/theme.dart';

import 'support/me.dart';

const _id = '11111111-1111-4111-8111-111111111111';

Map<String, dynamic> _version(
  int version, {
  String op = 'update',
  List<String> fields = const ['phone'],
  String? actor = 'Anna Muster',
  String at = '2026-12-02T09:15:00Z',
  String channel = 'app',
}) => {
  'seq': 100 + version,
  'txId': '$version',
  'at': at,
  'op': op,
  'entity': 'client',
  'entityId': _id,
  'version': version,
  'changedFields': fields,
  'actorUserId': actor == null ? null : 'u1',
  'actorName': actor,
  'apiKeyId': null,
  'channel': channel,
  'requestId': 'req',
};

Map<String, dynamic> _history({bool complete = true}) => {
  'entity': 'client',
  'entityId': _id,
  'since': '2026-12-01T08:00:00Z',
  'complete': complete,
  'versions': [
    _version(3, op: 'delete', at: '2026-12-04T11:00:00Z'),
    _version(2, fields: ['phone', 'zz_flag', 'total_cents', 'paid_at']),
    _version(
      1,
      op: 'create',
      actor: null,
      channel: 'system',
      at: '2026-12-01T08:00:00Z',
    ),
  ],
};

Map<String, dynamic> _detail(int version) => switch (version) {
  3 => {
    ..._version(3, op: 'delete', at: '2026-12-04T11:00:00Z'),
    'state': null,
    'previousState': {
      'id': _id,
      'tenant_id': 't',
      'phone': '030 222',
      'zz_flag': true,
    },
  },
  2 => {
    ..._version(2, fields: ['phone', 'zz_flag', 'total_cents', 'paid_at']),
    'state': {
      'phone': '030 222',
      'zz_flag': true,
      'total_cents': 12345,
      'paid_at': '2026-12-03T10:00:00Z',
    },
    'previousState': {
      'phone': '030 111',
      'zz_flag': null,
      'total_cents': 1000,
      'paid_at': null,
    },
  },
  _ => {
    ..._version(
      1,
      op: 'create',
      actor: null,
      channel: 'system',
      fields: ['id', 'tenant_id', 'first_name', 'phone'],
    ),
    'state': {
      'id': _id,
      'tenant_id': 't',
      'first_name': 'Erika',
      'phone': '030 111',
    },
    'previousState': null,
  },
};

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  late AppState original;
  late List<String> paths;
  late Map<String, dynamic> Function() history;
  late bool failing;

  setUp(() {
    original = appState;
    paths = [];
    failing = false;
    history = _history;
  });
  tearDown(() => appState = original);

  AppState live({String role = 'office'}) {
    final dio = Dio();
    dio.interceptors.add(
      InterceptorsWrapper(
        onRequest: (request, handler) {
          final route = '${request.method} ${request.path}';
          if (request.path.startsWith('/history/')) paths.add(request.path);
          if (failing && request.path.startsWith('/history/')) {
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
          final version = RegExp(r'/history/\w+/[\w-]+/(\d+)$')
              .firstMatch(request.path);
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
            'GET /employees' => {
              'items': [
                {
                  'id': demoAssignments(demoClients()).first.employeeId,
                  'firstName': 'Erika',
                  'lastName': 'Muster',
                  'team': 'Team A',
                  'active': true,
                },
              ],
            },
            _ when request.path.startsWith('/invoices/') => {
              'id': request.path.split('/').last,
              'number': 'RE-2026-0001',
              'clientId': 'c1',
              'clientName': 'Karl Kunde',
              'payerName': 'AOK',
              'periodStart': '2026-03-01',
              'periodEnd': '2026-03-31',
              'status': 'draft',
              'totalCents': 6000,
              'lines': [],
            },
            _ when version != null => _detail(int.parse(version.group(1)!)),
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
    tester.view.physicalSize = Size(width, 900);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
  }

  Future<void> pumpHome(WidgetTester tester, Widget home) async {
    await tester.pumpWidget(MaterialApp(theme: buildNahbarTheme(), home: home));
    await tester.pumpAndSettle();
  }

  Future<void> pumpView(WidgetTester tester, AppState state) => pumpHome(
    tester,
    Scaffold(
      body: SingleChildScrollView(
        child: EntityHistoryView(entity: 'client', entityId: _id, state: state),
      ),
    ),
  );

  group('version list', () {
    testWidgets('shows version, person, channel, time and changed fields', (
      tester,
    ) async {
      resize(tester, 1000);
      await pumpView(tester, await connected(tester));

      expect(paths, ['/history/client/$_id']);
      expect(find.textContaining('Version 3'), findsOneWidget);
      expect(find.textContaining('Version 2'), findsOneWidget);
      expect(
        find.textContaining('Anna Muster · App · 02.12.2026'),
        findsOneWidget,
      );
      expect(
        find.text('Telefon, zz_flag, Gesamtbetrag, Bezahlt am'),
        findsOneWidget,
      );
      // A creation by a job has no person.
      expect(
        find.textContaining('System · System · 01.12.2026'),
        findsOneWidget,
      );
      expect(find.textContaining('Verlauf beginnt am'), findsNothing);
    });

    testWidgets('says from when an incomplete history exists', (tester) async {
      history = () => _history(complete: false);
      resize(tester, 1000);
      await pumpView(tester, await connected(tester));

      expect(find.text('Verlauf beginnt am 01.12.2026'), findsOneWidget);
    });

    testWidgets('says so when nothing was recorded', (tester) async {
      history = () => {
        'entity': 'client',
        'entityId': _id,
        'since': null,
        'complete': false,
        'versions': <Map<String, dynamic>>[],
      };
      resize(tester, 1000);
      await pumpView(tester, await connected(tester));

      expect(find.text('Noch kein Verlauf'), findsOneWidget);
    });

    testWidgets('shows an error and retries', (tester) async {
      failing = true;
      resize(tester, 1000);
      await pumpView(tester, await connected(tester));
      expect(
        find.text('Der Verlauf konnte nicht geladen werden.'),
        findsOneWidget,
      );

      failing = false;
      await tester.tap(find.text('Erneut versuchen'));
      await tester.pumpAndSettle();

      expect(find.textContaining('Version 2'), findsOneWidget);
    });
  });

  group('field differences', () {
    testWidgets('lists field, before and after with German labels', (
      tester,
    ) async {
      resize(tester, 1000);
      await pumpView(tester, await connected(tester));

      await tester.tap(find.textContaining('Version 2'));
      await tester.pumpAndSettle();

      expect(paths.last, '/history/client/$_id/2');
      expect(find.text('Telefon'), findsOneWidget);
      expect(find.text('030 111'), findsOneWidget);
      expect(find.text('030 222'), findsOneWidget);
      // Technical name as the fallback, booleans in German, money formatted.
      expect(find.text('zz_flag'), findsOneWidget);
      expect(find.text('Ja'), findsOneWidget);
      expect(find.text(euro(1000, precise: true)), findsOneWidget);
      expect(find.text(euro(12345, precise: true)), findsOneWidget);
      // Empty values and timestamps.
      expect(find.text('–'), findsNWidgets(2));
      expect(
        find.text(dateTimeDe(DateTime.parse('2026-12-03T10:00:00Z').toLocal())),
        findsOneWidget,
      );
    });

    testWidgets('a creation shows its values without technical keys', (
      tester,
    ) async {
      resize(tester, 1000);
      await pumpView(tester, await connected(tester));

      await tester.tap(find.textContaining('Version 1'));
      await tester.pumpAndSettle();

      expect(find.text('Vorname'), findsOneWidget);
      expect(find.text('Erika'), findsOneWidget);
      expect(find.text('tenant_id'), findsNothing);
      expect(find.text('id'), findsNothing);
    });

    testWidgets('a deletion shows the values it removed', (tester) async {
      resize(tester, 1000);
      await pumpView(tester, await connected(tester));

      await tester.tap(find.textContaining('Version 3'));
      await tester.pumpAndSettle();

      expect(find.text('030 222'), findsOneWidget);
    });

    testWidgets('selecting the version again closes it', (tester) async {
      resize(tester, 1000);
      await pumpView(tester, await connected(tester));

      await tester.tap(find.textContaining('Version 2'));
      await tester.pumpAndSettle();
      await tester.tap(find.textContaining('Version 2'));
      await tester.pumpAndSettle();

      expect(find.text('030 222'), findsNothing);
    });

    testWidgets('fits 320 px', (tester) async {
      resize(tester, 320);
      await pumpView(tester, await connected(tester));
      await tester.tap(find.textContaining('Version 2'));
      await tester.pumpAndSettle();

      expect(find.text('Telefon'), findsOneWidget);
      expect(find.text('030 222'), findsOneWidget);
      expect(tester.takeException(), isNull);
    });
  });

  group('tab on detail pages', () {
    Future<void> openClient(WidgetTester tester, String role) async {
      resize(tester, 1400);
      final state = await connected(tester, role: role);
      state.clients.add(demoClients().first);
      appState = state;
      await pumpHome(
        tester,
        ClientDetailPage(clientId: demoClients().first.id),
      );
    }

    testWidgets('office opens the history of the client', (tester) async {
      await openClient(tester, 'office');

      await tester.tap(find.text('Verlauf'));
      await tester.pumpAndSettle();

      expect(paths, ['/history/client/${demoClients().first.id}']);
      expect(find.textContaining('Version 2'), findsOneWidget);
    });

    for (final role in ['teamlead', 'field']) {
      testWidgets('$role does not see the tab', (tester) async {
        await openClient(tester, role);

        expect(find.text('Verlauf'), findsNothing);
        expect(paths, isEmpty);
      });
    }

    testWidgets('the employee page has the tab too', (tester) async {
      resize(tester, 1400);
      final state = await connected(tester);
      state.employees.add(demoEmployees().first);
      appState = state;
      await pumpHome(
        tester,
        EmployeeDetailPage(employeeId: demoEmployees().first.id),
      );

      expect(find.text('Verlauf'), findsOneWidget);
    });

    testWidgets('the invoice page has the tab too', (tester) async {
      resize(tester, 1400);
      final state = await connected(tester);
      final invoice = demoInvoices(demoClients()).first;
      state.invoices.add(invoice);
      appState = state;
      await pumpHome(
        tester,
        InvoiceDetailPage(invoiceId: invoice.id, state: state),
      );

      await tester.tap(find.text('Verlauf'));
      await tester.pumpAndSettle();

      expect(paths, ['/history/invoice/${invoice.id}']);
    });

    for (final role in ['office', 'field']) {
      testWidgets('the visit page shows the tab only to office ($role)', (
        tester,
      ) async {
        resize(tester, 600);
        final state = await connected(tester, role: role);
        state.visits.add(demoVisits().first);
        appState = state;
        await pumpHome(tester, VisitDetailPage(visitId: demoVisits().first.id));

        expect(find.text('Verlauf'), findsNWidgets(role == 'office' ? 1 : 0));
      });
    }

    testWidgets('the tab fits 320 px', (tester) async {
      await openClient(tester, 'office');
      resize(tester, 320);
      await tester.pumpAndSettle();
      await tester.tap(find.text('Verlauf'));
      await tester.pumpAndSettle();

      expect(tester.takeException(), isNull);
    });
  });

  group('dialogs and series', () {
    testWidgets('the payer dialog switches to the history', (tester) async {
      resize(tester, 600);
      appState = await connected(tester);
      final payer = demoPayers().first;
      await pumpHome(tester, Scaffold(body: PayerDialog(existing: payer)));
      expect(find.text('Name'), findsOneWidget);

      await tester.tap(find.text('Verlauf'));
      await tester.pumpAndSettle();

      expect(paths, ['/history/payer/${payer.id}']);
      expect(find.text('Name'), findsNothing);
      expect(find.textContaining('Version 2'), findsOneWidget);
    });

    testWidgets('a new payer has no history', (tester) async {
      resize(tester, 600);
      appState = await connected(tester);
      await pumpHome(tester, const Scaffold(body: PayerDialog()));

      expect(find.text('Verlauf'), findsNothing);
    });

    testWidgets('the service type dialog has it, other roles do not', (
      tester,
    ) async {
      resize(tester, 600);
      appState = await connected(tester, role: 'teamlead');
      await pumpHome(
        tester,
        Scaffold(body: ServiceTypeDialog(existing: demoServiceTypes().first)),
      );
      expect(find.text('Verlauf'), findsNothing);

      appState = await connected(tester);
      await pumpHome(
        tester,
        Scaffold(body: ServiceTypeDialog(existing: demoServiceTypes().first)),
      );
      expect(find.text('Verlauf'), findsOneWidget);
    });

    Future<void> openSlot(WidgetTester tester, String role) async {
      resize(tester, 600);
      appState = await connected(tester, role: role);
      final slot = demoAssignments(demoClients()).first;
      await pumpHome(
        tester,
        Builder(
          builder: (context) => TextButton(
            onPressed: () =>
                showSlotActions(context, slot, DateTime(2026, 12, 7)),
            child: const Text('Aktionen'),
          ),
        ),
      );
      await tester.tap(find.text('Aktionen'));
      await tester.pumpAndSettle();
    }

    testWidgets('the series menu opens the history of the assignment', (
      tester,
    ) async {
      await openSlot(tester, 'office');

      await tester.tap(find.text('Verlauf'));
      await tester.pumpAndSettle();

      expect(paths.single, startsWith('/history/assignment/'));
      expect(find.textContaining('Version 2'), findsOneWidget);
    });

    testWidgets('teamleads plan but do not see the history', (tester) async {
      await openSlot(tester, 'teamlead');

      expect(find.text('Vertretung zuweisen'), findsOneWidget);
      expect(find.text('Verlauf'), findsNothing);
    });
  });
}
