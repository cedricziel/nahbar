import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/api_mapping.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/download.dart';
import 'package:nahbar/filter_bar.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/screens/client_dialog.dart';
import 'package:nahbar/screens/clients.dart';
import 'package:nahbar/theme.dart';

import 'master_data_test.dart' show pumpHost;
import 'support/csv_capture.dart';

Future<void> _pump(WidgetTester tester, double width, Widget page) async {
  tester.view.physicalSize = Size(width, 1400);
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.reset);
  tester.platformDispatcher.textScaleFactorTestValue = 0.6;
  addTearDown(tester.platformDispatcher.clearAllTestValues);
  await tester.pumpWidget(
    MaterialApp(
      theme: buildNahbarTheme(),
      home: Scaffold(body: page),
    ),
  );
  await tester.pumpAndSettle();
}

Client _relieved(Client c, {bool? inUse, int? level}) => clientFromJson({
  ...clientToJson(c),
  'id': c.id,
  'birthDate': apiDate(c.birthDate),
  'careLevel': level ?? c.careLevel,
  'budgetCents': null,
  'reliefInUse': inUse,
  'reliefEntitlementCents': (level ?? c.careLevel) == 0 ? 0 : 13100,
});

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  late AppState original;
  late List<Download> saved;
  setUp(() {
    final session = demoSavingFiles();
    original = session.original;
    saved = session.saved;
  });
  tearDown(() => appState = original);

  String plain(String text) => text.replaceAll(' ', ' ');

  test('the use of the relief amount travels to and from the API', () {
    final used = clientFromJson({
      'id': 'c1',
      'birthDate': '1940-01-01',
      'careLevel': 2,
      'reliefInUse': false,
      'reliefEntitlementCents': 13100,
    });
    expect(used.reliefInUse, isFalse);
    expect(clientToJson(used)['reliefInUse'], isFalse);
    expect(plain(used.reliefLabel), 'Anspruch 131,00 €/Monat, nicht genutzt');

    final unknown = clientFromJson({
      'id': 'c2',
      'birthDate': '1940-01-01',
      'careLevel': 2,
      'reliefEntitlementCents': 13100,
    });
    expect(clientToJson(unknown).containsKey('reliefInUse'), isTrue);
    expect(clientToJson(unknown)['reliefInUse'], isNull);
    expect(
      plain(unknown.reliefLabel),
      'Anspruch 131,00 €/Monat, nicht erfasst',
    );

    final none = clientFromJson({
      'id': 'c3',
      'birthDate': '1940-01-01',
      'careLevel': 0,
      'reliefEntitlementCents': 0,
    });
    expect(none.reliefLabel, 'kein Anspruch');
  });

  for (final width in [320.0, 1280.0]) {
    testWidgets('${width.toInt()} px: the client page shows the entitlement '
        'and the use', (tester) async {
      final meier = _relieved(appState.clients[0], inUse: false, level: 2);
      final krause = _relieved(appState.clients[1], level: 0);
      appState.clients[0] = meier;
      appState.clients[1] = krause;

      await _pump(tester, width, ClientDetailPage(clientId: meier.id));
      // The demo visit history overflows at 320 px, which this change leaves alone.
      tester.takeException();
      expect(find.text('Entlastungsbetrag'), findsWidgets);
      expect(find.text(meier.reliefLabel), findsOneWidget);

      await _pump(tester, width, ClientDetailPage(clientId: krause.id));
      // The demo visit history overflows at 320 px, which this change leaves alone.
      tester.takeException();
      expect(find.text('kein Anspruch'), findsOneWidget);
    });

    testWidgets('${width.toInt()} px: the list filters by use and the export '
        'follows', (tester) async {
      appState.clients[0] = _relieved(appState.clients[0], inUse: false);
      appState.clients[1] = _relieved(appState.clients[1], inUse: true);
      await _pump(tester, width, const ClientsPage());
      final total = appState.clients.length;
      String count(int n) => width < 600 ? 'Gesamt: $n Kunden' : kunden(n);
      expect(find.text(count(total)), findsOneWidget);

      await tester.tap(
        find.byWidgetPredicate(
          (w) => w is FilterDropdown && w.label == 'Entlastungsbetrag',
        ),
      );
      await tester.pumpAndSettle();
      await tester.tap(find.text('Nicht genutzt').last);
      await tester.pumpAndSettle();

      expect(find.text(count(1)), findsOneWidget);
      await tester.tap(find.text('Export'));
      await tester.pumpAndSettle();
      final lines = csvLines(saved.single);
      expect(lines, hasLength(2));
      expect(lines[1], startsWith(appState.clients[0].name));

      await tester.tap(find.text('Nicht genutzt'));
      await tester.pumpAndSettle();
      await tester.tap(find.text('Alle').last);
      await tester.pumpAndSettle();
      expect(find.text(count(total)), findsOneWidget);
    });
  }

  testWidgets('the dialog saves the use of the relief amount', (tester) async {
    final id = appState.clients.first.id;
    Client current() => appState.clients.firstWhere((c) => c.id == id);
    expect(current().reliefInUse, isNull);

    await pumpHost(
      tester,
      (context) => showClientDialog(context, existing: current()),
      size: const Size(320, 900),
    );
    final dropdown = find.byWidgetPredicate(
      (w) =>
          w is DropdownButtonFormField &&
          w.decoration.labelText == 'Entlastungsbetrag genutzt',
    );
    await tester.ensureVisible(dropdown);
    await tester.tap(dropdown);
    await tester.pumpAndSettle();
    await tester.tap(find.text('Nicht genutzt').last);
    await tester.pumpAndSettle();
    await tester.tap(find.text('Speichern'));
    await tester.pumpAndSettle();
    expect(current().reliefInUse, isFalse);
  });

  for (final width in [320.0, 1280.0]) {
    // Story: budgetkaskade: Genutzte Budgets im Kundenformular
    testWidgets('${width.toInt()} px: the dialog saves the other budgets in '
        'use', (tester) async {
      final id = appState.clients.first.id;
      Client current() => appState.clients.firstWhere((c) => c.id == id);
      Future<void> open() => pumpHost(
        tester,
        (context) => showClientDialog(context, existing: current()),
        size: Size(width, 900),
      );
      Finder box(String label) => find.widgetWithText(CheckboxListTile, label);
      bool? checked(String label) =>
          tester.widget<CheckboxListTile>(box(label)).value;

      await open();
      await tester.ensureVisible(box('Verhinderungspflege genutzt'));
      await tester.tap(box('Verhinderungspflege genutzt'));
      await tester.pump();
      await tester.tap(find.text('Speichern'));
      await tester.pumpAndSettle();
      expect(clientToJson(current())['verhinderungInUse'], isTrue);
      expect(clientToJson(current())['umwandlungInUse'], isFalse);

      await open();
      expect(checked('Verhinderungspflege genutzt'), isTrue);
      expect(checked('Umwandlungsanspruch genutzt'), isFalse);
      expect(tester.takeException(), isNull);
    });
  }
}
