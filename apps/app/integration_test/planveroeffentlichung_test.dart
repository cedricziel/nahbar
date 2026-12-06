import 'story.dart';

// The field app shows all three; test/field_week_test.dart checks them. The
// browser stories stay pending until they run somewhere: the UI story job in
// CI is switched off.
void main() {
  setUpStories();

  // Story: planveroeffentlichung: Verbindlicher Plan erkennbar
  pending(
    'Verbindlicher Plan erkennbar',
    'UI-Story läuft nirgends; Label im Widget-Test geprüft',
  );

  // Story: planveroeffentlichung: Plan noch nicht veröffentlicht
  pending(
    'Plan noch nicht veröffentlicht',
    'UI-Story läuft nirgends; Leerzustand im Widget-Test geprüft',
  );

  // Story: planveroeffentlichung: Einsatzkarte zeigt alle Angaben
  pending(
    'Einsatzkarte zeigt alle Angaben',
    'UI-Story läuft nirgends; Dauer und Adresse im Widget-Test geprüft',
  );
}
