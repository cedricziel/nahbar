import 'package:flutter_test/flutter_test.dart';
import 'package:nahbar/main.dart';

void main() {
  testWidgets('login screen renders', (tester) async {
    await tester.pumpWidget(const NahbarApp());
    expect(find.text('Willkommen zurück'), findsOneWidget);
    expect(find.text('Anmelden'), findsOneWidget);
  });
}
