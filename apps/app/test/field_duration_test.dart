import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/router.dart';
import 'package:nahbar/theme.dart';

// Scenarios of openspec/changes/einsatzdauer-in-der-feld-app.

Visit _visit({
  int startHour = 9,
  int startMinute = 0,
  int endHour = 10,
  int endMinute = 30,
  String publishState = 'published',
}) {
  final now = DateTime.now();
  return Visit(
    id: 'v-dauer',
    clientName: 'Frau Meier',
    address: 'Weg 1',
    serviceName: 'Einzelbetreuung',
    employeeName: 'Sabine Vogt',
    start: DateTime(now.year, now.month, now.day, startHour, startMinute),
    end: DateTime(now.year, now.month, now.day, endHour, endMinute),
    publishState: publishState,
    status: 'planned',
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

  const sizes = [Size(320, 900), Size(1280, 900)];

  for (final size in sizes) {
    // Story: feldapp: Dauer im Tagesplan
    testWidgets('Dauer im Tagesplan at ${size.width} px', (tester) async {
      plan(_visit());
      await open(tester, '/field', size);

      expect(find.textContaining('09:00 – 10:30'), findsOneWidget);
      expect(find.textContaining('90 Min.'), findsOneWidget);
      expect(tester.takeException(), isNull);
    });

    // Story: feldapp: Dauer im Einsatzdetail
    testWidgets('Dauer im Einsatzdetail at ${size.width} px', (tester) async {
      plan(_visit(startHour: 9));
      await open(tester, '/visits/v-dauer', size);

      expect(find.text('Zeitfenster'), findsOneWidget);
      expect(find.textContaining('09:00 – 10:30'), findsOneWidget);
      expect(find.textContaining('90 Min.'), findsOneWidget);
      expect(find.textContaining(RegExp(r'(^|\D)9:00 –')), findsNothing);
      expect(tester.takeException(), isNull);
    });

    // Story: feldapp: Geplante Dauer nach einer Verschiebung
    testWidgets('Geplante Dauer nach einer Verschiebung at ${size.width} px', (
      tester,
    ) async {
      plan(
        _visit(
          startHour: 14,
          endHour: 16,
          endMinute: 0,
          publishState: 'changed',
        ),
      );
      await open(tester, '/field', size);
      expect(find.textContaining('14:00 – 16:00'), findsOneWidget);
      expect(find.textContaining('120 Min.'), findsOneWidget);
      expect(find.text('Geändert'), findsWidgets);
      expect(find.textContaining('90 Min.'), findsNothing);

      await open(tester, '/visits/v-dauer', size);
      expect(find.textContaining('14:00 – 16:00'), findsOneWidget);
      expect(find.textContaining('120 Min.'), findsOneWidget);
      expect(tester.takeException(), isNull);
    });
  }

  // Story: feldapp: Geplante Dauer bleibt beim Check-in
  testWidgets('Geplante Dauer bleibt beim Check-in', (tester) async {
    plan(_visit());
    await open(tester, '/visits/v-dauer', const Size(320, 900));
    expect(find.textContaining('90 Min.'), findsOneWidget);

    await tester.tap(find.text('Einsatz starten'));
    await tester.pumpAndSettle();

    expect(find.text('Läuft'), findsWidgets);
    expect(find.textContaining('09:00 – 10:30'), findsOneWidget);
    expect(find.textContaining('90 Min.'), findsOneWidget);
    expect(tester.takeException(), isNull);
  });
}
