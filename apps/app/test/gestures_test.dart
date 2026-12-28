import 'package:flutter/gestures.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/router.dart';
import 'package:nahbar/screens/schedule.dart';
import 'package:nahbar/theme.dart';

Future<void> pumpAt(WidgetTester tester, Size size, Widget page) async {
  tester.view.physicalSize = size;
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.reset);
  await tester.pumpWidget(
    MaterialApp(
      theme: buildNahbarTheme(),
      home: Scaffold(
        body: AnimatedBuilder(animation: appState, builder: (_, _) => page),
      ),
    ),
  );
  await tester.pumpAndSettle();
}

Future<void> swipe(WidgetTester tester, Finder on, double dx) async {
  await tester.fling(on, Offset(dx, 0), 1000);
  await tester.pumpAndSettle();
}

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));
  setUp(() => appState.openDemo());

  group('field app', () {
    Future<void> pump(WidgetTester tester) async {
      tester.view.physicalSize = const Size(390, 900);
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);
      final router = createRouter('/field');
      addTearDown(router.dispose);
      await tester.pumpWidget(
        MaterialApp.router(theme: buildNahbarTheme(), routerConfig: router),
      );
      await tester.pumpAndSettle();
    }

    // Story: bedienbare-oberflaeche: Tab in der Feld-App wechseln
    testWidgets('swiping left and right switches the tabs', (tester) async {
      await pump(tester);
      final content = find.byType(Scrollable).first;

      await swipe(tester, content, -300);
      expect(find.text('Diese Woche'), findsOneWidget);

      await swipe(tester, find.text('Diese Woche'), -300);
      expect(find.text('Wochenstunden'), findsOneWidget);

      await swipe(tester, find.text('Wochenstunden'), -300);
      expect(find.text('Wochenstunden'), findsOneWidget);

      await swipe(tester, find.text('Wochenstunden'), 300);
      expect(find.text('Diese Woche'), findsOneWidget);
    });

    testWidgets('a vertical swipe still scrolls the tab', (tester) async {
      await pump(tester);
      await tester.tap(find.text('Woche'));
      await tester.pumpAndSettle();

      await tester.fling(find.text('Diese Woche'), const Offset(0, -300), 1000);
      await tester.pumpAndSettle();

      expect(find.text('Diese Woche', skipOffstage: false), findsOneWidget);
      expect(find.text('Wochenstunden'), findsNothing);
    });
  });

  group('plan at phone width', () {
    testWidgets('swiping left and right switches the day', (tester) async {
      await pumpAt(tester, const Size(390, 1400), const SchedulePage());
      final monday = find.text('Mo');
      await tester.tap(monday);
      await tester.pumpAndSettle();
      final mondaySlots = _visibleSlotIds(tester);

      await swipe(tester, monday, -300);
      final tuesdaySlots = _visibleSlotIds(tester);
      expect(tuesdaySlots, isNot(mondaySlots));
      expect(
        tuesdaySlots.every(
          (id) =>
              appState.assignments.firstWhere((a) => a.id == id).weekday == 2,
        ),
        isTrue,
      );

      await swipe(tester, monday, 300);
      expect(_visibleSlotIds(tester), mondaySlots);

      await swipe(tester, monday, 300);
      expect(_visibleSlotIds(tester), mondaySlots);
    });
  });

  group('plan grid on a touch screen', () {
    final touch = TargetPlatformVariant.only(TargetPlatform.iOS);

    Future<void> pump(WidgetTester tester) =>
        pumpAt(tester, const Size(1200, 900), const SchedulePage());

    // Story: bedienbare-oberflaeche: Dienstplan auf dem Tablet scrollen
    testWidgets('a swipe over a slot scrolls the plan', (tester) async {
      await pump(tester);
      final planned = appState.assignments.first;
      final where = (planned.employeeId, planned.weekday, planned.start);
      final slot = find.byKey(ValueKey('slot-${planned.id}'));
      final scrollable = find.byType(Scrollable).first;
      final before = tester.state<ScrollableState>(scrollable).position.pixels;

      final gesture = await tester.startGesture(tester.getCenter(slot));
      for (var i = 0; i < 10; i++) {
        await gesture.moveBy(const Offset(0, -15));
        await tester.pump();
      }
      await gesture.up();
      await tester.pumpAndSettle();

      expect(
        tester.state<ScrollableState>(scrollable).position.pixels,
        greaterThan(before),
      );
      expect(find.text('Termin verschoben.'), findsNothing);
      final after = appState.assignments.firstWhere((a) => a.id == planned.id);
      expect((after.employeeId, after.weekday, after.start), where);
    }, variant: touch);

    testWidgets('long-pressing a slot drags it to another day', (tester) async {
      await pump(tester);
      final first = appState.employees.first.id;
      final mine = appState.assignments.where((a) => a.employeeId == first);
      final slot = mine.first;
      final target = mine.firstWhere((a) => a.weekday != slot.weekday);
      final from = find.byKey(ValueKey('slot-${slot.id}'));
      final to = find.byKey(ValueKey('slot-${target.id}'));

      final gesture = await tester.startGesture(tester.getCenter(from));
      await tester.pump(kLongPressTimeout + const Duration(milliseconds: 50));
      await gesture.moveTo(tester.getCenter(to));
      await gesture.up();
      await tester.pumpAndSettle();

      final moved = appState.assignments.firstWhere((a) => a.id == slot.id);
      expect(moved.weekday, target.weekday);
      expect(find.text('Termin verschoben.'), findsOneWidget);
    }, variant: touch);
  });
}

Set<String> _visibleSlotIds(WidgetTester tester) => find
    .byWidgetPredicate(
      (w) =>
          w.key is ValueKey<String> &&
          (w.key! as ValueKey<String>).value.startsWith('slot-'),
    )
    .evaluate()
    .map((e) => (e.widget.key! as ValueKey<String>).value.substring(5))
    .toSet();
