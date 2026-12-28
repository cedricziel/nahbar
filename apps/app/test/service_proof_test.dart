import 'dart:convert';
import 'dart:typed_data';

import 'package:dio/dio.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:go_router/go_router.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/download.dart';
import 'package:nahbar/screens/clients.dart';
import 'package:nahbar/screens/field.dart';
import 'package:nahbar/screens/invoices.dart';
import 'package:nahbar/theme.dart';
import 'package:shared_preferences/shared_preferences.dart';

import 'support/attachment_backend.dart';
import 'support/me.dart';

/// A 1×1 PNG as the field app stores it at check-out.
const _signature =
    'data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNkYAAAAAYAAjCB0C8AAAAASUVORK5CYII=';

Map<String, dynamic> _invoice(String status, {int unsigned = 2}) => {
  'id': 'inv-1',
  'number': status == 'draft' ? '' : 'RE-2026-0001',
  'clientId': 'c1',
  'clientName': 'Karl Kunde',
  'payerName': 'AOK',
  'periodStart': '2026-03-01',
  'periodEnd': '2026-03-31',
  'status': status,
  'totalCents': 6000,
  'unsignedVisitCount': unsigned,
  'lines': [],
};

DioException _conflict(RequestOptions request, Map<String, dynamic> body) =>
    DioException.badResponse(
      statusCode: 409,
      requestOptions: request,
      response: Response(requestOptions: request, statusCode: 409, data: body),
    );

