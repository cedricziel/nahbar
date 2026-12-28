import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:integration_test/integration_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/main.dart';
import 'package:nahbar/router.dart';

/// Password of the demo logins that `cmd/seed` creates with SEED_DEMO=true.
const _password = String.fromEnvironment(
  'STORY_PASSWORD',
  defaultValue: 'demo1234',
);

/// Prepares a file of UI stories, which run against a live, demo-seeded API
/// given by `--dart-define=API_URL=…`.
void setUpStories() {
  IntegrationTestWidgetsFlutterBinding.ensureInitialized();
  setUpAll(() => initializeDateFormatting('de_DE'));
  tearDown(() async {
    await appState.signOut();
    appRouter.go('/login');
  });
}

Future<ApiClient> storyApi(String email) async {
  final api = ApiClient();
  api.token = await api.login(email, _password);
  return api;
}

/// Starts the app and signs in through the login screen.
Future<void> signIn(WidgetTester tester, String email) async {
  await tester.pumpWidget(const NahbarApp());
  appRouter.go('/login');
  await pumpUntilFound(tester, find.text('Anmelden'));
  await tester.enterText(find.byType(TextField).at(0), email);
  await tester.enterText(find.byType(TextField).at(1), _password);
  await tester.tap(find.text('Anmelden'));
  await pumpUntil(tester, () => appState.connected, 'sign-in as $email');
}

/// Pumps frames until [finder] matches, since requests to the live API
/// finish in real time and spinners keep `pumpAndSettle` from returning.
Future<void> pumpUntilFound(WidgetTester tester, Finder finder) => pumpUntil(
  tester,
  () => finder.evaluate().isNotEmpty,
  finder.describeMatch(Plurality.one),
);

Future<void> pumpUntil(
  WidgetTester tester,
  bool Function() done,
  String what, {
  Duration timeout = const Duration(seconds: 15),
}) async {
  final end = DateTime.now().add(timeout);
  while (!done()) {
    if (DateTime.now().isAfter(end)) fail('timed out waiting for $what');
    await tester.pump(const Duration(milliseconds: 100));
  }
  await tester.pump();
}

/// Registers a skipped UI story whose scenario is specified but not built
/// yet. `make score` counts the scenario as open until the test is written.
void pending(String description, String why) =>
    testWidgets('$description (pending: $why)', (_) async {}, skip: true);
