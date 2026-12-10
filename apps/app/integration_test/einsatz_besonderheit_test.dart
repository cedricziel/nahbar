import 'package:integration_test/integration_test.dart';

import 'story.dart';

const _why = 'change einsatz-besonderheit is specified, not built';

void main() {
  IntegrationTestWidgetsFlutterBinding.ensureInitialized();

  // Story: einsatz-besonderheit: Arztfahrt ohne Netz
  pending('Arztfahrt ohne Netz', _why);

  // Story: einsatz-besonderheit: Reihenfolge der Besonderheiten am Einsatz
  pending('Reihenfolge der Besonderheiten am Einsatz', _why);

  // Story: einsatz-besonderheit: Schnellwahl Arztfahrt
  pending('Schnellwahl Arztfahrt', _why);

  // Story: einsatz-besonderheit: Nur Einsätze mit Besonderheit
  pending('Nur Einsätze mit Besonderheit', _why);

  // Story: einsatz-besonderheit: Markierung im Zeitstrahl
  pending('Markierung im Zeitstrahl', _why);

  // Story: einsatz-besonderheit: Besonderheiten des Kunden in der Kundenmaske
  pending('Besonderheiten des Kunden in der Kundenmaske', _why);

  // Story: einsatz-besonderheit: Besonderheit im Dienstplan bearbeiten
  pending('Besonderheit im Dienstplan bearbeiten', _why);

  // Story: tagespruefung-zeitstrahl: Spalte Besonderheit
  pending('Spalte Besonderheit', _why);
}
