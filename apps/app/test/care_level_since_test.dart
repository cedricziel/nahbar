import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:material_ui/material_ui.dart';
import 'package:nahbar/api_mapping.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/screens/client_dialog.dart';

import 'master_data_test.dart' show pumpHost;

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  test('"Pflegegrad seit" travels to and from the API', () {
    final client = clientFromJson({
      'id': 'c1',
      'birthDate': '1940-01-01',
      'careLevel': 1,
      'careLevelSince': '2026-09-01T00:00:00Z',
    });
    expect(client.careLevelSince, DateTime(2026, 9));
    expect(client.lacksCareLevelSince, isFalse);
    expect(clientToJson(client)['careLevelSince'], '2026-09-01');
    expect(client.withCareDemand(null).careLevelSince, DateTime(2026, 9));

    final unknown = clientFromJson({
      'id': 'c1',
      'birthDate': '1940-01-01',
      'careLevel': 1,
    });
    expect(unknown.lacksCareLevelSince, isTrue);
    expect(clientToJson(unknown).containsKey('careLevelSince'), isTrue);
    expect(clientToJson(unknown)['careLevelSince'], isNull);
  });

  for (final width in [320.0, 1280.0]) {
    testWidgets('the client dialog sets and clears the day at $width px', (
      tester,
    ) async {
      final original = appState.clients.first;
      addTearDown(() => appState.clients[0] = original);
      Future<void> edit(Finder tap, {String? then}) async {
        await pumpHost(
          tester,
          (context) =>
              showClientDialog(context, existing: appState.clients.first),
          size: Size(width, 900),
        );
        await tester.ensureVisible(tap);
        await tester.tap(tap);
        await tester.pumpAndSettle();
        if (then != null) {
          await tester.tap(find.text(then));
          await tester.pumpAndSettle();
        }
        await tester.ensureVisible(find.text('Speichern'));
        await tester.tap(find.text('Speichern'));
        await tester.pumpAndSettle();
        expect(tester.takeException(), isNull);
      }

      await edit(find.text('Pflegegrad seit festlegen'), then: 'OK');
      final today = DateUtils.dateOnly(DateTime.now());
      expect(appState.clients.first.careLevelSince, today);

      await edit(find.byTooltip('Pflegegrad seit entfernen'));
      expect(appState.clients.first.careLevelSince, isNull);
    });
  }
}
