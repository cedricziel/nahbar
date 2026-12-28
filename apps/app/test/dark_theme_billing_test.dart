import 'dart:convert';
import 'dart:typed_data';

import 'package:dio/dio.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:go_router/go_router.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/access.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/download.dart';
import 'package:nahbar/screens/assistant.dart';
import 'package:nahbar/screens/billing_run.dart';
import 'package:nahbar/screens/dunning.dart';
import 'package:nahbar/screens/invoices.dart';
import 'package:nahbar/screens/month_release.dart';
import 'package:nahbar/screens/settings.dart';
import 'package:nahbar/screens/travel.dart';
import 'package:nahbar/theme.dart';
import 'package:shared_preferences/shared_preferences.dart';

import 'support/csv_capture.dart';
import 'support/me.dart';
import 'support/text_contrast.dart';

/// The billing and settings pages that render from the demo data.
final _pages = <String, Widget Function()>{
  'Rechnungen': () => const InvoicesPage(),
  'Mahnwesen': () => const DunningPage(),
  'Fahrtkosten': () => const TravelPage(),
  'Monatsabrechnung': () => const BillingRunPage(),
  'Monatsfreigabe': () => const MonthReleasePage(),
  'Einstellungen': () => const SettingsPage(),
  'Assistent': () => const AssistantPage(),
};

/// Labels of disabled buttons in the demo data; WCAG 1.4.3 exempts them.
const _disabledControls = {
  'Abrechnung starten (0)',
  'Monat freigeben',
  'API-Schlüssel verwalten',
  '\u{f0624}',
};

Future<void> _pump(
  WidgetTester tester,
  Widget page,
  Size size, {
  required ThemeMode mode,
}) async {
  tester.view.physicalSize = size;
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.reset);
  // The test font is wider than the app's.
  tester.platformDispatcher.textScaleFactorTestValue = 0.6;
  addTearDown(tester.platformDispatcher.clearAllTestValues);
  await tester.pumpWidget(
    MaterialApp(
      theme: buildNahbarTheme(),
      darkTheme: buildNahbarTheme(Brightness.dark),
      themeMode: mode,
      home: Scaffold(body: page),
    ),
  );
  await tester.pumpAndSettle();
}

