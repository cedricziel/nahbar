import 'package:dio/dio.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:material_ui/material_ui.dart';
import 'package:nahbar/app_state.dart';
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
      case 'POST $_path/d1/signature':
        declarations.first.addAll({
          'signedAt': '2026-03-01T09:00:00Z',
          'documentId': 'doc',
        });
        return declarations.first;
      case 'GET $_path/d1/document':
        throw const FakeHttpError(404);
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
          MaterialApp(theme: buildNahbarTheme(), home: const ClientHomePage()),
        );
        await tester.pumpAndSettle();
        return backend;
      }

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
