import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/screens/login.dart';
import 'package:nahbar/theme.dart';

import 'support/fake_api.dart';

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  Future<List<String>> fieldTexts(WidgetTester tester, {bool? demo}) async {
    tester.view.physicalSize = const Size(320, 1400);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    await tester.pumpWidget(
      MaterialApp(
        theme: buildNahbarTheme(),
        home: demo == null ? const LoginPage() : LoginPage(demo: demo),
      ),
    );
    expect(tester.takeException(), isNull);
    return [
      for (final field in tester.widgetList<TextField>(find.byType(TextField)))
        field.controller!.text,
    ];
  }

  // Story: mandanten-und-zugriff: Regulärer Build
  testWidgets(
    'a regular build leaves the login empty and shows no demo account',
    (tester) async {
      expect(await fieldTexts(tester), ['', '']);
      expect(
        find.text('Demo-Zugang: demo@matthias.de · Passwort: demo1234'),
        findsNothing,
      );
    },
  );

  // Story: mandanten-und-zugriff: Demo-Build
  testWidgets('a demo build fills in the demo account', (tester) async {
    expect(await fieldTexts(tester, demo: true), [
      'demo@matthias.de',
      'demo1234',
    ]);
    expect(
      find.text('Demo-Zugang: demo@matthias.de · Passwort: demo1234'),
      findsOneWidget,
    );
    expect(find.text('Admin'), findsOneWidget);
  });

  testWidgets('requests an SMS reset on a 320 px screen', (tester) async {
    final oldState = appState;
    final fake = FakeApi((request) {
      expect(request.data, {'phone': '+49 170 1234567', 'channel': 'sms'});
      expect(request.headers['Authorization'], isNull);
      return {
        'message':
            'Wenn der Zugang erreichbar ist, erhältst du einen Link '
            'zum Zurücksetzen deines Passworts.',
      };
    });
    appState = fake.state();
    addTearDown(() {
      appState.dispose();
      appState = oldState;
    });

    await fieldTexts(tester);
    await tester.tap(find.text('Passwort vergessen?'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('SMS'));
    await tester.pumpAndSettle();
    await tester.enterText(
      find.byKey(const Key('password-reset-contact')),
      '+49 170 1234567',
    );
    await tester.pumpAndSettle();
    await tester.tap(find.text('Link anfordern'));
    await tester.pumpAndSettle();

    expect(fake.calls, ['POST /api/v1/auth/forgot-password']);
    expect(
      find.textContaining('Wenn der Zugang erreichbar ist'),
      findsOneWidget,
    );
    expect(tester.takeException(), isNull);
  });
}
