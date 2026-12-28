import 'package:dio/dio.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/access.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/screens/roles.dart';
import 'package:nahbar/screens/settings.dart';
import 'package:nahbar/theme.dart';

import 'support/fake_api.dart';

const _catalog = {
  'items': [
    {
      'key': 'kern',
      'name': 'Kern',
      'permissions': [
        {
          'key': 'uebersicht.lesen',
          'name': 'Übersicht ansehen',
          'scopes': ['alle', 'team', 'eigene'],
        },
        {
          'key': 'zugaenge.verwalten',
          'name': 'Zugänge verwalten',
          'scopes': [],
        },
        {
          'key': 'verguetung.lesen',
          'name': 'Löhne ansehen',
          'scopes': ['alle', 'team'],
        },
      ],
    },
    {
      'key': 'abrechnung',
      'name': 'Abrechnung',
      'permissions': [
        {
          'key': 'rechnungen.lesen',
          'name': 'Rechnungen ansehen',
          'scopes': ['alle', 'eigene'],
        },
        {
          'key': 'rechnungen.erstellen',
          'name': 'Rechnungen erstellen',
          'scopes': [],
        },
      ],
    },
  ],
  'scopes': [
    {'key': 'alle', 'name': 'Alle'},
    {'key': 'team', 'name': 'Eigene Teams'},
    {'key': 'eigene', 'name': 'Nur eigene'},
  ],
};

const _pdl = {
  'key': 'pdl',
  'name': 'Pflegedienstleitung',
  'kind': 'personal',
  'system': true,
  'permissions': ['uebersicht.lesen:alle', 'zugaenge.verwalten'],
  'userCount': 1,
};

const _billing = {
  'key': 'abrechnung',
  'name': 'Abrechnungskraft',
  'kind': 'personal',
  'system': false,
  'permissions': ['rechnungen.lesen:alle'],
  'userCount': 2,
};

ApiUser _me(List<String> permissions) => ApiUser.fromJson({
  'id': 'me',
  'name': 'Ich',
  'email': 'ich@example.invalid',
  'kind': 'personal',
  'permissions': permissions,
  'modules': allModules.toList(),
  'tenantId': 't',
  'tenantName': 'Test',
  'team': '',
});

