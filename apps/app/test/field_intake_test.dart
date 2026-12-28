import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/api_mapping.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/router.dart';
import 'package:nahbar/screens/field.dart';
import 'package:nahbar/theme.dart';

Map<String, dynamic> _visitRow({bool withIntake = true}) {
  final today = DateTime.now();
  return {
    'id': 'erstgespraech',
    'clientName': 'Erika Meier',
    'plannedStart': DateTime(
      today.year,
      today.month,
      today.day,
      9,
    ).toIso8601String(),
    'plannedEnd': DateTime(
      today.year,
      today.month,
      today.day,
      10,
    ).toIso8601String(),
    'status': 'planned',
    'publishState': 'published',
    'careHints': 'Hund im Haus',
    if (withIntake) ...{
      'directions': 'Hinterhaus, zweite Klingel von oben',
      'tasks': ['Saugen', 'Bad'],
      'tasksNote': 'Blumen gießen',
      'agreements': 'Schlüssel beim Nachbarn',
      'healthNotes': ['insulinpflichtig / Unterzuckerung möglich'],
      'healthNote': 'Frühstück vor der Spritze',
      // The API never sends these to a carer; the screen must not show them
      // even if a response carried them.
      'gpName': 'Dr. Weber',
      'gpPhone': '02353 123456',
      'referral': 'Pflegeberatung',
      'billingEmail': 'rechnung@beispiel.de',
      'insuranceKind': 'private',
    },
  };
}

void _showOnly(Map<String, dynamic> row) {
  appState.openDemo();
  appState.visits
    ..clear()
    ..add(visitFromJson(row));
}

const _shown = [
  'Wegbeschreibung',
  'Hinterhaus, zweite Klingel von oben',
  'Aufgaben',
  'Saugen, Bad\nBlumen gießen',
  'Absprachen',
  'Schlüssel beim Nachbarn',
  'Gesundheitliche Besonderheiten',
  'insulinpflichtig / Unterzuckerung möglich\nFrühstück vor der Spritze',
];

const _hidden = [
  'Dr. Weber',
  '02353 123456',
  'Hausarzt',
  'Pflegeberatung',
  'Herkunft',
  'rechnung@beispiel.de',
  'Versicherungsart',
];

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));
  tearDown(() => appState.openDemo());

  // Story: erstgespraech: Petra sieht das Erstgespräch im Einsatz
  for (final width in [320.0, 1280.0]) {
    testWidgets('${width.toInt()} px: the visit page shows the Erstgespräch '
        'above "Einsatz starten"', (tester) async {
      tester.view.physicalSize = Size(width, 1600);
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);
      _showOnly(_visitRow());

      await tester.pumpWidget(
        MaterialApp(
          theme: buildNahbarTheme(),
          home: const VisitDetailPage(visitId: 'erstgespraech'),
        ),
      );
      await tester.pumpAndSettle();

      final start = tester.getTopLeft(find.text('Einsatz starten'));
      for (final text in _shown) {
        final shown = find.text(text);
        expect(shown, findsOneWidget, reason: '$text is shown');
        expect(
          tester.getBottomLeft(shown).dy,
          lessThan(start.dy),
          reason: '$text stands above "Einsatz starten"',
        );
      }
      for (final text in _hidden) {
        expect(find.text(text), findsNothing, reason: '$text is not shown');
      }
      expect(tester.takeException(), isNull);
    });
  }

  testWidgets('the day plan shows it above the start button too', (
    tester,
  ) async {
    tester.view.physicalSize = const Size(1280, 1600);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    _showOnly(_visitRow());
    final router = createRouter('/field');
    addTearDown(router.dispose);

    await tester.pumpWidget(
      MaterialApp.router(theme: buildNahbarTheme(), routerConfig: router),
    );
    await tester.pumpAndSettle();

    final directions = find.text('Hinterhaus, zweite Klingel von oben');
    await tester.scrollUntilVisible(directions, 180);
    expect(directions, findsOneWidget);
    expect(find.text('Dr. Weber'), findsNothing);
  });

  testWidgets('a visit without a recorded Erstgespräch shows no extra block', (
    tester,
  ) async {
    _showOnly(_visitRow(withIntake: false));

    await tester.pumpWidget(
      MaterialApp(
        theme: buildNahbarTheme(),
        home: const VisitDetailPage(visitId: 'erstgespraech'),
      ),
    );
    await tester.pumpAndSettle();

    expect(find.text('Hund im Haus'), findsOneWidget);
    for (final label in ['Wegbeschreibung', 'Aufgaben', 'Absprachen']) {
      expect(find.text(label), findsNothing);
    }
  });
}
