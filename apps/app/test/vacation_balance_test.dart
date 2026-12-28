import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/screens/vacation.dart';
import 'package:nahbar/theme.dart';

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));
  setUp(() => appState.openDemo());

  for (final size in [const Size(320, 900), const Size(1280, 900)]) {
    // Story: urlaubsplanung: Saldo nach einer Änderung aktualisieren
    testWidgets(
      'balances show reserved days of open requests at ${size.width.toInt()}px',
      (tester) async {
        tester.view.physicalSize = size;
        tester.view.devicePixelRatio = 1;
        addTearDown(tester.view.reset);
        final employee = appState.employees.first;
        employee.applyBalance(
          const VacationBalance(
            entitlement: 28,
            carryover: 3,
            approved: 10,
            pending: 4,
          ),
        );

        await tester.pumpWidget(
          MaterialApp(
            theme: buildNahbarTheme(),
            home: const Scaffold(body: VacationPage()),
          ),
        );
        await tester.scrollUntilVisible(
          find.text('4 Tage beantragt'),
          300,
          scrollable: find.byType(Scrollable).first,
        );

        expect(find.textContaining('21 Tage'), findsOneWidget);
        expect(find.text('4 Tage beantragt'), findsOneWidget);
        expect(tester.takeException(), isNull);
      },
    );
  }
}
