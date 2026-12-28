import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:go_router/go_router.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/screens/field.dart';
import 'package:nahbar/theme.dart';

import 'story.dart';

void main() {
  setUpStories();

  // Story: hinweise: Glocke zeigt ungelesene Hinweise
  testWidgets('Glocke zeigt ungelesene Hinweise', (tester) async {
    final field = await storyApi('feld@matthias.de');
    final office = await storyApi('demo@matthias.de');
    final employeeId = (await field.me()).employeeId!;
    final monday = AppState.currentMonday();
    final nextMonday = DateTime(monday.year, monday.month, monday.day + 7);
    final sunday = DateTime(monday.year, monday.month, monday.day + 13);
    final visits = await field.visitsBetween(nextMonday, sunday);
    final unreadBefore = (await field.notices()).where((n) => !n.read).length;
    final planned = visits.where((v) => v.status == 'planned').take(2).toList();
    expect(planned, hasLength(2));
    for (final visit in planned) {
      const shift = Duration(minutes: 15);
      await office.rescheduleVisit(
        visit.id,
        date: visit.start,
        start: timeDe(visit.start.add(shift)),
        end: timeDe(visit.end.add(shift)),
        employeeId: employeeId,
      );
    }
    final visitId = planned.first.id;
    final notice = (await field.notices()).firstWhere(
      (n) => !n.read && n.visitId == visitId,
    );

    await signIn(tester, 'feld@matthias.de');
    // VisitDetailPage loads attachments during build. Check the bell's
    // destination without mounting the detail page over the day plan.
    final router = GoRouter(
      initialLocation: '/field',
      overridePlatformDefaultLocation: true,
      routes: [
        GoRoute(path: '/field', builder: (_, _) => const FieldShell()),
        GoRoute(
          path: '/visits/:id',
          builder: (_, state) =>
              Scaffold(body: Text('Einsatz ${state.pathParameters['id']}')),
        ),
      ],
    );
    addTearDown(router.dispose);
    await tester.pumpWidget(
      MaterialApp.router(theme: buildNahbarTheme(), routerConfig: router),
    );
    final bell = find.byTooltip('Benachrichtigungen');
    Finder count(int n) => find.descendant(of: bell, matching: find.text('$n'));
    await pumpUntilFound(tester, count(unreadBefore + 2));
    await tester.tap(bell);
    final item = find.widgetWithText(PopupMenuItem<String>, notice.text);
    await pumpUntilFound(tester, item);
    await tester.tap(item);
    await pumpUntilFound(tester, find.text('Einsatz $visitId'));

    router.pop();
    await pumpUntilFound(tester, count(unreadBefore + 1));
  });
}
