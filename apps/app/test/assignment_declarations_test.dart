import 'dart:typed_data';

import 'package:dio/dio.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:material_ui/material_ui.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/screens/assignment_declarations.dart';
import 'package:nahbar/screens/client_home.dart';
import 'package:nahbar/theme.dart';

import 'client_home_test.dart' show signOnThePad;
import 'support/fake_api.dart';
import 'support/me.dart';

const _path = '/clients/c1/assignment-declarations';
const _text =
    'Ich beauftrage die Pflegekasse, die mir zustehenden Leistungen nach '
    '§ 45b SGB XI ab dem 01.03.2026 bis auf Widerruf an die T.i.G. GmbH zu zahlen.';

Map<String, dynamic> _declaration({
  String id = 'd1',
  String budget = 'entlastung',
  bool digital = false,
  String? until,
  String? document,
  String? signedAt,
}) => {
  'id': id,
  'clientId': 'c1',
  'budget': budget,
  'source': digital ? 'digital' : 'paper',
  'validFrom': '2026-03-01',
  'validUntil': until,
  'documentId': document,
  'text': digital ? _text : '',
  'signedAt': signedAt,
  'signedVia': signedAt == null ? null : 'own_login',
};

/// A session of [role] whose API keeps the declarations of the client `c1`.
class _Backend {
  _Backend(this.role, this.declarations, {this.refuse});

  final String role;
  final List<Map<String, dynamic>> declarations;
  final FakeHttpError? refuse;
  final sent = <String, Object?>{};
  late final api = FakeApi(_respond);

