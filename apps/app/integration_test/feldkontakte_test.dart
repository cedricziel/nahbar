import 'package:flutter/foundation.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:integration_test/integration_test.dart';

import 'support/visit_hints.dart';

void main() {
  IntegrationTestWidgetsFlutterBinding.ensureInitialized();
  setUpVisitHints();

  // Story: feldkontakte: Kontaktanzeige in der Feld-App
  testWidgets(
    'Kontaktanzeige in der Feld-App',
    showsVisitContacts,
    variant: clipboardPlatform,
  );

  // Story: feldkontakte: Anruf mit unterdrückter Nummer
  testWidgets(
    'Anruf mit unterdrückter Nummer',
    handsSuppressedNumberToDialer,
    variant: mobilePlatforms,
    skip: kIsWeb,
  );

  // Story: feldkontakte: Plattform ohne Unterdrückung
  testWidgets(
    'Telefonnummer kopieren',
    copiesNumberWhenDialingUnavailable,
    variant: clipboardPlatform,
  );
}
