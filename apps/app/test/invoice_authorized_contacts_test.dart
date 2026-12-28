import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/api_mapping.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/screens/invoices.dart';
import 'package:nahbar/theme.dart';

import 'support/csv_capture.dart';

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  late AppState original;
  setUp(() => original = demoSavingFiles().original);
  tearDown(() => appState = original);

  // Story: kundenverwaltung: Bevollmächtigte Angehörige
  for (final width in [320.0, 1280.0]) {
    testWidgets('${width.toInt()} px: the invoice names the authorized '
        'daughter as recipient, not the other contacts', (tester) async {
      final invoice = appState.invoices.first;
      final index = appState.clients.indexWhere(
        (c) => c.name == invoice.clientName,
      );
      final client = appState.clients[index];
      appState.clients[index] = clientFromJson({
        ...clientToJson(client),
        'id': client.id,
        'birthDate': apiDate(client.birthDate),
        'contacts': [
          {
            'name': 'Maria Meier',
            'relation': 'Tochter',
            'phone': '0211 1234567',
            'email': 'maria@example.org',
            'authorized': true,
          },
          {
            'name': 'Peter Nachbar',
            'relation': 'Nachbar',
            'phone': '',
            'email': '',
            'authorized': false,
          },
        ],
      });
      tester.view.physicalSize = Size(width, 2400);
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);
      await tester.pumpWidget(
        MaterialApp(
          theme: buildNahbarTheme(),
          home: Scaffold(body: InvoiceDetailPage(invoiceId: invoice.id)),
        ),
      );
      await tester.pumpAndSettle();
      tester.takeException();

      expect(
        find.text('Empfangsberechtigt: Maria Meier (Tochter)'),
        findsOneWidget,
      );
      expect(find.textContaining('Peter Nachbar'), findsNothing);
    });
  }
}
