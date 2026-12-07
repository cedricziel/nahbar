import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/api_mapping.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/screens/client_dialog.dart';
import 'package:nahbar/screens/schedule.dart';
import 'package:nahbar/theme.dart';

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));
  setUp(() => appState.openDemo());
  tearDown(() => appState.openDemo());

  for (final width in [320.0, 1280.0]) {
    testWidgets('Kundenhinweis speichern bei ${width.toInt()} px', (
      tester,
    ) async {
      await openDialog(tester, width, (context) {
        showClientDialog(context, existing: appState.clients.first);
      });

      final field = find.widgetWithText(TextField, 'Kundenhinweis');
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

    testWidgets('Einsatzhinweis speichern bei ${width.toInt()} px', (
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
      await tester.tap(find.text('Einsatzhinweis bearbeiten'));
      await tester.pumpAndSettle();

      final field = find.widgetWithText(
        TextField,
        'Hinweis für die Betreuungskraft',
      );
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
