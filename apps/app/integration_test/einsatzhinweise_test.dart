import 'package:flutter_test/flutter_test.dart';
import 'package:integration_test/integration_test.dart';

import '../test/support/visit_hints.dart';

void main() {
  IntegrationTestWidgetsFlutterBinding.ensureInitialized();
  setUpVisitHints();

  // Story: einsatzhinweise: Kundenhinweis vor dem Start in der App
  testWidgets(
    'Kundenhinweis vor dem Start in der App',
    showsCareHintBeforeStart,
  );

  // Story: einsatzhinweise: Hinweis in der Wochenübersicht
  testWidgets('Hinweis in der Wochenübersicht', showsTeamHintInDayAndWeek);
}
