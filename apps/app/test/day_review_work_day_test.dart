import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:material_ui/material_ui.dart';
import 'package:nahbar/widgets.dart';

import 'support/day_review_backend.dart';

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  /// A day in the past: a correction may not reach into the future.
  Backend petrasWorkDay({
    bool backfilled = false,
    String role = 'teamleitung',
  }) => Backend(
    items: [],
    role: role,
    workDays: [
      {
        ...workDay(petra, '08:00', '16:00'),
        'startedAt': DateTime(2026, 1, 12, 8, 0, 23).toIso8601String(),
        'endedAt': DateTime(2026, 1, 12, 16).toIso8601String(),
        'backfilled': backfilled,
      },
    ],
  );

  final correct = find.widgetWithText(TextButton, 'Korrigieren');
  final save = find.widgetWithText(FilledButton, 'Speichern');
  bool canSave(WidgetTester tester) =>
      tester.widget<FilledButton>(save).onPressed != null;
  void setTime(WidgetTester tester, String label, int hour, int minute) =>
      tester
          .widgetList<TimeField>(find.byType(TimeField))
          .firstWhere((f) => f.label == label)
          .onChanged!(TimeOfDay(hour: hour, minute: minute));

  for (final width in [320.0, 1280.0]) {
    // Story: arbeitszeit: Arbeitszeit in der App korrigieren
    testWidgets('Nicole corrects the start with a reason at '
        '${width.toInt()} px', (tester) async {
      final backend = petrasWorkDay();
      await openDayReview(
        tester,
        backend,
        '/day-review?date=2026-01-12',
        width: width,
      );
      expect(find.text('08:00–16:00 (Zuhause)'), findsOne);
      expect(find.text('korrigiert'), findsNothing);

      await tester.tap(correct);
      await tester.pumpAndSettle();
      setTime(tester, 'Start', 7, 30);
      await tester.pumpAndSettle();
      expect(canSave(tester), isFalse, reason: 'the reason is mandatory');
      await tester.enterText(
        find.byKey(const Key('work-day-reason')),
        'Start vergessen, tatsächlich 07:30',
      );
      await tester.pumpAndSettle();
      expect(tester.takeException(), isNull);
      await tester.tap(save);
      await tester.pumpAndSettle();

      final put = backend.requests.singleWhere((r) => r.method == 'PUT');
      expect(put.path, '/work-days/wd-$petra');
      expect(put.data, {
        'startedAt': DateTime(2026, 1, 12, 7, 30).toUtc().toIso8601String(),
        'reason': 'Start vergessen, tatsächlich 07:30',
      }, reason: 'only what Nicole changed goes to the server');
      expect(find.text('07:30–16:00 (Zuhause)'), findsOne);
      expect(find.text('korrigiert'), findsOne);
      expect(tester.takeException(), isNull);
    });
  }

  testWidgets('an end before the start cannot be saved', (tester) async {
    await openDayReview(tester, petrasWorkDay(), '/day-review?date=2026-01-12');
    await tester.tap(correct);
    await tester.pumpAndSettle();
    await tester.enterText(find.byKey(const Key('work-day-reason')), 'Grund');
    setTime(tester, 'Ende', 7, 0);
    await tester.pumpAndSettle();

    expect(find.text('Das Ende muss nach dem Start liegen.'), findsOne);
    expect(canSave(tester), isFalse);
  });

  testWidgets('the timeline view offers the correction and marks a '
      'backfilled start', (tester) async {
    await openDayReview(
      tester,
      petrasWorkDay(backfilled: true),
      '/day-review?date=2026-01-12&view=zeitstrahl',
    );
    expect(find.text('nachgetragen'), findsOne);
    expect(correct, findsOne);
  });
}
