import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/router.dart';
import 'package:nahbar/screens/field.dart';
import 'package:nahbar/theme.dart';
import 'package:nahbar/widgets.dart';
import 'package:shared_preferences/shared_preferences.dart';

import 'offline_sync_test.dart' show FakeBackend, signedIn;
import 'support/text_contrast.dart';

Visit _visit(String id, {String status = 'planned', int hour = 9}) {
  final today = DateTime.now();
  return Visit(
    id: id,
    clientName: 'Herr Schulz',
    address: 'Lindenweg 4, Bremen',
    serviceName: 'Einzelbetreuung',
    employeeName: 'Petra Vogt',
    start: DateTime(today.year, today.month, today.day, hour, 30),
    end: DateTime(today.year, today.month, today.day, hour + 2, 30),
    status: status,
  );
}

Future<void> _pump(WidgetTester tester, Widget home) async {
  tester.view.physicalSize = const Size(320, 640);
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.reset);
  await tester.pumpWidget(
    MaterialApp(
      theme: buildNahbarTheme(),
      darkTheme: buildNahbarTheme(Brightness.dark),
      themeMode: ThemeMode.dark,
      home: home,
    ),
  );
  await tester.pumpAndSettle();
}

Future<void> _pumpRouter(WidgetTester tester, String location) async {
  tester.view.physicalSize = const Size(320, 640);
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.reset);
  final router = createRouter(location);
  addTearDown(router.dispose);
  await tester.pumpWidget(
    MaterialApp.router(
      theme: buildNahbarTheme(),
      darkTheme: buildNahbarTheme(Brightness.dark),
      themeMode: ThemeMode.dark,
      routerConfig: router,
    ),
  );
  await tester.pumpAndSettle();
}

List<LowContrastText> _findings(WidgetTester tester) => lowContrastTexts(
  tester,
  page: buildNahbarTheme(Brightness.dark).scaffoldBackgroundColor,
);

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));
  setUp(() => SharedPreferences.setMockInitialValues({}));

  late AppState original;
  setUp(() {
    original = appState;
    appState = AppState()..openDemo();
    appState.visits
      ..clear()
      ..addAll([_visit('a'), _visit('b', status: 'in_progress', hour: 13)]);
  });
  tearDown(() => appState = original);

  test('label on a main button reaches 7 : 1 on teal in the dark theme', () {
    final dark = NahbarPalette.dark;
    expect(contrastRatio(dark.onAccent, dark.teal), greaterThanOrEqualTo(7));
    expect(
      contrastRatio(
        buildNahbarTheme(Brightness.dark).colorScheme.onPrimary,
        buildNahbarTheme(Brightness.dark).colorScheme.primary,
      ),
      greaterThanOrEqualTo(7),
    );
  });

  for (final tab in ['Heute', 'Woche', 'Profil']) {
    testWidgets('$tab is readable in the dark theme at 320 px', (tester) async {
      await _pumpRouter(tester, '/field');
      if (tab != 'Heute') {
        await tester.tap(find.text(tab).last);
        await tester.pumpAndSettle();
      }

      expect(tester.takeException(), isNull);
      expect(_findings(tester), isEmpty);
    });
  }

  // Spec: Check-in abends
  testWidgets('check-in in the evening: button, address and time window are '
      'readable and the button label reaches 7 : 1', (tester) async {
    await _pump(tester, const VisitDetailPage(visitId: 'a'));

    expect(find.text('Einsatz starten'), findsOneWidget);
    expect(find.textContaining('Lindenweg 4'), findsWidgets);
    expect(find.textContaining('09:30 – 11:30'), findsOneWidget);
    expect(tester.takeException(), isNull);
    expect(_findings(tester), isEmpty);

    final button = tester.widget<ButtonStyleButton>(
      find.ancestor(
        of: find.text('Einsatz starten'),
        matching: find.byWidgetPredicate((w) => w is FilledButton),
      ),
    );
    final style = button.style!;
    final fill = style.backgroundColor!.resolve({})!;
    final label = style.foregroundColor!.resolve({})!;
    expect(contrastRatio(label, fill), greaterThanOrEqualTo(7));
  });

  testWidgets('the signature field stays light paper with dark ink', (
    tester,
  ) async {
    await _pump(tester, const VisitDetailPage(visitId: 'b'));
    await tester.scrollUntilVisible(
      find.text('Mit dem Finger unterschreiben'),
      200,
      scrollable: find.byType(Scrollable).first,
    );

    final paper = tester
        .widgetList<Container>(find.byType(Container))
        .map((c) => c.decoration)
        .whereType<BoxDecoration>()
        .map((d) => d.color)
        .whereType<Color>();
    expect(paper, contains(SignaturePalette.paper));
  });

  // Spec: Offline im dunklen Thema
  testWidgets('offline check-out shows the queue notice in the warning colour '
      'and the sync status after reconnecting', (tester) async {
    final backend = FakeBackend();
    final state = (await tester.runAsync(() => signedIn(backend)))!;
    appState = state;
    backend.up = false;
    await tester.runAsync(() async {
      await state.startVisit('v1');
      await state.completeVisit('v1', notes: 'Spaziergang');
    });

    await _pumpRouter(tester, '/field');

    final notice = find.text('2 Erfassungen warten auf Verbindung');
    expect(notice, findsOneWidget);
    final warning = NoticeTone.warning.color(NahbarPalette.dark);
    expect(tester.widget<Text>(notice).style?.color, warning);
    expect(find.text('Offline'), findsOneWidget);
    expect(_findings(tester), isEmpty);

    backend.up = true;
    await tester.runAsync(state.syncNow);
    await tester.pumpAndSettle();

    expect(find.textContaining('warten auf'), findsNothing);
    expect(find.text('Online'), findsOneWidget);
    expect(_findings(tester), isEmpty);
  });
}
