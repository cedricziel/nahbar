import 'package:dio/dio.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/screens/catalog_dialogs.dart';
import 'package:nahbar/screens/client_dialog.dart';
import 'package:nahbar/screens/employee_dialog.dart';
import 'package:nahbar/form_dialog.dart';
import 'package:nahbar/widgets.dart';

import 'support/me.dart';

/// Opens [open] from a button, so dialogs get a real navigator.
Future<void> pumpHost(
  WidgetTester tester,
  Future<void> Function(BuildContext) open, {
  Size size = const Size(1000, 900),
}) async {
  tester.view.physicalSize = size;
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.reset);
  await tester.pumpWidget(
    MaterialApp(
      home: Builder(
        builder: (context) => Scaffold(
          body: TextButton(
            onPressed: () => open(context),
            child: const Text('öffnen'),
          ),
        ),
      ),
    ),
  );
  await tester.tap(find.text('öffnen'));
  await tester.pumpAndSettle();
}

Finder field(String label) => find.widgetWithText(TextField, label);

var armReloadFailure = false;

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  testWidgets('creating a client validates, then adds it to the list', (
    tester,
  ) async {
    final before = appState.clients.length;
    await pumpHost(tester, (context) => showClientDialog(context));

    await tester.tap(find.text('Anlegen'));
    await tester.pumpAndSettle();
    expect(
      find.descendant(
        of: find.byType(DateField),
        matching: find.text('Pflichtfeld'),
      ),
      findsOneWidget,
    );
    expect(appState.clients, hasLength(before));

    await tester.enterText(field('Vorname'), 'Erika');
    await tester.enterText(field('Nachname'), 'Musterfrau');
    await tester.enterText(field('Geburtsdatum'), '01011940');
    await tester.tap(find.text('Anlegen'));
    await tester.pumpAndSettle();

    expect(appState.clients, hasLength(before + 1));
    expect(appState.clients.last.name, 'Erika Musterfrau');
    expect(appState.clients.last.budgetCents, isNull);
    expect(appState.clients.last.account.monthlyRateCents, 13100);
    expect(find.text('Neuen Kunden anlegen'), findsNothing);
  });

  testWidgets('a new Abtretungserklärung needs its start', (tester) async {
    final before = appState.clients.length;
    await pumpHost(tester, (context) => showClientDialog(context));
    await tester.enterText(field('Vorname'), 'Erika');
    await tester.enterText(field('Nachname'), 'Musterfrau');
    await tester.enterText(field('Geburtsdatum'), '01011940');
    final signed = find.text('Abtretungserklärung liegt unterschrieben vor');
    await tester.ensureVisible(signed);
    await tester.tap(signed);
    await tester.tap(find.text('Anlegen'));
    await tester.pumpAndSettle();

    expect(
      find.descendant(
        of: find.byWidgetPredicate(
          (w) => w is DateField && w.label == 'Abtretung gültig ab',
        ),
        matching: find.text('Pflichtfeld'),
      ),
      findsOne,
    );
    expect(appState.clients, hasLength(before));
  });

  testWidgets('editing a client keeps its identity and changes the budget', (
    tester,
  ) async {
    final original = appState.clients.first;
    await pumpHost(
      tester,
      (context) => showClientDialog(context, existing: original),
    );
    expect(find.text('Kunden bearbeiten'), findsOneWidget);

    await tester.enterText(
      field('Eigener Monatsbetrag in € (leer: gesetzlicher Betrag)'),
      '160,50',
    );
    await tester.tap(find.text('Speichern'));
    await tester.pumpAndSettle();

    final edited = appState.clients.firstWhere((c) => c.id == original.id);
    expect(edited.budgetCents, 16050);
    expect(edited.lastName, original.lastName);
    expect(edited.birthDate, original.birthDate);
    expect(edited.contacts.length, original.contacts.length);
  });

  testWidgets('editing a client without a payer keeps it without one', (
    tester,
  ) async {
    final unassigned = Client(
      id: 'c-unassigned',
      firstName: 'Ohne',
      lastName: 'Kostenträger',
      birthDate: DateTime(1940, 1, 1),
      careLevel: 2,
      street: '',
      zip: '',
      city: '',
      phone: '',
      payer: '',
      billingMode: 'Privatrechnung',
      budgetCents: 13100,
      usedCents: 0,
      status: 'active',
    );
    appState.clients.add(unassigned);
    addTearDown(() => appState.clients.remove(unassigned));
    expect(appState.payers, isNotEmpty);

    await pumpHost(
      tester,
      (context) => showClientDialog(context, existing: unassigned),
    );
    await tester.tap(find.text('Speichern'));
    await tester.pumpAndSettle();

    final saved = appState.clients.firstWhere((c) => c.id == unassigned.id);
    expect(saved.payerId, isNull);
    expect(saved.insuranceNumber, isEmpty);
  });

  testWidgets('the insurance number is checked and stored in capitals', (
    tester,
  ) async {
    final original = appState.clients.firstWhere(
      (c) => c.billingMode == 'Abtretung',
    );
    await pumpHost(
      tester,
      (context) => showClientDialog(context, existing: original),
    );
    expect(
      tester.widget<TextField>(field('Versichertennummer')).controller!.text,
      original.insuranceNumber,
    );

    await tester.enterText(field('Versichertennummer'), 'A12345');
    await tester.tap(find.text('Speichern'));
    await tester.pumpAndSettle();
    expect(
      find.text('Ein Buchstabe und neun Ziffern, z. B. A123456780.'),
      findsOneWidget,
    );

    await tester.enterText(field('Versichertennummer'), ' k987654321 ');
    await tester.tap(find.text('Speichern'));
    await tester.pumpAndSettle();
    expect(find.text('Kunden bearbeiten'), findsNothing);
    expect(
      appState.clients.firstWhere((c) => c.id == original.id).insuranceNumber,
      'K987654321',
    );
  });

  // Story: kundenliste: Kennung erfassen
  testWidgets('the Kennung is free text', (tester) async {
    final original = appState.clients.first;
    addTearDown(() => appState.clients[0] = original);
    await pumpHost(
      tester,
      (context) => showClientDialog(context, existing: original),
    );
    await tester.enterText(field('Kennung'), ' Tour Süd / 17 ');
    await tester.tap(find.text('Speichern'));
    await tester.pumpAndSettle();
    expect(
      appState.clients.firstWhere((c) => c.id == original.id).identifier,
      'Tour Süd / 17',
    );
  });

  testWidgets('an absurd amount is rejected instead of crashing the save', (
    tester,
  ) async {
    await pumpHost(
      tester,
      (context) => showClientDialog(context, existing: appState.clients.first),
    );
    await tester.enterText(
      field('Eigener Monatsbetrag in € (leer: gesetzlicher Betrag)'),
      '1e308',
    );
    await tester.tap(find.text('Speichern'));
    await tester.pumpAndSettle();

    expect(tester.takeException(), isNull);
    expect(find.text('Kunden bearbeiten'), findsOneWidget);
    expect(find.text('Gib einen Betrag in Euro an.'), findsOneWidget);
  });

  test(
    'a price effective in the future is only scheduled in demo mode',
    () async {
      final service = ServiceType(
        's-sched',
        'Geplant',
        'einzelbetreuung',
        3000,
      );
      await appState.saveServiceType(service);
      addTearDown(
        () => appState.serviceTypes.removeWhere((s) => s.id == service.id),
      );

      final tomorrow = DateTime.now().add(const Duration(days: 1));
      await appState.saveServiceType(
        ServiceType('s-sched', 'Geplant', 'einzelbetreuung', 3600),
        validFrom: tomorrow,
      );
      final scheduled = appState.serviceTypes.firstWhere(
        (s) => s.id == service.id,
      );
      expect(scheduled.priceCents, 3000);
      expect(scheduled.nextPriceCents, 3600);
      expect(
        scheduled.nextValidFrom,
        DateTime(tomorrow.year, tomorrow.month, tomorrow.day),
      );

      await appState.saveServiceType(
        ServiceType('s-sched', 'Geplant', 'einzelbetreuung', 3300),
        validFrom: DateTime.now(),
      );
      final today = appState.serviceTypes.firstWhere((s) => s.id == service.id);
      expect(today.priceCents, 3300);
    },
  );

  test('renaming a service keeps its scheduled price in demo mode', () async {
    final service = ServiceType('s-keep', 'Alt', 'einzelbetreuung', 3000);
    await appState.saveServiceType(service);
    addTearDown(
      () => appState.serviceTypes.removeWhere((s) => s.id == service.id),
    );
    final tomorrow = DateTime.now().add(const Duration(days: 1));
    await appState.saveServiceType(
      ServiceType('s-keep', 'Alt', 'einzelbetreuung', 3600),
      validFrom: tomorrow,
    );

    await appState.saveServiceType(
      ServiceType('s-keep', 'Neu', 'einzelbetreuung', 3000),
      validFrom: DateTime.now(),
    );
    final renamed = appState.serviceTypes.firstWhere((s) => s.id == service.id);
    expect(renamed.name, 'Neu');
    expect(renamed.nextPriceCents, 3600);
    expect(renamed.nextValidFrom, isNotNull);
  });

  test(
    'a payer that clients still use is only deactivated in demo mode',
    () async {
      final payer = Payer('p-used', 'Genutzt', 'pflegekasse', '108018007');
      appState.payers.add(payer);
      final client = Client(
        id: 'c-used',
        firstName: 'Mit',
        lastName: 'Kostenträger',
        birthDate: DateTime(1940, 1, 1),
        careLevel: 2,
        street: '',
        zip: '',
        city: '',
        phone: '',
        payer: payer.name,
        payerId: payer.id,
        billingMode: 'Abtretung',
        budgetCents: 13100,
        usedCents: 0,
        status: 'active',
      );
      appState.clients.add(client);
      addTearDown(() {
        appState.clients.remove(client);
        appState.payers.removeWhere((p) => p.id == payer.id);
      });

      expect(await appState.deletePayer(payer), isFalse);
      expect(
        appState.payers.singleWhere((p) => p.id == payer.id).active,
        isFalse,
      );

      final free = Payer('p-free', 'Frei', 'self_payer', '');
      appState.payers.add(free);
      expect(await appState.deletePayer(free), isTrue);
      expect(appState.payers.any((p) => p.id == free.id), isFalse);
    },
  );

  testWidgets('a new client defaults to the first active payer', (
    tester,
  ) async {
    final inactive = Payer('p-off', 'Inaktiv', 'other', '', active: false);
    appState.payers.insert(0, inactive);
    addTearDown(() => appState.payers.removeWhere((p) => p.id == inactive.id));
    final firstActive = appState.payers.firstWhere((p) => p.active);

    await pumpHost(tester, (context) => showClientDialog(context));
    await tester.enterText(field('Vorname'), 'Aktiv');
    await tester.enterText(field('Nachname'), 'Kasse');
    await tester.enterText(field('Geburtsdatum'), '01011940');
    await tester.tap(find.text('Anlegen'));
    await tester.pumpAndSettle();

    expect(appState.clients.last.payerId, firstActive.id);
  });

  testWidgets('a form dialog cannot be dismissed while it saves', (
    tester,
  ) async {
    var saving = true;
    late StateSetter update;
    await pumpHost(
      tester,
      (context) => showDialog(
        context: context,
        builder: (_) => StatefulBuilder(
          builder: (_, setState) {
            update = setState;
            return FormDialog(
              title: 'Speichern',
              saveLabel: 'OK',
              saving: saving,
              onSave: () {},
              children: const [],
            );
          },
        ),
      ),
    );

    await tester.tapAt(const Offset(4, 4));
    await tester.pumpAndSettle();
    expect(find.text('Speichern'), findsOneWidget);

    update(() => saving = false);
    await tester.pump();
    await tester.tapAt(const Offset(4, 4));
    await tester.pumpAndSettle();
    expect(find.text('Speichern'), findsNothing);
  });

  testWidgets('a new employee needs a name and is listed afterwards', (
    tester,
  ) async {
    final before = appState.employees.length;
    await pumpHost(tester, (context) => showEmployeeDialog(context));
    await tester.tap(find.text('Anlegen'));
    await tester.pumpAndSettle();
    expect(appState.employees, hasLength(before));

    await tester.enterText(field('Vorname'), 'Lena');
    await tester.enterText(field('Nachname'), 'Neu');
    await tester.enterText(field('Wochenstunden'), '12,5');
    await tester.tap(find.text('Anlegen'));
    await tester.pumpAndSettle();

    final created = appState.employees.last;
    expect(created.name, 'Lena Neu');
    expect(created.weeklyHours, 12.5);
    expect(created.employmentType, 'part_time');
  });

  testWidgets('service type and payer dialogs save in demo mode', (
    tester,
  ) async {
    final services = appState.serviceTypes.length;
    await pumpHost(tester, (context) => showServiceTypeDialog(context));
    await tester.enterText(field('Code'), 'XT');
    await tester.enterText(field('Bezeichnung'), 'Testleistung');
    await tester.enterText(field('Preis pro Stunde in €'), '36,00');
    await tester.tap(find.text('Anlegen'));
    await tester.pumpAndSettle();
    expect(appState.serviceTypes, hasLength(services + 1));
    expect(appState.serviceTypes.last.priceCents, 3600);

    final payers = appState.payers.length;
    await pumpHost(tester, (context) => showPayerDialog(context));
    await tester.enterText(field('Name'), 'Testkasse');
    await tester.tap(find.text('Anlegen'));
    await tester.pumpAndSettle();
    expect(appState.payers, hasLength(payers + 1));
  });

  testWidgets('the client dialog fits a 320 px wide phone', (tester) async {
    await pumpHost(
      tester,
      (context) => showClientDialog(context, existing: appState.clients.first),
      size: const Size(320, 640),
    );
    expect(tester.takeException(), isNull);
    await tester.scrollUntilVisible(
      find.text('Kontakte und Angehörige'),
      200,
      scrollable: find.byType(Scrollable).last,
    );
    expect(tester.takeException(), isNull);
  });

  for (final width in [320.0, 1280.0]) {
    testWidgets('a contract end can be picked and cleared at $width px', (
      tester,
    ) async {
      await pumpHost(
        tester,
        (context) =>
            showClientDialog(context, existing: appState.clients.first),
        size: Size(width, 800),
      );

      final empty = find.text('Vertragsende festlegen');
      await tester.ensureVisible(empty);
      await tester.tap(empty);
      await tester.pumpAndSettle();
      await tester.tap(find.text('OK'));
      await tester.pumpAndSettle();

      expect(
        find.text('Vertragsende am ${dateDe(DateTime.now())}'),
        findsOneWidget,
      );
      final clear = find.byTooltip('Vertragsende entfernen');
      await tester.ensureVisible(clear);
      await tester.tap(clear);
      await tester.pumpAndSettle();
      expect(empty, findsOneWidget);
      expect(clear, findsNothing);
    });
  }

  group('API', () {
    test('updating a client sends PUT and replaces the list entry', () async {
      final requests = <RequestOptions>[];
      final state = apiState((request) {
        requests.add(request);
        if (request.method == 'PUT') {
          return {...clientJson, 'lastName': 'Geändert', 'budgetCents': 16000};
        }
        return defaultResponse(request);
      });
      addTearDown(state.dispose);
      await state.connect('demo@matthias.de', 'demo1234');

      final current = state.clients.single;
      await state.updateClient(
        Client(
          id: current.id,
          firstName: current.firstName,
          lastName: 'Geändert',
          birthDate: current.birthDate,
          careLevel: current.careLevel,
          street: current.street,
          zip: current.zip,
          city: current.city,
          phone: current.phone,
          payer: current.payer,
          payerId: current.payerId,
          billingMode: current.billingMode,
          assignmentSigned: current.assignmentSigned,
          budgetCents: 16000,
          usedCents: 0,
          status: 'active',
        ),
      );

      final put = requests.singleWhere((r) => r.method == 'PUT');
      expect(put.path, '/clients/client-1');
      expect((put.data as Map)['budgetCents'], 16000);
      expect((put.data as Map)['billingMode'], 'assignment');
      expect(state.clients.single.lastName, 'Geändert');
    });

    test('a 422 response exposes German field messages', () async {
      final state = apiState((request) {
        if (request.method == 'POST' && request.path == '/payers') {
          throw DioException(
            requestOptions: request,
            type: DioExceptionType.badResponse,
            response: Response(
              requestOptions: request,
              statusCode: 422,
              data: {
                'error': 'validation failed',
                'fields': {'ikNumber': 'invalid', 'name': 'required'},
              },
            ),
          );
        }
        return defaultResponse(request);
      });
      addTearDown(state.dispose);
      await state.connect('demo@matthias.de', 'demo1234');

      await expectLater(
        state.savePayer(Payer('new', '', 'pflegekasse', '12')),
        throwsA(
          isA<ApiError>()
              .having((e) => e.status, 'status', 422)
              .having((e) => e.fieldMessage('name'), 'name', 'Pflichtfeld')
              .having(
                (e) => e.fieldMessage('ikNumber'),
                'ikNumber',
                'Ungültige Eingabe',
              )
              .having((e) => e.fieldMessage('city'), 'city', isNull),
        ),
      );
      expect(state.payers, isEmpty);
    });

    test(
      'deleting a referenced service type reloads the deactivated row',
      () async {
        var deleted = false;
        final state = apiState((request) {
          if (request.method == 'DELETE') {
            deleted = true;
            return {'id': 's1', 'result': 'deactivated'};
          }
          if (request.path == '/service-types') {
            return {
              'items': [
                {
                  'id': 's1',
                  'name': 'Einzelbetreuung',
                  'category': 'einzelbetreuung',
                  'priceCents': 3500,
                  'active': !deleted,
                },
              ],
            };
          }
          return defaultResponse(request);
        });
        addTearDown(state.dispose);
        await state.connect('demo@matthias.de', 'demo1234');

        final removed = await state.deleteServiceType(
          state.serviceTypes.single,
        );
        expect(removed, isFalse);
        expect(state.serviceTypes.single.active, isFalse);
      },
    );

    test('a deactivation stays applied when the reload fails', () async {
      final state = apiState((request) {
        if (request.method == 'DELETE') {
          return {'id': 's1', 'result': 'deactivated'};
        }
        if (request.path == '/service-types' && request.method == 'GET') {
          if (armReloadFailure) {
            throw DioException(requestOptions: request);
          }
          return {
            'items': [
              {
                'id': 's1',
                'name': 'Einzelbetreuung',
                'category': 'einzelbetreuung',
                'priceCents': 3500,
                'active': true,
              },
            ],
          };
        }
        return defaultResponse(request);
      });
      addTearDown(state.dispose);
      await state.connect('demo@matthias.de', 'demo1234');
      armReloadFailure = true;
      addTearDown(() => armReloadFailure = false);

      final removed = await state.deleteServiceType(state.serviceTypes.single);
      expect(removed, isFalse);
      expect(state.serviceTypes.single.active, isFalse);
    });
  });
}

