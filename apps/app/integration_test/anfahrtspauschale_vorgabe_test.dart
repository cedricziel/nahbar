import 'package:integration_test/integration_test.dart';

import 'story.dart';

const _why = 'change anfahrtspauschale-vorgabe is specified, not built';

void main() {
  IntegrationTestWidgetsFlutterBinding.ensureInitialized();

  // Story: anfahrtspauschale: Dialog schlägt 5,00 € vor
  pending('Dialog schlägt 5,00 € vor', _why);

  // Story: anfahrtspauschale: Eigener Preis bleibt
  pending('Eigener Preis bleibt', _why);
}
