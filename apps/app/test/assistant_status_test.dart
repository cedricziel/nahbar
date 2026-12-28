import 'package:dio/dio.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/screens/assistant.dart';
import 'package:nahbar/theme.dart';

import 'support/fake_api.dart';
import 'support/me.dart';

/// A signed-in office user whose API answers capabilities with [capabilities]
/// or fails them when it is null.
AppState _live(Map<String, Object?>? capabilities) {
  final dio = Dio();
  dio.interceptors.add(
    InterceptorsWrapper(
      onRequest: (request, handler) {
        final key = '${request.method} ${request.path}';
        if (key == 'GET /assistant/capabilities' && capabilities == null) {
          handler.reject(
            DioException(
              requestOptions: request,
              response: Response(
                requestOptions: request,
                statusCode: 500,
                data: {'error': 'boom'},
              ),
            ),
            true,
          );
          return;
        }
        final data = switch (key) {
          'POST /auth/login' => {'token': 'token'},
          'GET /me' => {
            'id': 'user',
            'name': 'Sabine Weber',
            'email': 'office@matthias.de',
            ...meAccess('office'),
            'tenantId': 'tenant',
            'tenantName': 'Testbetrieb',
            'team': 'Team A',
          },
          'GET /schedule' => {'assignments': []},
          'GET /assistant/capabilities' => capabilities,
          _ => {'items': []},
        };
        handler.resolve(Response(requestOptions: request, data: data));
      },
    ),
  );
  return AppState(
    api: ApiClient(dio: dio, baseUrl: 'http://localhost:8080/api/v1'),
  );
}

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  Future<void> pump(WidgetTester tester, Widget child) async {
    tester.view.physicalSize = const Size(320, 640);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    await tester.pumpWidget(
      MaterialApp(
        theme: buildNahbarTheme(),
        home: Scaffold(body: child),
      ),
    );
  }

  test('capabilities come from the assistant endpoint', () async {
    final api = FakeApi(
      (_) => {
        'mode': 'rules',
        'tools': [
          {'name': 'whoami', 'description': 'Wer bin ich'},
          {'name': 'list_today_visits', 'description': 'Heute'},
        ],
      },
    );
    final caps = await api.state().assistantCapabilities();
    expect(api.calls, ['GET /api/v1/assistant/capabilities']);
    expect(caps.llm, isFalse);
    expect(caps.tools, ['whoami', 'list_today_visits']);
  });

  testWidgets('rule mode explains that no language model is configured', (
    tester,
  ) async {
    await pump(
      tester,
      const AssistantStatusNotice(
        capabilities: AssistantCapabilities(llm: false, tools: ['whoami']),
      ),
    );
    expect(
      find.textContaining('Kein Sprachmodell eingerichtet'),
      findsOneWidget,
    );
    expect(tester.takeException(), isNull);
  });

  testWidgets('llm mode shows no notice', (tester) async {
    await pump(
      tester,
      const AssistantStatusNotice(
        capabilities: AssistantCapabilities(llm: true, tools: ['whoami']),
      ),
    );
    expect(find.textContaining('Sprachmodell'), findsNothing);
  });

  testWidgets('a failed status request offers a retry', (tester) async {
    var retries = 0;
    await pump(
      tester,
      AssistantStatusNotice(
        error: ApiError.fromDio(
          DioException(requestOptions: RequestOptions(path: '/x')),
        ),
        onRetry: () => retries++,
      ),
    );
    expect(
      find.textContaining('Status des Assistenten konnte nicht geladen'),
      findsOneWidget,
    );
    await tester.tap(find.text('Erneut versuchen'));
    expect(retries, 1);
    expect(tester.takeException(), isNull);
  });

  Future<void> openPage(WidgetTester tester, Map<String, Object?>? caps) async {
    final previous = appState;
    appState = _live(caps);
    addTearDown(() {
      appState.dispose();
      appState = previous;
    });
    await tester.runAsync(() => appState.connect('office@matthias.de', 'pw'));
    expect(appState.connected, isTrue);
    await pump(tester, const AssistantPage());
    for (var i = 0; i < 5; i++) {
      await tester.pump(const Duration(milliseconds: 20));
    }
  }

  testWidgets('the live page says when no language model is configured', (
    tester,
  ) async {
    await openPage(tester, {
      'mode': 'rules',
      'tools': [
        {'name': 'whoami', 'description': ''},
      ],
    });
    expect(
      find.textContaining('Kein Sprachmodell eingerichtet'),
      findsOneWidget,
    );
    expect(find.textContaining('1 von'), findsOneWidget);
    expect(tester.takeException(), isNull);
  });

  testWidgets('the live page offers a retry when the status request fails', (
    tester,
  ) async {
    await openPage(tester, null);
    expect(find.text('Erneut versuchen'), findsOneWidget);
    expect(tester.takeException(), isNull);
  });
}