const clientJson = {
  'id': 'client-1',
  'firstName': 'Anna',
  'lastName': 'Müller',
  'birthDate': '1940-01-01T00:00:00Z',
  'careLevel': 3,
  'street': 'Bilker Allee 12',
  'zip': '40217',
  'city': 'Düsseldorf',
  'phone': '0211 1',
  'payerId': 'payer-1',
  'payerName': 'AOK',
  'billingMode': 'assignment',
  'assignmentSigned': true,
  'budgetCents': 13100,
  'budgetUsedCents': 0,
  'status': 'active',
  'contacts': [],
};

Map<String, dynamic> defaultResponse(RequestOptions request) {
  if (request.path == '/auth/login') return {'token': 'test-token'};
  if (request.path == '/me') {
    return {
      'id': 'user',
      'name': 'Sabine Weber',
      'email': 'demo@matthias.de',
      ...meAccess('office'),
      'tenantId': 'tenant',
      'tenantName': 'Testbetrieb',
      'team': '',
    };
  }
  if (request.path == '/clients') {
    return {
      'items': [clientJson],
    };
  }
  if (request.path == '/schedule') return {'assignments': []};
  return {'items': []};
}

AppState apiState(Map<String, dynamic> Function(RequestOptions) respond) {
  final dio = Dio();
  final client = ApiClient(dio: dio, baseUrl: 'http://localhost:8080/api/v1');
  dio.interceptors.add(
    InterceptorsWrapper(
      onRequest: (request, handler) {
        try {
          handler.resolve(
            Response(requestOptions: request, data: respond(request)),
          );
        } on DioException catch (error) {
          handler.reject(error, true);
        }
      },
    ),
  );
  return AppState(api: client);
}
