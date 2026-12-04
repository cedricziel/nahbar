import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/utilization_model.dart';

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  group('utilizationStatus', () {
    test('60 percent is under-utilized, 105 percent over-utilized', () {
      expect(utilizationStatus(60, 100), 'unterausgelastet');
      expect(utilizationStatus(105, 100), 'ueberausgelastet');
    });

    test('the thresholds themselves are on target', () {
      expect(utilizationStatus(70, 100), 'ok');
      expect(utilizationStatus(100, 100), 'ok');
    });

    test('no target is informational', () {
      expect(utilizationStatus(10, 0), 'informativ');
    });
  });

  test('demo utilization honors team and employment type filters', () {
    final state = AppState();
    final month = DateTime(2027, 2);
    final all = demoUtilization(
      state.employees,
      UtilizationQuery(month: month),
    );
    final team = all.teams.first;
    final one = demoUtilization(
      state.employees,
      UtilizationQuery(month: month, team: team),
    );
    expect(one.rows, isNotEmpty);
    expect(one.rows.length, lessThan(all.rows.length));
    expect(one.rows.every((r) => r.team == team), isTrue);
    expect(
      demoUtilization(
        state.employees,
        UtilizationQuery(month: month, employmentType: 'nope'),
      ).rows,
      isEmpty,
    );
  });
}
