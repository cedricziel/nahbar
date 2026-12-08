import 'package:dio/dio.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/screens/budgets.dart';
import 'package:nahbar/screens/invoices.dart';
import 'package:nahbar/theme.dart';

import 'support/me.dart';

Map<String, dynamic> _invoice(String status) => {
  'id': 'inv-1',
  'number': status == 'draft' ? '' : 'RE-2026-0001',
  'clientId': 'c1',
  'clientName': 'Karl Kunde',
  'payerName': 'AOK',
  'periodStart': '2026-03-01',
  'periodEnd': '2026-03-31',
  'status': status,
  'totalCents': 21000,
  'lines': [],
};

/// A live [AppState] whose API refuses to issue over budget unless the
/// request confirms the overrun; issue requests land in [issued].
({AppState state, List<Object?> issued}) _live({int budgetCents = 13100}) {
  final issued = <Object?>[];
  final dio = Dio();
  dio.interceptors.add(
    InterceptorsWrapper(
      onRequest: (request, handler) {
        Response<dynamic> ok(dynamic data) =>
            Response(requestOptions: request, data: data);
        final path = request.uri.path.replaceFirst('/api/v1', '');
        if (path == '/invoices/inv-1/issue') {
          issued.add(request.data);
          final data = request.data as Map;
          if (data['splitBudget'] == true) {
            return handler.resolve(
              ok({
                ..._invoice('issued'),
                'totalCents': 13100,
                'splitInvoiceId': 'inv-2',
                'splitInvoiceNumber': 'RE-2026-0002',
              }),
            );
          }
          if (data['overrideBudget'] != true) {
            return handler.reject(
              DioException.badResponse(
                statusCode: 409,
                requestOptions: request,
                response: Response(
                  requestOptions: request,
                  statusCode: 409,
                  data: {
                    'error': 'Die Rechnung übersteigt das verfügbare Budget.',
                    'reason': 'budget_exceeded',
                    'totalCents': 21000,
                    'budgetCents': budgetCents,
                  },
                ),
              ),
            );
          }
          return handler.resolve(ok(_invoice('issued')));
        }
        handler.resolve(switch (path) {
          '/auth/login' => ok({'token': 'token'}),
          '/me' => ok({
            'id': 'user',
            'name': 'Sabine Weber',
            'email': 'office@matthias.de',
            ...meAccess('office'),
            'tenantId': 'tenant',
            'tenantName': 'Testbetrieb',
            'team': '',
          }),
          '/clients' => ok({
            'items': [
              {
                'id': 'c1',
                'firstName': 'Karl',
                'lastName': 'Kunde',
                'birthDate': '1940-01-01',
                'careLevel': 2,
                'budgetCents': null,
                'budget': {
                  'year': 2026,
                  'monthlyRateCents': 13100,
                  'accruedCents': 13100,
                  'billedCents': 0,
                  'availableCents': 13100,
                },
                'status': 'active',
              },
            ],
          }),
          '/invoices' => ok({
            'items': [_invoice('draft')],
          }),
          '/invoices/inv-1' => ok(_invoice('draft')),
          '/invoices/inv-2' => ok({
            ..._invoice('issued'),
            'id': 'inv-2',
            'number': 'RE-2026-0002',
            'payerName': '',
            'totalCents': 7900,
            'splitFromInvoiceId': 'inv-1',
          }),
          _ => ok({'items': []}),
        });
      },
    ),
  );
  return (
    state: AppState(
      api: ApiClient(dio: dio, baseUrl: 'http://localhost:8080/api/v1'),
    ),
    issued: issued,
  );
}

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  Future<({AppState state, List<Object?> issued})> pump(
    WidgetTester tester,
    Widget Function(AppState) page, {
    double width = 1200,
    int budgetCents = 13100,
  }) async {
    final live = _live(budgetCents: budgetCents);
    addTearDown(live.state.dispose);
    await tester.runAsync(() => live.state.connect('office@matthias.de', 'pw'));
    tester.view.physicalSize = Size(width, 1600);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    await tester.pumpWidget(
      MaterialApp(
        theme: buildNahbarTheme(),
        home: Scaffold(body: page(live.state)),
      ),
    );
    await tester.pumpAndSettle();
    return live;
  }

  Future<void> confirmWith(WidgetTester tester, String reason) async {
    await tester.enterText(find.byType(TextField).last, reason);
    await tester.pump();
    await tester.tap(find.text('Trotzdem ausstellen'));
    await tester.pumpAndSettle();
  }

  testWidgets('issuing over budget asks for a reason, then overrides', (
    tester,
  ) async {
    final live = await pump(
      tester,
      (s) => InvoiceDetailPage(invoiceId: 'inv-1', state: s),
    );

    await tester.tap(find.text('Ausstellen'));
    await tester.pumpAndSettle();

    expect(find.text('Budget überschritten'), findsOneWidget);
    expect(
      find.textContaining(
        'Die Rechnung über ${euro(21000, precise: true)} übersteigt das '
        'verfügbare Budget der Leistungsmonate um ${euro(7900, precise: true)}. '
        'Gedeckt sind ${euro(13100, precise: true)}.',
      ),
      findsOneWidget,
    );
    final confirm = find.widgetWithText(FilledButton, 'Trotzdem ausstellen');
    expect(tester.widget<FilledButton>(confirm).onPressed, isNull);

    await confirmWith(tester, 'Zusätzliche Begleitung');

    expect(live.issued, [
      <String, dynamic>{},
      {'overrideBudget': true, 'overrideReason': 'Zusätzliche Begleitung'},
    ]);
    expect(live.state.invoices.single.status, 'issued');
    expect(find.text('Budget überschritten'), findsNothing);
  });

  testWidgets('cancelling the overrun dialog leaves the draft alone', (
    tester,
  ) async {
    final live = await pump(
      tester,
      (s) => InvoiceDetailPage(invoiceId: 'inv-1', state: s),
    );

    await tester.tap(find.text('Ausstellen'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Abbrechen'));
    await tester.pumpAndSettle();

    expect(live.issued, hasLength(1));
    expect(live.state.invoices.single.status, 'draft');
    expect(find.byType(SnackBar), findsNothing);
  });

  for (final width in [1200.0, 320.0]) {
    testWidgets(
      'Freigeben on the budget page runs the same flow at $width px',
      (tester) async {
        final live = await pump(
          tester,
          (s) => BudgetsPage(state: s),
          width: width,
        );

        await tester.ensureVisible(find.text('Freigeben').first);
        await tester.tap(find.text('Freigeben').first);
        await tester.pumpAndSettle();
        expect(find.text('Budget überschritten'), findsOneWidget);
        await confirmWith(tester, 'Vertretung nach Krankheit');

        expect(live.issued.last, {
          'overrideBudget': true,
          'overrideReason': 'Vertretung nach Krankheit',
        });
        expect(live.state.invoices.single.status, 'issued');
        expect(find.text('Freigeben'), findsNothing);
        expect(tester.takeException(), isNull);
      },
    );
  }

  for (final width in [1280.0, 320.0]) {
    // Story: budgetueberschreitung: Aufteilen in der App
    testWidgets('splitting bills the uncovered part privately at $width px', (
      tester,
    ) async {
      final live = await pump(
        tester,
        (s) => InvoiceDetailPage(invoiceId: 'inv-1', state: s),
        width: width,
      );

      if (width < 600) {
        await tester.tap(find.byIcon(Icons.more_vert));
        await tester.pumpAndSettle();
      }
      await tester.tap(find.text('Ausstellen').last);
      await tester.pumpAndSettle();
      await tester.tap(find.widgetWithText(FilledButton, 'Aufteilen'));
      await tester.pumpAndSettle();

      expect(live.issued, [
        <String, dynamic>{},
        {'splitBudget': true},
      ]);
      final invoices = {for (final i in live.state.invoices) i.id: i};
      expect(invoices['inv-1']!.status, 'issued');
      expect(invoices['inv-2']!.number, 'RE-2026-0002');
      expect(invoices['inv-1']!.number, 'RE-2026-0001');
      expect(find.textContaining('RE-2026-0001 geht an'), findsOneWidget);
      expect(
        find.textContaining('RE-2026-0002 berechnet den Rest privat'),
        findsOneWidget,
      );
      expect(tester.takeException(), isNull);
    });
  }

  testWidgets('without any budget there is nothing to split', (tester) async {
    await pump(
      tester,
      (s) => InvoiceDetailPage(invoiceId: 'inv-1', state: s),
      budgetCents: 0,
    );

    await tester.tap(find.text('Ausstellen'));
    await tester.pumpAndSettle();

    expect(find.text('Budget überschritten'), findsOneWidget);
    expect(find.widgetWithText(FilledButton, 'Aufteilen'), findsNothing);
  });
}
