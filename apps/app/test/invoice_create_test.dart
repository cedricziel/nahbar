import 'dart:convert';
import 'dart:typed_data';

import 'package:dio/dio.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:go_router/go_router.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/download.dart';
import 'package:nahbar/screens/invoices.dart';
import 'package:nahbar/theme.dart';

import 'support/me.dart';
import 'support/search_select.dart';

class _Call {
  _Call(this.method, this.path, this.query, this.data, this.auth);
  final String method;
  final String path;
  final Map<String, dynamic> query;
  final dynamic data;
  final String? auth;
}

String _day(DateTime d) =>
    '${d.year}-${d.month.toString().padLeft(2, '0')}-${d.day.toString().padLeft(2, '0')}';

Map<String, dynamic> _invoice(String status, {String number = ''}) {
  final now = DateTime.now();
  return {
    'id': 'inv-new',
    'number': number,
    'clientId': 'c1',
    'clientName': 'Karl Kunde',
    'payerId': 'p1',
    'payerName': 'Kasse',
    'periodStart': _day(DateTime(now.year, now.month - 1, 1)),
    'periodEnd': _day(DateTime(now.year, now.month, 0)),
    'status': status,
    'subtotalCents': 7500,
    'totalCents': 7500,
    'notes': '',
    'lines': [
      {
        'description': 'Einzelbetreuung',
        'quantityMinutes': 150,
        'unitPriceCents': 3000,
        'amountCents': 7500,
      },
    ],
  };
}