  Map<String, dynamic> _respond(RequestOptions request) {
    final path = request.uri.path.replaceFirst('/api/v1', '');
    final key = '${request.method} $path';
    if (request.method != 'GET') {
      sent[key] = request.data;
      if (refuse != null && path.startsWith(_path)) throw refuse!;
    }
    switch (key) {
      case 'POST /auth/login':
        return {'token': 'token'};
      case 'GET /me':
        return {
          'id': 'u',
          'name': 'Test Person',
          'email': 'p@x.de',
          ...meAccess(role),
          'tenantId': 't',
          'tenantName': 'Betrieb',
          'team': 'Team A',
          if (role == 'client') 'clientId': 'c1',
        };
      case 'GET /clients':
        return {
          'items': [
            {
              'id': 'c1',
              'firstName': 'Erna',
              'lastName': 'Meier',
              'birthDate': '1940-01-01',
              'status': 'active',
            },
          ],
        };
      case 'GET $_path':
        return {'items': declarations};
      case 'POST $_path':
        final data = (request.data as Map).cast<String, dynamic>();
        declarations.add({
          ..._declaration(id: 'new', digital: data['source'] == 'digital'),
          ...data,
        });
        return declarations.last;
      case 'POST $_path/d1/signature':
        declarations.first.addAll({
          'signedAt': '2026-03-01T09:00:00Z',
          'documentId': 'doc',
        });
        return declarations.first;
      case 'POST $_path/d1/withdrawal':
        declarations.first.addAll((request.data as Map).cast());
        return declarations.first;
      case 'POST /clients/c1/documents':
        declarations.first['documentId'] = 'doc';
        return {'id': 'doc', 'kind': 'abtretung'};
      case 'GET $_path/d1/document':
        throw const FakeHttpError(404);
      case 'DELETE $_path/d1':
        declarations.clear();
        return {};
    }
    return {'items': []};
  }
}

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  late AppState original;
  setUp(() => original = appState);
  tearDown(() => appState = original);

  for (final width in [320.0, 1280.0]) {
    group('at ${width.toInt()} px', () {
      Future<_Backend> open(
        WidgetTester tester,
        List<Map<String, dynamic>> declarations, {
        String role = 'office',
        FakeHttpError? refuse,
      }) async {
        final backend = _Backend(role, [...declarations], refuse: refuse);
        final state = backend.api.state();
        addTearDown(state.dispose);
        expect(
          await tester.runAsync(() => state.connect('p@x.de', 'pw')),
          isTrue,
          reason: state.error,
        );
        appState = state;
        tester.view.physicalSize = Size(width, 2000);
        tester.view.devicePixelRatio = 1;
        addTearDown(tester.view.reset);
        await tester.pumpWidget(
          MaterialApp(
            theme: buildNahbarTheme(),
            home: role == 'client'
                ? const ClientHomePage()
                : Scaffold(
                    body: SingleChildScrollView(
                      child: AssignmentDeclarationsCard(
                        client: appState.clients.single,
                        pickDocument: () async => (
                          name: 'abtretung.pdf',
                          bytes: Uint8List.fromList('%PDF-1.7'.codeUnits),
                        ),
                      ),
                    ),
                  ),
          ),
        );
        await tester.pumpAndSettle();
        return backend;
      }

      Future<void> choose(WidgetTester tester, String action) async {
        await tester.tap(find.byTooltip('Erklärung bearbeiten'));
        await tester.pumpAndSettle();
        await tester.tap(find.text(action));
        await tester.pumpAndSettle();
      }

      // Story: abtretung-bei-unterschrift: Übersicht je Budget
      testWidgets('shows validity and document per budget', (tester) async {
        await open(tester, [
          _declaration(until: '2026-12-31'),
          _declaration(
            id: 'd2',
            budget: 'verhinderung',
            digital: true,
            document: 'doc',
            signedAt: '2026-03-01T09:00:00Z',
          ),
        ]);

        expect(find.text('Papier · 01.03.2026 bis 31.12.2026'), findsOne);
        expect(find.text('Dokument fehlt'), findsOne);
        expect(find.text('Digital · ab 01.03.2026'), findsOne);
        expect(find.text('Umwandlungsanspruch (§ 45a)'), findsOne);
        expect(find.text('Keine Erklärung hinterlegt.'), findsOne);
        expect(tester.takeException(), isNull);
      });

      // Story: abtretung-bei-unterschrift: Teamleitung sieht die Erklärungen nur
      testWidgets('Teamleitung cannot change anything', (tester) async {
        await open(tester, [_declaration()], role: 'teamlead');

        expect(find.text('Papier · ab 01.03.2026'), findsOne);
        expect(find.byTooltip('Erklärung bearbeiten'), findsNothing);
        expect(find.widgetWithText(TextButton, 'Erklärung'), findsNothing);
      });

      testWidgets('the office prepares a digital declaration', (tester) async {
        final backend = await open(tester, []);
        await tester.tap(find.widgetWithText(TextButton, 'Erklärung'));
        await tester.pumpAndSettle();

        await tester.tap(find.widgetWithText(FilledButton, 'Anlegen'));
        await tester.pumpAndSettle();
        expect(find.text('Pflichtfeld'), findsOne);
        expect(backend.sent, isNot(contains('POST $_path')));

        await tester.tap(find.textContaining('Gültig ab'));
        await tester.pumpAndSettle();
        await tester.tap(find.text('OK'));
        await tester.pumpAndSettle();
        await tester.tap(find.widgetWithText(FilledButton, 'Anlegen'));
        await tester.pumpAndSettle();

        final sent = backend.sent['POST $_path'] as Map;
        expect(sent['source'], 'digital');
        expect(sent['budget'], 'entlastung');
        expect(sent['validFrom'], isNotNull);
        expect(find.text('Unterschrift fehlt'), findsOne);
        expect(tester.takeException(), isNull);
      });

      testWidgets('the client signs on the device of the office', (
        tester,
      ) async {
        final backend = await open(tester, [_declaration(digital: true)]);
        await choose(tester, 'Auf diesem Gerät unterschreiben');
        expect(find.text(_text), findsOne);
        await signOnThePad(tester);

        final sent = backend.sent['POST $_path/d1/signature'] as Map;
        expect(sent['signatureData'], startsWith('data:image/png;base64,'));
        expect(find.text('Unterschrift fehlt'), findsNothing);
      });

      testWidgets('an unsigned declaration is deleted after a question', (
        tester,
      ) async {
        final backend = await open(tester, [_declaration(digital: true)]);
        await choose(tester, 'Löschen');
        await tester.tap(find.widgetWithText(FilledButton, 'Löschen'));
        await tester.pumpAndSettle();

        expect(backend.sent, contains('DELETE $_path/d1'));
        expect(find.text('Keine Erklärung hinterlegt.'), findsNWidgets(3));
      });

      testWidgets('the office uploads the paper declaration', (tester) async {
        final backend = await open(tester, [_declaration()]);
        await choose(tester, 'Dokument hochladen');

        expect(
          backend.api.calls,
          contains(
            'POST /api/v1/clients/c1/documents?kind=abtretung&declarationId=d1',
          ),
        );
        expect(find.text('Dokument fehlt'), findsNothing);
      });

      // Story: abtretung-bei-unterschrift: Widerruf auf der Kundenseite
      testWidgets('the office withdraws a declaration', (tester) async {
        final backend = await open(tester, [_declaration(document: 'doc')]);
        await choose(tester, 'Widerrufen');
        await tester.tap(find.textContaining('Letzter gültiger Tag'));
        await tester.pumpAndSettle();
        await tester.tap(find.text('OK'));
        await tester.pumpAndSettle();
        await tester.tap(find.widgetWithText(FilledButton, 'Speichern'));
        await tester.pumpAndSettle();

        final until =
            (backend.sent['POST $_path/d1/withdrawal'] as Map)['validUntil'];
        expect(
          find.text('Papier · 01.03.2026 bis ${dateDe(DateTime.parse(until))}'),
          findsOne,
        );
      });

      testWidgets('a refused declaration keeps the dialog open', (
        tester,
      ) async {
        await open(
          tester,
          [],
          refuse: const FakeHttpError(409, {
            'message': 'Für dieses Budget gilt schon eine Erklärung.',
          }),
        );
        await tester.tap(find.widgetWithText(TextButton, 'Erklärung'));
        await tester.pumpAndSettle();
        await tester.tap(find.textContaining('Gültig ab'));
        await tester.pumpAndSettle();
        await tester.tap(find.text('OK'));
        await tester.pumpAndSettle();
        await tester.tap(find.widgetWithText(FilledButton, 'Anlegen'));
        await tester.pumpAndSettle();

        expect(find.text('Abtretungserklärung anlegen'), findsOne);
        expect(find.textContaining('gilt schon eine Erklärung'), findsOne);
      });

      // Story: abtretung-bei-unterschrift: Kunde unterschreibt in der Kundenansicht
      testWidgets('the client signs in the own login', (tester) async {
        final backend = await open(tester, [
          _declaration(digital: true),
        ], role: 'client');
        expect(find.text(_text), findsOne);
        await tester.tap(find.text('Erklärung unterschreiben'));
        await tester.pumpAndSettle();
        await signOnThePad(tester);

        expect(backend.sent, contains('POST $_path/d1/signature'));
        expect(find.text('Erklärung unterschreiben'), findsNothing);
        await tester.tap(find.text('Dokument herunterladen'));
        await tester.pumpAndSettle();
        expect(backend.api.calls, contains('GET /api/v1$_path/d1/document'));
        expect(tester.takeException(), isNull);
      });
    });
  }
}
