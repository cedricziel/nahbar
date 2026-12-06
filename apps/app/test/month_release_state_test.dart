import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/app_state.dart';

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));
  setUp(() => appState.openDemo());

  test('the demo lists unreviewed visits and refuses the release', () async {
    final first = appState.visits.first.start;
    final month = DateTime(first.year, first.month);

    final overview = await appState.monthOverview(month);

    expect(overview.visitCount, greaterThan(0));
    expect(overview.openVisits, isNotEmpty);
    expect(overview.releasable, isFalse);
    await expectLater(
      appState.releaseMonth(month),
      throwsA(isA<ApiError>().having((e) => e.reason, 'reason', 'month_open')),
    );
  });

  test('a month without visits has nothing to release', () async {
    final overview = await appState.monthOverview(DateTime(2001));

    expect(overview.visitCount, 0);
    expect(overview.releasable, isFalse);
  });
}
