import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/api_mapping.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/demo_data.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/screens/catalog_dialogs.dart';
import 'package:nahbar/screens/invoices.dart';
import 'package:nahbar/screens/settings.dart';
import 'package:nahbar/search_select.dart';
import 'package:nahbar/theme.dart';

import 'support/search_select.dart';

ServiceType _flat(String id, String name, {int cents = 500}) =>
    ServiceType(id, name, 'begleitung', cents, perVisit: true, unit: 'Einsatz');

ServiceType _timed() {
  final service = ServiceType(
    'm1',
    'Unterstützung im Alltag',
    'begleitung',
    3000,
    code: 'UA',
  );
  appState.serviceTypes.add(service);
  return service;
}

Future<void> _pump(WidgetTester tester, Widget page, double width) async {
  tester.view.physicalSize = Size(width, 1800);
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.reset);
  await tester.pumpWidget(
    MaterialApp(
      theme: buildNahbarTheme(),
      home: Scaffold(body: page),
    ),
  );
  await tester.pumpAndSettle();
}

Future<void> _openDialog(
  WidgetTester tester,
  ServiceType existing,
  double width,
) async {
  await _pump(
    tester,
    Builder(
      builder: (context) => TextButton(
        onPressed: () => showServiceTypeDialog(context, existing: existing),
        child: const Text('öffnen'),
      ),
    ),
    width,
  );
  await tester.tap(find.text('öffnen'));
  await tester.pumpAndSettle();
}

Future<void> _openNewDialog(WidgetTester tester, double width) async {
  await _pump(
    tester,
    Builder(
      builder: (context) => TextButton(
        onPressed: () => showServiceTypeDialog(context),
        child: const Text('öffnen'),
      ),
    ),
    width,
  );
  await tester.tap(find.text('öffnen'));
  await tester.pumpAndSettle();
}

Finder _priceField(String label) => find.widgetWithText(TextField, label);

String _priceText(WidgetTester tester, String label) =>
    tester.widget<TextField>(_priceField(label)).controller!.text;

