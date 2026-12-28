import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/screens/invoices.dart';
import 'package:nahbar/theme.dart';

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));
  setUp(() => appState.openDemo());
  tearDown(() => appState.openDemo());

  for (final width in [320.0, 1280.0]) {
    // Story: rechnungsstellung: Ausgestellte Rechnung ändern
    testWidgets('an issued invoice cannot be edited, only cancelled at '
        '${width.toInt()} px', (tester) async {
      final issued = appState.invoices.firstWhere((i) => i.status == 'issued');
      tester.view.physicalSize = Size(width, 1600);
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);
      await tester.pumpWidget(
        MaterialApp(
          theme: buildNahbarTheme(),
          home: Scaffold(body: InvoiceDetailPage(invoiceId: issued.id)),
        ),
      );
      await tester.pumpAndSettle();
      if (width < 600) {
        await tester.tap(find.byIcon(Icons.more_vert));
        await tester.pumpAndSettle();
      }

      expect(find.text('Stornieren'), findsOneWidget);
      for (final edit in ['Bearbeiten', 'Ändern', 'Löschen', 'Ausstellen']) {
        expect(find.text(edit), findsNothing, reason: edit);
      }
      expect(find.byType(TextField), findsNothing);
    });
  }
}