final _invoiceJson = <String, dynamic>{
  'id': 'inv1',
  'number': 'ST-2027-0001',
  'clientId': 'c1',
  'clientName': 'Karl Kunde',
  'payerId': 'p1',
  'payerName': 'Kasse',
  'periodStart': '2027-01-01',
  'periodEnd': '2027-01-31',
  'status': 'issued',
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

/// A connected state serving one invoice and its PDF, recording every request
/// except the login as `METHOD path?query body`.
Future<({AppState state, List<String> calls, List<Download> saved})>
_invoiceState() async {
  final calls = <String>[];
  final saved = <Download>[];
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
        if (request.path != '/auth/login' && request.path != '/me') {
          calls.add(
            '${request.method} ${request.path}?${request.queryParameters} '
            '${request.data} ${request.headers}',
          );
        }
        switch (request.path) {
          case '/auth/login':
            return handler.resolve(ok({'token': 'token'}));
          case '/me':
            return handler.resolve(
              ok({
                'id': 'user',
                'name': 'Nicole Test',
                'email': 'demo@matthias.de',
                ...meAccess('office'),
                'tenantId': 'tenant',
                'tenantName': 'Testbetrieb',
                'team': '',
              }),
            );
          case '/invoices':
            return handler.resolve(
              ok({
                'items': [_invoiceJson],
              }),
            );
          case '/invoices/inv1':
            return handler.resolve(ok(_invoiceJson));
          case '/invoices/inv1/pdf':
            return handler.resolve(
              ok(Uint8List.fromList(utf8.encode('%PDF-1.4')), {
                'content-type': ['application/pdf'],
                'content-disposition': ['attachment; filename="R.pdf"'],
              }),
            );
        }
        handler.resolve(ok({'items': []}));
      },
    ),
  );
  final state = AppState(
    api: ApiClient(dio: dio, baseUrl: 'http://localhost:8080/api/v1'),
    saver: (file) async => saved.add(file),
  );
  await state.connect('demo@matthias.de', 'demo1234');
  return (state: state, calls: calls, saved: saved);
}

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));
  setUp(() => SharedPreferences.setMockInitialValues({}));

  group('demo pages', () {
    late AppState original;
    setUp(() {
      original = appState;
      appState = AppState()
        ..openDemo(
          name: 'Nicole Test',
          demoRole: 'Admin',
          access: Access.fromJson({
            'kind': 'personal',
            'permissions': permissionModules.keys.toList(),
            'modules': allModules.toList(),
          }),
        );
    });
    tearDown(() => appState = original);

    final dark = buildNahbarTheme(Brightness.dark);
    for (final MapEntry(key: name, value: build) in _pages.entries) {
      for (final size in const [Size(320, 640), Size(1280, 800)]) {
        testWidgets('$name in the dark theme at ${size.width.toInt()} px', (
          tester,
        ) async {
          await _pump(tester, build(), size, mode: ThemeMode.dark);

          expect(tester.takeException(), isNull);
          expect(find.byType(Text), findsWidgets);
          final findings = lowContrastTexts(
            tester,
            page: dark.scaffoldBackgroundColor,
          );
          expect(
            findings.where((f) => !_disabledControls.contains(f.text)),
            isEmpty,
          );
        });
      }
    }
  });

  // Spec: CSV-Export
  testWidgets('the invoice list as CSV is the same in both themes and carries '
      'no colour', (tester) async {
    final saved = <Download>[];
    for (final mode in [ThemeMode.light, ThemeMode.dark]) {
      final live = (await tester.runAsync(_invoiceState))!;
      addTearDown(live.state.dispose);
      await _pump(
        tester,
        InvoicesPage(state: live.state),
        const Size(1400, 1000),
        mode: mode,
      );
      await tester.tap(find.text('Listen-CSV'));
      await tester.pumpAndSettle();
      expect(live.saved, hasLength(1));
      saved.add(live.saved.single);
    }

    expect(saved.last.name, saved.first.name);
    expect(saved.last.bytes, saved.first.bytes);
    final lines = csvLines(saved.first);
    expect(lines, hasLength(2));
    expect(lines.join('\n'), contains('ST-2027-0001'));
    expect(lines.join('\n'), isNot(matches(RegExp(r'#[0-9a-fA-F]{6}|0xFF'))));
  });

  // Spec: Rechnung aus dem dunklen Thema
  testWidgets('the invoice PDF is requested in the same way in both themes', (
    tester,
  ) async {
    final requests = <List<String>>[];
    for (final mode in [ThemeMode.light, ThemeMode.dark]) {
      final live = (await tester.runAsync(_invoiceState))!;
      addTearDown(live.state.dispose);
      tester.view.physicalSize = const Size(1280, 1400);
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);
      await tester.pumpWidget(
        MaterialApp.router(
          theme: buildNahbarTheme(),
          darkTheme: buildNahbarTheme(Brightness.dark),
          themeMode: mode,
          routerConfig: GoRouter(
            routes: [
              GoRoute(
                path: '/',
                builder: (_, _) =>
                    InvoiceDetailPage(invoiceId: 'inv1', state: live.state),
              ),
            ],
          ),
        ),
      );
      await tester.pumpAndSettle();

      await tester.tap(find.text('PDF'));
      await tester.pumpAndSettle();

      expect(live.saved, hasLength(1));
      requests.add(live.calls);
    }

    expect(requests.last, requests.first);
    expect(requests.first.any((call) => call.contains('/pdf')), isTrue);
    expect(
      requests.first.join('\n').toLowerCase(),
      isNot(anyOf(contains('dark'), contains('theme'), contains('mode'))),
    );
  });
}
