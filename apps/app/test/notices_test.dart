import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:go_router/go_router.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/screens/field.dart';
import 'package:nahbar/screens/shell.dart';
import 'package:nahbar/theme.dart';
import 'package:shared_preferences/shared_preferences.dart';

import 'support/notices_backend.dart';

const _sizes = [Size(320, 900), Size(1280, 900)];

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));
  setUp(() => SharedPreferences.setMockInitialValues({}));

  late AppState original;
  setUp(() => original = appState);
  tearDown(() => appState = original);

  final cancelled = notice(
    'n1',
    'Einsatz bei Anna Müller, Dienstag, 09:00 Uhr, wurde vom Kunden abgesagt',
  );
  final suspended = notice(
    'n2',
    'Anna Müller ist vom 03.12. bis 10.12. abwesend, 2 Einsätze entfallen',
    kind: 'visits_suspended',
  );
  final old = notice('n3', 'Ein älterer Hinweis', read: true);

  test('a visit handed to another carer is not opened', () async {
    final state = await NoticesBackend(
      notices: [notice('n4', 'Einsatz entfällt', kind: 'visit_removed')],
    ).signIn();

    expect(state.notices.single.visitId, 'v1');
    expect(state.notices.single.openableVisitId, isNull);
  });

  test('the unread notices are the ones without a read time', () async {
    final backend = NoticesBackend(notices: [cancelled, old]);
    final state = await backend.signIn();

    expect(state.notices.map((n) => n.id), ['n1', 'n3']);
    expect(state.unreadNotices.map((n) => n.id), ['n1']);
    expect(state.notices.first.visitId, 'v1');
  });

  test('reading a notice tells the API and keeps it as read', () async {
    final backend = NoticesBackend(notices: [cancelled]);
    final state = await backend.signIn();

    await state.readNotice(state.notices.single);

    expect(backend.sent.containsKey('POST /notices/n1/read'), isTrue);
    expect(state.unreadNotices, isEmpty);
    expect(state.notices.single.read, isTrue);
  });

  for (final size in _sizes) {
    final width = size.width.toInt();

    group('at $width px', () {
      Future<NoticesBackend> openField(
        WidgetTester tester,
        List<Map<String, dynamic>> notices,
      ) async {
        final backend = NoticesBackend(notices: notices);
        appState = (await tester.runAsync(backend.signIn))!;
        tester.view.physicalSize = size;
        tester.view.devicePixelRatio = 1;
        addTearDown(tester.view.reset);
        await tester.pumpWidget(
          MaterialApp.router(
            theme: buildNahbarTheme(),
            routerConfig: GoRouter(
              routes: [
                GoRoute(path: '/', builder: (_, _) => const FieldShell()),
                GoRoute(
                  path: '/visits/:id',
                  builder: (_, state) =>
                      Text('Einsatz ${state.pathParameters['id']}'),
                ),
              ],
            ),
          ),
        );
        await tester.pumpAndSettle();
        return backend;
      }

      testWidgets('Petra sees the hints on her day plan', (tester) async {
        await openField(tester, [cancelled, suspended, old]);

        expect(find.textContaining('wurde vom Kunden abgesagt'), findsOne);
        expect(find.textContaining('2 Einsätze entfallen'), findsOne);
        expect(find.text('Ein älterer Hinweis'), findsNothing);
        expect(tester.takeException(), isNull);
      });

      testWidgets('a hint can be marked as read and then disappears', (
        tester,
      ) async {
        final backend = await openField(tester, [cancelled, suspended]);

        await tester.tap(find.byTooltip('Als gelesen markieren').first);
        await tester.pumpAndSettle();

        expect(backend.sent.containsKey('POST /notices/n1/read'), isTrue);
        expect(find.textContaining('wurde vom Kunden abgesagt'), findsNothing);
        expect(find.textContaining('2 Einsätze entfallen'), findsOne);
      });

      testWidgets('the bell counts unread hints and opens the visit', (
        tester,
      ) async {
        final backend = await openField(tester, [cancelled, suspended, old]);
        final bell = find.byTooltip('Benachrichtigungen');
        Finder count(int n) =>
            find.descendant(of: bell, matching: find.text('$n'));
        expect(count(2), findsOne);

        await tester.tap(bell);
        await tester.pumpAndSettle();
        await tester.tap(find.textContaining('wurde vom Kunden abgesagt').last);
        await tester.pumpAndSettle();

        expect(backend.sent.containsKey('POST /notices/n1/read'), isTrue);
        expect(find.text('Einsatz v1'), findsOne);
        expect(appState.unreadNotices.length, 1);
        expect(tester.takeException(), isNull);
      });

      // Story: hinweise: Keine Hinweise
      testWidgets('no hints, no hint cards', (tester) async {
        await openField(tester, [old]);

        expect(find.byTooltip('Als gelesen markieren'), findsNothing);
        expect(
          find.descendant(
            of: find.byTooltip('Benachrichtigungen'),
            matching: find.textContaining(RegExp(r'\d')),
          ),
          findsNothing,
        );
        await tester.tap(find.byTooltip('Benachrichtigungen'));
        await tester.pumpAndSettle();
        expect(find.text('Keine neuen Benachrichtigungen'), findsOne);
      });
    });
  }

  group('the bell of the office', () {
    Future<NoticesBackend> openShell(
      WidgetTester tester,
      List<Map<String, dynamic>> notices,
    ) async {
      final backend = NoticesBackend(role: 'office', notices: notices);
      appState = (await tester.runAsync(backend.signIn))!;
      tester.view.physicalSize = const Size(1400, 900);
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);
      final router = GoRouter(
        initialLocation: '/dashboard',
        routes: [
          GoRoute(path: '/login', builder: (_, _) => const Text('Login')),
          GoRoute(
            path: '/visits/:id',
            builder: (_, state) =>
                Text('Einsatz ${state.pathParameters['id']}'),
          ),
          GoRoute(
            path: '/employees/:id',
            builder: (_, state) =>
                Text('Mitarbeiter ${state.pathParameters['id']}'),
          ),
          ShellRoute(
            builder: (_, state, child) =>
                AdminShell(location: state.uri.path, child: child),
            routes: [
              GoRoute(
                path: '/dashboard',
                builder: (_, _) => const Text('Seite'),
              ),
            ],
          ),
        ],
      );
      await tester.pumpWidget(
        MaterialApp.router(theme: buildNahbarTheme(), routerConfig: router),
      );
      await tester.pumpAndSettle();
      return backend;
    }

    testWidgets('lists the unread hints and reads one on tap', (tester) async {
      final backend = await openShell(tester, [cancelled, old]);

      await tester.tap(find.byTooltip('Benachrichtigungen'));
      await tester.pumpAndSettle();
      expect(find.textContaining('wurde vom Kunden abgesagt'), findsOne);
      expect(find.text('Ein älterer Hinweis'), findsNothing);

      await tester.tap(find.textContaining('wurde vom Kunden abgesagt'));
      await tester.pumpAndSettle();
      expect(backend.sent.containsKey('POST /notices/n1/read'), isTrue);
      expect(find.text('Einsatz v1'), findsOne);
      expect(appState.unreadNotices, isEmpty);
    });

    testWidgets('opens the employee of a fixed-term question on tap', (
      tester,
    ) async {
      const text =
          'Befristung von Sandra Hoffmeister endet am 31.01.2027: übernehmen, verlängern oder auslaufen lassen?';
      final backend = await openShell(tester, [
        notice('n5', text, kind: 'contract_decision_due', employeeId: 'e1'),
      ]);

      await tester.tap(find.byTooltip('Benachrichtigungen'));
      await tester.pumpAndSettle();
      expect(find.text('Tippen, um die Mitarbeiterseite zu öffnen'), findsOne);

      await tester.tap(find.text(text));
      await tester.pumpAndSettle();
      expect(backend.sent.containsKey('POST /notices/n5/read'), isTrue);
      expect(find.text('Mitarbeiter e1'), findsOne);
      expect(appState.unreadNotices, isEmpty);
    });
  });
}
