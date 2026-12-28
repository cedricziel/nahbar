import 'package:dio/dio.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/screens/settings.dart';
import 'package:nahbar/screens/webhooks.dart';
import 'package:nahbar/theme.dart';

import 'support/me.dart';

Map<String, dynamic> _hook({
  String id = 'w1',
  String url = 'https://erp.example.org/hooks/matthias',
  List<String> types = const ['invoice.paid', 'visit.checked_in'],
  bool active = true,
  int failures = 0,
}) => {
  'id': id,
  'url': url,
  'eventTypes': types,
  'active': active,
  'consecutiveFailures': failures,
  'createdAt': '2026-12-01T09:00:00Z',
  'updatedAt': '2026-12-01T09:00:00Z',
};

Map<String, dynamic> _delivery(
  String id,
  String status, {
  int attempts = 1,
  int? code,
  String type = 'invoice.paid',
  String error = '',
}) => {
  'id': id,
  'subscriptionId': 'w1',
  'eventType': type,
  'status': status,
  'attempts': attempts,
  'lastAttemptAt': '2026-12-02T10:00:00',
  'lastStatusCode': code,
  'lastResponse': '',
  'lastError': error,
  'createdAt': '2026-12-02T09:00:00',
};

const _catalog = {
  'items': [
    {
      'type': 'invoice.issued',
      'description': 'Eine Rechnung wurde ausgestellt.',
    },
    {
      'type': 'invoice.paid',
      'description': 'Eine Rechnung wurde als bezahlt markiert.',
    },
    {
      'type': 'visit.checked_in',
      'description': 'Ein Einsatz wurde begonnen (Check-in).',
    },
  ],
};

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  late AppState original;
  late List<String> sent;
  late String? copied;
  late List<Map<String, dynamic>> hooks;
  late List<Map<String, dynamic>> deliveries;
  late Map<String, String>? conflict;

  setUp(() {
    original = appState;
    sent = [];
    conflict = null;
    copied = null;
    hooks = [
      _hook(),
      _hook(
        id: 'w2',
        url: 'https://b.example.org/h',
        active: false,
        failures: 50,
      ),
    ];
    deliveries = [
      _delivery(
        'd1',
        'failed',
        attempts: 8,
        code: 503,
        error: 'Zeitüberschreitung',
      ),
      _delivery('d2', 'succeeded', code: 200, type: 'visit.checked_in'),
    ];
    TestDefaultBinaryMessengerBinding.instance.defaultBinaryMessenger
        .setMockMethodCallHandler(SystemChannels.platform, (call) async {
          if (call.method == 'Clipboard.setData') {
            copied = (call.arguments as Map)['text'] as String;
          }
          return null;
        });
  });
  tearDown(() => appState = original);

  AppState live({String role = 'office'}) {
    final dio = Dio();
    dio.interceptors.add(
      InterceptorsWrapper(
        onRequest: (request, handler) {
          final route = '${request.method} ${request.path}';
          if (request.method != 'GET') sent.add('$route ${request.data}');
          if (conflict case final error?
              when request.method == 'POST' && route != 'POST /auth/login') {
            return handler.reject(
              DioException(
                requestOptions: request,
                response: Response(
                  requestOptions: request,
                  statusCode: 409,
                  data: error,
                ),
                type: DioExceptionType.badResponse,
              ),
              true,
            );
          }
          final data = switch (route) {
            'POST /auth/login' => {'token': 'token'},
            'GET /me' => {
              'id': 'user',
              'name': 'Sabine Weber',
              'email': 'office@matthias.de',
              ...meAccess(role),
              'tenantId': 'tenant',
              'tenantName': 'Testbetrieb',
              'team': 'Team A',
            },
            'GET /webhooks' => {'items': hooks, 'total': hooks.length},
            'GET /webhooks/event-types' => _catalog,
            'GET /webhooks/w1' => hooks.first,
            'POST /webhooks' => {
              ..._hook(id: 'w3'),
              'secret': 'whsec_einmalig',
            },
            'PATCH /webhooks/w1' => {...hooks.first, 'active': false},
            'PATCH /webhooks/w2' => {...hooks.last, 'active': true},
            'POST /webhooks/w1/rotate-secret' => {
              ...hooks.first,
              'secret': 'whsec_rotiert',
            },
            'POST /webhooks/w1/test' => _delivery(
              'd3',
              'pending',
              type: 'webhook.test',
            ),
            'GET /webhooks/w1/deliveries' => {
              'items': deliveries,
              'total': deliveries.length,
            },
            'POST /webhooks/w1/deliveries/d1/retry' => _delivery(
              'd1',
              'pending',
              attempts: 0,
            ),
            'DELETE /webhooks/w1' => <String, dynamic>{},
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

  Future<AppState> connected(
    WidgetTester tester, {
    String role = 'office',
  }) async {
    final state = live(role: role);
    addTearDown(state.dispose);
    await tester.runAsync(() => state.connect('office@matthias.de', 'pw'));
    sent.clear();
    return state;
  }

  void resize(WidgetTester tester, double width) {
    tester.view.physicalSize = Size(width, 900);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
  }

  Future<void> pumpHome(WidgetTester tester, Widget home) async {
    await tester.pumpWidget(MaterialApp(theme: buildNahbarTheme(), home: home));
    await tester.pumpAndSettle();
  }

  Future<void> pumpCard(WidgetTester tester, AppState state) => pumpHome(
    tester,
    Scaffold(
      body: SingleChildScrollView(child: WebhooksCard(state: state)),
    ),
  );

  group('access', () {
    testWidgets('office sees the Webhooks tab in the settings', (tester) async {
      resize(tester, 1600);
      appState = await connected(tester);
      await pumpHome(tester, const Scaffold(body: SettingsPage()));

      await tester.tap(find.text('Webhooks').first);
      await tester.pumpAndSettle();

      expect(
        find.text('https://erp.example.org/hooks/matthias'),
        findsOneWidget,
      );
      expect(find.text('2 Ereignistypen · Aktiv'), findsOneWidget);
      expect(find.text('2 Ereignistypen · Pausiert'), findsOneWidget);
      expect(find.byType(Switch), findsNWidgets(2));
    });

    // Story: webhooks: Andere Rolle
    testWidgets('pdl does not see the Webhooks tab', (tester) async {
      resize(tester, 1600);
      appState = await connected(tester, role: 'pdl');
      await pumpHome(tester, const Scaffold(body: SettingsPage()));

      expect(find.text('Benutzer & Zugänge'), findsWidgets);
      expect(find.text('Webhooks'), findsNothing);
    });

    testWidgets('the demo has no Webhooks tab', (tester) async {
      resize(tester, 1600);
      appState.openDemo();
      await pumpHome(tester, const Scaffold(body: SettingsPage()));

      expect(find.text('Webhooks'), findsNothing);
    });
  });

  group('list', () {
    testWidgets('the switch pauses and resumes a subscription', (tester) async {
      final state = await connected(tester);
      await pumpCard(tester, state);

      await tester.tap(find.byType(Switch).first);
      await tester.pumpAndSettle();
      await tester.tap(find.byType(Switch).last);
      await tester.pumpAndSettle();

      expect(sent, [
        'PATCH /webhooks/w1 {active: false}',
        'PATCH /webhooks/w2 {active: true}',
      ]);
    });

    testWidgets('an empty list says so', (tester) async {
      hooks.clear();
      final state = await connected(tester);
      await pumpCard(tester, state);

      expect(find.text('Noch keine Webhooks angelegt.'), findsOneWidget);
    });
  });

  group('create', () {
    Future<AppState> openForm(WidgetTester tester) async {
      final state = await connected(tester);
      await pumpCard(tester, state);
      await tester.tap(find.text('Webhook anlegen'));
      await tester.pumpAndSettle();
      return state;
    }

    testWidgets('warns that the receiver gets personal data', (tester) async {
      await openForm(tester);

      expect(find.textContaining('Personendaten'), findsOneWidget);
      expect(find.textContaining('Auftragsverarbeiter'), findsOneWidget);
    });

    testWidgets('groups the event types by entity with descriptions', (
      tester,
    ) async {
      await openForm(tester);

      expect(find.text('Rechnung (0/2)'), findsOneWidget);
      expect(find.text('Einsatz (0/1)'), findsOneWidget);
      await tester.tap(find.text('Rechnung (0/2)'));
      await tester.pumpAndSettle();
      expect(find.text('invoice.paid'), findsOneWidget);
      expect(
        find.text('Eine Rechnung wurde als bezahlt markiert.'),
        findsOneWidget,
      );
    });

    testWidgets('saving needs an address and an event type', (tester) async {
      await openForm(tester);
      FilledButton save() => tester.widget<FilledButton>(
        find.widgetWithText(FilledButton, 'Anlegen'),
      );

      expect(save().onPressed, isNull);
      await tester.enterText(find.byType(TextField), 'https://x.example.org/h');
      await tester.pumpAndSettle();
      expect(save().onPressed, isNull);
      await tester.tap(find.text('Einsatz (0/1)'));
      await tester.pumpAndSettle();
      await tester.tap(find.text('visit.checked_in'));
      await tester.pumpAndSettle();
      expect(save().onPressed, isNotNull);
    });

    // Story: webhooks: Geheimnis kopieren
    testWidgets('shows the secret once with a copy button', (tester) async {
      await openForm(tester);

      await tester.enterText(
        find.byType(TextField),
        ' https://x.example.org/h ',
      );
      await tester.tap(find.text('Rechnung (0/2)'));
      await tester.pumpAndSettle();
      await tester.tap(find.text('Alle Rechnung-Ereignisse'));
      await tester.pumpAndSettle();
      await tester.tap(find.text('Anlegen'));
      await tester.pumpAndSettle();

      expect(
        sent.single,
        'POST /webhooks {url: https://x.example.org/h, eventTypes: [invoice.issued, invoice.paid]}',
      );
      expect(find.text('Webhook angelegt'), findsOneWidget);
      expect(
        tester
            .widget<SelectableText>(find.byKey(const Key('webhook-secret')))
            .data,
        'whsec_einmalig',
      );
      expect(find.textContaining('nur jetzt angezeigt'), findsOneWidget);

      await tester.tap(find.text('Geheimnis kopieren'));
      expect(copied, 'whsec_einmalig');
      await tester.tap(find.text('Fertig'));
      await tester.pumpAndSettle();

      expect(find.byKey(const Key('webhook-secret')), findsNothing);
      expect(find.text('whsec_einmalig'), findsNothing);
    });
  });

  group('detail', () {
    Future<void> openDetail(WidgetTester tester, {double width = 1000}) async {
      resize(tester, width);
      final state = await connected(tester);
      await pumpHome(
        tester,
        Builder(
          builder: (context) => TextButton(
            onPressed: () => Navigator.push<void>(
              context,
              MaterialPageRoute(
                builder: (_) =>
                    WebhookDetailPage(webhookId: 'w1', state: state),
              ),
            ),
            child: const Text('öffnen'),
          ),
        ),
      );
      await tester.tap(find.text('öffnen'));
      await tester.pumpAndSettle();
    }

    testWidgets('lists the deliveries with status, attempts, code and time', (
      tester,
    ) async {
      await openDetail(tester);

      expect(find.text('Fehlgeschlagen'), findsOneWidget);
      expect(find.text('Zugestellt'), findsOneWidget);
      expect(
        find.text('8 Versuche · HTTP 503 · 02.12.2026, 10:00'),
        findsOneWidget,
      );
      expect(
        find.text('1 Versuch · HTTP 200 · 02.12.2026, 10:00'),
        findsOneWidget,
      );
      expect(find.text('Zeitüberschreitung'), findsOneWidget);
    });

    testWidgets('only a failed delivery can be retried', (tester) async {
      await openDetail(tester);

      expect(find.text('Erneut senden'), findsOneWidget);
      await tester.tap(find.text('Erneut senden'));
      await tester.pumpAndSettle();

      expect(sent, ['POST /webhooks/w1/deliveries/d1/retry {}']);
      expect(find.text('Zustellung wird erneut versucht.'), findsOneWidget);
    });

    testWidgets('sends a test event', (tester) async {
      await openDetail(tester);

      await tester.tap(find.text('Testereignis senden'));
      await tester.pumpAndSettle();

      expect(sent, ['POST /webhooks/w1/test {}']);
      expect(
        find.text('Testereignis ist in der Warteschlange.'),
        findsOneWidget,
      );
    });

    testWidgets('shows the refusal of a test event on a paused webhook', (
      tester,
    ) async {
      await openDetail(tester);
      conflict = {
        'error': 'webhook is paused',
        'reason': 'webhook_paused',
        'message': 'Das Abonnement ist pausiert.',
      };

      await tester.tap(find.text('Testereignis senden'));
      await tester.pumpAndSettle();

      expect(find.text('Das Abonnement ist pausiert.'), findsOneWidget);
    });

    testWidgets('shows the refusal of a retry of a queued delivery', (
      tester,
    ) async {
      await openDetail(tester);
      conflict = {
        'error': 'delivery is already pending',
        'reason': 'delivery_pending',
        'message': 'Die Zustellung wartet bereits.',
      };

      await tester.tap(find.text('Erneut senden'));
      await tester.pumpAndSettle();

      expect(find.text('Die Zustellung wartet bereits.'), findsOneWidget);
    });

    testWidgets('rotating asks first, then shows the new secret once', (
      tester,
    ) async {
      await openDetail(tester);

      await tester.tap(find.text('Geheimnis rotieren'));
      await tester.pumpAndSettle();
      expect(find.text('Geheimnis rotieren?'), findsOneWidget);
      await tester.tap(find.text('Abbrechen'));
      await tester.pumpAndSettle();
      expect(sent, isEmpty);

      await tester.tap(find.text('Geheimnis rotieren'));
      await tester.pumpAndSettle();
      await tester.tap(find.widgetWithText(FilledButton, 'Rotieren'));
      await tester.pumpAndSettle();

      expect(sent, ['POST /webhooks/w1/rotate-secret {}']);
      expect(find.text('Neues Geheimnis'), findsOneWidget);
      await tester.tap(find.text('Geheimnis kopieren'));
      expect(copied, 'whsec_rotiert');
      await tester.tap(find.text('Fertig'));
      await tester.pumpAndSettle();
      expect(find.text('whsec_rotiert'), findsNothing);
    });

    testWidgets('deleting asks first, then goes back', (tester) async {
      await openDetail(tester);

      await tester.tap(find.widgetWithText(OutlinedButton, 'Löschen'));
      await tester.pumpAndSettle();
      expect(find.text('Webhook löschen?'), findsOneWidget);
      await tester.tap(find.widgetWithText(FilledButton, 'Löschen'));
      await tester.pumpAndSettle();

      expect(sent, ['DELETE /webhooks/w1 null']);
      expect(find.byType(WebhookDetailPage), findsNothing);
    });

    testWidgets('fits 320 px', (tester) async {
      await openDetail(tester, width: 320);

      expect(find.text('Zustellprotokoll'), findsOneWidget);
      expect(tester.takeException(), isNull);
    });
  });

  group('layout at 320 px', () {
    testWidgets('the list, the form and the secret fit', (tester) async {
      resize(tester, 320);
      final state = await connected(tester);
      await pumpCard(tester, state);
      expect(tester.takeException(), isNull);

      await tester.tap(find.text('Webhook anlegen'));
      await tester.pumpAndSettle();
      await tester.tap(find.text('Rechnung (0/2)'));
      await tester.pumpAndSettle();
      expect(tester.takeException(), isNull);

      await tester.enterText(find.byType(TextField), 'https://x.example.org/h');
      await tester.tap(find.text('Alle Rechnung-Ereignisse'));
      await tester.pumpAndSettle();
      await tester.tap(find.text('Anlegen'));
      await tester.pumpAndSettle();
      expect(find.text('Webhook angelegt'), findsOneWidget);
      expect(tester.takeException(), isNull);
    });
  });
}
