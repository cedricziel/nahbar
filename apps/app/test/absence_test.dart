import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/screens/vacation.dart';
import 'package:nahbar/theme.dart';

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));
  setUp(() => appState.openDemo());

  Future<void> pumpVacation(WidgetTester tester, Size size) async {
    tester.view.physicalSize = size;
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    await tester.pumpWidget(
      MaterialApp(
        theme: buildNahbarTheme(),
        home: Scaffold(
          body: AnimatedBuilder(
            animation: appState,
            builder: (_, _) => VacationPage(),
          ),
        ),
      ),
    );
  }

  Future<void> chooseType(WidgetTester tester, String label) async {
    await tester.tap(find.byType(DropdownButtonFormField<String>));
    await tester.pumpAndSettle();
    await tester.tap(find.text(label).last);
    await tester.pumpAndSettle();
  }

  for (final size in [const Size(320, 900), const Size(1280, 900)]) {
    group('vacation page at ${size.width.toInt()}px', () {
      testWidgets('a sick note is recorded without approval', (tester) async {
        await pumpVacation(tester, size);
        final before = appState.absences.length;

        await tester.tap(find.text('Abwesenheit erfassen'));
        await tester.pumpAndSettle();
        await chooseType(tester, 'Krankmeldung');
        await tester.tap(find.text('Krank melden'));
        await tester.pumpAndSettle();

        expect(appState.absences.length, before + 1);
        final note = appState.absences.first;
        expect(note.type, 'sick');
        expect(note.status, 'approved');
        expect(find.text('Abwesenheit erfassen'), findsOneWidget);
        expect(tester.takeException(), isNull);
      });

      testWidgets('a request can be approved and then cancelled', (
        tester,
      ) async {
        await pumpVacation(tester, size);
        final pendingBefore = appState.pendingAbsences;

        await tester.tap(find.text('Abwesenheit erfassen'));
        await tester.pumpAndSettle();
        await tester.tap(find.text('Speichern'));
        await tester.pumpAndSettle();

        final filed = appState.absences.first;
        expect(filed.type, 'vacation');
        expect(filed.status, 'requested');
        expect(appState.pendingAbsences, pendingBefore + 1);

        await appState.approveAbsence(filed.id);
        await tester.pumpAndSettle();
        expect(filed.status, 'approved');
        expect(appState.pendingAbsences, pendingBefore);

        final cancel = find.byKey(ValueKey('cancel-${filed.id}'));
        await tester.ensureVisible(cancel);
        await tester.tap(cancel);
        await tester.pumpAndSettle();

        expect(filed.status, 'cancelled');
        expect(tester.takeException(), isNull);
      });
    });
  }
}
