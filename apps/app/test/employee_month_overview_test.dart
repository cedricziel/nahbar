import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/kpi.dart';
import 'package:nahbar/screens/employees.dart';
import 'package:nahbar/theme.dart';

import 'support/csv_capture.dart';

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  AppState? original;
  tearDown(() {
    if (original case final saved?) appState = saved;
    original = null;
  });

  for (final width in [320.0, 1280.0]) {
    testWidgets('${width.toInt()} px: the month overview shows Soll, Plan and '
        'Ist as statistic cards', (tester) async {
      original = demoSavingFiles(role: 'buero').original;
      tester.view.physicalSize = Size(width, 1600);
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);
      // The test font is wider than Roboto; scaled down like the other
      // employee page tests so that only real overflows fail.
      tester.platformDispatcher.textScaleFactorTestValue = 0.6;
      addTearDown(tester.platformDispatcher.clearAllTestValues);
      await tester.pumpWidget(
        MaterialApp(
          theme: buildNahbarTheme(),
          home: Scaffold(
            body: EmployeeDetailPage(employeeId: appState.employees.first.id),
          ),
        ),
      );
      await tester.pumpAndSettle();

      expect(find.text('Monat im Überblick'), findsOneWidget);
      for (final label in ['Soll', 'Plan', 'Ist']) {
        expect(
          find.descendant(of: find.byType(KpiCard), matching: find.text(label)),
          findsOneWidget,
        );
      }
      expect(tester.takeException(), isNull);
    });
  }
}
