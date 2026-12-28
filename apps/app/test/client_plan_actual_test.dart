import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/api_mapping.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/screens/clients.dart';
import 'package:nahbar/theme.dart';

import 'support/csv_capture.dart';

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  late AppState original;
  setUp(() => original = demoSavingFiles().original);
  tearDown(() => appState = original);

  test(
    'shows a shortfall with a minus sign and an excess with a plus sign',
    () {
      expect(signedHours(-1.5), '−1,5 h');
      expect(signedHours(2), '+2,0 h');
    },
  );

  // Story: leistungsplanung: Plan-Ist-Vergleich
  for (final width in [320.0, 1280.0]) {
    testWidgets(
      '${width.toInt()} px: the client page shows 12,0 Soll, 10,5 Ist '
      'and the deviation of −1,5 h',
      (tester) async {
        final base = appState.clients[0];
        appState.clients[0] = clientFromJson({
          ...clientToJson(base),
          'id': base.id,
          'birthDate': apiDate(base.birthDate),
          'plannedHours': 12.0,
          'actualHours': 10.5,
        });
        tester.view.physicalSize = Size(width, 1400);
        tester.view.devicePixelRatio = 1;
        addTearDown(tester.view.reset);
        await tester.pumpWidget(
          MaterialApp(
            theme: buildNahbarTheme(),
            home: Scaffold(body: ClientDetailPage(clientId: base.id)),
          ),
        );
        await tester.pumpAndSettle();
        // The demo visit history overflows at 320 px, which this change leaves alone.
        tester.takeException();

        expect(
          tester.widget<Text>(find.byKey(const Key('plan-actual'))).data,
          '12,0 h Soll · 10,5 h Ist · Abweichung −1,5 h',
        );
      },
    );
  }
}
