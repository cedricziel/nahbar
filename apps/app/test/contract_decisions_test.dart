import 'package:dio/dio.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:go_router/go_router.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/api_mapping.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/contract_decision_model.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/notice_model.dart';
import 'package:nahbar/screens/contract_decisions.dart';
import 'package:nahbar/screens/dashboard.dart';
import 'package:nahbar/theme.dart';

import 'support/me.dart';

const _question = {
  'employeeId': 'e1',
  'firstName': 'Sandra',
  'lastName': 'Hoffmeister',
  'team': 'Team A',
  'contractEnd': '2027-01-31',
  'dueSince': '2026-09-30',
};

const _decision = {
  'decision': 'uebernehmen',
  'contractEnd': '2027-01-31',
  'newContractEnd': null,
  'note': 'Bewährt',
  'decidedBy': 'Matthias Test',
  'decidedAt': '2026-10-05T09:30:00Z',
};

/// A connected session whose API answers the contract routes from [open] and
/// [decisions] and records every request.
Future<({AppState state, List<RequestOptions> requests})> _connect({
  String role = 'office',
  List<Map<String, Object?>> open = const [_question],
  List<Map<String, Object?>> decisions = const [],
}) async {
  final requests = <RequestOptions>[];
  final dio = Dio();
  dio.interceptors.add(
    InterceptorsWrapper(
      onRequest: (request, handler) {
        requests.add(request);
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
          '/contract-decisions/open' => {'items': open},
          '/employees/e1' when request.method == 'GET' => {
            ..._employee,
            'contractDecisions': decisions,
          },
          '/employees/e1/contract-decision' => {
            ..._employee,
            'contractEnd': null,
          },
          '/dashboard' => {
            'month': '2027-02',
            'teams': <String>[],
            'locations': <String>[],
            'budgetWarnings': [],
            'absentEmployees': [],
          },
          _ => {'items': []},
        };
        handler.resolve(Response(requestOptions: request, data: data));
      },
    ),
  );
  final state = AppState(
    api: ApiClient(dio: dio, baseUrl: 'http://localhost/api/v1'),
  );
  await state.connect('demo@matthias.de', 'demo1234');
  return (state: state, requests: requests);
}

const _employee = {
  'id': 'e1',
  'firstName': 'Sandra',
  'lastName': 'Hoffmeister',
  'team': 'Team A',
  'employmentType': 'part_time',
  'weeklyHours': 26,
  'active': true,
  'contractEnd': '2027-01-31T00:00:00Z',
};

Future<void> _pump(WidgetTester tester, double width, Widget page) async {
  tester.view.physicalSize = Size(width, 2400);
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.reset);
  await tester.pumpWidget(
    MaterialApp(
      theme: buildNahbarTheme(),
      home: Scaffold(body: SingleChildScrollView(child: page)),
    ),
  );
  await tester.pumpAndSettle();
}

