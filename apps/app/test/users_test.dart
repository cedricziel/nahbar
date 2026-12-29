import 'package:dio/dio.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/access.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/screens/users.dart';
import 'package:nahbar/widgets.dart';

import 'support/fake_api.dart';
import 'support/search_select.dart';

/// A login as the API sends it: with one legacy [role], or with [roles] as
/// an API with several roles per login does.
Map<String, dynamic> _user(
  String id,
  String name, {
  String role = 'field',
  List<Map<String, dynamic>>? roles,
  String? clientId,
  bool active = true,
  bool hasPassword = true,
  String? linkExpiresAt,
  bool manageable = true,
}) => {
  'id': id,
  'email': '$id@example.de',
  'name': name,
  if (roles != null) 'roles': roles else 'role': role,
  'team': '',
  'employeeId': clientId == null ? 'e-$id' : null,
  'clientId': clientId,
  'active': active,
  'hasPassword': hasPassword,
  'linkExpiresAt': linkExpiresAt,
  'createdAt': '2026-12-01T09:00:00Z',
  'manageable': manageable,
};

Map<String, dynamic> _ref(String key, String name, {bool system = true}) => {
  'key': key,
  'name': name,
  'system': system,
};

Map<String, dynamic> _role(
  String key,
  String name,
  List<String> permissions, {
  String kind = 'personal',
  bool system = true,
}) => {
  'key': key,
  'name': name,
  'kind': kind,
  'system': system,
  'permissions': permissions,
  'userCount': 0,
};

final _roles = [
  _role('buero', 'Admin', permissionModules.keys.toList()),
  _role('teamleitung', 'Teamleitung', ['uebersicht.lesen:team']),
  _role('betreuungskraft', 'Betreuungskraft', ['einsaetze.lesen:eigene']),
  _role('kunde', 'Kunde', ['rechnungen.lesen:eigene'], kind: 'kunde'),
  _role('abrechnung', 'Abrechnungskraft', [
    'rechnungen.lesen:alle',
    'mandant.verwalten',
  ], system: false),
];

