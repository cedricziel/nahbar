import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/api_mapping.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/screens/client_dialog.dart';
import 'package:nahbar/screens/clients.dart';
import 'package:nahbar/screens/schedule.dart';
import 'package:nahbar/theme.dart';

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));
  setUp(() => appState.openDemo());
  tearDown(() => appState.openDemo());

  for (final width in [320.0, 1280.0]) {
    // Story: einsatz-besonderheit: Besonderheiten des Kunden in der Kundenmaske
    testWidgets('Besonderheiten des Kunden speichern bei ${width.toInt()} px', (
      tester,
    ) async {
      await openDialog(tester, width, (context) {
        showClientDialog(context, existing: appState.clients.first);
      });

      final field = find.widgetWithText(TextField, 'Besonderheiten des Kunden');
      await tester.ensureVisible(field);
      await tester.enterText(field, 'Schlüssel beim Nachbarn');
      await tester.tap(find.text('Speichern'));
      await tester.pumpAndSettle();

      expect(
        clientToJson(appState.clients.first)['careHints'],
        'Schlüssel beim Nachbarn',
      );
      expect(tester.takeException(), isNull);
    });

    // Story: einsatz-besonderheit: Besonderheiten des Kunden in der Kundenmaske
    testWidgets('the client record shows the Besonderheiten des Kunden as a '
        'read field at ${width.toInt()} px', (tester) async {
      final demo = appState.clients.first;
      appState.clients[0] = clientFromJson({
        ...clientToJson(demo),
        'id': demo.id,
        'payerName': demo.payer,
        'careHints': 'Hund im Haus',
      });
      await openDialog(tester, width, (context) {
        showClientDialog(context, existing: appState.clients.first);
      });
      expect(
        tester
            .widget<TextField>(
              find.widgetWithText(TextField, 'Besonderheiten des Kunden'),
            )
            .controller!
            .text,
        'Hund im Haus',
      );
      await tester.pumpWidget(const SizedBox.shrink());

      tester.view.physicalSize = Size(width, 2400);
      await tester.pumpWidget(
        MaterialApp(
          theme: buildNahbarTheme(),
          home: ClientDetailPage(clientId: demo.id),
        ),
      );
      await tester.pumpAndSettle();

      expect(find.text('Besonderheiten des Kunden'), findsOneWidget);
      expect(find.text('Hund im Haus'), findsOneWidget);
      expect(tester.takeException(), isNull);
    });

    // Story: einsatz-besonderheit: Besonderheit im Dienstplan bearbeiten
    testWidgets('Besonderheit vom Büro speichern bei ${width.toInt()} px', (
      tester,
    ) async {
      final slot = assignmentFromJson({
        'clientName': 'Anna Meier',
        'visitId': 'visit',
        'weekday': 1,
        'teamHint': 'Ausflug',
        'publishState': 'published',
      });
      await openDialog(tester, width, (context) {
        showSlotActions(context, slot, AppState.currentMonday());
      });
      await tester.tap(find.text('Besonderheit bearbeiten'));
      await tester.pumpAndSettle();

      final field = find.widgetWithText(TextField, 'Besonderheit vom Büro');
      expect(tester.widget<TextField>(field).controller!.text, 'Ausflug');
      await tester.enterText(field, 'Einkauf');
      await tester.tap(find.text('Speichern'));
      await tester.pumpAndSettle();

      expect(slot.teamHint, 'Einkauf');
      expect(slot.publishState, 'changed');
      expect(tester.takeException(), isNull);
    });
  }
}

Future<void> openDialog(
  WidgetTester tester,
  double width,
  void Function(BuildContext) open,
) async {
  tester.view.physicalSize = Size(width, 800);
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.reset);
  await tester.pumpWidget(
    MaterialApp(
      theme: buildNahbarTheme(),
      home: Scaffold(
        body: Builder(
          builder: (context) => TextButton(
            onPressed: () => open(context),
            child: const Text('Dialog öffnen'),
          ),
        ),
      ),
    ),
  );
  await tester.tap(find.text('Dialog öffnen'));
  await tester.pumpAndSettle();
}
