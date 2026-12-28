import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:go_router/go_router.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/access.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/main.dart';
import 'package:nahbar/screens/client_home.dart';
import 'package:nahbar/screens/field.dart';
import 'package:nahbar/screens/shell.dart';
import 'package:nahbar/theme.dart';
import 'package:nahbar/widgets.dart';
import 'package:shared_preferences/shared_preferences.dart';

Widget _released(Widget child, {bool released = true}) => DarkThemeScope(
  released: released,
  child: MaterialApp(
    theme: buildNahbarTheme(),
    home: Scaffold(body: child),
  ),
);

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));
  setUp(() {
    SharedPreferences.setMockInitialValues({});
    appState.openDemo();
  });
  tearDown(() => appState.openDemo());

  group('AppearanceSwitch', () {
    testWidgets('offers System, Hell and Dunkel with the current one chosen', (
      tester,
    ) async {
      await tester.pumpWidget(_released(const AppearanceSwitch()));

      expect(find.text('Darstellung'), findsOneWidget);
      for (final label in ['System', 'Hell', 'Dunkel']) {
        expect(find.text(label), findsOneWidget);
      }
      final selected = tester
          .widget<SegmentedButton<ThemeMode>>(
            find.byType(SegmentedButton<ThemeMode>),
          )
          .selected;
      expect(selected, {ThemeMode.system});
    });

    testWidgets('a tap chooses at once', (tester) async {
      await tester.pumpWidget(_released(const AppearanceSwitch()));

      await tester.tap(find.text('Dunkel'));
      await tester.pump();

      expect(appState.appearance, ThemeMode.dark);
      expect(
        tester
            .widget<SegmentedButton<ThemeMode>>(
              find.byType(SegmentedButton<ThemeMode>),
            )
            .selected,
        {ThemeMode.dark},
      );
    });

    testWidgets('stays hidden while the dark theme is unreleased', (
      tester,
    ) async {
      await tester.pumpWidget(
        _released(const AppearanceSwitch(), released: false),
      );

      expect(find.text('Darstellung'), findsNothing);
      expect(find.byType(SegmentedButton<ThemeMode>), findsNothing);
    });

    testWidgets('fits a 320 px column', (tester) async {
      tester.view.physicalSize = const Size(320, 640);
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);
      await tester.pumpWidget(_released(const AppearanceSwitch()));

      expect(tester.takeException(), isNull);
    });
  });

  group('where people choose', () {
    Future<void> showShell(
      WidgetTester tester, {
      required bool released,
    }) async {
      tester.view.physicalSize = const Size(1400, 900);
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);
      final router = GoRouter(
        initialLocation: '/dashboard',
        routes: [
          ShellRoute(
            builder: (_, state, child) =>
                AdminShell(location: state.uri.path, child: child),
            routes: [
              GoRoute(path: '/dashboard', builder: (_, _) => const Text('x')),
            ],
          ),
        ],
      );
      await tester.pumpWidget(
        DarkThemeScope(
          released: released,
          child: MaterialApp.router(
            theme: buildNahbarTheme(),
            routerConfig: router,
          ),
        ),
      );
      await tester.pumpAndSettle();
    }

    testWidgets('the account menu of the admin shell', (tester) async {
      await showShell(tester, released: true);
      await tester.tap(find.byTooltip('Konto'));
      await tester.pumpAndSettle();

      expect(find.text('Darstellung'), findsOneWidget);
      await tester.tap(find.text('Dunkel'));
      await tester.pump();
      expect(appState.appearance, ThemeMode.dark);
    });

    testWidgets('the account menu hides it while unreleased', (tester) async {
      await showShell(tester, released: false);
      await tester.tap(find.byTooltip('Konto'));
      await tester.pumpAndSettle();

      expect(find.text('Darstellung'), findsNothing);
    });

    testWidgets('the profile of the field app', (tester) async {
      tester.view.physicalSize = const Size(390, 900);
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);
      await tester.pumpWidget(
        DarkThemeScope(
          released: true,
          child: MaterialApp.router(
            theme: buildNahbarTheme(),
            routerConfig: GoRouter(
              routes: [
                GoRoute(
                  path: '/',
                  builder: (_, _) => const FieldShell(page: FieldPage.profile),
                ),
              ],
            ),
          ),
        ),
      );
      await tester.pumpAndSettle();

      expect(find.text('Darstellung'), findsOneWidget);
      await tester.tap(find.text('Hell'));
      await tester.pump();
      expect(appState.appearance, ThemeMode.light);
    });

    testWidgets('the menu of the client view next to Abmelden', (tester) async {
      appState.openDemo(
        name: 'Anna Berger',
        demoRole: 'Kunde',
        access: Access.systemRole('kunde'),
      );
      await tester.pumpWidget(_released(const ClientHomePage()));
      await tester.pumpAndSettle();

      await tester.tap(find.byTooltip('Darstellung'));
      await tester.pumpAndSettle();
      expect(find.text('System'), findsOneWidget);
      await tester.tap(find.text('Dunkel'));
      await tester.pump();

      expect(appState.appearance, ThemeMode.dark);
      expect(find.byTooltip('Abmelden'), findsOneWidget);
    });
  });

  group('the app follows the appearance', () {
    Brightness shown(WidgetTester tester) =>
        Theme.of(tester.element(find.text('Willkommen zurück'))).brightness;

    setUp(() => appState.appearance = ThemeMode.system);

    testWidgets('System follows a dark device', (tester) async {
      tester.platformDispatcher.platformBrightnessTestValue = Brightness.dark;
      addTearDown(tester.platformDispatcher.clearPlatformBrightnessTestValue);

      await tester.pumpWidget(const NahbarApp(darkReleased: true));

      expect(shown(tester), Brightness.dark);
    });

    testWidgets('a device switching to dark while the app is open', (
      tester,
    ) async {
      tester.platformDispatcher.platformBrightnessTestValue = Brightness.light;
      addTearDown(tester.platformDispatcher.clearPlatformBrightnessTestValue);
      await tester.pumpWidget(const NahbarApp(darkReleased: true));
      await tester.enterText(
        find.byType(TextField).first,
        'petra@example.test',
      );
      expect(shown(tester), Brightness.light);

      tester.platformDispatcher.platformBrightnessTestValue = Brightness.dark;
      await tester.pumpAndSettle();

      expect(shown(tester), Brightness.dark);
      expect(find.text('petra@example.test'), findsOneWidget);
    });

    testWidgets('a choice wins over the device at once', (tester) async {
      tester.platformDispatcher.platformBrightnessTestValue = Brightness.dark;
      addTearDown(tester.platformDispatcher.clearPlatformBrightnessTestValue);
      await tester.pumpWidget(const NahbarApp(darkReleased: true));
      await tester.enterText(
        find.byType(TextField).first,
        'nicole@example.test',
      );

      await appState.setAppearance(ThemeMode.light);
      await tester.pumpAndSettle();

      expect(shown(tester), Brightness.light);
      expect(find.text('nicole@example.test'), findsOneWidget);
    });

    testWidgets('a switched-off dark theme ignores the choice', (tester) async {
      await appState.setAppearance(ThemeMode.dark);
      await tester.pumpWidget(const NahbarApp(darkReleased: false));

      expect(shown(tester), Brightness.light);
    });
  });
}
