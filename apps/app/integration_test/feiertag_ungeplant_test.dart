import 'package:integration_test/integration_test.dart';

import 'story.dart';

const _why = 'change feiertag-ungeplanter-einsatz is specified, not built';

void main() {
  IntegrationTestWidgetsFlutterBinding.ensureInitialized();

  // Story: planungsrhythmus: Ungeplanter Einsatz im Dienstplan
  pending('Ungeplanter Einsatz im Dienstplan', _why);
}
