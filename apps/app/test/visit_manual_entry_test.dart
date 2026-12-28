import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:go_router/go_router.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/screens/schedule.dart';
import 'package:nahbar/theme.dart';
import 'package:nahbar/widgets.dart';

import 'support/corrections_backend.dart';
import 'support/fake_api.dart';
import 'support/search_select.dart';

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  late AppState original;
  setUp(() => original = appState);
  tearDown(() => appState = original);

  Future<CorrectionsBackend> openSchedule(
    WidgetTester tester,
    Size size, {
    String role = 'office',
    FakeHttpError? refusal,
  }) async {
    final backend = CorrectionsBackend(role: role, refusal: refusal);
    appState = (await tester.runAsync(backend.signIn))!;
    tester.view.physicalSize = size;
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    final router = GoRouter(
      initialLocation: '/schedule',
      routes: [
        GoRoute(
          path: '/schedule',
          builder: (_, _) => Scaffold(
            body: AnimatedBuilder(
              animation: appState,
              builder: (_, _) => SchedulePage(),
            ),
          ),
        ),
      ],
    );
    await tester.pumpWidget(
      MaterialApp.router(theme: buildNahbarTheme(), routerConfig: router),
    );
    await tester.pumpAndSettle();
    return backend;
  }

  Future<void> pick<T extends Object>(WidgetTester tester, String name) =>
      searchAndSelect(
        tester,
        find.descendant(
          of: find.byType(SearchSelect<T>),
          matching: find.byType(TextField),
        ),
        name,
      );

  final save = find.widgetWithText(FilledButton, 'Nachtragen');
  final reason = find.widgetWithText(TextField, 'Grund');

  for (final size in const [Size(320, 1800), Size(1280, 1800)]) {
    final width = size.width.toInt();

    group('at $width px', () {
      testWidgets('office adds a visit from the schedule', (tester) async {
        final backend = await openSchedule(tester, size);

        await tester.tap(find.text('Einsatz nachtragen'));
        await tester.pumpAndSettle();
        expect(tester.widget<FilledButton>(save).onPressed, isNull);

        await pick<Client>(tester, 'Anna Müller');
        await pick<Employee>(tester, 'Sabine Vogt');
        await pick<ServiceType>(tester, 'Einzelbetreuung');
        expect(tester.widget<FilledButton>(save).onPressed, isNull);

        await tester.enterText(reason, 'Papierzettel nachgereicht');
        await tester.pump();
        expect(tester.widget<FilledButton>(save).onPressed, isNotNull);
        await tester.tap(save);
        await tester.pumpAndSettle();

        final now = DateTime.now();
        final yesterday = DateTime(now.year, now.month, now.day - 1);
        expect(backend.sent['POST /visits'], {
          'clientId': 'c1',
          'employeeId': 'e1',
          'serviceTypeId': 's1',
          'actualStart': yesterday
              .add(const Duration(hours: 9))
              .toUtc()
              .toIso8601String(),
          'actualEnd': yesterday
              .add(const Duration(hours: 10))
              .toUtc()
              .toIso8601String(),
          'reason': 'Papierzettel nachgereicht',
        });
        expect(find.text('Einsatz nachgetragen.'), findsOneWidget);
        expect(appState.visits.last.manualEntry, isTrue);
      });

      testWidgets('the refusal of the API is shown and the dialog stays', (
        tester,
      ) async {
        await openSchedule(
          tester,
          size,
          refusal: const FakeHttpError(400, {
            'error': 'end in future',
            'message': 'Das Ende darf nicht in der Zukunft liegen.',
          }),
        );

        await tester.tap(find.text('Einsatz nachtragen'));
        await tester.pumpAndSettle();
        await pick<Client>(tester, 'Anna Müller');
        await pick<Employee>(tester, 'Sabine Vogt');
        await pick<ServiceType>(tester, 'Einzelbetreuung');
        await tester.enterText(reason, 'Nachtrag');
        await tester.pump();
        await tester.tap(save);
        await tester.pumpAndSettle();

        expect(
          find.text('Das Ende darf nicht in der Zukunft liegen.'),
          findsOneWidget,
        );
        expect(save, findsOneWidget);
      });

      testWidgets('a team lead has no entry point', (tester) async {
        await openSchedule(tester, size, role: 'teamlead');

        expect(find.text('Dienstplan'), findsOneWidget);
        expect(find.text('Einsatz nachtragen'), findsNothing);
      });
    });
  }
}
