import 'package:flutter/gestures.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/day_timeline.dart';
import 'package:nahbar/screens/day_review.dart';
import 'package:nahbar/theme.dart';

import 'support/day_review_backend.dart';

/// The fixtures of the spec lie in January 2027; a correction needs a day that
/// is over.
Map<String, dynamic> _past(Map<String, dynamic> json) => {
  for (final MapEntry(:key, :value) in json.entries)
    key: value is String
        ? value.replaceFirst('2027-01-12', '2026-01-12')
        : value,
};

Backend _day({
  String role = 'teamleitung',
  Map<String, dynamic>? refusal,
  String actual = '09:05-10:10',
}) => Backend(
  role: role,
  refusal: refusal,
  items: [
    _past(visit('v1', petra, 'Frau Meier', '09:00-10:00', actual: actual)),
  ],
  workDays: [_past(workDay(petra, '08:40', '13:30'))],
);

const _path = '/day-review?date=2026-01-12&view=zeitstrahl';

Finder _key(String name) => find.byKey(Key(name));
final _bar = _key('bar-actual-v1');

double _hour(WidgetTester tester) =>
    tester.getTopLeft(_key('axis-10')).dx -
    tester.getTopLeft(_key('axis-9')).dx;

/// Drags from [from] by [minutes] on the axis and leaves the pointer down.
Future<TestGesture> _grab(
  WidgetTester tester,
  Offset from,
  double minutes, {
  PointerDeviceKind kind = PointerDeviceKind.mouse,
}) async {
  final distance = minutes / 60 * _hour(tester);
  final gesture = await tester.startGesture(from, kind: kind);
  if (kind == PointerDeviceKind.touch) {
    await tester.pump(kLongPressTimeout + const Duration(milliseconds: 100));
  }
  await gesture.moveBy(Offset(distance / 2, 0));
  await gesture.moveBy(Offset(distance / 2, 0));
  await tester.pump();
  return gesture;
}

Future<void> _drag(
  WidgetTester tester,
  Offset from,
  double minutes, {
  PointerDeviceKind kind = PointerDeviceKind.mouse,
}) async {
  final gesture = await _grab(tester, from, minutes, kind: kind);
  await gesture.up();
  await tester.pumpAndSettle();
}

Offset _leftEdge(WidgetTester tester) =>
    tester.getRect(_bar).centerLeft + const Offset(2, 0);
Offset _rightEdge(WidgetTester tester) =>
    tester.getRect(_bar).centerRight - const Offset(2, 0);

Future<Map<String, dynamic>> _save(WidgetTester tester, Backend backend) async {
  await tester.enterText(find.widgetWithText(TextField, 'Grund'), 'Vergessen');
  await tester.pump();
  await tester.tap(find.text('Speichern'));
  await tester.pumpAndSettle();
  if (backend.refusal == null) expect(_dialog, findsNothing);
  final put = backend.requests.lastWhere((r) => r.method == 'PUT');
  return put.data as Map<String, dynamic>;
}

void _expectTimes(Map<String, dynamic> data, String from, String to) {
  String clock(Object? value) {
    final t = DateTime.parse(value! as String).toLocal();
    return '${t.hour.toString().padLeft(2, '0')}:${t.minute.toString().padLeft(2, '0')}';
  }

  expect(
    (clock(data['actualStart']), clock(data['actualEnd'])),
    (from, to),
    reason: '$data',
  );
}

