import 'dart:async';

import 'package:dio/dio.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/api_mapping.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/screens/dunning.dart';

import 'support/me.dart';

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  for (final width in [320.0, 1280.0]) {
    // Story: mahnwesen: Demo-Modus
    testWidgets(
      'demo dunning page escalates an invoice at ${width.toInt()} px',
      (tester) async {
        tester.view.physicalSize = Size(width, 1600);
        tester.view.devicePixelRatio = 1;
        addTearDown(tester.view.reset);
        final item = appState.dunningItems.first;
        final invoice = appState.invoices.firstWhere(
          (i) => i.id == item.invoiceId,
        );
        invoice.dunningLevel = 0;

        await tester.pumpWidget(
          const MaterialApp(home: Scaffold(body: DunningPage())),
        );
        expect(find.text('Mahnwesen'), findsOneWidget);
        expect(tester.takeException(), isNull);

        final button = find.widgetWithText(TextButton, 'Mahnung').first;
        await tester.ensureVisible(button);
        await tester.tap(button);
        await tester.pumpAndSettle();
        expect(
          find.textContaining('Nächste Stufe: Erinnerung'),
          findsOneWidget,
        );

        await tester.tap(find.text('Mahnung erstellen'));
        await tester.pumpAndSettle();

        expect(invoice.dunningLevel, 1);
        expect(find.textContaining('erstellt.'), findsOneWidget);
        expect(tester.takeException(), isNull);
      },
    );
  }

  group('public payer', () {
    final item = DunningItem(
      invoiceId: 'inv-7',
      number: 'RE-7',
      clientName: 'Karl Kunde',
      payerName: 'Gesundheitskasse Rheinland',
      dueDate: DateTime(2026, 11, 1),
      daysOverdue: 20,
      totalCents: 10000,
      feesCents: 0,
      level: 1,
      nextFeeCents: 0,
      publicPayer: true,
    );

    test('reads the payer type and labels levels as reminders', () {
      expect(
        dunningItemFromJson({'publicPayer': true, 'dueDate': '2026-11-01'})
            .publicPayer,
        isTrue,
      );
      expect(item.levelLabel, 'Erinnerung');
      expect(item.nextLevelLabel, '2. Erinnerung');
      expect(item.payerLine, 'Gesundheitskasse Rheinland · ohne Gebühren');
    });

    for (final width in [320.0, 1280.0]) {
      // Story: mahnwesen: Erinnerung an die Pflegekasse
      testWidgets('reminder dialog names no fee at ${width.toInt()} px', (
        tester,
      ) async {
        tester.view.physicalSize = Size(width, 1200);
        tester.view.devicePixelRatio = 1;
        addTearDown(tester.view.reset);
        await tester.pumpWidget(
          MaterialApp(
            home: Scaffold(body: ReminderDialog(invoice: item)),
          ),
        );
        expect(find.text('Zahlungserinnerung zu RE-7'), findsOneWidget);
        expect(
          find.text('Nächste Stufe: 2. Erinnerung · ohne Gebühr'),
          findsOneWidget,
        );
        expect(find.text('Erinnerung erstellen'), findsOneWidget);
        expect(find.textContaining('Mahn'), findsNothing);
        expect(tester.takeException(), isNull);
      });
    }
  });

  // Story: mahnwesen: Mahnlauf
  testWidgets('row actions and the Mahnlauf are disabled during a run', (
    tester,
  ) async {
    tester.view.physicalSize = const Size(1280, 1600);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    final item = appState.dunningItems.first;
    appState.invoices.firstWhere((i) => i.id == item.invoiceId).dunningLevel =
        0;
    addTearDown(() => appState.dunningRunActive = false);

    await tester.pumpWidget(
      MaterialApp(
        home: Scaffold(
          body: ListenableBuilder(
            listenable: appState,
            // a const page would not rebuild when the app state changes
            builder: (_, _) => DunningPage(key: UniqueKey()),
          ),
        ),
      ),
    );
    bool enabled(Finder button) =>
        tester.widget<ButtonStyleButton>(button).enabled;
    final row = find.widgetWithText(TextButton, 'Mahnung').first;
    final run = find.widgetWithText(FilledButton, 'Mahnlauf starten');
    expect(enabled(row), isTrue);
    expect(enabled(run), isTrue);

    appState.dunningRunActive = true;
    appState.notifyListeners();
    await tester.pump();

    expect(enabled(row), isFalse);
    expect(enabled(run), isFalse);
  });

  // Story: mahnwesen: Mahnlauf
  test(
    'the Mahnlauf skips an invoice that left level 0 in the meantime',
    () async {
      final posted = <String>[];
      var reloads = 0;
      Map<String, dynamic> row(String id, int level) => {
        'invoiceId': id,
        'number': 'RE-$id',
        'clientName': 'Werner Klein',
        'payerName': 'Kasse',
        'dueDate': '2026-11-14',
        'daysOverdue': 20,
        'totalCents': 10000,
        'feesCents': 0,
        'level': level,
        'nextLevel': level + 1,
        'nextFeeCents': 0,
      };
      final dio = Dio();
      dio.interceptors.add(
        InterceptorsWrapper(
          onRequest: (request, handler) {
            final Map<String, dynamic> data = switch (request.path) {
              '/auth/login' => {'token': 'token'},
              '/me' => {
                'id': 'user',
                'name': 'Sabine Weber',
                'email': 'demo@matthias.de',
                ...meAccess('office'),
                'tenantId': 'tenant',
                'tenantName': 'Testbetrieb',
                'team': '',
              },
              '/dunning' => {
                'feeCents': [0, 500, 1000],
                // Somebody else escalated "b" while the run was sending "a".
                'items': [
                  row('a', reloads++ == 0 ? 0 : 1),
                  row('b', reloads == 1 ? 0 : 1),
                ],
              },
              '/schedule' => {'assignments': []},
              _ => {},
            };
            if (request.method == 'POST') posted.add(request.path);
            handler.resolve(Response(requestOptions: request, data: data));
          },
        ),
      );
      final state = AppState(
        api: ApiClient(dio: dio, baseUrl: 'http://localhost/api/v1'),
      );
      addTearDown(state.dispose);
      await state.connect('demo@matthias.de', 'demo1234');
      expect(state.dunningItems.map((i) => i.level), [0, 0]);

      final sent = await state.runDunning();

      expect(sent, 1);
      expect(posted.where((p) => p.endsWith('/dunning')), [
        '/invoices/a/dunning',
      ]);
      expect(state.dunningRunActive, isFalse);
    },
  );

  group('reminder dialog', () {
    late Completer<void> release;
    late int posts;
    late AppState state;
    late DunningItem item;

    setUp(() async {
      posts = 0;
      final dio = Dio();
      dio.interceptors.add(
        InterceptorsWrapper(
          onRequest: (request, handler) async {
            final Map<String, dynamic> data = switch (request.path) {
              '/auth/login' => {'token': 'token'},
              '/me' => {
                'id': 'user',
                'name': 'Sabine Weber',
                'email': 'demo@matthias.de',
                ...meAccess('office'),
                'tenantId': 'tenant',
                'tenantName': 'Testbetrieb',
                'team': '',
              },
              '/dunning' => {
                'feeCents': [0, 500, 1000],
                'items': [
                  {
                    'invoiceId': 'inv',
                    'number': 'RE-1',
                    'clientName': 'Werner Klein',
                    'payerName': 'Kasse',
                    'dueDate': '2026-11-14',
                    'daysOverdue': 20,
                    'totalCents': 10000,
                    'feesCents': 0,
                    'level': posts,
                    'nextLevel': posts + 1,
                    'nextFeeCents': 0,
                  },
                ],
              },
              '/schedule' => {'assignments': []},
              '/invoices/inv/dunning' => {},
              _ => {'items': []},
            };
            if (request.path == '/invoices/inv/dunning') {
              await release.future;
              if (request.data['fromLevel'] != posts) {
                return handler.reject(
                  DioException(
                    requestOptions: request,
                    type: DioExceptionType.badResponse,
                    response: Response(
                      requestOptions: request,
                      statusCode: 409,
                      data: {'error': 'dunning level changed'},
                    ),
                  ),
                );
              }
              posts++;
            }
            handler.resolve(Response(requestOptions: request, data: data));
          },
        ),
      );
      state = AppState(
        api: ApiClient(dio: dio, baseUrl: 'http://localhost/api/v1'),
      );
      await state.connect('demo@matthias.de', 'demo1234');
      item = state.dunningItems.single;
    });

    tearDown(() => state.dispose());

    Future<void> openDialog(WidgetTester tester) async {
      // Created here so its callbacks run in the test's fake-async zone.
      release = Completer<void>();
      await tester.pumpWidget(
        MaterialApp(
          home: Scaffold(
            body: Builder(
              builder: (context) => TextButton(
                onPressed: () => showDialog<void>(
                  context: context,
                  builder: (_) => ReminderDialog(invoice: item, state: state),
                ),
                child: const Text('open'),
              ),
            ),
          ),
        ),
      );
      await tester.tap(find.text('open'));
      await tester.pumpAndSettle();
    }

    // Story: mahnwesen: Dialog während der Anfrage
    // Story: mahnwesen: Mahnung auslösen
    testWidgets('cannot be dismissed while the request runs', (tester) async {
      await openDialog(tester);
      await tester.tap(find.text('Mahnung erstellen'));
      await tester.pump();

      await tester.tapAt(const Offset(2, 2)); // barrier
      await tester.pump();
      await tester.binding.handlePopRoute(); // back button
      await tester.pumpAndSettle();
      expect(find.text('Mahnung zu RE-1'), findsOneWidget);
      expect(
        tester
            .widget<TextButton>(find.widgetWithText(TextButton, 'Abbrechen'))
            .enabled,
        isFalse,
      );

      release.complete();
      await tester.pumpAndSettle();

      expect(find.text('Mahnung zu RE-1'), findsNothing);
      expect(find.text('open'), findsOneWidget);
      expect(find.text('Mahnung für RE-1 erstellt.'), findsOneWidget);
      expect(posts, 1);
      expect(state.dunningItems.single.level, 1);
    });

    // Story: mahnwesen: Doppelte Mahnung vermeiden
    testWidgets('closes and reports an invoice that was already escalated', (
      tester,
    ) async {
      posts = 1; // somebody else already sent level 1; the dialog still shows 0
      await openDialog(tester);
      release.complete();

      await tester.tap(find.text('Mahnung erstellen'));
      await tester.pumpAndSettle();

      expect(find.text('Mahnung zu RE-1'), findsNothing);
      expect(find.textContaining('wurde bereits gemahnt'), findsOneWidget);
      expect(posts, 1);
      expect(state.dunningItems.single.level, 1);
    });
  });
}
