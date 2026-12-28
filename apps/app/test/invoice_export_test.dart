import 'dart:convert';
import 'dart:typed_data';

import 'package:dio/dio.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/download.dart';
import 'package:nahbar/screens/invoices.dart';
import 'package:nahbar/theme.dart';

import 'support/me.dart';

({AppState state, List<Map<String, dynamic>> exports, List<Download> saved})
_live() {
  final exports = <Map<String, dynamic>>[];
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
          case '/invoices/export':
            exports.add(request.queryParameters);
            return handler.resolve(
              ok(Uint8List.fromList(utf8.encode('EXTF')), {
                'content-type': ['text/csv; charset=windows-1252'],
                'content-disposition': [
                  'attachment; filename="EXTF_Buchungsstapel.csv"',
                ],
              }),
            );
        }
        handler.resolve(ok({'items': []}));
      },
    ),
  );
  final client = ApiClient(dio: dio, baseUrl: 'http://localhost:8080/api/v1');
  final state = AppState(api: client, saver: (file) async => saved.add(file));
  return (state: state, exports: exports, saved: saved);
}

String _day(DateTime d) =>
    '${d.year}-${d.month.toString().padLeft(2, '0')}-${d.day.toString().padLeft(2, '0')}';

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  Future<void> pump(WidgetTester tester, AppState state, double width) async {
    tester.view.physicalSize = Size(width, 1200);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    await tester.pumpWidget(
      MaterialApp(
        theme: buildNahbarTheme(),
        home: Scaffold(body: InvoicesPage(state: state)),
      ),
    );
    await tester.pumpAndSettle();
  }

  testWidgets('Export downloads the DATEV batch of the previous month', (
    tester,
  ) async {
    final live = _live();
    addTearDown(live.state.dispose);
    await tester.runAsync(() => live.state.connect('office@matthias.de', 'pw'));
    await pump(tester, live.state, 1200);

    await tester.tap(find.text('Export'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('DATEV'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Herunterladen'));
    await tester.pumpAndSettle();

    final now = DateTime.now();
    expect(live.exports, [
      {
        'from': _day(DateTime(now.year, now.month - 1)),
        'to': _day(DateTime(now.year, now.month, 0)),
        'format': 'datev',
      },
    ]);
    expect(live.saved.single.name, 'EXTF_Buchungsstapel.csv');
    expect(find.text('Herunterladen'), findsNothing);
  });

  testWidgets('the export dialog fits 320 px', (tester) async {
    final live = _live();
    addTearDown(live.state.dispose);
    await tester.runAsync(() => live.state.connect('office@matthias.de', 'pw'));
    await pump(tester, live.state, 320);

    await tester.tap(find.text('Export'));
    await tester.pumpAndSettle();

    expect(find.text('Rechnungen exportieren'), findsOneWidget);
    expect(tester.takeException(), isNull);
  });

  testWidgets('demo mode has no export', (tester) async {
    final state = AppState();
    addTearDown(state.dispose);
    await pump(tester, state, 1200);

    final button = tester.widget<OutlinedButton>(
      find.ancestor(
        of: find.text('Export'),
        matching: find.byType(OutlinedButton),
      ),
    );
    expect(button.onPressed, isNull);
  });
}
