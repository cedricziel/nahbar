import 'story.dart';

// The bell of the field app and of the office counts unread notices and opens
// the visit of a tapped one; test/notices_test.dart checks it. The browser
// story stays pending until it runs somewhere: the UI story job in CI is off.
void main() {
  setUpStories();

  // Story: hinweise: Glocke zeigt ungelesene Hinweise
  pending(
    'Glocke zeigt ungelesene Hinweise',
    'UI-Story läuft nirgends; Glocke im Widget-Test geprüft',
  );
}
