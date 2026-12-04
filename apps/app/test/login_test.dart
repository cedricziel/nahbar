import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/screens/login.dart';
import 'package:nahbar/theme.dart';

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

  testWidgets('a demo build fills in the demo account', (tester) async {
    expect(await fieldTexts(tester, demo: true), [
      'demo@matthias.de',
      'demo1234',
    ]);
    expect(
      find.text('Demo-Zugang: demo@matthias.de · Passwort: demo1234'),
      findsOneWidget,
    );
  });
}
