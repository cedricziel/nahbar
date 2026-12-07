import 'dart:async';

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/screens/field.dart';
import 'package:nahbar/theme.dart';

import 'story.dart';

void main() {
  setUpStories();

  // Story: feldapp: Einsatz im Funkloch
  pending(
    'Einsatz im Funkloch',
    'Netzabbruch lässt sich im Headless-Chrome-Lauf noch nicht simulieren',
  );

  // Story: feldapp: Kommentar in der App abfragen
  testWidgets('Kommentar in der App abfragen', (tester) async {
    tester.view.physicalSize = const Size(360, 2400);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    await signIn(tester, 'feld@matthias.de');
    // A planned visit that is longer than the deviation limit, so stopping it
    // right after the start is off the plan by more than 30 minutes.
    bool startable(Visit visit) =>
        visit.status == 'planned' &&
        visit.end.difference(visit.start) > const Duration(minutes: 35);
    await pumpUntil(
      tester,
      () => appState.visits.any(startable),
      'a planned visit of the field employee',
    );
    final visit = appState.visits.firstWhere(startable);
    unawaited(appState.startVisit(visit.id));
    await pumpUntil(tester, () => appState.pendingSync == 0, 'the check-in');

    // Mount the detail without a day plan behind it. The initial attachment
    // load otherwise notifies the mounted plan during the detail's build.
    await tester.pumpWidget(
      MaterialApp(
        theme: buildNahbarTheme(),
        home: VisitDetailPage(visitId: visit.id),
      ),
    );
    await pumpUntilFound(tester, find.text('Einsatz abschließen'));
    await tester.ensureVisible(find.text('Einsatz abschließen'));
    await tester.tap(find.text('Einsatz abschließen'));
    await pumpUntilFound(tester, find.text('Kommentar zur Abweichung'));

    expect(find.textContaining('Minuten kürzer als geplant'), findsOneWidget);
    final end = find.widgetWithText(FilledButton, 'Einsatz beenden');
    expect(tester.widget<FilledButton>(end).onPressed, isNull);
    await tester.enterText(
      find.widgetWithText(TextField, 'Kommentar zur Abweichung'),
      'Frau Meier war nicht zu Hause',
    );
    await tester.pump();
    expect(tester.widget<FilledButton>(end).onPressed, isNotNull);
    await tester.tap(find.text('Abbrechen'));
    await pumpUntil(
      tester,
      () => find.text('Kommentar zur Abweichung').evaluate().isEmpty,
      'den geschlossenen Kommentardialog',
    );
  });
}
