import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/models.dart';

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  test('names the year once and the month once where it can', () {
    expect(
      dateRangeDe(DateTime(2026, 11, 1), DateTime(2026, 11, 30)),
      '01.–30.11.2026',
    );
    expect(
      dateRangeDe(DateTime(2026, 11, 30), DateTime(2026, 12, 6)),
      '30.11.–06.12.2026',
    );
    expect(
      dateRangeDe(DateTime(2026, 12, 30), DateTime(2027, 1, 5)),
      '30.12.2026 – 05.01.2027',
    );
  });

  test('a single day is the plain date', () {
    expect(
      dateRangeDe(DateTime(2026, 11, 17), DateTime(2026, 11, 17)),
      '17.11.2026',
    );
  });
}
