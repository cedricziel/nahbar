import 'package:flutter/foundation.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/api_mapping.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/router.dart';
import 'package:nahbar/screens/field.dart';
import 'package:nahbar/theme.dart';
import 'package:url_launcher_platform_interface/url_launcher_platform_interface.dart';

void setUpVisitHints() {
  setUpAll(() => initializeDateFormatting('de_DE'));
  tearDown(() => appState.openDemo());
}

const mobilePlatforms = TargetPlatformVariant({
  TargetPlatform.android,
  TargetPlatform.iOS,
});
final clipboardPlatform = TargetPlatformVariant({
  kIsWeb ? TargetPlatform.android : TargetPlatform.linux,
});

Future<void> showsCareHintBeforeStart(WidgetTester tester) async {
  for (final width in [320.0, 1280.0]) {
    tester.view.physicalSize = Size(width, 1200);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    appState.openDemo();
    appState.visits
      ..clear()
      ..add(_hintVisit());

    await tester.pumpWidget(
      MaterialApp(
        theme: buildNahbarTheme(),
        home: const VisitDetailPage(visitId: 'hinweise'),
      ),
    );
    await tester.pumpAndSettle();
    final hint = find.text('Hund im Haus');
    final start = find.text('Einsatz starten');
    expect(hint, findsOneWidget);
    expect(start.hitTestable(), findsOneWidget);
    expect(
      tester.getBottomLeft(hint).dy,
      lessThan(tester.getTopLeft(start).dy),
    );
    expect(tester.takeException(), isNull);
    await tester.pumpWidget(const SizedBox.shrink());
  }
}

Future<void> showsTeamHintInDayAndWeek(WidgetTester tester) async {
  appState.openDemo();
  appState.visits
    ..clear()
    ..add(_hintVisit());
  final router = createRouter('/field');
  addTearDown(router.dispose);
  await tester.pumpWidget(
    MaterialApp.router(theme: buildNahbarTheme(), routerConfig: router),
  );
  await tester.pumpAndSettle();
  final hint = find.text('Einkaufsfahrt');
  await tester.scrollUntilVisible(hint, 180);
  expect(hint, findsOneWidget);

  await tester.tap(find.text('Woche'));
  await tester.pumpAndSettle();
  await tester.scrollUntilVisible(hint, 180);
  expect(hint, findsOneWidget);
  expect(find.text('Geändert'), findsOneWidget);
}

Future<void> showsVisitContacts(WidgetTester tester) async {
  for (final width in [320.0, 1280.0]) {
    await _openVisit(tester, width);
    for (final text in [
      'Kontakte',
      'Anna Meier',
      'Kundenkontakt',
      '0211 9876543',
      'Sabine Meier',
      'Tochter',
      'Bevollmächtigt',
      '0211 1234567',
      'Herr Kaya',
      'Nachbar',
      '0171 7654321',
      'Frau Scholz',
      'Nachbarin',
    ]) {
      expect(find.text(text), findsAtLeastNWidgets(1));
    }
    expect(find.byTooltip('Nummer kopieren'), findsNWidgets(3));
    expect(tester.takeException(), isNull);
    await tester.pumpWidget(const SizedBox.shrink());
  }
}

Future<void> handsSuppressedNumberToDialer(WidgetTester tester) async {
  final original = UrlLauncherPlatform.instance;
  final dialer = _Dialer();
  UrlLauncherPlatform.instance = dialer;
  addTearDown(() => UrlLauncherPlatform.instance = original);

  await _openVisit(tester, 320);
  final number = find.text('0211 1234567');
  await tester.ensureVisible(number);
  await tester.tap(number);
  await tester.pumpAndSettle();

  expect(dialer.urls.single, 'tel:%2331%2302111234567');
}

Future<void> copiesNumberWhenDialingUnavailable(WidgetTester tester) async {
  final original = UrlLauncherPlatform.instance;
  final dialer = _Dialer(opens: false);
  UrlLauncherPlatform.instance = dialer;
  addTearDown(() => UrlLauncherPlatform.instance = original);
  final messenger = tester.binding.defaultBinaryMessenger;
  String? copied;
  messenger.setMockMethodCallHandler(SystemChannels.platform, (call) async {
    if (call.method == 'Clipboard.setData') {
      copied = (call.arguments as Map)['text'] as String;
    }
    return null;
  });
  addTearDown(
    () => messenger.setMockMethodCallHandler(SystemChannels.platform, null),
  );

  await _openVisit(tester, 320);
  final number = find.text('0211 1234567');
  await tester.ensureVisible(number);
  await tester.tap(number);
  await tester.pumpAndSettle();

  expect(dialer.urls, isEmpty);
  expect(copied, '0211 1234567');
  expect(find.text('Nummer kopiert'), findsOneWidget);
  expect(find.text('0211 1234567'), findsOneWidget);
}

Visit _hintVisit() {
  final today = DateTime.now();
  return visitFromJson({
    'id': 'hinweise',
    'clientName': 'Anna Meier',
    'clientPhone': '0211 9876543',
    'clientContacts': [
      {
        'name': 'Sabine Meier',
        'relation': 'Tochter',
        'phone': '0211 1234567',
        'authorized': true,
      },
      {'name': 'Herr Kaya', 'relation': 'Nachbar', 'phone': '0171 7654321'},
      {'name': 'Frau Scholz', 'relation': 'Nachbarin'},
    ],
    'plannedStart': DateTime(
      today.year,
      today.month,
      today.day,
      9,
    ).toIso8601String(),
    'plannedEnd': DateTime(
      today.year,
      today.month,
      today.day,
      10,
    ).toIso8601String(),
    'status': 'planned',
    'publishState': 'changed',
    'careHints': 'Hund im Haus',
    'teamHint': 'Einkaufsfahrt',
  });
}

Future<void> _openVisit(WidgetTester tester, double width) async {
  tester.view.physicalSize = Size(width, 1200);
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.reset);
  appState.openDemo();
  appState.visits
    ..clear()
    ..add(_hintVisit());

  await tester.pumpWidget(
    MaterialApp(
      theme: buildNahbarTheme(),
      home: const VisitDetailPage(visitId: 'hinweise'),
    ),
  );
  await tester.pumpAndSettle();
}

class _Dialer extends UrlLauncherPlatform {
  _Dialer({this.opens = true});

  final bool opens;
  final urls = <String>[];

  @override
  Null get linkDelegate => null;

  @override
  Future<bool> launchUrl(String url, LaunchOptions options) async {
    urls.add(url);
    return opens;
  }
}
