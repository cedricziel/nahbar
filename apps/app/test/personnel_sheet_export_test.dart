import 'dart:convert';

import 'package:dio/dio.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:go_router/go_router.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/download.dart';
import 'package:nahbar/screens/employees.dart';
import 'package:nahbar/theme.dart';

import 'support/me.dart';

const _employees = [
  {
    'id': 'e1',
    'firstName': 'Petra',
    'lastName': 'Muster',
    'team': 'Team A',
    'employmentType': 'part_time',
    'weeklyHours': 20,
    'active': true,
  },
  {
    'id': 'e2',
    'firstName': 'Andrea',
    'lastName': 'Schulte',
    'team': 'Team A',
    'employmentType': 'minijob',
    'weeklyHours': 6,
    'active': true,
  },
];

/// A connected session for the system [role]; the API serves two employees and
/// answers the export routes with a file. [requests] records every request and
/// [saved] the files the saver received.
Future<({AppState state, List<RequestOptions> requests, List<Download> saved})>
_connect(String role) async {
  final requests = <RequestOptions>[];
  final saved = <Download>[];
  final dio = Dio();
  dio.interceptors.add(
    InterceptorsWrapper(
      onRequest: (request, handler) {
        requests.add(request);
        if (request.path.contains('personnel-sheet')) {
          final pdf = request.path.endsWith('.pdf');
          handler.resolve(
            Response<List<int>>(
              requestOptions: request,
              data: utf8.encode('sheet'),
              headers: Headers.fromMap({
                'content-type': [pdf ? 'application/pdf' : 'text/csv'],
                'content-disposition': [
                  'attachment; filename="${pdf ? 'Personalbogen_Muster_Petra_2027-01-15.pdf' : 'Personalboegen_2027-01-15.csv'}"',
                ],
              }),
            ),
          );
          return;
        }
        final Map<String, dynamic> data = switch (request.path) {
          '/auth/login' => {'token': 'token'},
          '/me' => {
            'id': 'user',
            'name': 'Matthias Test',
            'email': 'demo@matthias.de',
            ...meAccess(role),
            'tenantId': 'tenant',
            'tenantName': 'Testbetrieb',
            'team': '',
          },
          '/employees' => {'items': _employees, 'total': _employees.length},
          _ => {'items': []},
        };
        handler.resolve(Response(requestOptions: request, data: data));
      },
    ),
  );
  final state = AppState(
    api: ApiClient(dio: dio, baseUrl: 'http://localhost/api/v1'),
    saver: (file) async => saved.add(file),
  );
  await state.connect('demo@matthias.de', 'demo1234');
  return (state: state, requests: requests, saved: saved);
}

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  late AppState original;
  setUp(() => original = appState);
  tearDown(() => appState = original);

  Future<GoRouter> pump(
    WidgetTester tester,
    double width,
    String location,
  ) async {
    tester.view.physicalSize = Size(width, 1400);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    tester.platformDispatcher.textScaleFactorTestValue = 0.6;
    addTearDown(tester.platformDispatcher.clearAllTestValues);
    final router = GoRouter(
      initialLocation: location,
      routes: [
        GoRoute(
          path: '/employees',
          builder: (_, _) => const Scaffold(body: EmployeesPage()),
          routes: [
            GoRoute(
              path: ':id',
              builder: (_, state) =>
                  EmployeeDetailPage(employeeId: state.pathParameters['id']!),
            ),
          ],
        ),
        GoRoute(
          path: '/settings/changes/access',
          builder: (_, state) => Text('PROTOKOLL ${state.uri.query}'),
        ),
      ],
    );
    addTearDown(router.dispose);
    await tester.pumpWidget(
      MaterialApp.router(theme: buildNahbarTheme(), routerConfig: router),
    );
    await tester.pumpAndSettle();
    return router;
  }

  for (final width in [320.0, 1280.0]) {
    testWidgets('the list exports the sheets of the listed employees as a CSV '
        'at $width px', (tester) async {
      final env = (await tester.runAsync(() => _connect('buero')))!;
      appState = env.state;
      await pump(tester, width, '/employees');

      final csv = find.text('Personalbögen (CSV)');
      expect(csv, findsOneWidget);
      await tester.ensureVisible(csv);
      await tester.tap(csv);
      await tester.pumpAndSettle();

      final request = env.requests.lastWhere(
        (r) => r.path == '/employees/personnel-sheets.csv',
      );
      // In the order of the table, which sorts by name: Andrea before Petra.
      expect(request.queryParameters['ids'], 'e2,e1');
      expect(env.saved.single.name, 'Personalboegen_2027-01-15.csv');
    });

    testWidgets('the employee page exports the PDF and links the access log '
        'at $width px', (tester) async {
      final env = (await tester.runAsync(() => _connect('buero')))!;
      appState = env.state;
      final router = await pump(tester, width, '/employees/e1');

      if (width < 760) {
        await tester.tap(find.byIcon(Icons.more_vert));
        await tester.pumpAndSettle();
      }
      await tester.tap(find.text('Personalbogen exportieren'));
      await tester.pumpAndSettle();
      expect(
        env.requests.any((r) => r.path == '/employees/e1/personnel-sheet.pdf'),
        isTrue,
      );
      expect(env.saved.single.mimeType, 'application/pdf');
      expect(env.saved.single.name, startsWith('Personalbogen_Muster_Petra'));

      await tester.tap(find.byIcon(Icons.more_vert));
      await tester.pumpAndSettle();
      await tester.tap(find.text('Personalbogen-Exporte ansehen'));
      await tester.pumpAndSettle();
      expect(
        router.state.uri.toString(),
        '/settings/changes/access?entity=personnel_sheet&entityId=e1',
      );
    });

    testWidgets('without the permission there is no button at $width px', (
      tester,
    ) async {
      final env = (await tester.runAsync(() => _connect('pdl')))!;
      appState = env.state;
      await pump(tester, width, '/employees');
      expect(find.text('Personalbögen (CSV)'), findsNothing);

      final router = await pump(tester, width, '/employees/e1');
      expect(router.state.uri.path, '/employees/e1');
      if (width < 760) {
        await tester.tap(find.byIcon(Icons.more_vert).first);
        await tester.pumpAndSettle();
      }
      expect(find.text('Personalbogen exportieren'), findsNothing);
      expect(find.text('Personalbogen-Exporte ansehen'), findsNothing);
    });
  }

  testWidgets('a demo session has no export button either', (tester) async {
    appState = AppState()
      ..openDemo(name: 'Test', demoRole: 'buero', access: null);
    await pump(tester, 1280, '/employees');
    expect(find.text('Personalbögen (CSV)'), findsNothing);
  });
}
