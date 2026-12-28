import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/api_mapping.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/router.dart';
import 'package:nahbar/theme.dart';

// Scenarios of openspec/changes/doppelbesetzung, requirement
// „Doppelbesetzte Einsätze“ in the field app.

Visit _visit({String partner = '', bool missing = false}) {
  final now = DateTime.now();
  return Visit(
    id: 'v-doppel',
    clientName: 'Herr Krause',
    address: 'Weg 1',
    serviceName: 'Einzelbetreuung',
    employeeName: 'Petra Schulz',
    start: DateTime(now.year, now.month, now.day, 10),
    end: DateTime(now.year, now.month, now.day, 12),
    status: 'planned',
    staffingPairKey: partner.isEmpty && !missing ? null : 'pair-1',
    partnerName: partner,
    partnerMissing: missing,
  );
}

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));
  tearDown(() => appState.openDemo());

  Future<void> open(WidgetTester tester, String location, Size size) async {
    tester.view.physicalSize = size;
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    final router = createRouter(location);
    addTearDown(router.dispose);
    await tester.pumpWidget(
      MaterialApp.router(theme: buildNahbarTheme(), routerConfig: router),
    );
    await tester.pumpAndSettle();
  }

  void plan(Visit visit) {
    appState.openDemo();
    appState.visits
      ..clear()
      ..add(visit);
  }

  test('visitFromJson reads the partner, the pair key and the open seat', () {
    final paired = visitFromJson({
      'id': 'a',
      'plannedStart': '2027-01-04T10:00:00+01:00',
      'plannedEnd': '2027-01-04T12:00:00+01:00',
      'staffingPairKey': 'k',
      'partner': {'employeeId': 'e', 'firstName': 'Sandra', 'lastName': 'Koch'},
      'partnerMissing': false,
    });
    expect(paired.doubleStaffed, isTrue);
    expect(paired.partnerNote, 'mit Sandra Koch');

    final open = visitFromJson({
      'id': 'b',
      'plannedStart': '2027-01-04T10:00:00+01:00',
      'plannedEnd': '2027-01-04T12:00:00+01:00',
      'staffingPairKey': 'k',
      'partner': null,
      'partnerMissing': true,
    });
    expect(open.partnerNote, '2. Kraft fehlt');

    final alone = visitFromJson({
      'id': 'c',
      'plannedStart': '2027-01-04T10:00:00+01:00',
      'plannedEnd': '2027-01-04T12:00:00+01:00',
      'staffingPairKey': null,
      'partner': null,
      'partnerMissing': false,
    });
    expect(alone.doubleStaffed, isFalse);
    expect(alone.partnerNote, isEmpty);
  });

  for (final size in const [Size(320, 900), Size(1280, 900)]) {
    // Story: doppelbesetzung: Kollegin in der Feld-App
    testWidgets('Kollegin im Tagesplan at ${size.width} px', (tester) async {
      plan(_visit(partner: 'Sandra Koch'));
      await open(tester, '/field', size);

      expect(find.text('mit Sandra Koch'), findsOneWidget);
      expect(find.text('2. Kraft fehlt'), findsNothing);
      expect(tester.takeException(), isNull);
    });

    // Story: doppelbesetzung: Kollegin in der Feld-App
    testWidgets('Kollegin im Einsatzdetail at ${size.width} px', (
      tester,
    ) async {
      plan(_visit(partner: 'Sandra Koch'));
      await open(tester, '/visits/v-doppel', size);

      expect(find.text('Zweite Kraft'), findsOneWidget);
      expect(find.text('mit Sandra Koch'), findsOneWidget);
      expect(tester.takeException(), isNull);
    });

    // Story: doppelbesetzung: Kollegin in der Feld-App
    testWidgets('Offener Platz im Tagesplan und Detail at ${size.width} px', (
      tester,
    ) async {
      plan(_visit(missing: true));
      await open(tester, '/field', size);
      expect(find.text('2. Kraft fehlt'), findsOneWidget);

      await open(tester, '/visits/v-doppel', size);
      expect(find.text('2. Kraft fehlt'), findsOneWidget);
      expect(tester.takeException(), isNull);
    });

    testWidgets('A single-staffed visit shows no partner at ${size.width} px', (
      tester,
    ) async {
      plan(_visit());
      await open(tester, '/field', size);

      expect(find.textContaining(RegExp(r'^mit [A-ZÄÖÜ]')), findsNothing);
      expect(find.text('2. Kraft fehlt'), findsNothing);
      expect(tester.takeException(), isNull);
    });
  }
}
