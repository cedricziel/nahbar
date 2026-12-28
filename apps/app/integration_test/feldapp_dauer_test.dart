import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/router.dart';

import 'story.dart';

/// Journey of the deploy milestone of einsatzdauer-in-der-feld-app (task 2.1):
/// Petra signs in, sees start, end and planned duration of a published visit
/// in "Heute" and the same values in the visit detail. It carries no "Story:"
/// tag; the scenarios are tagged on test/field_duration_test.dart.
void main() {
  setUpStories();

  testWidgets('Petra sieht Beginn, Ende und Dauer ihres Einsatzes', (
    tester,
  ) async {
    tester.view.physicalSize = const Size(360, 2400);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    await signIn(tester, 'field@nahbar-essen.de');

    final visit = appState.visits.firstWhere(
      (v) => v.publishState == 'published' && v.status == 'planned',
    );
    final window = '${timeDe(visit.start)} – ${timeDe(visit.end)}';
    final duration = minutesDe(visit.minutes);

    if (DateUtils.isSameDay(visit.start, DateTime.now())) {
      await pumpUntilFound(tester, find.textContaining('$window · $duration'));
    }

    appRouter.push<void>('/visits/${visit.id}');
    await pumpUntilFound(tester, find.text('Zeitfenster'));
    expect(find.textContaining('$window · $duration'), findsOneWidget);
  });
}
