import 'package:flutter_test/flutter_test.dart';

/// Scrolls [target] into view when it sits in a table that scrolls inside a
/// page that scrolls. One call moves the table's own list; the page only
/// follows after the next frame, so it takes a second call.
Future<void> reveal(WidgetTester tester, Finder target) async {
  for (var i = 0; i < 2; i++) {
    await tester.ensureVisible(target);
    await tester.pump();
  }
}
