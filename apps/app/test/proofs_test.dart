import 'package:dio/dio.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/access.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/care_proof_model.dart';
import 'package:nahbar/screens/proofs.dart';
import 'package:nahbar/theme.dart';

import 'support/me.dart';

const _open = [
  {
    'clientId': 'c1',
    'clientName': 'Maria Fischer',
    'month': '2026-11',
    'status': 'offen',
    'visitCount': 5,
    'unsignedVisits': [
      {'id': 'v1', 'plannedStart': '2026-11-03T08:00:00Z'},
      {'id': 'v2', 'plannedStart': '2026-11-04T08:00:00Z'},
    ],
  },
  {
    'clientId': 'c2',
    'clientName': 'Karl Ohnenummer',
    'month': '2026-11',
    'status': 'offen',
    'visitCount': 1,
    'unsignedVisits': [
      {'id': 'v3', 'plannedStart': '2026-11-05T08:00:00Z'},
    ],
  },
];

class _Backend {
  final requests = <RequestOptions>[];

  /// The clients whose signature the office noted on paper.
  final noted = <String>{};

  AppState state() {
    final dio = Dio();
    dio.interceptors.add(
      InterceptorsWrapper(
        onRequest: (request, handler) {
          Response<dynamic> ok(dynamic data) =>
              Response(requestOptions: request, data: data);
          switch ('${request.method} ${request.path}') {
            case 'POST /auth/login':
              return handler.resolve(ok({'token': 'token'}));
            case 'GET /me':
              return handler.resolve(
                ok({
                  'id': 'user',
                  'name': 'Nicole Neumann',
                  'email': 'nicole@matthias.de',
                  ...meAccess('office'),
                  'tenantId': 'tenant',
                  'tenantName': 'Testbetrieb',
                  'team': '',
                }),
              );
            case 'GET /care-proofs':
              requests.add(request);
              return handler.resolve(
                ok({
                  'month': '2026-11',
                  'items': [
                    for (final p in _open)
                      if (!noted.contains(p['clientId'])) p,
                  ],
                }),
              );
            case 'PUT /clients/c1/care-proof/paper':
              requests.add(request);
              noted.add('c1');
              return handler.resolve(ok({'clientId': 'c1'}));
            case 'DELETE /clients/c1/care-proof/paper':
              requests.add(request);
              noted.remove('c1');
              return handler.resolve(ok({'clientId': 'c1'}));
          }
          handler.resolve(ok({'items': []}));
        },
      ),
    );
    return AppState(
      api: ApiClient(dio: dio, baseUrl: 'http://localhost:8080/api/v1'),
    );
  }
}

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  Future<_Backend> pump(WidgetTester tester, double width) async {
    tester.view.physicalSize = Size(width, 2400);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    final backend = _Backend();
    final state = backend.state();
    addTearDown(state.dispose);
    await tester.runAsync(() => state.connect('nicole@matthias.de', 'pw'));
    await tester.pumpWidget(
      MaterialApp(
        theme: buildNahbarTheme(),
        home: Scaffold(
          body: ProofsPage(state: state, initialMonth: DateTime(2026, 11)),
        ),
      ),
    );
    await tester.pumpAndSettle();
    return backend;
  }

  for (final width in [320.0, 1280.0]) {
    testWidgets('lists where signatures are missing at ${width.toInt()} px', (
      tester,
    ) async {
      final backend = await pump(tester, width);

      expect(find.text('November 2026'), findsOneWidget);
      expect(find.text('Maria Fischer'), findsOneWidget);
      expect(find.text('2 von 5 Einsätzen ohne Unterschrift'), findsOneWidget);
      expect(find.text('Karl Ohnenummer'), findsOneWidget);
      expect(backend.requests.single.queryParameters, {'month': '2026-11'});
      expect(tester.takeException(), isNull);
    });
  }

  testWidgets('notes a paper signature and can take it back', (tester) async {
    final backend = await pump(tester, 320);

    await tester.tap(find.text('Unterschrift liegt in Papierform vor').first);
    await tester.pumpAndSettle();

    expect(backend.requests.map((r) => r.method), ['GET', 'PUT', 'GET']);
    expect(backend.requests[1].queryParameters, {'month': '2026-11'});
    expect(find.text('Maria Fischer'), findsNothing);
    expect(find.text('Papierform für Maria Fischer vermerkt.'), findsOneWidget);

    await tester.tap(find.text('Rückgängig'));
    await tester.pumpAndSettle();

    expect(backend.requests.map((r) => r.method).skip(3), ['DELETE', 'GET']);
    expect(find.text('Maria Fischer'), findsOneWidget);
  });

  testWidgets('says so when nothing is missing', (tester) async {
    final backend = await pump(tester, 320);
    backend.noted.addAll(['c1', 'c2']);

    await tester.tap(find.byTooltip('Nächster Monat').first);
    await tester.pumpAndSettle();

    expect(find.text('Nichts offen'), findsOneWidget);
  });

  group('who may open the page', () {
    for (final (role, may) in [
      ('buero', true),
      ('pdl', true),
      ('teamleitung', true),
      ('betreuungskraft', false),
      ('kunde', false),
    ]) {
      test('$role ${may ? 'may' : 'may not'}', () {
        expect(mayOpen(Access.systemRole(role), '/proofs'), may);
      });
    }
  });

  group('what a client sends and reads', () {
    final sent = <RequestOptions>[];
    final api = ApiClient(
      dio: Dio()
        ..interceptors.add(
          InterceptorsWrapper(
            onRequest: (request, handler) {
              sent.add(request);
              handler.resolve(
                Response(
                  requestOptions: request,
                  data: request.path.endsWith('client-signature')
                      ? {
                          'id': 'v1',
                          'clientId': 'c1',
                          'clientName': 'Maria Fischer',
                          'plannedStart': '2026-11-03T08:00:00Z',
                          'plannedEnd': '2026-11-03T09:00:00Z',
                          'status': 'completed',
                          'signed': true,
                        }
                      : {
                          ..._open.first,
                          'signedAt': '2026-11-30T10:00:00Z',
                          'status': 'freigegeben',
                        },
                ),
              );
            },
          ),
        ),
      baseUrl: 'http://localhost:8080/api/v1',
    );

    test('a visit signature goes to the visit and counts as signed', () async {
      final visit = await api.signVisit('v1', 'data:image/png;base64,AA==');

      expect(sent.last.method, 'POST');
      expect(sent.last.path, '/visits/v1/client-signature');
      expect(sent.last.data, {'signatureData': 'data:image/png;base64,AA=='});
      expect(visit.signature, isTrue);
    });

    test('the month signature names the month', () async {
      final proof = await api.signCareProof(
        'c1',
        DateTime(2026, 11),
        'data:image/png;base64,AA==',
      );

      expect(sent.last.path, '/clients/c1/care-proof/signature');
      expect(sent.last.data, {
        'month': '2026-11',
        'signatureData': 'data:image/png;base64,AA==',
      });
      expect(proof.status, ProofStatus.signed);
      expect(proof.signedAt, isNotNull);
      expect(proof.canSignMonth, isFalse);
      expect(proof.signedVisits, 3);
    });
  });
}
