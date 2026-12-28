import 'package:dio/dio.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:go_router/go_router.dart';
import 'package:shared_preferences/shared_preferences.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/device_identity.dart';
import 'package:nahbar/screens/password.dart';

import 'support/fake_api.dart';

/// An API that refuses requests whose body contains [refused] with a 400
/// carrying the German [message], and records the other bodies.
FakeApi _api(List<Object?> bodies, {String? refused, String message = ''}) =>
    FakeApi((RequestOptions request) {
      final body = '${request.data}';
      if (refused != null && body.contains(refused)) {
        throw DioException(
          requestOptions: request,
          response: Response(
            requestOptions: request,
            statusCode: 400,
            data: {'error': 'refused', 'message': message},
          ),
        );
      }
      bodies.add('${request.path} $body');
      return {'token': 'neues-token'};
    });

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));
  setUp(() {
    SharedPreferences.setMockInitialValues({
      'nahbar.deviceId': 'test-device-1',
    });
    DeviceIdentity.reset();
  });

  Future<void> pumpPage(WidgetTester tester, AppState state) async {
    final router = GoRouter(
      initialLocation: '/passwort-festlegen',
      routes: [
        GoRoute(
          path: '/passwort-festlegen',
          builder: (_, _) => SetPasswordPage(token: 'abc', state: state),
        ),
        GoRoute(path: '/login', builder: (_, _) => const Text('Anmeldeseite')),
      ],
    );
    await tester.pumpWidget(MaterialApp.router(routerConfig: router));
  }

  Future<void> fill(WidgetTester tester, List<String> values) async {
    final fields = find.byType(TextField);
    for (var i = 0; i < values.length; i++) {
      await tester.enterText(fields.at(i), values[i]);
    }
  }

  testWidgets('a link sets the password and leads to the login', (
    tester,
  ) async {
    tester.view.physicalSize = const Size(320, 640);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    final bodies = <Object?>[];
    await pumpPage(tester, _api(bodies).state());

    await fill(tester, ['kurz', 'kurz']);
    await tester.tap(find.text('Passwort speichern'));
    await tester.pump();
    expect(find.textContaining('mindestens 10 Zeichen'), findsWidgets);
    expect(bodies, isEmpty);

    await fill(tester, ['Wolke-Tasse-Baum', 'Wolke-Tasse-Bäume']);
    await tester.tap(find.text('Passwort speichern'));
    await tester.pump();
    expect(find.text('Die beiden Eingaben stimmen nicht überein.'), findsOne);

    await fill(tester, ['Wolke-Tasse-Baum', 'Wolke-Tasse-Baum']);
    await tester.tap(find.text('Passwort speichern'));
    await tester.pumpAndSettle();
    expect(bodies, [
      '/auth/set-password {token: abc, password: Wolke-Tasse-Baum, '
          'deviceId: test-device-1, deviceName: ${DeviceIdentity.name}}',
    ]);
    expect(tester.takeException(), isNull);

    await tester.tap(find.text('Zur Anmeldung'));
    await tester.pumpAndSettle();
    expect(find.text('Anmeldeseite'), findsOneWidget);
  });

  testWidgets('a used link explains what to do', (tester) async {
    await pumpPage(
      tester,
      _api(
        [],
        refused: 'token',
        message:
            'Der Link ist ungültig, abgelaufen oder wurde schon benutzt. '
            'Bitte im Büro einen neuen anfordern.',
      ).state(),
    );
    await fill(tester, ['Wolke-Tasse-Baum', 'Wolke-Tasse-Baum']);
    await tester.tap(find.text('Passwort speichern'));
    await tester.pumpAndSettle();

    expect(find.textContaining('einen neuen anfordern'), findsOneWidget);
  });

  testWidgets('changing the password keeps the session with a new token', (
    tester,
  ) async {
    final bodies = <Object?>[];
    final state = _api(bodies).state();
    await tester.pumpWidget(
      MaterialApp(
        home: Scaffold(
          body: Builder(
            builder: (context) => TextButton(
              onPressed: () => showChangePassword(context, state: state),
              child: const Text('öffnen'),
            ),
          ),
        ),
      ),
    );
    await tester.tap(find.text('öffnen'));
    await tester.pumpAndSettle();

    await fill(tester, [
      'alt-passwort',
      'Wolke-Tasse-Baum',
      'Wolke-Tasse-Baum',
    ]);
    await tester.tap(find.text('Ändern'));
    await tester.pumpAndSettle();

    expect(bodies, [
      '/auth/password {currentPassword: alt-passwort, newPassword: Wolke-Tasse-Baum}',
    ]);
    expect(find.text('Passwort ändern'), findsNothing);
    expect(
      find.textContaining('Andere Geräte sind jetzt abgemeldet'),
      findsOne,
    );
  });

  testWidgets('a wrong current password is reported in German', (tester) async {
    final state = _api(
      [],
      refused: 'currentPassword',
      message: 'Das bisherige Passwort stimmt nicht.',
    ).state();
    await tester.pumpWidget(
      MaterialApp(
        home: Builder(
          builder: (context) => TextButton(
            onPressed: () => showChangePassword(context, state: state),
            child: const Text('öffnen'),
          ),
        ),
      ),
    );
    await tester.tap(find.text('öffnen'));
    await tester.pumpAndSettle();
    await fill(tester, [
      'falsch-falsch',
      'Wolke-Tasse-Baum',
      'Wolke-Tasse-Baum',
    ]);
    await tester.tap(find.text('Ändern'));
    await tester.pumpAndSettle();

    expect(find.text('Das bisherige Passwort stimmt nicht.'), findsOneWidget);
  });
}