const _link = {
  'token': 'geheim-123',
  'purpose': 'invite',
  'expiresAt': '2026-12-07T10:00:00Z',
};

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  late List<String> bodies;
  late String? copied;

  setUp(() {
    bodies = [];
    copied = null;
    TestDefaultBinaryMessengerBinding.instance.defaultBinaryMessenger
        .setMockMethodCallHandler(SystemChannels.platform, (call) async {
          if (call.method == 'Clipboard.setData') {
            copied = (call.arguments as Map)['text'] as String;
          }
          return null;
        });
  });

  /// The API of a tenant. [rolesApi] false answers as an API before
  /// `/roles`; [refuse] answers role changes with that error.
  FakeApi api({
    bool rolesApi = true,
    FakeHttpError? refuse,
    Map<String, String>? delivery,
  }) => FakeApi((RequestOptions request) {
    if (request.method != 'GET') {
      bodies.add('${request.method} ${request.path} ${request.data}');
    }
    final route = '${request.method} ${request.uri.path}';
    if (route.startsWith('PUT') && refuse != null) throw refuse;
    if (!rolesApi && route.contains('roles')) {
      throw const FakeHttpError(404);
    }
    return switch (route) {
      'GET /api/v1/users' => {
        'items': [
          _user('u1', 'Anna Büro', role: 'office', manageable: false),
          _user(
            'u2',
            'Ben Feld',
            roles: [_ref('betreuungskraft', 'Betreuungskraft')],
          ),
          _user('u3', 'Cem Gesperrt', active: false),
          _user(
            'u4',
            'Dora Neu',
            hasPassword: false,
            linkExpiresAt: '2026-12-07T11:00:00',
          ),
          _user('u6', 'Klara Kundin', role: 'client', clientId: 'c1'),
        ],
      },
      'GET /api/v1/roles' => {'items': _roles},
      'POST /api/v1/users' => {
        'user': _user('u5', 'Erika Muster', hasPassword: false),
        if (delivery == null) 'link': _link else 'delivery': delivery,
      },
      'POST /api/v1/users/u4/invitation' => {
        'delivery': {'email': 'sent', 'sms': 'missing'},
      },
      'PUT /api/v1/users/u2/roles' ||
      'PUT /api/v1/users/u2/role' => _user('u2', 'Ben Feld'),
      'POST /api/v1/users/u2/block' => _user('u2', 'Ben Feld', active: false),
      'POST /api/v1/users/u2/password-reset' => {..._link, 'purpose': 'reset'},
      _ => throw StateError('unexpected ${request.method} ${request.path}'),
    };
  });

  Future<void> pump(
    WidgetTester tester,
    AppState state, {
    double width = 1280,
  }) async {
    tester.view.physicalSize = Size(width, 1400);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    await tester.pumpWidget(
      MaterialApp(
        home: Scaffold(
          body: SingleChildScrollView(child: UsersCard(state: state)),
        ),
      ),
    );
    await tester.pumpAndSettle();
  }

  Future<void> openMenu(WidgetTester tester, String name, String item) async {
    await tester.tap(find.byTooltip('Aktionen für $name'));
    await tester.pumpAndSettle();
    await tester.tap(find.text(item).last);
    await tester.pumpAndSettle();
  }

  Iterable<String> offered(WidgetTester tester) sync* {
    final field = tester.widget<SearchSelect<String>>(
      find.descendant(
        of: find.byType(RolePicker),
        matching: find.byType(SearchSelect<String>),
      ),
    );
    yield* field.options.values;
    yield* tester
        .widgetList<InputChip>(find.byType(InputChip))
        .map((chip) => (chip.label as Text).data!);
  }

  Future<void> chooseRole(WidgetTester tester, String name) => searchAndSelect(
    tester,
    find.descendant(
      of: find.byType(RolePicker),
      matching: find.byType(TextField),
    ),
    name,
  );

  final email = find.widgetWithText(
    TextField,
    'E-Mail-Adresse für die Anmeldung',
  );

  for (final width in [320.0, 1280.0]) {
    testWidgets('lists logins with roles as chips at ${width.toInt()} px', (
      tester,
    ) async {
      await pump(tester, api().state(), width: width);

      expect(find.text('Admin'), findsOneWidget);
      expect(find.text('Betreuungskraft'), findsNWidgets(3));
      expect(find.text('Gesperrt'), findsOneWidget);
      expect(find.text('Link offen bis 07.12.2026, 11:00'), findsOneWidget);
      // Only logins the API marks as manageable get an action menu.
      expect(find.byTooltip('Aktionen für Anna Büro'), findsNothing);
      expect(find.byTooltip('Aktionen für Ben Feld'), findsOneWidget);

      await openMenu(tester, 'Ben Feld', 'Rollen ändern');
      await chooseRole(tester, 'Teamleitung');
      expect(find.widgetWithText(InputChip, 'Teamleitung'), findsOneWidget);
      expect(tester.takeException(), isNull);
    });
  }

  test('reads a login with a legacy role or with several roles', () {
    final legacy = UserAccount.fromJson(_user('u1', 'Anna', role: 'teamlead'));
    expect(legacy.roles.map((r) => (r.key, r.name, r.system)), [
      ('teamleitung', 'Teamleitung', true),
    ]);

    final several = UserAccount.fromJson(
      _user(
        'u2',
        'Ben',
        roles: [
          _ref('teamleitung', 'Teamleitung'),
          _ref('abrechnung', 'Abrechnungskraft', system: false),
        ],
      ),
    );
    expect(several.roles.map((r) => r.key), ['teamleitung', 'abrechnung']);
    expect(several.roles.last.system, isFalse);
    expect(several.kind, 'personal');
  });

  testWidgets('assigns two roles to a login', (tester) async {
    await pump(tester, api().state());

    await openMenu(tester, 'Ben Feld', 'Rollen ändern');
    await chooseRole(tester, 'Teamleitung');
    await tester.tap(find.text('Speichern'));
    await tester.pumpAndSettle();

    expect(bodies, [
      'PUT /users/u2/roles {roles: [betreuungskraft, teamleitung]}',
    ]);
    expect(find.text('Rollen von Ben Feld'), findsNothing);
  });

  testWidgets('an API without several roles takes one the old way', (
    tester,
  ) async {
    await pump(tester, api(rolesApi: false).state());

    await openMenu(tester, 'Ben Feld', 'Rollen ändern');
    await chooseRole(tester, 'Teamleitung');
    await tester.tap(find.text('Speichern'));
    await tester.pumpAndSettle();

    expect(bodies, [
      'PUT /users/u2/roles {roles: [teamleitung]}',
      'PUT /users/u2/role {role: teamlead}',
    ]);
  });

  testWidgets('offers only roles of the login kind', (tester) async {
    await pump(tester, api().state());

    await openMenu(tester, 'Klara Kundin', 'Rollen ändern');
    expect(offered(tester), ['Kunde']);
  });

  testWidgets('hides roles beyond the own rights', (tester) async {
    final state = api().state()..openDemo(access: Access.systemRole('pdl'));
    await pump(tester, state);

    await openMenu(tester, 'Ben Feld', 'Rollen ändern');
    expect(offered(tester), ['Teamleitung', 'Betreuungskraft']);
  });

  for (final (refusal, text) in [
    (
      const FakeHttpError(409, {'reason': 'last_office'}),
      'Mindestens ein aktiver Zugang muss die Rolle „Admin“ '
          'behalten.',
    ),
    (
      const FakeHttpError(400, {'reason': 'role_kind'}),
      'Diese Rollen passen nicht zum Zugang: Kundenzugänge erhalten nur '
          'Kundenrollen, alle anderen nur Rollen für Personal.',
    ),
  ]) {
    testWidgets('explains ${refusal.body['reason']} in German', (tester) async {
      await pump(tester, api(refuse: refusal).state());

      await openMenu(tester, 'Ben Feld', 'Rollen ändern');
      await tester.tap(find.text('Speichern'));
      await tester.pumpAndSettle();

      expect(find.text(text), findsOneWidget);
    });
  }

  testWidgets('a new login gets several roles and shows its link once', (
    tester,
  ) async {
    final state = api().state();
    await pump(tester, state);

    await tester.tap(find.text('Zugang anlegen'));
    await tester.pumpAndSettle();
    expect(
      offered(tester),
      unorderedEquals([
        'Admin',
        'Teamleitung',
        'Betreuungskraft',
        'Abrechnungskraft',
      ]),
    );
    final employee = state.employees.first;
    await searchAndSelect(
      tester,
      find.widgetWithText(TextField, 'Mitarbeiter:in'),
      employee.name,
    );
    await chooseRole(tester, 'Abrechnungskraft');
    await tester.enterText(email, ' neu@example.de ');
    await tester.tap(find.widgetWithText(FilledButton, 'Zugang anlegen'));
    await tester.pumpAndSettle();

    expect(bodies, [
      'POST /users {email: neu@example.de, roles: [betreuungskraft, '
          'abrechnung], employeeId: ${employee.id}}',
    ]);
    expect(find.text('Einladungslink'), findsOneWidget);
    final link = tester
        .widget<SelectableText>(find.byKey(const Key('password-link')))
        .data!;
    expect(Uri.parse(link).path, '/passwort-festlegen');
    expect(Uri.parse(link).queryParameters['token'], 'geheim-123');

    await tester.tap(find.text('Link kopieren'));
    expect(copied, link);
    await tester.tap(find.text('Fertig'));
    await tester.pumpAndSettle();
    expect(find.text('Einladungslink'), findsNothing);
  });

  testWidgets('a client login gets a client role', (tester) async {
    final state = api().state();
    await pump(tester, state);

    await tester.tap(find.text('Zugang anlegen'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Kundenzugang'));
    await tester.pumpAndSettle();
    expect(offered(tester), ['Kunde']);
    final client = state.clients.firstWhere((c) => c.id != 'c1');
    await searchAndSelect(
      tester,
      find.widgetWithText(TextField, 'Kundin/Kunde'),
      client.name,
    );
    await tester.enterText(email, 'k@example.de');
    await tester.tap(find.widgetWithText(FilledButton, 'Zugang anlegen'));
    await tester.pumpAndSettle();

    // One system role goes out as the legacy name both APIs accept.
    expect(bodies, [
      'POST /users {email: k@example.de, role: client, clientId: ${client.id}}',
    ]);
  });

  testWidgets('blocking asks first and then calls the API', (tester) async {
    await pump(tester, api().state());

    await openMenu(tester, 'Ben Feld', 'Sperren');
    expect(find.text('Zugang sperren?'), findsOneWidget);
    await tester.tap(find.widgetWithText(FilledButton, 'Sperren'));
    await tester.pumpAndSettle();

    expect(bodies, ['POST /users/u2/block {}']);
  });

  testWidgets('a reset shows the reset link', (tester) async {
    await pump(tester, api().state());

    await openMenu(tester, 'Ben Feld', 'Passwort zurücksetzen');
    await tester.tap(find.widgetWithText(FilledButton, 'Zurücksetzen'));
    await tester.pumpAndSettle();

    expect(bodies, ['POST /users/u2/password-reset {}']);
    expect(find.text('Link zum Zurücksetzen'), findsOneWidget);
  });

  testWidgets('shows partial delivery without a link at 320 px', (
    tester,
  ) async {
    final state = api(delivery: {'email': 'sent', 'sms': 'failed'}).state();
    await pump(tester, state, width: 320);

    await tester.tap(find.text('Zugang anlegen'));
    await tester.pumpAndSettle();
    await searchAndSelect(
      tester,
      find.widgetWithText(TextField, 'Mitarbeiter:in'),
      state.employees.first.name,
    );
    await tester.enterText(email, 'neu@example.de');
    await tester.tap(find.widgetWithText(FilledButton, 'Zugang anlegen'));
    await tester.pumpAndSettle();

    expect(find.text('E-Mail · Gesendet'), findsOneWidget);
    expect(find.text('SMS · Fehlgeschlagen'), findsOneWidget);
    expect(find.byKey(const Key('password-link')), findsNothing);
    expect(tester.takeException(), isNull);
  });

  testWidgets('resends a pending invitation at 320 px', (tester) async {
    await pump(tester, api().state(), width: 320);

    await openMenu(tester, 'Dora Neu', 'Einladung erneut senden');
    await tester.tap(find.widgetWithText(FilledButton, 'Erneut senden'));
    await tester.pumpAndSettle();

    expect(bodies, ['POST /users/u4/invitation {}']);
    expect(find.text('E-Mail · Gesendet'), findsOneWidget);
    expect(find.text('SMS · Nicht hinterlegt'), findsOneWidget);
    expect(find.byKey(const Key('password-link')), findsNothing);
    expect(tester.takeException(), isNull);
  });

  testWidgets('anonymises a blocked staff login without employee', (
    tester,
  ) async {
    final state = FakeApi((RequestOptions request) {
      if (request.method != 'GET') {
        bodies.add('${request.method} ${request.path} ${request.data}');
      }
      return switch ('${request.method} ${request.uri.path}') {
        'GET /api/v1/users' => {
          'items': [
            {..._user('u7', 'Aylin Alt', active: false), 'employeeId': null},
          ],
        },
        'GET /api/v1/roles' => {'items': _roles},
        'POST /api/v1/users/u7/anonymize' => <String, dynamic>{},
        _ => throw StateError('unexpected ${request.method} ${request.path}'),
      };
    }).state();
    await pump(tester, state, width: 320);

    await openMenu(tester, 'Aylin Alt', 'Anonymisieren');
    expect(find.textContaining('ausgeschriebene Namen'), findsOneWidget);
    final confirm = find.widgetWithText(FilledButton, 'Anonymisieren');
    expect(tester.widget<FilledButton>(confirm).onPressed, isNull);
    await tester.enterText(
      find.byKey(const ValueKey('anonymise-confirm')),
      'Aylin Alt',
    );
    await tester.pump();
    await tester.tap(confirm);
    await tester.pumpAndSettle();

    expect(bodies, ['POST /users/u7/anonymize {confirmName: Aylin Alt}']);
    expect(tester.takeException(), isNull);
  });

  // Anonymising takes no less than unblocking.
  testWidgets('a login one may not manage cannot be anonymised', (
    tester,
  ) async {
    final state = FakeApi((RequestOptions request) {
      return switch ('${request.method} ${request.uri.path}') {
        'GET /api/v1/users' => {
          'items': [
            {
              ..._user('u7', 'Aylin Alt', active: false, manageable: false),
              'employeeId': null,
            },
          ],
        },
        'GET /api/v1/roles' => {'items': _roles},
        _ => throw StateError('unexpected ${request.method} ${request.path}'),
      };
    }).state();
    await pump(tester, state, width: 320);

    expect(find.text('Aylin Alt'), findsOneWidget);
    expect(find.byTooltip('Aktionen für Aylin Alt'), findsNothing);
  });

  test('a name is confirmed whatever its spacing', () {
    expect(confirmsName(' Anna  Becker ', 'Anna Becker'), isTrue);
    expect(confirmsName('Anna Becker', 'Anna  Becker '), isTrue);
    expect(confirmsName('Anna', 'Anna Becker'), isFalse);
  });

  test('a link points at the set-password page of the app', () {
    final link = PasswordLink.fromJson(_link);
    expect(
      link.url(Uri.parse('https://nahbar.example/dashboard#x')).toString(),
      'https://nahbar.example/passwort-festlegen?token=geheim-123',
    );
  });
}
