import 'dart:typed_data';

import 'package:dio/dio.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/access.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/download.dart';
import 'package:nahbar/screens/billing_run.dart';
import 'package:nahbar/theme.dart';

import 'support/me.dart';

const _preview = {
  'month': '2026-11',
  'proofs': {'signed': 10, 'unsigned': 2},
  'groups': [
    {
      'payerKey': 'aok',
      'payerName': 'AOK Rheinland/Hamburg',
      'payerType': 'pflegekasse',
      'totalCents': 9000,
      'clients': [
        {
          'clientId': 'c1',
          'clientName': 'Maria Fischer',
          'visitCount': 2,
          'totalCents': 6000,
          'blockers': [],
        },
        {
          'clientId': 'c2',
          'clientName': 'Karl Ohnenummer',
          'visitCount': 1,
          'totalCents': 3000,
          'blockers': [
            {
              'reason': 'insurance_number_missing',
              'message': 'Für die Abrechnung fehlt die Versichertennummer.',
            },
          ],
        },
      ],
    },
    {
      'payerKey': 'private',
      'payerName': 'Selbstzahler',
      'payerType': 'self_payer',
      'totalCents': 4500,
      'clients': [
        {
          'clientId': 'c3',
          'clientName': 'Jürgen Weiß',
          'visitCount': 1,
          'totalCents': 4500,
          'blockers': [],
        },
      ],
    },
  ],
};

class _Backend {
  _Backend({this.permissions, this.preview = _preview});

  final Map<String, dynamic> preview;

  /// Overrides the office permissions of `/me`.
  final List<String>? permissions;
  final runs = <Object?>[];
  final bundles = <Map<String, dynamic>>[];
  final proofs = <Map<String, dynamic>>[];
  final saved = <Download>[];

