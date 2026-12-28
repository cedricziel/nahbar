import 'dart:convert';
import 'dart:typed_data';

import 'package:dio/dio.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/download.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/screens/dunning.dart';

import 'support/me.dart';

DunningItem _item(int level) => DunningItem(
  invoiceId: 'inv',
  number: 'RE-1',
  clientName: 'Werner Klein',
  payerName: 'Kasse',
  dueDate: DateTime(2026, 11, 14),
  daysOverdue: 20,
  totalCents: 10000,
  feesCents: 0,
  level: level,
  nextFeeCents: 0,
);

({AppState state, List<String> paths, List<String?> auth, List<Download> saved})
_live() {
  final paths = <String>[];
  final auth = <String?>[];
  final saved = <Download>[];
  final dio = Dio();
  final client = ApiClient(dio: dio, baseUrl: 'http://localhost:8080/api/v1');
  // Added after the client's own interceptor, so it sees the session header.
  dio.interceptors.add(
    InterceptorsWrapper(
      onRequest: (request, handler) {
        Response<dynamic> ok(dynamic data) =>
            Response(requestOptions: request, data: data);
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
          case '/schedule':
            return handler.resolve(ok({'assignments': []}));
        }
        if (request.path.endsWith('/pdf')) {
          paths.add(request.path);
          auth.add(request.headers['Authorization'] as String?);
          return handler.resolve(
            Response(
              requestOptions: request,
              data: Uint8List.fromList(utf8.encode('%PDF-1.4')),
              headers: Headers.fromMap({
                'content-type': ['application/pdf'],
                'content-disposition': [
                  'attachment; filename="Mahnung_RE-1_Stufe2.pdf"',
                ],
              }),
            ),
          );
        }
        handler.resolve(ok({'items': []}));
      },
    ),
  );
  final state = AppState(api: client, saver: (file) async => saved.add(file));
  return (state: state, paths: paths, auth: auth, saved: saved);
}

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  Future<void> pump(WidgetTester tester, Widget child) => tester.pumpWidget(
    MaterialApp(
      home: Scaffold(body: Center(child: child)),
    ),
  );

  // Story: mahnwesen: Mahnschreiben herunterladen
  testWidgets('the button downloads the letter of the current level', (
    tester,
  ) async {
    final live = _live();
    addTearDown(live.state.dispose);
    await tester.runAsync(() => live.state.connect('office@matthias.de', 'pw'));
    await pump(tester, DunningLetterButton(item: _item(2), state: live.state));

    await tester.tap(find.byTooltip('Mahnschreiben als PDF'));
    await tester.pumpAndSettle();

    expect(live.paths, ['/invoices/inv/dunning/2/pdf']);
    expect(live.auth, ['Bearer token']);
    expect(live.saved.single.name, 'Mahnung_RE-1_Stufe2.pdf');
  });

  testWidgets('there is no letter before the first dunning', (tester) async {
    final live = _live();
    addTearDown(live.state.dispose);
    await tester.runAsync(() => live.state.connect('office@matthias.de', 'pw'));
    await pump(tester, DunningLetterButton(item: _item(0), state: live.state));

    expect(find.byTooltip('Mahnschreiben als PDF'), findsNothing);
  });

  testWidgets('demo mode has no letters', (tester) async {
    final state = AppState();
    addTearDown(state.dispose);
    await pump(tester, DunningLetterButton(item: _item(1), state: state));

    expect(find.byTooltip('Mahnschreiben als PDF'), findsNothing);
  });
}
