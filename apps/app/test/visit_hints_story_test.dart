import 'package:flutter/foundation.dart';
import 'package:flutter_test/flutter_test.dart';

import '../integration_test/support/visit_hints.dart';

void main() {
  setUpVisitHints();

  testWidgets('Kundenhinweis vor dem Start', showsCareHintBeforeStart);
  testWidgets('Einsatzhinweis in Woche und Tag', showsTeamHintInDayAndWeek);
  testWidgets(
    'Kontakte im Einsatzdetail',
    showsVisitContacts,
    variant: clipboardPlatform,
  );
  testWidgets(
    'Anruf mit unterdrückter Nummer',
    handsSuppressedNumberToDialer,
    variant: mobilePlatforms,
    skip: kIsWeb,
  );
  testWidgets(
    'Telefonnummer kopieren',
    copiesNumberWhenDialingUnavailable,
    variant: clipboardPlatform,
  );
}
