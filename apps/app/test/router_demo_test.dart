import 'package:flutter_test/flutter_test.dart';
import 'package:nahbar/router.dart';

void main() {
  test('numbered demo links open the admin shortcut', () {
    expect(demoRoute('0'), '/dashboard');
    expect(demoRoute('5'), '/schedule');
    expect(demoRoute('13'), '/assistant');
  });

  test('an out-of-range number falls back to the nearest screen', () {
    expect(demoRoute('99'), adminPaths.last);
  });

  test('a path names the screen, so any admin page can be linked', () {
    expect(demoRoute('3', path: '/day-review'), '/day-review');
    expect(demoRoute('9', path: '/settings/roles'), '/settings/roles');
  });

  test('a deep link keeps its query', () {
    expect(
      demoRoute('3', path: '/day-review', query: 'date=2026-12-07'),
      '/day-review?date=2026-12-07',
    );
  });

  test('the persona shortcuts keep their fixed screen', () {
    expect(demoRoute('field', path: '/whatever'), '/field');
    expect(demoRoute('kunde', path: '/whatever'), '/betreuung');
    expect(demoRoute('client'), '/clients/c1');
    expect(demoRoute('invoice'), '/invoices/inv0');
    expect(demoRoute('visit'), '/visits/v3');
  });

  test('the field persona can link to a specific week', () {
    expect(
      demoRoute(
        'field',
        path: '/field/week',
        query: 'demo=field&date=2020-07-14',
      ),
      '/field/week?demo=field&date=2020-07-14',
    );
  });

  test('the root path falls back to the demo shortcut', () {
    expect(demoRoute('4', path: '/'), '/employees');
  });
}
