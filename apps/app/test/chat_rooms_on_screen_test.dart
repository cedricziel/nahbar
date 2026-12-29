import 'package:flutter_test/flutter_test.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/router.dart';
import 'package:nahbar/theme.dart';
import 'package:material_ui/material_ui.dart';
import 'package:shared_preferences/shared_preferences.dart';

import 'support/chat.dart';
import 'support/chat_field_backend.dart';

void main() {
  late AppState original;
  late FieldChatBackend backend;
  setUpAll(initChatTests);
  setUp(() {
    SharedPreferences.setMockInitialValues({});
    original = appState;
  });
  tearDown(() {
    appState.dispose();
    appState = original;
  });

  /// The room list requests of three counter refreshes on [route].
  Future<int> listRequests(
    WidgetTester tester,
    String route, {
    required String role,
    Size size = const Size(390, 844),
    String? then,
  }) async {
    backend = FieldChatBackend(role: role);
    appState = (await tester.runAsync(backend.signIn))!;
    tester.view.physicalSize = size;
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    final router = createRouter(route);
    addTearDown(router.dispose);
    await tester.pumpWidget(
      MaterialApp.router(
        theme: buildNahbarTheme(Brightness.light),
        routerConfig: router,
      ),
    );
    await tester.pumpAndSettle();
    if (then != null) {
      router.go(then);
      await tester.pumpAndSettle();
    }
    backend.api.calls.clear();
    for (var i = 0; i < 3; i++) {
      await tester.pump(const Duration(seconds: 60));
      await tester.pumpAndSettle();
    }
    final count = backend.api.calls
        .where((call) => call == 'GET /api/v1/chat/rooms')
        .length;
    await tester.pumpWidget(const SizedBox());
    await tester.pumpAndSettle();
    appState.openDemo();
    return count;
  }

  testWidgets('the field list stays current while it is on screen', (
    tester,
  ) async {
    expect(await listRequests(tester, '/field/chat', role: 'field'), 3);
  });

  testWidgets('a field room over the list asks for no list', (tester) async {
    expect(
      await listRequests(
        tester,
        '/field/chat',
        role: 'field',
        then: '/field/chat/general',
      ),
      0,
    );
  });

  testWidgets('the wide office page shows the list beside the room', (
    tester,
  ) async {
    expect(
      await listRequests(
        tester,
        '/chat/general',
        role: 'pdl',
        size: const Size(1280, 900),
      ),
      3,
    );
  });

  testWidgets('the narrow office room asks for no list', (tester) async {
    expect(await listRequests(tester, '/chat/general', role: 'pdl'), 0);
  });
}
