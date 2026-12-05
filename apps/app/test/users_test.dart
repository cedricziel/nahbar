import 'package:dio/dio.dart';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/access.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/screens/users.dart';

import 'support/fake_api.dart';

Map<String, dynamic> _user(
  String id,
  String name, {
  String role = 'field',
  bool active = true,
  bool hasPassword = true,
  String? linkExpiresAt,
  bool manageable = true,
}) => {
  'id': id,
  'email': '$id@example.de',
  'name': name,
  'role': role,
  'team': '',
  'employeeId': null,
  'clientId': null,
  'active': active,
  'hasPassword': hasPassword,
  'linkExpiresAt': linkExpiresAt,
  'createdAt': '2026-12-01T09:00:00Z',
  'manageable': manageable,
};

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

  FakeApi api() => FakeApi((RequestOptions request) {
    if (request.method != 'GET') bodies.add('${request.path} ${request.data}');
    return switch ('${request.method} ${request.uri.path}') {
      'GET /api/v1/users' => {
        'items': [
          _user('u1', 'Anna Büro', role: 'office', manageable: false),
          _user('u2', 'Ben Feld'),
          _user('u3', 'Cem Gesperrt', active: false),
          _user(
            'u4',
            'Dora Neu',
            hasPassword: false,
            linkExpiresAt: '2026-12-07T11:00:00',
          ),
        ],
      },
      'POST /api/v1/users' => {
        'user': _user('u5', 'Erika Muster', hasPassword: false),
        'link': _link,
      },
      'POST /api/v1/users/u2/block' => _user('u2', 'Ben Feld', active: false),
      'POST /api/v1/users/u2/password-reset' => {..._link, 'purpose': 'reset'},
      _ => throw StateError('unexpected ${request.method} ${request.path}'),
    };
  });

  Future<void> pump(WidgetTester tester, AppState state) async {
    await tester.pumpWidget(
      MaterialApp(
        home: Scaffold(
          body: SingleChildScrollView(child: UsersCard(state: state)),
        ),
      ),
    );
    await tester.pumpAndSettle();
  }

  testWidgets('lists logins with their state and fits 320 px', (tester) async {
    tester.view.physicalSize = const Size(320, 900);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    await pump(tester, api().state());

    expect(find.text('Büro · Aktiv'), findsOneWidget);
    expect(find.text('Betreuungskraft · Gesperrt'), findsOneWidget);
    expect(
      find.text('Betreuungskraft · Link offen bis 07.12.2026, 11:00'),
      findsOneWidget,
    );
    // Only logins the API marks as manageable get an action menu.
    expect(find.byTooltip('Aktionen für Anna Büro'), findsNothing);
    expect(find.byTooltip('Aktionen für Ben Feld'), findsOneWidget);
    expect(tester.takeException(), isNull);
  });

  testWidgets('a new login shows its link once with a copy button', (
    tester,
  ) async {
    final state = api().state();
    await pump(tester, state);

    await tester.tap(find.text('Zugang anlegen'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Mitarbeiter:in'));
    await tester.pumpAndSettle();
    final employee = state.employees.first;
    await tester.tap(find.text(employee.name).last);
    await tester.pumpAndSettle();
    await tester.enterText(find.byType(TextField), ' neu@example.de ');
    await tester.tap(find.text('Anlegen und Link erzeugen'));
    await tester.pumpAndSettle();

    expect(
      bodies.single,
      '/users {email: neu@example.de, role: field, employeeId: ${employee.id}}',
    );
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

  testWidgets('blocking asks first and then calls the API', (tester) async {
    await pump(tester, api().state());

    await tester.tap(find.byTooltip('Aktionen für Ben Feld'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Sperren').last);
    await tester.pumpAndSettle();
    expect(find.text('Zugang sperren?'), findsOneWidget);
    await tester.tap(find.widgetWithText(FilledButton, 'Sperren'));
    await tester.pumpAndSettle();

    expect(bodies, ['/users/u2/block {}']);
  });

  testWidgets('a reset shows the reset link', (tester) async {
    await pump(tester, api().state());

    await tester.tap(find.byTooltip('Aktionen für Ben Feld'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Passwort zurücksetzen'));
    await tester.pumpAndSettle();
    await tester.tap(find.widgetWithText(FilledButton, 'Zurücksetzen'));
    await tester.pumpAndSettle();

    expect(bodies, ['/users/u2/password-reset {}']);
    expect(find.text('Link zum Zurücksetzen'), findsOneWidget);
  });

  test('pdl may not grant office or pdl', () {
    expect(grantableRoles(Access.systemRole('pdl')), [
      'teamlead',
      'field',
      'client',
    ]);
    expect(grantableRoles(Access.systemRole('buero')), roleLabels.keys);
    expect(grantableRoles(Access.systemRole('teamleitung')), isEmpty);
  });

  test('a link points at the set-password page of the app', () {
    final link = PasswordLink.fromJson(_link);
    expect(
      link.url(Uri.parse('https://nahbar.example/dashboard#x')).toString(),
      'https://nahbar.example/passwort-festlegen?token=geheim-123',
    );
  });
}
