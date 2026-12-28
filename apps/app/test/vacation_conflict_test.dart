import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:go_router/go_router.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/screens/vacation.dart';
import 'package:nahbar/theme.dart';

Visit _visit(
  String id,
  String employee,
  DateTime start, {
  String status = 'planned',
}) => Visit(
  id: id,
  clientName: 'Kunde $id',
  address: '',
  serviceName: 'Einzelbetreuung',
  employeeName: employee,
  start: start,
  end: start.add(const Duration(hours: 1)),
  status: status,
);

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  final first = DateTime.now().add(const Duration(days: 20));
  final monday = DateUtils.dateOnly(first);

  setUp(() {
    appState.openDemo();
    appState.absences
      ..clear()
      ..addAll([
        Absence(
          id: 'req',
          employeeName: 'Sabine Vogt',
          type: 'vacation',
          start: monday,
          end: monday.add(const Duration(days: 2)),
          days: 3,
          status: 'requested',
        ),
        Absence(
          id: 'free',
          employeeName: 'Thomas Klein',
          type: 'vacation',
          start: monday,
          end: monday.add(const Duration(days: 2)),
          days: 3,
          status: 'requested',
        ),
      ]);
    appState.visits
      ..clear()
      ..addAll([
        _visit('a', 'Sabine Vogt', monday.add(const Duration(hours: 9))),
        _visit(
          'b',
          'Sabine Vogt',
          monday.add(const Duration(days: 2, hours: 14)),
        ),
        _visit(
          'c',
          'Sabine Vogt',
          monday.add(const Duration(days: 3, hours: 9)),
        ),
        _visit(
          'd',
          'Sabine Vogt',
          monday.add(const Duration(days: 1, hours: 9)),
          status: 'cancelled',
        ),
      ]);
  });

  Future<void> pump(WidgetTester tester, Size size) async {
    tester.view.physicalSize = size;
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    final router = GoRouter(
      routes: [
        GoRoute(
          path: '/',
          builder: (_, _) => Scaffold(
            body: AnimatedBuilder(
              animation: appState,
              builder: (_, _) => VacationPage(),
            ),
          ),
        ),
        GoRoute(
          path: '/schedule',
          builder: (_, _) => const Text('Dienstplan-Seite'),
        ),
      ],
    );
    await tester.pumpWidget(
      MaterialApp.router(theme: buildNahbarTheme(), routerConfig: router),
    );
    await tester.pumpAndSettle();
  }

  for (final size in [const Size(320, 900), const Size(1280, 900)]) {
    group('conflicts at ${size.width.toInt()}px', () {
      testWidgets('a request lists the visits it affects before approval', (
        tester,
      ) async {
        await pump(tester, size);

        final panel = find.byKey(const ValueKey('conflicts-req'));
        await tester.ensureVisible(panel);
        expect(
          find.descendant(
            of: panel,
            matching: find.text('2 Einsätze betroffen'),
          ),
          findsOneWidget,
        );
        expect(
          find.descendant(of: panel, matching: find.textContaining('Kunde a')),
          findsOneWidget,
        );
        expect(
          find.descendant(of: panel, matching: find.textContaining('Kunde b')),
          findsOneWidget,
        );
        // Outside the period and cancelled visits are not affected.
        expect(
          find.descendant(of: panel, matching: find.textContaining('Kunde c')),
          findsNothing,
        );
        expect(
          find.descendant(of: panel, matching: find.textContaining('Kunde d')),
          findsNothing,
        );
        expect(tester.takeException(), isNull);
      });

      testWidgets(
        'a panel never keeps the visits of a request that left the list',
        (tester) async {
          await pump(tester, size);
          expect(find.byKey(const ValueKey('conflicts-req')), findsOneWidget);

          await appState.rejectAbsence('req');
          await tester.pumpAndSettle();

          expect(find.byKey(const ValueKey('conflicts-req')), findsNothing);
          final panel = find.byKey(const ValueKey('conflicts-free'));
          await tester.ensureVisible(panel);
          expect(
            find.descendant(
              of: panel,
              matching: find.text('Keine Einsätze betroffen'),
            ),
            findsOneWidget,
          );
          expect(find.text('2 Einsätze betroffen'), findsNothing);
        },
      );

      // Story: urlaubsplanung: Antrag ohne Einsätze im Zeitraum
      testWidgets('a request without visits says so', (tester) async {
        await pump(tester, size);

        final panel = find.byKey(const ValueKey('conflicts-free'));
        await tester.ensureVisible(panel);
        expect(
          find.descendant(
            of: panel,
            matching: find.text('Keine Einsätze betroffen'),
          ),
          findsOneWidget,
        );
        expect(
          find.descendant(
            of: panel,
            matching: find.text('Vertretung zuweisen'),
          ),
          findsNothing,
        );
      });

      testWidgets('the substitute hint leads to the schedule', (tester) async {
        await pump(tester, size);

        final link = find.byKey(const ValueKey('substitute-req'));
        await tester.ensureVisible(link);
        await tester.tap(link);
        await tester.pumpAndSettle();

        expect(find.text('Dienstplan-Seite'), findsOneWidget);
      });

      testWidgets('approved absences load their visits on demand', (
        tester,
      ) async {
        appState.absences.add(
          Absence(
            id: 'ok',
            employeeName: 'Sabine Vogt',
            type: 'sick',
            start: monday,
            end: monday,
            days: 1,
            status: 'approved',
          ),
        );
        await pump(tester, size);
        expect(find.byKey(const ValueKey('conflicts-ok')), findsNothing);

        final check = find.byKey(const ValueKey('check-ok'));
        await tester.ensureVisible(check);
        await tester.tap(check);
        await tester.pumpAndSettle();

        final panel = find.byKey(const ValueKey('conflicts-ok'));
        expect(
          find.descendant(
            of: panel,
            matching: find.text('1 Einsatz betroffen'),
          ),
          findsOneWidget,
        );
      });
    });
  }
}
