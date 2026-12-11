import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/main.dart';

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  testWidgets('login screen renders', (tester) async {
    await tester.pumpWidget(const NahbarApp());
    expect(find.text('Willkommen zurück'), findsOneWidget);
    expect(find.text('Anmelden'), findsOneWidget);
  });
}