final _dialog = find.text('Zeiten korrigieren');

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  // Story: tagespruefung-zeitstrahl: Ist-Balken verschieben
  testWidgets('dragging the bar moves start and end in steps of 5 minutes', (
    tester,
  ) async {
    final backend = _day();
    await openDayReview(tester, backend, _path);
    final left = tester.getRect(_bar).left;

    final gesture = await _grab(tester, tester.getCenter(_bar), 14);
    expect(
      find.descendant(
        of: _key('drag-times-v1'),
        matching: find.text('09:20–10:25'),
      ),
      findsOne,
    );
    expect(tester.getRect(_bar).left, greaterThan(left));
    await gesture.up();
    await tester.pumpAndSettle();

    expect(_dialog, findsOne);
    expect(backend.requests.where((r) => r.method == 'PUT'), isEmpty);
    final data = await _save(tester, backend);
    _expectTimes(data, '09:20', '10:25');
    expect(data['reason'], 'Vergessen');
  });

  // Story: tagespruefung-zeitstrahl: Rand ziehen
  testWidgets('dragging an edge changes that side only', (tester) async {
    final backend = _day();
    await openDayReview(tester, backend, _path);
    await _drag(tester, _leftEdge(tester), -20);
    _expectTimes(await _save(tester, backend), '08:45', '10:10');

    await _drag(tester, _rightEdge(tester), 30);
    _expectTimes(await _save(tester, backend), '09:05', '10:40');
  });

  // Story: tagespruefung-zeitstrahl: Ziehen nach langem Druck
  testWidgets('on touch the drag starts with a long press', (tester) async {
    final backend = _day();
    await openDayReview(tester, backend, _path);
    await _drag(
      tester,
      tester.getCenter(_bar),
      30,
      kind: PointerDeviceKind.touch,
    );
    expect(_dialog, findsOne);
    _expectTimes(await _save(tester, backend), '09:35', '10:40');
  });

  // Story: tagespruefung-zeitstrahl: Abbrechen stellt den Balken zurück
  testWidgets('cancelling puts the bar back and saves nothing', (tester) async {
    final backend = _day();
    await openDayReview(tester, backend, _path);
    final before = tester.getRect(_bar);
    await _drag(tester, tester.getCenter(_bar), 60);
    expect(tester.getRect(_bar).left, greaterThan(before.left));

    await tester.tap(find.text('Abbrechen'));
    await tester.pumpAndSettle();
    expect(tester.getRect(_bar), before);
    expect(_key('drag-times-v1'), findsNothing);
    expect(backend.requests.where((r) => r.method == 'PUT'), isEmpty);
  });

  testWidgets('a drag shorter than a step opens nothing', (tester) async {
    await openDayReview(tester, _day(), _path);
    await _drag(tester, tester.getCenter(_bar), 2);
    expect(_dialog, findsNothing);
  });

  // Story: tagespruefung-zeitstrahl: Plan und Arbeitstag bleiben stehen
  testWidgets('plan and working day bars do not move', (tester) async {
    await openDayReview(tester, _day(), _path);
    for (final name in [
      'bar-plan-v1',
      'bar-work-plan-$petra',
      'bar-work-actual-$petra-0',
    ]) {
      final before = tester.getRect(_key(name));
      final gesture = await _grab(tester, before.center, 60);
      expect(tester.getRect(_key(name)), before, reason: name);
      await gesture.up();
      await tester.pumpAndSettle();
      expect(_dialog, findsNothing, reason: name);
    }
  });

  // Story: tagespruefung-zeitstrahl: Ohne Korrekturrecht
  testWidgets('without the right to correct the bar stays put', (tester) async {
    final backend = _day(role: 'betreuungskraft');
    tester.view.physicalSize = const Size(1280, 2400);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    tester.platformDispatcher.textScaleFactorTestValue = 0.6;
    addTearDown(tester.platformDispatcher.clearAllTestValues);
    final state = backend.state();
    addTearDown(state.dispose);
    await tester.runAsync(() => state.connect('petra@matthias.de', 'pw'));
    await tester.pumpWidget(
      MaterialApp(
        theme: buildNahbarTheme(),
        home: Scaffold(
          body: DayReviewPage(
            state: state,
            initialDay: DateTime(2026, 1, 12),
            initialView: DayReviewView.timeline,
          ),
        ),
      ),
    );
    await tester.pumpAndSettle();
    final before = tester.getRect(_bar);
    final gesture = await _grab(tester, before.center, 60);
    expect(tester.getRect(_bar), before);
    await gesture.up();
    await tester.pumpAndSettle();
    expect(_dialog, findsNothing);
  });

  // Story: tagespruefung-zeitstrahl: Abgerechneter Einsatz
  testWidgets('a refused correction is shown and the bar goes back', (
    tester,
  ) async {
    const message = 'Der Einsatz ist bereits abgerechnet.';
    final backend = _day(refusal: {'message': message, 'reason': 'invoiced'});
    await openDayReview(tester, backend, _path);
    final before = tester.getRect(_bar);
    await _drag(tester, tester.getCenter(_bar), 30);
    await _save(tester, backend);
    expect(find.textContaining(message), findsOne);

    await tester.tap(find.text('Abbrechen'));
    await tester.pumpAndSettle();
    expect(tester.getRect(_bar), before);
  });

  // Story: tagespruefung-zeitstrahl: Fehlenden Check-out ziehen
  testWidgets('dragging the end of an open visit proposes its end', (
    tester,
  ) async {
    final backend = _day(actual: '09:05');
    await openDayReview(tester, backend, _path);
    await _drag(tester, _rightEdge(tester), 15);
    _expectTimes(await _save(tester, backend), '09:05', '10:15');
  });

  // Story: tagespruefung-zeitstrahl: Grenzen beim Ziehen
  testWidgets(
    'the end stays after the start, on the day and not in the future',
    (tester) async {
      (DateTime, DateTime)? dropped;
      DateTime at(int h, int m) => DateTime(2026, 1, 12, h, m);
      await tester.pumpWidget(
        MaterialApp(
          theme: buildNahbarTheme(),
          home: Scaffold(
            body: DayTimeline(
              day: DateTime(2026, 1, 12),
              now: at(11, 32),
              rows: [
                TimelineRow(
                  id: 'r',
                  title: 'Petra Beispiel',
                  actual: [
                    TimelineBar(
                      id: 'v1',
                      kind: TimelineBarKind.actual,
                      start: at(9, 0),
                      end: at(10, 0),
                      onChangeTimes: (s, e) async => dropped = (s, e),
                    ),
                  ],
                ),
              ],
            ),
          ),
        ),
      );

      await _drag(tester, _rightEdge(tester), -300);
      expect(dropped, (at(9, 0), at(9, 5)));
      await _drag(tester, _leftEdge(tester), 300);
      expect(dropped, (at(9, 55), at(10, 0)));
      await _drag(tester, _rightEdge(tester), 300);
      expect(dropped, (at(9, 0), at(11, 30)));
      await _drag(tester, tester.getCenter(_bar), 600);
      expect(dropped, (at(10, 30), at(11, 30)));
      await _drag(tester, tester.getCenter(_bar), -900);
      expect(dropped, (at(6, 0), at(7, 0)));
    },
  );

  // Story: tagespruefung-zeitstrahl: Wischen scrollt auf dem Handy
  testWidgets('at 320 px a swipe scrolls and a long press drags', (
    tester,
  ) async {
    final backend = _day();
    await openDayReview(tester, backend, _path, width: 320);
    final before = tester.getRect(_bar).left;

    // The bar's right part lies outside the card until the axis scrolls.
    await tester.dragFrom(
      tester.getRect(_bar).centerLeft + const Offset(8, 0),
      const Offset(-120, 0),
    );
    await tester.pumpAndSettle();
    expect(_dialog, findsNothing);
    final scrolled = tester.getRect(_bar).left;
    expect(scrolled, lessThan(before));

    await _drag(
      tester,
      tester.getCenter(_bar),
      30,
      kind: PointerDeviceKind.touch,
    );
    expect(_dialog, findsOne);
    _expectTimes(await _save(tester, backend), '09:35', '10:40');
    expect(tester.takeException(), isNull);
  });

  // Story: tagespruefung-zeitstrahl: Korrigieren ohne Zeiger
  testWidgets('the draggable bar says so and still opens the dialog', (
    tester,
  ) async {
    await openDayReview(tester, _day(), _path);
    expect(
      find.byWidgetPredicate(
        (w) =>
            w is Semantics &&
            (w.properties.hint ?? '').contains('Zeiten korrigieren'),
      ),
      findsOne,
    );
    await tester.tap(_bar);
    await tester.pumpAndSettle();
    await tester.tap(_key('correct-v1'));
    await tester.pumpAndSettle();
    expect(_key('correct-v1'), findsNothing);
    expect(find.widgetWithText(TextField, 'Grund'), findsOne);
  });
}
