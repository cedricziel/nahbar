import 'package:flutter_test/flutter_test.dart';
import 'package:nahbar_widgetbook/fixtures.dart';

void main() {
  test('the fixed day is Monday, 7 December 2026', () {
    expect(stichtag, DateTime(2026, 12, 7));
    expect(stichtag.weekday, DateTime.monday);
  });

  test('every person a fixture shows comes from the demo data', () {
    expect(fixturePersonNames, isNotEmpty);
    expect(demoPersonNames, containsAll(fixturePersonNames));
    expect(fixturePersonNames, contains('Anna Berger'));
  });
}