final _everything = permissionModules.keys.toList();

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  late List<String> bodies;
  setUp(() => bodies = []);

  /// A signed-in state whose API answers with [respond] before the defaults.
  AppState signedIn({
    List<String>? permissions,
    Object? Function(RequestOptions request)? respond,
  }) {
    final state = FakeApi((request) {
      if (request.method != 'GET') {
        bodies.add('${request.method} ${request.path} ${request.data ?? ''}');
      }
      if (respond?.call(request) case final Map<String, dynamic> data) {
        return data;
      }
      return switch ('${request.method} ${request.path}') {
        'GET /permissions' => _catalog,
        'GET /roles' => {
          'items': [_pdl, _billing],
        },
        'POST /roles' => {..._billing, ...request.data as Map<String, dynamic>},
        _ => {'items': []},
      };
    }).state();
    state.currentUser = _me(permissions ?? _everything);
    addTearDown(state.dispose);
    return state;
  }

  Future<void> pumpPage(
    WidgetTester tester,
    Widget body, {
    double width = 1280,
  }) async {
    tester.view.physicalSize = Size(width, 2400);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    await tester.pumpWidget(
      MaterialApp(
        theme: buildNahbarTheme(),
        home: Scaffold(body: body),
      ),
    );
    await tester.pumpAndSettle();
  }

  Future<void> pump(
    WidgetTester tester,
    AppState state, {
    double width = 1280,
  }) => pumpPage(
    tester,
    SingleChildScrollView(child: RolesCard(state: state)),
    width: width,
  );

  Future<void> expand(WidgetTester tester, String text) async {
    await tester.ensureVisible(find.text(text).last);
    await tester.tap(find.text(text).last);
    await tester.pumpAndSettle();
  }

  group('the Rollen tab', () {
    late AppState original;
    setUp(() => original = appState);
    tearDown(() => appState = original);

    Future<void> showSettings(WidgetTester tester, List<String> perms) async {
      appState = signedIn(permissions: perms);
      await pumpPage(tester, const SettingsPage());
    }

    testWidgets('shows with rollen.verwalten', (tester) async {
      await showSettings(tester, _everything);
      expect(find.widgetWithText(Tab, 'Rollen'), findsOneWidget);
    });

    testWidgets('stays hidden without it', (tester) async {
      await showSettings(tester, [
        for (final p in _everything)
          if (p != 'rollen.verwalten') p,
      ]);
      expect(find.widgetWithText(Tab, 'Rollen'), findsNothing);
      expect(mayOpen(appState.access, '/settings/roles'), isFalse);
    });
  });

  for (final width in [320.0, 1280.0]) {
    testWidgets('lists roles with kind, users and scopes at ${width.toInt()} '
        'px', (tester) async {
      final state = signedIn(
        respond: (request) => request.path == '/roles'
            ? {
                'items': [
                  for (final (key, name) in [
                    ('buero', 'Admin'),
                    ('verwaltung', 'Verwaltung'),
                    ('geschaeftsfuehrung', 'Geschäftsführung'),
                  ])
                    {..._pdl, 'key': key, 'name': name},
                  _pdl,
                  _billing,
                ],
              }
            : null,
      );
      await pump(tester, state, width: width);

      for (final name in ['Admin', 'Verwaltung', 'Geschäftsführung']) {
        expect(find.text(name), findsOneWidget);
      }
      expect(find.text('Systemrolle'), findsNWidgets(4));
      expect(find.text('Eigene Rolle'), findsOneWidget);
      expect(find.text('Personal · 2 Zugänge'), findsOneWidget);
      await expand(tester, 'Pflegedienstleitung');
      expect(find.text('Übersicht ansehen · Alle'), findsOneWidget);
      expect(find.text('Zugänge verwalten'), findsOneWidget);

      await tester.tap(find.text('Rolle anlegen'));
      await tester.pumpAndSettle();
      await expand(tester, 'Abrechnung');
      expect(
        find.byKey(const ValueKey('permission-rechnungen.lesen')),
        findsOneWidget,
      );
      expect(tester.takeException(), isNull);
    });
  }

  testWidgets('a system role is read-only and copies into a custom role', (
    tester,
  ) async {
    await pump(tester, signedIn());
    await expand(tester, 'Pflegedienstleitung');

    final tile = find.byKey(const ValueKey('role-pdl'));
    expect(
      find.descendant(of: tile, matching: find.text('Bearbeiten')),
      findsNothing,
    );
    expect(
      find.descendant(of: tile, matching: find.text('Löschen')),
      findsNothing,
    );
    await tester.tap(find.text('Als eigene Rolle kopieren'));
    await tester.pumpAndSettle();

    expect(find.text('Kopie von Pflegedienstleitung'), findsOneWidget);
    await tester.tap(find.widgetWithText(FilledButton, 'Rolle anlegen'));
    await tester.pumpAndSettle();
    expect(bodies, [
      'POST /roles {key: kopie-von-pflegedienstleitung, '
          'name: Kopie von Pflegedienstleitung, kind: personal, '
          'permissions: [uebersicht.lesen:alle, zugaenge.verwalten]}',
    ]);
  });

  testWidgets('creates a custom role, widening a scope', (tester) async {
    await pump(tester, signedIn());

    await tester.tap(find.text('Rolle anlegen'));
    await tester.pumpAndSettle();
    await tester.enterText(
      find.widgetWithText(TextField, 'Name'),
      'Abrechnungskraft Süd',
    );
    await expand(tester, 'Abrechnung');
    await tester.tap(find.text('Rechnungen ansehen'));
    await tester.tap(find.text('Rechnungen erstellen'));
    await tester.pumpAndSettle();
    final scope = find.byKey(const ValueKey('scope-rechnungen.lesen'));
    expect(tester.widget<DropdownButton<Scope>>(scope).value, Scope.eigene);
    await tester.tap(scope);
    await tester.pumpAndSettle();
    await tester.tap(find.text('Alle').last);
    await tester.pumpAndSettle();
    await tester.tap(find.widgetWithText(FilledButton, 'Rolle anlegen'));
    await tester.pumpAndSettle();

    expect(bodies, [
      'POST /roles {key: abrechnungskraft-sued, name: Abrechnungskraft Süd, '
          'kind: personal, '
          'permissions: [rechnungen.lesen:alle, rechnungen.erstellen]}',
    ]);
    expect(find.text('Rolle bearbeiten'), findsNothing);
  });

  testWidgets(
    'wages are read for the own team until the scope is widened to all',
    (tester) async {
      await pump(tester, signedIn());

      await tester.tap(find.text('Rolle anlegen'));
      await tester.pumpAndSettle();
      await tester.enterText(
        find.widgetWithText(TextField, 'Name'),
        'Lohn Süd',
      );
      await expand(tester, 'Kern');
      await tester.tap(find.text('Löhne ansehen'));
      await tester.pumpAndSettle();
      final scope = find.byKey(const ValueKey('scope-verguetung.lesen'));
      expect(tester.widget<DropdownButton<Scope>>(scope).value, Scope.team);
      await tester.tap(scope);
      await tester.pumpAndSettle();
      expect(find.text('Eigene Teams'), findsWidgets);
      await tester.tap(find.text('Alle').last);
      await tester.pumpAndSettle();
      await tester.tap(find.widgetWithText(FilledButton, 'Rolle anlegen'));
      await tester.pumpAndSettle();

      expect(bodies, [
        'POST /roles {key: lohn-sued, name: Lohn Süd, kind: personal, '
            'permissions: [verguetung.lesen:alle]}',
      ]);
    },
  );

  testWidgets('offers only permissions and scopes the user holds', (
    tester,
  ) async {
    await pump(
      tester,
      signedIn(permissions: ['rollen.verwalten', 'rechnungen.lesen:eigene']),
    );

    await tester.tap(find.text('Rolle anlegen'));
    await tester.pumpAndSettle();
    await expand(tester, 'Abrechnung');
    final create = find.byKey(
      const ValueKey('permission-rechnungen.erstellen'),
    );
    expect(tester.widget<CheckboxListTile>(create).onChanged, isNull);
    expect(
      find.descendant(of: create, matching: find.text('Hast du selbst nicht')),
      findsOneWidget,
    );

    await tester.tap(find.text('Rechnungen ansehen'));
    await tester.pumpAndSettle();
    final scope = tester.widget<DropdownButton<Scope>>(
      find.byKey(const ValueKey('scope-rechnungen.lesen')),
    );
    expect(scope.items!.map((i) => i.value), [Scope.eigene]);
  });

  testWidgets('shows field errors and refusals in German', (tester) async {
    var answer = const FakeHttpError(422, {
      'fields': {'key': 'invalid'},
    });
    await pump(
      tester,
      signedIn(
        respond: (request) => request.method == 'POST' ? throw answer : null,
      ),
    );
    await tester.tap(find.text('Rolle anlegen'));
    await tester.pumpAndSettle();
    await tester.enterText(find.widgetWithText(TextField, 'Name'), 'pdl');
    await tester.tap(find.widgetWithText(FilledButton, 'Rolle anlegen'));
    await tester.pumpAndSettle();
    expect(find.textContaining('Namen von Systemrollen'), findsOneWidget);

    answer = const FakeHttpError(409, {'reason': 'duplicate'});
    await tester.tap(find.widgetWithText(FilledButton, 'Rolle anlegen'));
    await tester.pumpAndSettle();
    expect(find.text('Diesen Schlüssel gibt es schon.'), findsOneWidget);

    answer = const FakeHttpError(403, {'error': 'forbidden'});
    await tester.tap(find.widgetWithText(FilledButton, 'Rolle anlegen'));
    await tester.pumpAndSettle();
    expect(
      find.textContaining('mehr Rechte, als du selbst hast'),
      findsOneWidget,
    );
  });

  testWidgets('deleting a role still in use explains why it stays', (
    tester,
  ) async {
    await pump(
      tester,
      signedIn(
        respond: (request) => request.method == 'DELETE'
            ? throw const FakeHttpError(409, {'reason': 'role_in_use'})
            : null,
      ),
    );
    await expand(tester, 'Abrechnungskraft');
    await tester.tap(find.text('Löschen'));
    await tester.pumpAndSettle();
    await tester.tap(find.widgetWithText(FilledButton, 'Löschen'));
    await tester.pumpAndSettle();

    expect(bodies, ['DELETE /roles/abrechnung ']);
    expect(
      find.textContaining('„Abrechnungskraft“ ist noch Zugängen zugeordnet'),
      findsOneWidget,
    );
  });

  testWidgets('says when the server does not offer roles yet', (tester) async {
    await pump(
      tester,
      signedIn(
        respond: (request) => request.path == '/permissions'
            ? throw const FakeHttpError(404)
            : null,
      ),
    );
    expect(find.text('Noch nicht verfügbar'), findsOneWidget);
  });

  test('role keys follow the API pattern', () {
    expect(roleKeyFor('Abrechnung & Büro'), 'abrechnung-buero');
    expect(roleKeyFor('1. Stelle'), 'stelle');
  });
}
