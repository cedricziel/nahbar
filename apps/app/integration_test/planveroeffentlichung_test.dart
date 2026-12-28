import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/models.dart';

import 'story.dart';

void main() {
  setUpStories();

  DateTime dayInWeek(int week, int day) {
    final monday = AppState.currentMonday();
    return DateTime(monday.year, monday.month, monday.day + 7 * week + day);
  }

  Future<void> openNextWeek(WidgetTester tester) async {
    await signIn(tester, 'feld@matthias.de');
    final weekTab = find.text('Woche');
    await pumpUntilFound(tester, weekTab);
    await tester.tap(weekTab);
    final next = find.byTooltip('Nächste Woche');
    await pumpUntilFound(tester, next);
    await tester.tap(next);
    await pumpUntilFound(tester, find.text('Nächste Woche'));
  }

  // Story: planveroeffentlichung: Verbindlicher Plan erkennbar
  testWidgets('Verbindlicher Plan erkennbar', (tester) async {
    final api = await storyApi('feld@matthias.de');
    final visits = await api.visitsBetween(dayInWeek(1, 0), dayInWeek(1, 6));
    final published = visits.map((v) => v.publishedAt).nonNulls.toList()
      ..sort();
    final at = published.last;

    await openNextWeek(tester);
    await pumpUntilFound(
      tester,
      find.text(
        'Verbindlicher Plan, veröffentlicht am ${weekdayDe(at)}, ${timeDe(at)} Uhr',
      ),
    );
  });

  // Story: planveroeffentlichung: Plan noch nicht veröffentlicht
  testWidgets('Plan noch nicht veröffentlicht', (tester) async {
    final api = await storyApi('demo@matthias.de');
    final visits = await api.visitsBetween(dayInWeek(2, 0), dayInWeek(2, 6));
    expect(visits, isNotEmpty);
    expect(visits.map((visit) => visit.publishState), everyElement('draft'));

    await openNextWeek(tester);
    await tester.tap(find.byTooltip('Nächste Woche'));
    await pumpUntilFound(tester, find.text('Plan noch nicht veröffentlicht'));
    expect(find.textContaining('Verbindlicher Plan'), findsNothing);
  });

  // Story: planveroeffentlichung: Einsatzkarte zeigt alle Angaben
  testWidgets('Einsatzkarte zeigt alle Angaben', (tester) async {
    final api = await storyApi('feld@matthias.de');
    final visits = await api.visitsBetween(dayInWeek(1, 0), dayInWeek(1, 6));
    final visit = visits.first;
    expect(visit.address, isNotEmpty);

    await openNextWeek(tester);
    // The client may have further visits that week; the earliest comes first.
    final row = find.widgetWithText(InkWell, visit.clientName).first;
    await pumpUntilFound(tester, row);
    Finder onCard(String label) =>
        find.descendant(of: row, matching: find.text(label));
    expect(find.text(weekdayDe(visit.start)), findsOneWidget);
    expect(
      onCard('${timeDe(visit.start)} – ${timeDe(visit.end)}'),
      findsOneWidget,
    );
    expect(onCard('${visit.minutes} Min.'), findsOneWidget);
    expect(onCard(visit.address), findsOneWidget);
  });
}
