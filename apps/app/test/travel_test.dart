import 'package:dio/dio.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/filter_bar.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/screens/travel.dart';
import 'package:nahbar/theme.dart';

import 'support/me.dart';
import 'support/reveal.dart';

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  Future<void> pumpTravel(WidgetTester tester, Size size) async {
    tester.view.physicalSize = size;
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    await tester.pumpWidget(
      MaterialApp(
        theme: buildNahbarTheme(),
        home: Scaffold(
          body: AnimatedBuilder(
            animation: appState,
            builder: (_, _) => const TravelPage(),
          ),
        ),
      ),
    );
  }

  Trip trip(String id, String from, String to, double km, {int hour = 8}) {
    final now = DateTime.now();
    return Trip(
      id: id,
      employeeName: 'Sabine Vogt',
      date: DateTime(now.year, now.month, now.day, hour),
      from: from,
      to: to,
      km: km,
      source: 'routing',
      serverAmountCents: (km * 30).round(),
    );
  }

  TravelStatement statement(String id, String status, {String note = ''}) =>
      TravelStatement(
        id: id,
        employeeId: 'e1',
        employeeName: 'Sabine Vogt',
        period: 'Oktober 2026',
        km: 8,
        status: status,
        note: note,
        serverAmountCents: 240,
      );

  void seed(List<TravelStatement> statements) {
    appState.openDemo();
    appState.trips
      ..clear()
      ..addAll([
        trip('t1', 'Büro', 'Anna Berger', 4.2),
        trip('t2', 'Anna Berger', 'Büro', 3.8, hour: 11),
      ]);
    appState.statements
      ..clear()
      ..addAll(statements);
  }

  for (final size in const [Size(320, 900), Size(1200, 900)]) {
    testWidgets(
      'shows trips, kilometres and amount at ${size.width.toInt()} px',
      (tester) async {
        seed([statement('s1', 'submitted')]);
        await pumpTravel(tester, size);

        expect(find.text('8,0 km'), findsWidgets);
        expect(find.text(euro(240)), findsWidgets);
        await reveal(tester, find.textContaining('3,8 km'));
        expect(find.textContaining('3,8 km'), findsWidgets);
        await reveal(tester, find.textContaining('4,2 km'));
        expect(find.textContaining('4,2 km'), findsWidgets);
        expect(find.textContaining('Anna Berger'), findsWidgets);
        expect(find.text('Genehmigen'), findsOneWidget);
        expect(tester.takeException(), isNull);
      },
    );
  }

  testWidgets('without trips the average shows a dash instead of NaN', (
    tester,
  ) async {
    seed([]);
    appState.trips.clear();
    await pumpTravel(tester, const Size(1200, 900));

    expect(find.textContaining('NaN'), findsNothing);
    expect(find.text('Keine Fahrten in diesem Monat.'), findsOneWidget);
    expect(tester.takeException(), isNull);
  });

  testWidgets('approving a submitted statement marks it approved', (
    tester,
  ) async {
    seed([statement('s1', 'submitted')]);
    await pumpTravel(tester, const Size(320, 900));

    await tester.ensureVisible(find.text('Genehmigen'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Genehmigen'));
    await tester.pumpAndSettle();

    expect(find.text('Genehmigt'), findsOneWidget);
    expect(find.text('Genehmigen'), findsNothing);
  });

  testWidgets('rejecting needs a reason and shows it on the statement', (
    tester,
  ) async {
    seed([statement('s1', 'submitted')]);
    await pumpTravel(tester, const Size(320, 900));

    await tester.ensureVisible(find.text('Ablehnen'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Ablehnen'));
    await tester.pumpAndSettle();
    await tester.tap(find.widgetWithText(FilledButton, 'Ablehnen'));
    await tester.pumpAndSettle();
    expect(find.text('Bitte einen Grund angeben.'), findsOneWidget);

    await tester.enterText(
      find.descendant(
        of: find.byType(AlertDialog),
        matching: find.byType(TextField),
      ),
      'Fahrt 2 prüfen',
    );
    await tester.tap(find.widgetWithText(FilledButton, 'Ablehnen'));
    await tester.pumpAndSettle();

    expect(find.text('Abgelehnt'), findsOneWidget);
    expect(find.textContaining('Fahrt 2 prüfen'), findsOneWidget);
    expect(find.text('Einreichen'), findsOneWidget);
  });

  TravelStatement approved(
    String id,
    String name,
    String signature, {
    String status = 'approved',
  }) => TravelStatement(
    id: id,
    employeeId: id,
    employeeName: name,
    period: 'November 2026',
    month: DateTime(2026, 11),
    km: 8,
    status: status,
    serverAmountCents: 240,
    signatureState: signature,
  );

  // Story: fahrtkosten-unterschrift: Offene Unterschriften finden
  testWidgets('the table shows who signed and filters on open signatures at '
      '1280 px', (tester) async {
    seed([
      approved('s1', 'Petra Peters', 'signed'),
      approved('s2', 'Peter Probst', 'open'),
      approved('s3', 'Paula Pohl', 'not_required', status: 'submitted'),
    ]);
    await pumpTravel(tester, const Size(1280, 900));
    await tester.pumpAndSettle();

    expect(find.text('UNTERSCHRIFT'), findsOneWidget);
    expect(find.text('Unterschrieben'), findsOneWidget);
    expect(find.text('Unterschrift offen'), findsOneWidget);
    expect(find.text('3 Abrechnungen'), findsOneWidget);

    final signature = find.byWidgetPredicate(
      (w) => w is FilterDropdown && w.label == 'Unterschrift',
    );
    await tester.ensureVisible(signature);
    await tester.pumpAndSettle();
    await tester.tap(signature);
    await tester.pumpAndSettle();
    await tester.tap(find.text('Unterschrift offen').last);
    await tester.pumpAndSettle();

    expect(find.text('Peter Probst'), findsOneWidget);
    expect(find.text('Petra Peters'), findsNothing);
    expect(find.text('Paula Pohl'), findsNothing);
    expect(find.text('1 Abrechnungen'), findsOneWidget);
    expect(tester.takeException(), isNull);
  });

  testWidgets('a draft statement can be submitted', (tester) async {
    seed([statement('s1', 'draft')]);
    await pumpTravel(tester, const Size(320, 900));

    await tester.ensureVisible(find.text('Einreichen'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Einreichen'));
    await tester.pumpAndSettle();

    expect(find.text('Eingereicht'), findsOneWidget);
  });

  testWidgets('generating a statement adds a draft for the chosen employee', (
    tester,
  ) async {
    seed([]);
    appState.employees
      ..clear()
      ..add(
        Employee(
          id: 'e1',
          firstName: 'Sabine',
          lastName: 'Vogt',
          team: 'Team A',
          employmentType: 'part_time',
          weeklyHours: 20,
          targetHours: 20,
          plannedHours: 0,
          actualHours: 0,
          vacationDays: 30,
          vacationUsed: 0,
          qualifications: const [],
        ),
      );
    await pumpTravel(tester, const Size(1200, 900));

    await tester.tap(find.text('Abrechnung erzeugen'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Erzeugen'));
    await tester.pumpAndSettle();

    expect(appState.statements.single.status, 'draft');
    expect(appState.statements.single.employeeName, 'Sabine Vogt');
    expect(find.text('Entwurf'), findsOneWidget);
  });

  group('live mode', () {
    test('generate, submit, reject and approve follow the API', () async {
      final calls = <String>[];
      final state = liveState((request) {
        calls.add('${request.method} ${request.path} ${request.data ?? ''}');
        return switch (request.path) {
          '/travel-statements/generate' => api('s1', 'draft'),
          '/travel-statements/s1/submit' => api('s1', 'submitted'),
          '/travel-statements/s1/reject' => api(
            's1',
            'rejected',
            note: 'Fahrt 2 prüfen',
          ),
          '/travel-statements/s1/approve' => api('s1', 'approved'),
          _ => {'items': []},
        };
      });
      addTearDown(state.dispose);
      expect(await state.connect('office@matthias.de', 'demo1234'), isTrue);

      final employee = Employee(
        id: 'e1',
        firstName: 'Sabine',
        lastName: 'Vogt',
        team: '',
        employmentType: 'part_time',
        weeklyHours: 20,
        targetHours: 20,
        plannedHours: 0,
        actualHours: 0,
        vacationDays: 30,
        vacationUsed: 0,
        qualifications: const [],
      );
      await state.generateStatement(employee, DateTime(2026, 10));
      expect(state.statements.single.status, 'draft');
      await state.submitStatement('s1');
      expect(state.statements.single.status, 'submitted');
      await state.rejectStatement('s1', 'Fahrt 2 prüfen');
      expect(state.statements.single.note, 'Fahrt 2 prüfen');
      await state.submitStatement('s1');
      await state.approveStatement('s1');
      expect(state.statements.single.status, 'approved');
      expect(
        calls.firstWhere((c) => c.contains('generate')),
        contains('{employeeId: e1, month: 2026-10}'),
      );
      expect(
        calls.firstWhere((c) => c.contains('reject')),
        contains('{reason: Fahrt 2 prüfen}'),
      );
    });

    test('a refused transition keeps the statement unchanged', () async {
      final state = liveState((request) {
        if (request.path == '/travel-statements/s1/approve') {
          throw DioException(
            requestOptions: request,
            response: Response(
              requestOptions: request,
              statusCode: 409,
              data: {'error': 'only submitted statements can be approved'},
            ),
          );
        }
        return {
          'items': request.path == '/travel-statements'
              ? [api('s1', 'draft')]
              : [],
        };
      });
      addTearDown(state.dispose);
      expect(await state.connect('office@matthias.de', 'demo1234'), isTrue);

      await expectLater(
        state.approveStatement('s1'),
        throwsA(isA<ApiError>().having((e) => e.status, 'status', 409)),
      );
      expect(state.statements.single.status, 'draft');
    });

    test('only office roles approve; field staff only submit', () async {
      for (final role in ['office', 'pdl', 'teamlead', 'field']) {
        final state = liveState((_) => {'items': []}, role: role);
        addTearDown(state.dispose);
        await state.connect('$role@matthias.de', 'demo1234');
        expect(
          state.can('fahrtkostenabrechnungen.freigeben'),
          role != 'field',
          reason: role,
        );
        expect(
          state.can('fahrtkostenabrechnungen.erstellen'),
          role == 'office' || role == 'pdl',
          reason: role,
        );
      }
    });
  });
}

Map<String, dynamic> api(String id, String status, {String note = ''}) => {
  'id': id,
  'employeeId': 'e1',
  'employeeName': 'Sabine Vogt',
  'periodStart': '2026-10-01',
  'periodEnd': '2026-10-31',
  'totalKm': 8.0,
  'totalCents': 240,
  'status': status,
  'note': note,
};

AppState liveState(
  Map<String, dynamic> Function(RequestOptions) respond, {
  String role = 'office',
}) {
  final dio = Dio();
  final client = ApiClient(dio: dio, baseUrl: 'http://localhost:8080/api/v1');
  dio.interceptors.add(
    InterceptorsWrapper(
      onRequest: (request, handler) {
        if (request.path == '/auth/login') {
          return handler.resolve(
            Response(requestOptions: request, data: {'token': 'token'}),
          );
        }
        if (request.path == '/me') {
          return handler.resolve(
            Response(
              requestOptions: request,
              data: {
                'id': 'user',
                'name': 'Sabine Weber',
                'email': 'demo@matthias.de',
                ...meAccess(role),
                'tenantId': 'tenant',
                'tenantName': 'Testbetrieb',
                'team': '',
              },
            ),
          );
        }
        if (request.path == '/schedule') {
          return handler.resolve(
            Response(requestOptions: request, data: {'assignments': []}),
          );
        }
        try {
          handler.resolve(
            Response(requestOptions: request, data: respond(request)),
          );
        } on DioException catch (error) {
          handler.reject(error, true);
        }
      },
    ),
  );
  return AppState(api: client);
}