Map<String, dynamic> _bodyOfDecision(List<RequestOptions> requests) =>
    requests.lastWhere((r) => r.path == '/employees/e1/contract-decision').data
        as Map<String, dynamic>;

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  late AppState original;
  setUp(() => original = appState);
  tearDown(() => appState = original);

  test('a question, a decision and a notice about an employee are read from the API', () {
    final question = contractQuestionFromJson({..._question});
    expect(question.name, 'Sandra Hoffmeister');
    expect(question.contractEnd, DateTime(2027, 1, 31));
    expect(question.dueSince, DateTime(2026, 9, 30));

    final decision = contractDecisionFromJson({
      ..._decision,
      'decision': 'verlaengern',
      'newContractEnd': '2028-01-31',
    });
    expect(decision.answer, ContractAnswer.extend);
    expect(decision.newContractEnd, DateTime(2028, 1, 31));
    expect(decision.decidedBy, 'Matthias Test');

    final notice = noticeFromJson({
      'id': 'n1',
      'kind': 'contract_decision_due',
      'text': 'Befristung von Sandra Hoffmeister endet am 31.01.2027: …',
      'createdAt': '2026-09-30T10:00:00Z',
      'employeeId': 'e1',
    });
    expect(notice.openableRoute, '/employees/e1');
    expect(notice.asRead().employeeId, 'e1');
    expect(
      Notice(
        id: 'n',
        kind: 'visit_moved',
        text: '',
        createdAt: DateTime(2026),
        visitId: 'v1',
      ).openableRoute,
      '/visits/v1',
    );
  });

  for (final width in [320.0, 1280.0]) {
    testWidgets('the overview lists the open questions at $width px', (
      tester,
    ) async {
      final env = (await tester.runAsync(_connect))!;
      appState = env.state;
      final questions = (await tester.runAsync(
        env.state.openContractQuestions,
      ))!;
      var decided = 0;
      await _pump(
        tester,
        width,
        ContractQuestionsCard(questions: questions, onDecided: () => decided++),
      );

      expect(find.text('Befristungen entscheiden'), findsOneWidget);
      expect(find.text('Sandra Hoffmeister'), findsOneWidget);
      expect(find.text('Team A · befristet bis 31.01.2027'), findsOneWidget);
      expect(find.text('Entscheiden'), findsOneWidget);
      expect(tester.takeException(), isNull);

      await tester.tap(find.text('Entscheiden'));
      await tester.pumpAndSettle();
      expect(find.text('Befristung entscheiden'), findsOneWidget);
      expect(tester.takeException(), isNull);
      expect(decided, 0);
    });

    testWidgets(
      'the card stays out of the way without a question at $width px',
      (tester) async {
        await _pump(
          tester,
          width,
          ContractQuestionsCard(questions: const [], onDecided: () {}),
        );
        expect(find.text('Befristungen entscheiden'), findsNothing);
      },
    );
  }

  Future<GoRouter> pumpDashboard(WidgetTester tester, AppState state) async {
    tester.view.physicalSize = const Size(1280, 2600);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    final router = GoRouter(
      initialLocation: '/dashboard',
      routes: [
        GoRoute(
          path: '/dashboard',
          builder: (_, _) => Scaffold(
            body: DashboardPage(state: state, initialMonth: DateTime(2027, 2)),
          ),
        ),
        GoRoute(path: '/:any', builder: (_, s) => Text('ZIEL ${s.uri}')),
      ],
    );
    addTearDown(router.dispose);
    appState = state;
    await tester.pumpWidget(
      MaterialApp.router(theme: buildNahbarTheme(), routerConfig: router),
    );
    await tester.pumpAndSettle();
    return router;
  }

  testWidgets('the dashboard shows the section to those who may decide', (
    tester,
  ) async {
    final env = (await tester.runAsync(_connect))!;
    await pumpDashboard(tester, env.state);
    expect(find.byKey(const Key('contract-questions')), findsOneWidget);
    expect(find.text('Sandra Hoffmeister'), findsOneWidget);
    expect(tester.takeException(), isNull);
  });

  testWidgets('team leads see no section and ask for no question', (
    tester,
  ) async {
    final env = (await tester.runAsync(() => _connect(role: 'teamlead')))!;
    await pumpDashboard(tester, env.state);
    expect(find.byKey(const Key('contract-questions')), findsNothing);
    expect(
      env.requests.any((r) => r.path == '/contract-decisions/open'),
      isFalse,
    );
  });

  group('the dialog', () {
    Future<List<RequestOptions>> open(
      WidgetTester tester, {
      double width = 1280,
    }) async {
      final env = (await tester.runAsync(_connect))!;
      appState = env.state;
      await _pump(
        tester,
        width,
        Builder(
          builder: (context) => TextButton(
            onPressed: () => showContractDecisionDialog(
              context,
              employeeId: 'e1',
              name: 'Sandra Hoffmeister',
              contractEnd: DateTime(2027, 1, 31),
            ),
            child: const Text('Öffnen'),
          ),
        ),
      );
      await tester.tap(find.text('Öffnen'));
      await tester.pumpAndSettle();
      return env.requests;
    }

    Future<void> save(WidgetTester tester) async {
      await tester.tap(find.text('Speichern'));
      await tester.runAsync(
        () => Future<void>.delayed(const Duration(milliseconds: 50)),
      );
      await tester.pumpAndSettle();
    }

    testWidgets('offers the three answers and asks to choose one', (
      tester,
    ) async {
      final requests = await open(tester);
      for (final answer in ContractAnswer.values) {
        expect(find.byKey(Key('answer-${answer.key}')), findsOneWidget);
      }
      await save(tester);
      expect(find.text('Bitte eine Antwort wählen.'), findsOneWidget);
      expect(
        requests.any((r) => r.path == '/employees/e1/contract-decision'),
        isFalse,
      );
    });

    testWidgets('fits 320 px with the date field showing', (tester) async {
      await open(tester, width: 320);
      await tester.tap(find.byKey(const Key('answer-verlaengern')));
      await tester.pumpAndSettle();
      expect(find.byKey(const Key('new-contract-end')), findsOneWidget);
      expect(find.text('Speichern'), findsOneWidget);
      expect(tester.takeException(), isNull);
    });

    testWidgets('Übernehmen sends the answer alone', (tester) async {
      final requests = await open(tester);
      await tester.tap(find.byKey(const Key('answer-uebernehmen')));
      await tester.pumpAndSettle();
      await save(tester);
      expect(_bodyOfDecision(requests), {
        'decision': 'uebernehmen',
        'note': '',
      });
      expect(find.text('Befristung entscheiden'), findsNothing);
    });

    testWidgets('Auslaufen lassen sends the answer with the note', (
      tester,
    ) async {
      final requests = await open(tester);
      await tester.tap(find.byKey(const Key('answer-auslaufen')));
      await tester.pumpAndSettle();
      await tester.enterText(find.byType(TextField), 'Wunsch der Kraft');
      await save(tester);
      expect(_bodyOfDecision(requests), {
        'decision': 'auslaufen',
        'note': 'Wunsch der Kraft',
      });
    });

    testWidgets('Verlängern needs a later contract end and sends it', (
      tester,
    ) async {
      final requests = await open(tester);
      await tester.tap(find.byKey(const Key('answer-verlaengern')));
      await tester.pumpAndSettle();
      expect(find.byKey(const Key('new-contract-end')), findsOneWidget);

      await save(tester);
      expect(find.text('Bitte das neue Vertragsende angeben.'), findsOneWidget);

      await tester.tap(find.byKey(const Key('new-contract-end')));
      await tester.pumpAndSettle();
      await tester.tap(find.text('OK'));
      await tester.pumpAndSettle();
      await save(tester);
      final body = _bodyOfDecision(requests);
      expect(body['decision'], 'verlaengern');
      expect(
        DateTime.parse(body['newContractEnd'] as String)
            .isAfter(DateTime(2027, 1, 31)),
        isTrue,
      );
    });
  });

  group('the employee page', () {
    Employee employee() => employeeFromJson({..._employee, 'targetHours': 0});

    testWidgets('names the open question and the earlier answers', (
      tester,
    ) async {
      final env = (await tester.runAsync(
        () => _connect(decisions: [_decision]),
      ))!;
      appState = env.state;
      await _pump(tester, 320, EmployeeContractSection(employee: employee()));

      expect(find.byKey(const Key('decide-contract')), findsOneWidget);
      expect(
        find.textContaining('Die Befristung endet am 31.01.2027'),
        findsOneWidget,
      );
      expect(
        find.text('Befristung bis 31.01.2027: übernommen'),
        findsOneWidget,
      );
      expect(find.textContaining('Matthias Test'), findsOneWidget);
      expect(find.text('Bewährt'), findsOneWidget);
      expect(tester.takeException(), isNull);
    });

    testWidgets('shows only the history once nothing is open', (tester) async {
      final env = (await tester.runAsync(
        () => _connect(open: const [], decisions: [_decision]),
      ))!;
      appState = env.state;
      await _pump(tester, 1280, EmployeeContractSection(employee: employee()));
      expect(find.byKey(const Key('decide-contract')), findsNothing);
      expect(
        find.text('Befristung bis 31.01.2027: übernommen'),
        findsOneWidget,
      );
    });

    testWidgets('names the new end of an extension', (tester) async {
      final env = (await tester.runAsync(
        () => _connect(
          open: const [],
          decisions: [
            {
              ..._decision,
              'decision': 'verlaengern',
              'newContractEnd': '2028-01-31',
            },
          ],
        ),
      ))!;
      appState = env.state;
      await _pump(tester, 1280, EmployeeContractSection(employee: employee()));
      expect(
        find.text('Befristung bis 31.01.2027: verlängert bis 31.01.2028'),
        findsOneWidget,
      );
    });

    testWidgets('is absent without anything to say', (tester) async {
      final env = (await tester.runAsync(() => _connect(open: const [])))!;
      appState = env.state;
      await _pump(tester, 1280, EmployeeContractSection(employee: employee()));
      expect(find.byKey(const Key('contract-decisions')), findsNothing);
    });
  });
}
