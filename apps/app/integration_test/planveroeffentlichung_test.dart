import 'story.dart';

void main() {
  setUpStories();

  // Story: planveroeffentlichung: Verbindlicher Plan erkennbar
  pending(
    'Verbindlicher Plan erkennbar',
    'Label und Veröffentlichungszeitpunkt fehlen in der Wochenübersicht',
  );

  // Story: planveroeffentlichung: Plan noch nicht veröffentlicht
  pending(
    'Plan noch nicht veröffentlicht',
    'Leerzustand "Plan noch nicht veröffentlicht" fehlt',
  );

  // Story: planveroeffentlichung: Einsatzkarte zeigt alle Angaben
  pending(
    'Einsatzkarte zeigt alle Angaben',
    'Die Einsatzkarte zeigt die Dauer nicht',
  );
}
