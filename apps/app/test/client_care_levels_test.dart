import 'package:dio/dio.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:go_router/go_router.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:material_ui/material_ui.dart';
import 'package:nahbar/api_mapping.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/screens/client_care_levels.dart';
import 'package:nahbar/screens/clients.dart';
import 'package:nahbar/theme.dart';

import 'support/fake_api.dart';
import 'support/me.dart';

const _taken = 'Ab dem 01.05.2024 ist bereits Pflegegrad 3 eingetragen.';

class _Backend {
  _Backend(this.role, this.entries, {this.refuse});

  final String role;
  final List<Map<String, dynamic>> entries;
  final FakeHttpError? refuse;
  final sent = <String, Object?>{};
  late final api = FakeApi(_respond);

  Map<String, dynamic> get _client => {
    'id': 'c1',
    'firstName': 'Heinz',
    'lastName': 'Meier',
    'birthDate': '1940-01-01',
    'status': 'active',
    'careLevel': entries.first['careLevel'],
    'careLevelSince': entries.first['validFrom'],
  };

  Map<String, dynamic> _respond(RequestOptions request) {
    final key =
        '${request.method} ${request.uri.path.replaceFirst('/api/v1', '')}';
    if (request.method != 'GET') sent[key] = request.data;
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
        };
      case 'GET /clients':
        return {
          'items': [_client],
        };
      case 'GET /clients/c1' || 'PUT /clients/c1':
        return _client;
      case 'GET /clients/c1/care-levels':
        return {'items': entries};
      case 'POST /clients/c1/care-levels' || 'PUT /clients/c1/care-levels/e1':
        if (refuse != null) throw refuse!;
        final data = (request.data as Map).cast<String, dynamic>();
        if (request.method == 'PUT') entries.clear();
        entries.insert(0, {'id': 'new', ...data});
        return entries.first;
    }
    return {'items': []};
  }

  Future<void> signIn() async {
    final state = api.state();
    addTearDown(state.dispose);
    expect(await state.connect('p@x.de', 'pw'), isTrue, reason: state.error);
    appState = state;
  }
}

Map<String, dynamic> _entry(String id, int level, String? from) => {
  'id': id,
  'careLevel': level,
  'validFrom': from,
};

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  late AppState original;
  setUp(() => original = appState);
  tearDown(() => appState = original);

  for (final size in const [Size(320, 900), Size(1280, 900)]) {
    final at = '${size.width.toInt()} px';

    Future<void> pump(WidgetTester tester, Widget child) async {
      tester.view.physicalSize = size;
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);
      await tester.pumpWidget(
        MaterialApp(
          theme: buildNahbarTheme(),
          home: Scaffold(body: child),
        ),
      );
      await tester.pumpAndSettle();
    }

    Future<void> card(WidgetTester tester) => pump(
      tester,
      SingleChildScrollView(
        child: ClientCareLevelsCard(client: appState.clients.single),
      ),
    );

    // Story: pflegegradverlauf: Pflegegrad seit im Kopf
    testWidgets('the header names month and year at $at', (tester) async {
      final before = appState.clients.first;
      addTearDown(() => original.clients[0] = before);
      appState.clients[0] = clientFromJson({
        'id': 'c1',
        'firstName': 'Heinz',
        'lastName': 'Meier',
        'birthDate': '1940-01-01',
        'status': 'active',
        'careLevel': 3,
        'careLevelSince': '2024-05-01',
      });
      final router = GoRouter(
        routes: [
          GoRoute(
            path: '/',
            builder: (_, _) => const ClientDetailPage(clientId: 'c1'),
          ),
        ],
      );
      addTearDown(router.dispose);
      tester.view.physicalSize = size;
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);
      await tester.pumpWidget(
        MaterialApp.router(theme: buildNahbarTheme(), routerConfig: router),
      );
      await tester.pumpAndSettle();
      expect(
        find.textContaining('Pflegegrad 3 (seit 05/2024)'),
        findsOneWidget,
      );
      expect(tester.takeException(), isNull);
    });

    // Story: pflegegradverlauf: Beginn unbekannt
    testWidgets('an unknown first day can be added at $at', (tester) async {
      final backend = _Backend('office', [_entry('e1', 3, null)]);
      await tester.runAsync(backend.signIn);
      expect(appState.clients.single.careLevelShort, 'Pflegegrad 3');

      await card(tester);
      expect(find.text('Beginn unbekannt'), findsOneWidget);
      await tester.tap(find.text('Datum nachtragen'));
      await tester.pumpAndSettle();
      await tester.tap(find.textContaining('Gilt ab').last);
      await tester.pumpAndSettle();
      await tester.tap(find.text('OK'));
      await tester.pumpAndSettle();
      await tester.tap(find.text('Speichern'));
      await tester.pumpAndSettle();

      final today = DateUtils.dateOnly(DateTime.now());
      expect(backend.sent['PUT /clients/c1/care-levels/e1'], {
        'careLevel': 3,
        'validFrom': today.toIso8601String().substring(0, 10),
      });
      expect(find.text('ab ${dateDe(today)}'), findsOneWidget);
      expect(appState.clients.single.careLevelSince, today);
      expect(tester.takeException(), isNull);
    });

    testWidgets('a day that is taken is refused on the field at $at', (
      tester,
    ) async {
      await tester.runAsync(
        _Backend(
          'office',
          [_entry('e1', 3, '2024-05-01')],
          refuse: const FakeHttpError(422, {
            'error': _taken,
            'fields': {'validFrom': 'taken'},
            'messages': {'validFrom': _taken},
          }),
        ).signIn,
      );
      await card(tester);
      await tester.tap(find.byTooltip('Eintrag bearbeiten'));
      await tester.pumpAndSettle();
      await tester.tap(find.text('Ändern'));
      await tester.pumpAndSettle();
      await tester.tap(find.text('Speichern'));
      await tester.pumpAndSettle();
      expect(find.text(_taken), findsWidgets);
      expect(tester.takeException(), isNull);
    });

    // Story: pflegegradverlauf: Verlauf ohne Recht zum Bearbeiten
    testWidgets('a team lead reads the history only at $at', (tester) async {
      await tester.runAsync(
        _Backend('teamlead', [
          _entry('e2', 4, '2099-02-01'),
          _entry('e1', 3, '2024-05-01'),
          _entry('e0', 2, null),
        ]).signIn,
      );
      await card(tester);
      expect(find.text('ab 01.02.2099'), findsOneWidget);
      expect(find.text('künftig'), findsOneWidget);
      expect(find.text('Beginn unbekannt'), findsOneWidget);
      expect(
        tester.getTopLeft(find.text('Pflegegrad 4')).dy,
        lessThan(tester.getTopLeft(find.text('Pflegegrad 3')).dy),
      );
      expect(find.byTooltip('Eintrag bearbeiten'), findsNothing);
      expect(find.text('Datum nachtragen'), findsNothing);
      expect(find.byIcon(Icons.add), findsNothing);
      expect(tester.takeException(), isNull);
    });
  }

  test('saving the client leaves the Pflegegrad to its history', () async {
    final backend = _Backend('office', [_entry('e1', 3, '2024-05-01')]);
    await backend.signIn();
    await appState.updateClient(appState.clients.single);
    final sent = backend.sent['PUT /clients/c1']! as Map;
    expect(sent.keys, isNot(contains('careLevel')));
    expect(sent.keys, isNot(contains('careLevelSince')));
  });
}
