import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/access.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/screens/schedule.dart';
import 'package:nahbar/theme.dart';
import 'package:shared_preferences/shared_preferences.dart';

import 'support/text_contrast.dart';

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));
  setUp(() => SharedPreferences.setMockInitialValues({}));

  late AppState original;
  setUp(() {
    original = appState;
    appState = AppState()
      ..openDemo(
        name: 'Nicole Test',
        demoRole: 'Admin',
        access: Access.fromJson({
          'kind': 'personal',
          'permissions': permissionModules.keys.toList(),
          'modules': allModules.toList(),
        }),
      );
  });
  tearDown(() => appState = original);

  testWidgets('a colour a person picked stays as it is where it reads and '
      'moves towards the ink where it does not', (tester) async {
    late BuildContext light;
    late BuildContext dark;
    await tester.pumpWidget(
      MaterialApp(
        theme: buildNahbarTheme(),
        home: Builder(
          builder: (context) {
            light = context;
            return Theme(
              data: buildNahbarTheme(Brightness.dark),
              child: Builder(
                builder: (inner) {
                  dark = inner;
                  return const SizedBox();
                },
              ),
            );
          },
        ),
      ),
    );
    const violet = Color(0xFF6D28D9);

    expect(light.legible(violet), violet);
    final adjusted = dark.legible(violet);
    expect(adjusted, isNot(violet));
    expect(
      contrastRatio(adjusted, NahbarPalette.dark.surface),
      greaterThanOrEqualTo(4.5),
    );
  });

  for (final width in const [320.0, 1280.0]) {
    testWidgets('the schedule renders readably in the dark theme at '
        '${width.toInt()} px', (tester) async {
      tester.view.physicalSize = Size(width, 1600);
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);
      // The test font is wider than the app's.
      tester.platformDispatcher.textScaleFactorTestValue = 0.6;
      addTearDown(tester.platformDispatcher.clearAllTestValues);
      final dark = buildNahbarTheme(Brightness.dark);
      await tester.pumpWidget(
        MaterialApp(
          theme: buildNahbarTheme(),
          darkTheme: dark,
          themeMode: ThemeMode.dark,
          home: const Scaffold(body: SchedulePage()),
        ),
      );
      await tester.pumpAndSettle();

      expect(tester.takeException(), isNull);
      expect(find.byType(Text), findsWidgets);
      expect(
        lowContrastTexts(tester, page: dark.scaffoldBackgroundColor),
        isEmpty,
      );
    });
  }
}