Future<void> _chooseFlat(WidgetTester tester) async {
  await tester.tap(find.text('nach Zeit'));
  await tester.pumpAndSettle();
  await tester.tap(find.text('pauschal je Einsatz').last);
  await tester.pumpAndSettle();
}

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));
  void reset() {
    appState.openDemo();
    appState.serviceTypes
      ..clear()
      ..addAll(demoServiceTypes());
  }

  setUp(reset);
  tearDown(reset);

  group('service type mapping', () {
    test('reads the billing unit and the add-on', () {
      final service = serviceTypeFromJson({
        'id': 's1',
        'name': 'Unterstützung im Alltag',
        'category': 'begleitung',
        'priceCents': 3000,
        'active': true,
        'billingUnit': 'minutes',
        'addonServiceTypeId': 'f1',
        'addonServiceTypeName': 'Anfahrtspauschale',
      });

      expect(service.perVisit, isFalse);
      expect(service.addonServiceTypeId, 'f1');
      expect(service.addonServiceTypeName, 'Anfahrtspauschale');
      expect(
        serviceTypeFromJson({'id': 'f1', 'billingUnit': 'per_visit'}).perVisit,
        isTrue,
      );
    });

    test('sends the billing unit and clears a removed add-on', () {
      final json = serviceTypeToJson(
        ServiceType('s1', 'Alltag', 'begleitung', 3000),
        null,
      );

      expect(json['billingUnit'], 'minutes');
      expect(json.containsKey('addonServiceTypeId'), isTrue);
      expect(json['addonServiceTypeId'], isNull);
      expect(
        serviceTypeToJson(_flat('f1', 'Pauschale'), null)['billingUnit'],
        'per_visit',
      );
    });
  });

  group('invoice line quantity', () {
    test('a flat line counts visits, a line by time hours', () {
      final flat = serviceTypeFromJson({}).perVisit;
      expect(flat, isFalse);
      final lines = billablePreviewFromJson({
        'visitCount': 2,
        'totalCents': 7000,
        'unsignedVisitCount': 0,
        'lines': [
          {
            'description': 'Unterstützung im Alltag',
            'quantityMinutes': 90,
            'unitPriceCents': 3000,
            'amountCents': 4500,
          },
          {
            'description': 'Anfahrtspauschale',
            'quantityMinutes': 0,
            'quantity': 4,
            'unitPriceCents': 500,
            'amountCents': 2000,
          },
        ],
      }).lines;

      expect(lines[0].quantityLabel, '1,5 h');
      expect(lines[1].quantityLabel, 'Anzahl 4');
      expect(lines[1].amountCents, 2000);
    });
  });

  for (final width in [320.0, 1280.0]) {
    // Story: anfahrtspauschale: Anfahrtspauschale anlegen
    testWidgets('a flat service is created with its price per visit at '
        '${width.toInt()} px', (tester) async {
      await _pump(
        tester,
        Builder(
          builder: (context) => TextButton(
            onPressed: () => showServiceTypeDialog(context),
            child: const Text('öffnen'),
          ),
        ),
        width,
      );
      await tester.tap(find.text('öffnen'));
      await tester.pumpAndSettle();

      await tester.enterText(find.widgetWithText(TextField, 'Code'), 'AP');
      await tester.enterText(
        find.widgetWithText(TextField, 'Bezeichnung'),
        'Anfahrtspauschale',
      );
      await tester.tap(find.text('nach Zeit'));
      await tester.pumpAndSettle();
      await tester.tap(find.text('pauschal je Einsatz').last);
      await tester.pumpAndSettle();
      expect(find.text('Zusatzleistung je Einsatz'), findsNothing);
      await tester.enterText(
        find.widgetWithText(TextField, 'Preis je Einsatz in €'),
        '5,00',
      );
      await tester.tap(find.text('Anlegen'));
      await tester.pumpAndSettle();

      final created = appState.serviceTypes.last;
      expect(created.perVisit, isTrue);
      expect(created.priceCents, 500);
      expect(created.unit, 'Einsatz');
      expect(tester.takeException(), isNull);
    });

    // Story: anfahrtspauschale: Dialog schlägt 5,00 € vor
    testWidgets('a new flat service suggests 5,00 € at ${width.toInt()} px', (
      tester,
    ) async {
      await _openNewDialog(tester, width);

      expect(_priceField('Preis pro Stunde in €'), findsOneWidget);
      expect(_priceText(tester, 'Preis pro Stunde in €'), '35,00');
      await _chooseFlat(tester);

      expect(_priceText(tester, 'Preis je Einsatz in €'), '5,00');
      expect(tester.takeException(), isNull);
    });

    // Story: anfahrtspauschale: Eigener Preis bleibt
    testWidgets('an own price survives choosing the flat fee at '
        '${width.toInt()} px', (tester) async {
      await _openNewDialog(tester, width);

      await tester.enterText(_priceField('Preis pro Stunde in €'), '7,50');
      await _chooseFlat(tester);

      expect(_priceText(tester, 'Preis je Einsatz in €'), '7,50');
      expect(tester.takeException(), isNull);
    });

    testWidgets('an existing service keeps its price when its billing mode '
        'changes at ${width.toInt()} px', (tester) async {
      await _openDialog(tester, _timed(), width);

      await _chooseFlat(tester);

      expect(_priceText(tester, 'Preis je Einsatz in €'), '30,00');
    });

    testWidgets('going back to time restores the hourly suggestion at '
        '${width.toInt()} px', (tester) async {
      await _openNewDialog(tester, width);
      await _chooseFlat(tester);

      await tester.tap(find.text('pauschal je Einsatz'));
      await tester.pumpAndSettle();
      await tester.tap(find.text('nach Zeit').last);
      await tester.pumpAndSettle();

      expect(_priceText(tester, 'Preis pro Stunde in €'), '35,00');
    });

    // Story: anfahrtspauschale: Anfahrtspauschale zu jedem Einsatz
    testWidgets('an add-on is chosen from the flat services at '
        '${width.toInt()} px', (tester) async {
      appState.serviceTypes.add(_flat('f1', 'Anfahrtspauschale'));
      await _openDialog(tester, _timed(), width);

      await tester.ensureVisible(find.text('Zusatzleistung je Einsatz'));
      await tester.tap(find.text('Keine'));
      await tester.pumpAndSettle();
      await tester.tap(find.text('Anfahrtspauschale').last);
      await tester.pumpAndSettle();
      await tester.tap(find.text('Speichern'));
      await tester.pumpAndSettle();

      final saved = appState.serviceTypes.firstWhere((s) => s.id == 'm1');
      expect(saved.addonServiceTypeId, 'f1');
      expect(saved.addonServiceTypeName, 'Anfahrtspauschale');
      expect(tester.takeException(), isNull);
    });

    testWidgets('more than five flat services open a search at '
        '${width.toInt()} px', (tester) async {
      for (var i = 1; i <= 6; i++) {
        appState.serviceTypes.add(_flat('f$i', 'Pauschale $i'));
      }
      await _openDialog(tester, _timed(), width);

      expect(find.byType(SearchSelect<String>), findsWidgets);
      await searchAndSelect(
        tester,
        find.widgetWithText(TextField, 'Zusatzleistung je Einsatz'),
        'Pauschale 6',
      );
      await tester.tap(find.text('Speichern'));
      await tester.pumpAndSettle();

      expect(
        appState.serviceTypes
            .firstWhere((s) => s.id == 'm1')
            .addonServiceTypeId,
        'f6',
      );
    });

    testWidgets('a flat service offers no add-on at ${width.toInt()} px', (
      tester,
    ) async {
      final flat = _flat('f1', 'Anfahrtspauschale');
      appState.serviceTypes.add(flat);
      await _openDialog(tester, flat, width);

      expect(find.text('Zusatzleistung je Einsatz'), findsNothing);
      expect(find.text('Preis je Einsatz in €'), findsOneWidget);
    });

    testWidgets('the catalog names the add-on under the service at '
        '${width.toInt()} px', (tester) async {
      final main = appState.serviceTypes.first;
      appState.serviceTypes
        ..add(_flat('f1', 'Anfahrtspauschale'))
        ..[0] = ServiceType(
          main.id,
          main.name,
          main.category,
          main.priceCents,
          addonServiceTypeId: 'f1',
          addonServiceTypeName: 'Anfahrtspauschale',
        );
      await _pump(
        tester,
        const SettingsPage(section: SettingsSection.services),
        width,
      );

      expect(find.text('+ Anfahrtspauschale je Einsatz'), findsOneWidget);
      expect(find.textContaining('je Einsatz'), findsWidgets);
    });

    // Story: anfahrtspauschale: Anfahrtspauschale zu jedem Einsatz
    testWidgets('the invoice shows the count of a flat line at '
        '${width.toInt()} px', (tester) async {
      final invoice = appState.invoices.firstWhere((i) => i.status == 'issued');
      invoice.lines
        ..clear()
        ..addAll([
          InvoiceLine('Unterstützung im Alltag', 360, 3000),
          InvoiceLine('Anfahrtspauschale', 0, 500, visits: 4),
        ]);
      await _pump(tester, InvoiceDetailPage(invoiceId: invoice.id), width);

      expect(find.text('Anzahl 4'), findsOneWidget);
      expect(find.text('6,0 h'), findsOneWidget);
    });
  }
}