  AppState state() {
    final dio = Dio();
    dio.interceptors.add(
      InterceptorsWrapper(
        onRequest: (request, handler) {
          Response<dynamic> ok(dynamic data, [Map<String, List<String>>? h]) =>
              Response(
                requestOptions: request,
                data: data,
                headers: h == null ? null : Headers.fromMap(h),
              );
          switch ('${request.method} ${request.path}') {
            case 'POST /auth/login':
              return handler.resolve(ok({'token': 'token'}));
            case 'GET /me':
              final access = meAccess('office');
              if (permissions case final p?) access['permissions'] = p;
              return handler.resolve(
                ok({
                  'id': 'user',
                  'name': 'Sabine Weber',
                  'email': 'demo@matthias.de',
                  ...access,
                  'tenantId': 'tenant',
                  'tenantName': 'Testbetrieb',
                  'team': '',
                }),
              );
            case 'GET /invoices/billing-run':
              return handler.resolve(ok(preview));
            case 'POST /invoices/billing-run':
              runs.add(request.data);
              return handler.resolve(
                ok({
                  'month': '2026-11',
                  'issued': 1,
                  'drafts': 1,
                  'failed': 0,
                  'items': [
                    {
                      'clientId': 'c1',
                      'clientName': 'Maria Fischer',
                      'outcome': 'issued',
                      'number': 'RE-2026-0042',
                      'totalCents': 6000,
                    },
                    {
                      'clientId': 'c3',
                      'clientName': 'Jürgen Weiß',
                      'outcome': 'draft',
                      'totalCents': 4500,
                      'reason': 'unsigned_visits',
                      'message': '1 Einsatz ohne Unterschrift.',
                    },
                  ],
                }),
              );
            case 'GET /invoices/billing-run/proofs.pdf':
              proofs.add(request.queryParameters);
              return handler.resolve(
                ok(Uint8List.fromList([37, 80, 68, 70]), {
                  'content-type': ['application/pdf'],
                  'content-disposition': [
                    'attachment; filename="Leistungsnachweise_2026-11.pdf"',
                  ],
                }),
              );
            case 'GET /invoices/billing-run/bundle':
              bundles.add(request.queryParameters);
              return handler.resolve(
                ok(Uint8List.fromList([37, 80, 68, 70]), {
                  'content-type': ['application/pdf'],
                  'content-disposition': [
                    'attachment; filename="Sammelabrechnung.pdf"',
                  ],
                }),
              );
          }
          handler.resolve(ok({'items': []}));
        },
      ),
    );
    final client = ApiClient(dio: dio, baseUrl: 'http://localhost:8080/api/v1');
    return AppState(api: client, saver: (file) async => saved.add(file));
  }
}

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  Future<AppState> pump(
    WidgetTester tester,
    _Backend backend,
    double width,
  ) async {
    tester.view.physicalSize = Size(width, 2400);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    final state = backend.state();
    addTearDown(state.dispose);
    await tester.runAsync(() => state.connect('office@matthias.de', 'pw'));
    await tester.pumpWidget(
      MaterialApp(
        theme: buildNahbarTheme(),
        home: Scaffold(
          body: BillingRunPage(state: state, initialMonth: DateTime(2026, 11)),
        ),
      ),
    );
    await tester.pumpAndSettle();
    return state;
  }

  for (final width in [320.0, 1280.0]) {
    // Story: monatsabrechnung: Schmale Ansicht
    testWidgets(
      'lists the month by payer with blockers at ${width.toInt()} px',
      (tester) async {
        await pump(tester, _Backend(), width);

        expect(find.text('November 2026'), findsOneWidget);
        expect(find.text('AOK Rheinland/Hamburg'), findsWidgets);
        expect(find.text('Selbstzahler'), findsWidgets);
        expect(
          find.text('Für die Abrechnung fehlt die Versichertennummer.'),
          findsOneWidget,
        );
        expect(find.text('Abrechnung starten (2)'), findsOneWidget);
        expect(tester.takeException(), isNull);
      },
    );

    testWidgets('runs the selected clients at ${width.toInt()} px', (
      tester,
    ) async {
      final backend = _Backend();
      await pump(tester, backend, width);

      await tester.ensureVisible(find.text('Abrechnung starten (2)'));
      await tester.tap(find.text('Abrechnung starten (2)'));
      await tester.pumpAndSettle();
      await tester.tap(find.text('Ausstellen'));
      await tester.pumpAndSettle();

      expect(backend.runs, [
        {
          'month': '2026-11',
          'clientIds': ['c1', 'c3'],
        },
      ]);
      expect(
        find.text('1 ausgestellt · 1 Entwurf · 0 fehlgeschlagen'),
        findsOneWidget,
      );
      expect(find.text('RE-2026-0042'), findsOneWidget);
      expect(find.text('1 Einsatz ohne Unterschrift.'), findsOneWidget);
      expect(tester.takeException(), isNull);
    });
  }

  const signedProofs = 'Unterschriebene Leistungsnachweise (PDF)';

  for (final width in [320.0, 1280.0]) {
    // Story: monatsabrechnung: Sammel-PDF im Abrechnungslauf
    testWidgets('names who did not sign digitally before saving the signed '
        'proofs at ${width.toInt()} px', (tester) async {
      final backend = _Backend();
      await pump(tester, backend, width);

      expect(find.text('10 Kunden mit digitaler Unterschrift'), findsOne);
      expect(
        find.text('2 Kunden ohne digitale Unterschrift fehlen im PDF'),
        findsOne,
      );
      await tester.ensureVisible(find.text(signedProofs));
      await tester.tap(find.text(signedProofs));
      await tester.pumpAndSettle();

      expect(backend.proofs, [
        {'month': '2026-11'},
      ]);
      expect(backend.saved.single.name, 'Leistungsnachweise_2026-11.pdf');
      expect(tester.takeException(), isNull);
    });
  }

  testWidgets('a month without open invoices still offers the signed proofs', (
    tester,
  ) async {
    await pump(
      tester,
      _Backend(
        preview: {
          'month': '2026-11',
          'groups': [],
          'proofs': {'signed': 1, 'unsigned': 0},
        },
      ),
      1280,
    );

    expect(find.text('Nichts offen'), findsOne);
    expect(find.text('1 Kunde mit digitaler Unterschrift'), findsOne);
    expect(find.textContaining('ohne digitale Unterschrift'), findsNothing);
    expect(
      tester
          .widget<OutlinedButton>(
            find.ancestor(
              of: find.text(signedProofs),
              matching: find.byWidgetPredicate((w) => w is OutlinedButton),
            ),
          )
          .onPressed,
      isNotNull,
    );
  });

  testWidgets('without a signed proof there is nothing to download', (
    tester,
  ) async {
    await pump(
      tester,
      _Backend(
        preview: {
          'month': '2026-11',
          'groups': [],
          'proofs': {'signed': 0, 'unsigned': 3},
        },
      ),
      1280,
    );

    expect(
      tester
          .widget<OutlinedButton>(
            find.ancestor(
              of: find.text(signedProofs),
              matching: find.byWidgetPredicate((w) => w is OutlinedButton),
            ),
          )
          .onPressed,
      isNull,
    );
  });

  testWidgets('a blocked client can be added to the run', (tester) async {
    final backend = _Backend();
    await pump(tester, backend, 1280);

    await tester.tap(find.byTooltip('Karl Ohnenummer abrechnen'));
    await tester.pumpAndSettle();

    expect(find.text('Abrechnung starten (3)'), findsOneWidget);
  });

  testWidgets('downloads a payer bundle as PDF or ZIP', (tester) async {
    final backend = _Backend();
    await pump(tester, backend, 320);

    await tester.ensureVisible(find.byTooltip('ZIP von AOK Rheinland/Hamburg'));
    await tester.tap(find.byTooltip('ZIP von AOK Rheinland/Hamburg'));
    await tester.pumpAndSettle();
    await tester.tap(find.byTooltip('PDF von Selbstzahler'));
    await tester.pumpAndSettle();

    expect(backend.bundles, [
      {'month': '2026-11', 'payer': 'aok', 'format': 'zip'},
      {'month': '2026-11', 'payer': 'private', 'format': 'pdf'},
    ]);
    expect(backend.saved, hasLength(2));
  });

  // Story: monatsabrechnung: Ohne Ausstellrecht
  testWidgets('without the right to issue there is no run', (tester) async {
    final backend = _Backend(
      permissions: ['rechnungen.lesen:alle', 'rechnungen.erstellen'],
    );
    await pump(tester, backend, 1280);

    expect(find.text('AOK Rheinland/Hamburg'), findsWidgets);
    expect(find.textContaining('Abrechnung starten'), findsNothing);
    expect(find.byTooltip('PDF von Selbstzahler'), findsOneWidget);
  });

  test('the page needs the right to create invoices', () {
    expect(mayOpen(Access.systemRole('buero'), '/billing-run'), isTrue);
    expect(mayOpen(Access.systemRole('teamleitung'), '/billing-run'), isFalse);
  });
}