/// A connected state whose API serves one client, one payer and the invoice
/// endpoints, and records every request the app made.
({AppState state, List<_Call> calls, List<Download> saved}) _live({
  Map<String, dynamic>? billable,
  List<Map<String, dynamic>> invoices = const [],
}) {
  final calls = <_Call>[];
  final saved = <Download>[];
  final dio = Dio();
  final api = ApiClient(dio: dio, baseUrl: 'http://localhost:8080/api/v1');
  dio.interceptors.add(
    InterceptorsWrapper(
      onRequest: (request, handler) {
        Response<dynamic> ok(dynamic data) =>
            Response(requestOptions: request, data: data);
        calls.add(
          _Call(
            request.method,
            request.path,
            request.queryParameters,
            request.data,
            request.headers['Authorization'] as String?,
          ),
        );
        switch (request.path) {
          case '/auth/login':
            return handler.resolve(ok({'token': 'token'}));
          case '/me':
            return handler.resolve(
              ok({
                'id': 'user',
                'name': 'Sabine Weber',
                'email': 'demo@matthias.de',
                ...meAccess('office'),
                'tenantId': 'tenant',
                'tenantName': 'Testbetrieb',
                'team': '',
              }),
            );
          case '/clients':
            return handler.resolve(
              ok({
                'items': [
                  {
                    'id': 'c1',
                    'firstName': 'Karl',
                    'lastName': 'Kunde',
                    'birthDate': '1940-01-01',
                    'payerId': 'p1',
                    'payerName': 'Kasse',
                    'billingMode': 'assignment',
                    'status': 'active',
                  },
                ],
              }),
            );
          case '/payers':
            return handler.resolve(
              ok({
                'items': [
                  {'id': 'p1', 'name': 'Kasse', 'type': 'pflegekasse'},
                ],
              }),
            );
          case '/invoices':
            return handler.resolve(ok({'items': invoices}));
          case '/invoices/billable':
            return handler.resolve(
              ok(
                billable ??
                    {
                      'visitCount': 2,
                      'totalCents': 7500,
                      'lines': _invoice('draft')['lines'],
                    },
              ),
            );
          case '/invoices/generate':
            return handler.resolve(ok(_invoice('draft')));
          case '/invoices/inv-new':
            return handler.resolve(
              ok(invoices.firstOrNull ?? _invoice('draft')),
            );
          case '/invoices/inv-new/cancel':
            return handler.resolve(
              ok({
                ..._invoice('issued', number: 'ST-2026-0001'),
                'id': 'credit',
                'totalCents': -7500,
              }),
            );
          case '/invoices/inv-new/pdf':
            return handler.resolve(
              Response(
                requestOptions: request,
                data: Uint8List.fromList(utf8.encode('%PDF-1.4')),
                headers: Headers.fromMap({
                  'content-type': ['application/pdf'],
                  'content-disposition': [
                    'attachment; filename="Rechnungsentwurf.pdf"',
                  ],
                }),
              ),
            );
        }
        handler.resolve(ok({'items': []}));
      },
    ),
  );
  final state = AppState(api: api, saver: (file) async => saved.add(file));
  return (state: state, calls: calls, saved: saved);
}

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  Future<void> pumpApp(
    WidgetTester tester,
    AppState state, {
    double width = 1200,
  }) async {
    tester.view.physicalSize = Size(width, 900);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    final router = GoRouter(
      routes: [
        GoRoute(
          path: '/',
          builder: (_, _) => Scaffold(body: InvoicesPage(state: state)),
        ),
        GoRoute(
          path: '/invoices/:id',
          builder: (_, route) => InvoiceDetailPage(
            invoiceId: route.pathParameters['id']!,
            state: state,
          ),
        ),
      ],
    );
    await tester.pumpWidget(
      MaterialApp.router(theme: buildNahbarTheme(), routerConfig: router),
    );
  }

  Future<void> chooseClient(
    WidgetTester tester, {
    String clientName = 'Karl Kunde',
    String? payer,
  }) async {
    await tester.tap(find.text('Rechnung erstellen'));
    await tester.pumpAndSettle();
    if (payer != null) {
      await searchAndSelect(
        tester,
        find.widgetWithText(TextField, 'Kostenträger'),
        payer,
      );
    }
    await searchAndSelect(
      tester,
      find.widgetWithText(TextField, 'Kunde'),
      clientName,
    );
  }

  testWidgets(
    'creating an invoice previews the billable visits, creates the draft and opens it',
    (tester) async {
      final live = _live();
      addTearDown(live.state.dispose);
      await tester.runAsync(
        () => live.state.connect('office@matthias.de', 'pw'),
      );
      await pumpApp(tester, live.state);

      await tester.tap(find.text('Rechnung erstellen'));
      await tester.pumpAndSettle();
      expect(
        tester
            .widget<FilledButton>(
              find.widgetWithText(FilledButton, 'Entwurf anlegen'),
            )
            .onPressed,
        isNull,
        reason: 'no client chosen yet',
      );

      await searchAndSelect(
        tester,
        find.widgetWithText(TextField, 'Kostenträger'),
        'Kasse',
      );
      await searchAndSelect(
        tester,
        find.widgetWithText(TextField, 'Kunde'),
        'Karl Kunde',
      );

      final now = DateTime.now();
      final preview = live.calls.singleWhere(
        (c) => c.path == '/invoices/billable',
      );
      expect(preview.query, {
        'clientId': 'c1',
        'periodStart': _day(DateTime(now.year, now.month - 1, 1)),
        'periodEnd': _day(DateTime(now.year, now.month, 0)),
      });
      expect(find.text('Einzelbetreuung'), findsOneWidget);
      expect(
        find.textContaining('2 abgeschlossenen Einsätzen'),
        findsOneWidget,
      );
      expect(find.textContaining('75,00'), findsWidgets);
      expect(
        live.calls.where((c) => c.path == '/invoices/generate'),
        isEmpty,
        reason: 'the preview must not create anything',
      );

      await tester.tap(find.text('Entwurf anlegen'));
      await tester.pumpAndSettle();

      final generate = live.calls.singleWhere(
        (c) => c.path == '/invoices/generate',
      );
      expect(generate.auth, 'Bearer token');
      expect(generate.data, {
        'clientId': 'c1',
        'periodStart': preview.query['periodStart'],
        'periodEnd': preview.query['periodEnd'],
      });
      expect(find.text('Rechnungsentwurf'), findsWidgets);
      expect(find.text('Ausstellen'), findsOneWidget);
      expect(find.text('Einzelbetreuung'), findsOneWidget);

      await tester.tap(find.text('PDF'));
      await tester.pumpAndSettle();

      final pdf = live.calls.singleWhere(
        (c) => c.path == '/invoices/inv-new/pdf',
      );
      expect(pdf.auth, 'Bearer token');
      expect(live.saved.single.name, 'Rechnungsentwurf.pdf');
      expect(live.saved.single.mimeType, 'application/pdf');
    },
  );

  testWidgets('without billable visits no draft can be created', (
    tester,
  ) async {
    final live = _live(
      billable: {'visitCount': 0, 'totalCents': 0, 'lines': []},
    );
    addTearDown(live.state.dispose);
    await tester.runAsync(() => live.state.connect('office@matthias.de', 'pw'));
    await pumpApp(tester, live.state, width: 320);

    await chooseClient(tester, payer: 'Kasse');

    expect(find.textContaining('Keine abrechenbaren Einsätze'), findsOneWidget);
    expect(
      tester
          .widget<FilledButton>(
            find.widgetWithText(FilledButton, 'Entwurf anlegen'),
          )
          .onPressed,
      isNull,
    );
    expect(tester.takeException(), isNull);
  });

  testWidgets('an issued invoice can be cancelled with a reason', (
    tester,
  ) async {
    final live = _live(invoices: [_invoice('issued', number: 'RE-2026-0001')]);
    addTearDown(live.state.dispose);
    await tester.runAsync(() => live.state.connect('office@matthias.de', 'pw'));
    await pumpApp(tester, live.state);

    await tester.tap(find.text('RE-2026-0001'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Stornieren'));
    await tester.pumpAndSettle();
    await tester.enterText(find.byType(TextField), 'falsche Leistungsart');
    await tester.tap(find.widgetWithText(FilledButton, 'Stornieren'));
    await tester.pumpAndSettle();

    final cancel = live.calls.singleWhere(
      (c) => c.path == '/invoices/inv-new/cancel',
    );
    expect(cancel.data, {'reason': 'falsche Leistungsart'});
    expect(live.state.invoices.map((i) => i.status), ['issued', 'cancelled']);
    expect(live.state.invoices.first.number, 'ST-2026-0001');
    expect(live.state.invoices.first.totalCents, -7500);
  });

  testWidgets('the demo still creates a draft without an API', (tester) async {
    appState.openDemo();
    final before = appState.invoices.length;
    await pumpApp(tester, appState);

    await chooseClient(tester, clientName: appState.clients.first.name);
    await tester.tap(find.text('Entwurf anlegen'));
    await tester.pumpAndSettle();

    expect(appState.invoices.length, before + 1);
    expect(appState.invoices.first.status, 'draft');
    expect(find.text('Rechnungsentwurf'), findsWidgets);
  });

  testWidgets('the preview warns about visits without signature', (
    tester,
  ) async {
    final live = _live(
      billable: {
        'visitCount': 2,
        'unsignedVisitCount': 1,
        'totalCents': 7500,
        'lines': _invoice('draft')['lines'],
      },
    );
    addTearDown(live.state.dispose);
    await tester.runAsync(() => live.state.connect('office@matthias.de', 'pw'));
    await pumpApp(tester, live.state);

    await chooseClient(tester);

    expect(find.text('1 Einsatz ohne Unterschrift'), findsOneWidget);
    expect(tester.takeException(), isNull);
  });
}
