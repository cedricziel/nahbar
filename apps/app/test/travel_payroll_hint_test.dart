import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/screens/travel.dart';
import 'package:nahbar/theme.dart';

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  TravelStatement statement(
    String id,
    String name,
    String signature, {
    DateTime? month,
    String status = 'approved',
  }) => TravelStatement(
    id: id,
    employeeId: 'e-$id',
    employeeName: name,
    period: 'November 2026',
    km: 8,
    status: status,
    serverAmountCents: 240,
    month: month ?? DateTime(2026, 11),
    signatureState: signature,
  );

  Future<void> pumpTravel(
    WidgetTester tester,
    Size size,
    List<TravelStatement> statements,
  ) async {
    tester.view.physicalSize = size;
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    appState.openDemo();
    appState.trips.clear();
    appState.statements
      ..clear()
      ..addAll(statements);
    await tester.pumpWidget(
      MaterialApp(
        theme: buildNahbarTheme(),
        home: Scaffold(
          body: AnimatedBuilder(
            animation: appState,
            builder: (_, _) => TravelPage(initialMonth: DateTime(2026, 11)),
          ),
        ),
      ),
    );
  }

  const hint = 'Nicht im Lohnexport, weil die Unterschrift fehlt: ';

  for (final size in const [Size(320, 900), Size(1280, 900)]) {
    // Story: fahrtkosten-unterschrift: Hinweis auf fehlende Unterschriften
    testWidgets(
      'the page names the unsigned statements of the month and links to the '
      'filter at ${size.width.toInt()} px',
      (tester) async {
        await pumpTravel(tester, size, [
          statement('s1', 'Petra Probe', 'signed'),
          statement('s2', 'Peter Probe', 'open'),
          statement('s3', 'Paula Probe', 'open', month: DateTime(2026, 10)),
          statement('s4', 'Pia Probe', 'not_required', status: 'submitted'),
        ]);

        expect(find.text('${hint}Peter Probe (November 2026)'), findsOne);
        expect(find.textContaining(hint), findsOne);
        expect(find.textContaining('Paula Probe ('), findsNothing);

        expect(find.text('4 Abrechnungen', skipOffstage: false), findsOne);
        await tester.ensureVisible(find.text('Unterschrift offen anzeigen'));
        await tester.pumpAndSettle();
        await tester.tap(find.text('Unterschrift offen anzeigen'));
        await tester.pumpAndSettle();
        expect(find.text('Unterschrift: Unterschrift offen'), findsOne);
        expect(find.text('2 Abrechnungen', skipOffstage: false), findsOne);
        expect(tester.takeException(), isNull);
      },
    );
  }

  testWidgets('without an unsigned statement the page shows no hint', (
    tester,
  ) async {
    await pumpTravel(tester, const Size(1280, 900), [
      statement('s1', 'Petra Probe', 'signed'),
      statement('s2', 'Pia Probe', 'not_required', status: 'submitted'),
    ]);
    expect(find.textContaining(hint), findsNothing);
    expect(find.text('Unterschrift offen anzeigen'), findsNothing);
  });

  testWidgets('every unsigned statement of the month has a line of its own', (
    tester,
  ) async {
    await pumpTravel(tester, const Size(1280, 900), [
      statement('s1', 'Peter Probe', 'open'),
      statement('s2', 'Paula Probe', 'open'),
    ]);
    expect(find.text('${hint}Peter Probe (November 2026)'), findsOne);
    expect(find.text('${hint}Paula Probe (November 2026)'), findsOne);
    expect(find.text('Unterschrift offen anzeigen'), findsOne);
  });
}