/// A live [AppState] whose API refuses to issue unsigned visits (and, with
/// [overBudget], an overrun) until the request confirms them. Issue bodies
/// land in [issued], downloads in [downloads] and [saved].
({
  AppState state,
  List<Object?> issued,
  List<RequestOptions> downloads,
  List<Download> saved,
})
_live({bool overBudget = false}) {
  final issued = <Object?>[];
  final downloads = <RequestOptions>[];
  final saved = <Download>[];
  final dio = Dio();
  dio.interceptors.add(
    InterceptorsWrapper(
      onRequest: (request, handler) {
        Response<dynamic> ok(dynamic data) =>
            Response(requestOptions: request, data: data);
        final path = request.uri.path.replaceFirst('/api/v1', '');
        if (path.endsWith('/proof.pdf')) {
          downloads.add(request);
          return handler.resolve(
            Response(
              requestOptions: request,
              data: Uint8List.fromList(utf8.encode('%PDF-1.4')),
              headers: Headers.fromMap({
                'content-type': ['application/pdf'],
                'content-disposition': [
                  'attachment; filename="Leistungsnachweis.pdf"',
                ],
              }),
            ),
          );
        }
        if (path == '/invoices/inv-1/issue') {
          final data = request.data as Map;
          issued.add(data);
          if (data['confirmUnsigned'] != true) {
            return handler.reject(
              _conflict(request, {
                'error':
                    '2 Einsätze ohne Unterschrift der versicherten Person.',
                'reason': 'unsigned_visits',
                'unsignedCount': 2,
              }),
            );
          }
          if (overBudget && data['overrideBudget'] != true) {
            return handler.reject(
              _conflict(request, {
                'error': 'Die Rechnung übersteigt das verfügbare Budget.',
                'reason': 'budget_exceeded',
                'totalCents': 6000,
                'budgetCents': 5000,
              }),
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
                'status': 'active',
              },
            ],
          }),
          '/invoices' => ok({
            'items': [_invoice('draft')],
          }),
          '/invoices/inv-1' => ok(_invoice('draft')),
          _ => ok({'items': []}),
        });
      },
    ),
  );
  return (
    state: AppState(
      api: ApiClient(dio: dio, baseUrl: 'http://localhost:8080/api/v1'),
      saver: (file) async => saved.add(file),
    ),
    issued: issued,
    downloads: downloads,
    saved: saved,
  );
}

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  late AppState original;
  setUp(() => original = appState);
  tearDown(() => appState = original);

  Future<ReturnType> pump<ReturnType extends Record>(
    WidgetTester tester,
    ReturnType live,
    AppState state,
    Widget page, {
    double width = 1200,
  }) async {
    addTearDown(state.dispose);
    await tester.runAsync(() => state.connect('office@matthias.de', 'pw'));
    tester.view.physicalSize = Size(width, 1600);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    await tester.pumpWidget(
      MaterialApp(
        theme: buildNahbarTheme(),
        home: Scaffold(body: page),
      ),
    );
    await tester.pumpAndSettle();
    return live;
  }

  group('issuing an invoice with unsigned visits', () {
    // Story: rechnungsstellung: Einsätze ohne Unterschrift
    testWidgets('warns on the draft and asks before issuing', (tester) async {
      final live = _live();
      await pump(
        tester,
        live,
        live.state,
        InvoiceDetailPage(invoiceId: 'inv-1', state: live.state),
      );

      expect(
        find.textContaining('2 Einsätze ohne Unterschrift'),
        findsOneWidget,
      );

      await tester.tap(find.text('Ausstellen'));
      await tester.pumpAndSettle();
      expect(find.text('Unterschriften fehlen'), findsOneWidget);
      await tester.tap(find.text('Trotzdem ausstellen'));
      await tester.pumpAndSettle();

      expect(live.issued, [
        <String, dynamic>{},
        {'confirmUnsigned': true},
      ]);
      expect(live.state.invoices.single.status, 'issued');
    });

    testWidgets('cancelling leaves the draft alone', (tester) async {
      final live = _live();
      await pump(
        tester,
        live,
        live.state,
        InvoiceDetailPage(invoiceId: 'inv-1', state: live.state),
      );

      await tester.tap(find.text('Ausstellen'));
      await tester.pumpAndSettle();
      await tester.tap(find.text('Abbrechen'));
      await tester.pumpAndSettle();

      expect(live.issued, hasLength(1));
      expect(live.state.invoices.single.status, 'draft');
      expect(find.byType(SnackBar), findsNothing);
    });

    testWidgets('a budget overrun is confirmed after the signatures', (
      tester,
    ) async {
      final live = _live(overBudget: true);
      await pump(
        tester,
        live,
        live.state,
        InvoiceDetailPage(invoiceId: 'inv-1', state: live.state),
      );

      await tester.tap(find.text('Ausstellen'));
      await tester.pumpAndSettle();
      await tester.tap(find.text('Trotzdem ausstellen'));
      await tester.pumpAndSettle();
      expect(find.text('Budget überschritten'), findsOneWidget);
      await tester.enterText(find.byType(TextField).last, 'Mehrbedarf');
      await tester.pump();
      await tester.tap(find.text('Trotzdem ausstellen'));
      await tester.pumpAndSettle();

      expect(live.issued.last, {
        'confirmUnsigned': true,
        'overrideBudget': true,
        'overrideReason': 'Mehrbedarf',
      });
      expect(live.state.invoices.single.status, 'issued');
    });
  });

  for (final width in [1200.0, 320.0]) {
    testWidgets(
      'the invoice detail downloads the Leistungsnachweis at $width px',
      (tester) async {
        final live = _live();
        await pump(
          tester,
          live,
          live.state,
          InvoiceDetailPage(invoiceId: 'inv-1', state: live.state),
          width: width,
        );

        if (width < 760) {
          await tester.tap(find.byIcon(Icons.more_vert));
          await tester.pumpAndSettle();
        }
        await tester.tap(find.text('Leistungsnachweis'));
        await tester.pumpAndSettle();

        expect(live.downloads.single.path, '/invoices/inv-1/proof.pdf');
        expect(live.saved.single.name, 'Leistungsnachweis.pdf');
        expect(tester.takeException(), isNull);
      },
    );

    testWidgets('the client detail downloads a month at $width px', (
      tester,
    ) async {
      final live = _live();
      appState = live.state;
      await pump(
        tester,
        live,
        live.state,
        const ClientDetailPage(clientId: 'c1'),
        width: width,
      );

      if (width < 760) {
        await tester.tap(find.byIcon(Icons.more_vert));
        await tester.pumpAndSettle();
      }
      await tester.tap(find.text('Leistungsnachweis'));
      await tester.pumpAndSettle();
      await tester.tap(find.text('Herunterladen'));
      await tester.pumpAndSettle();

      final now = DateTime.now();
      final last = DateTime(now.year, now.month - 1);
      final month = '${last.year}-${last.month.toString().padLeft(2, '0')}';
      expect(live.downloads.single.path, '/clients/c1/proof.pdf');
      expect(live.downloads.single.queryParameters, {'month': month});
      expect(live.saved, hasLength(1));
      expect(tester.takeException(), isNull);
    });
  }

  group('visit detail', () {
    setUp(() => SharedPreferences.setMockInitialValues({}));

    Future<void> openVisit(WidgetTester tester, String signature) async {
      final backend = AttachmentBackend()
        ..status = 'completed'
        ..signatureData = signature;
      appState = (await tester.runAsync(() => signedIn(backend)))!;
      tester.view.physicalSize = const Size(320, 1800);
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);
      await tester.pumpWidget(
        MaterialApp.router(
          theme: buildNahbarTheme(),
          routerConfig: GoRouter(
            initialLocation: '/visits/v1',
            routes: [
              GoRoute(
                path: '/visits/:id',
                builder: (_, state) =>
                    VisitDetailPage(visitId: state.pathParameters['id']!),
              ),
            ],
          ),
        ),
      );
      await tester.pumpAndSettle();
    }

    // Story: feldapp: Unterschrift ansehen
    testWidgets('shows the captured signature of a completed visit', (
      tester,
    ) async {
      await openVisit(tester, _signature);

      expect(find.byKey(const ValueKey('visit-signature')), findsOneWidget);
      expect(find.text('Nicht unterschrieben'), findsNothing);
      expect(find.text('Mit dem Finger unterschreiben'), findsNothing);
      expect(tester.takeException(), isNull);
    });

    testWidgets('says so when a completed visit was not signed', (
      tester,
    ) async {
      await openVisit(tester, '');

      expect(find.text('Nicht unterschrieben'), findsOneWidget);
      expect(find.byKey(const ValueKey('visit-signature')), findsNothing);
    });
  });
}
