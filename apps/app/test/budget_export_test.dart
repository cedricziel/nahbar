import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/download.dart';
import 'package:nahbar/screens/budgets.dart';

import 'support/csv_capture.dart';

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  late AppState original;
  late List<Download> saved;
  setUp(() {
    final session = demoSavingFiles();
    original = session.original;
    saved = session.saved;
  });
  tearDown(() => appState = original);

  Future<void> exportBudgets(WidgetTester tester) async {
    await pumpDesktopPage(tester, const BudgetsPage());
    await tester.tap(find.text('Export'));
    await tester.pumpAndSettle();
  }

  testWidgets('"Export" saves the budgets of the active clients', (
    tester,
  ) async {
    await exportBudgets(tester);

    final file = saved.single;
    expect(file.name, matches(RegExp(r'^budgets-\d{4}-\d{2}-\d{2}\.csv$')));
    final lines = csvLines(file);
    expect(
      lines.first,
      'Kunde;Pflegegrad;Budget (€);Verbraucht (€);Rest (€);Auslastung (%);'
      'Status',
    );
    final active = appState.clients.where((c) => c.status == 'active');
    expect(lines, hasLength(active.length + 1));
    expect(
      lines[1],
      '${active.first.name};3;131,00;104,80;26,20;80;Fast ausgeschöpft',
    );
  });

  testWidgets('"Nur Warnungen" narrows the export', (tester) async {
    await pumpDesktopPage(tester, const BudgetsPage());
    await tester.tap(find.text('Nur Warnungen'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Export'));
    await tester.pumpAndSettle();

    final warned = appState.clients.where(
      (c) => c.status == 'active' && c.budgetPercent >= 80,
    );
    final lines = csvLines(saved.single);
    expect(lines, hasLength(warned.length + 1));
    expect(lines.skip(1).any((l) => l.endsWith('Im Rahmen')), isFalse);
  });
}
