import 'package:dio/dio.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/api_mapping.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/client_addon_price_model.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/screens/client_addon_prices.dart';
import 'package:nahbar/screens/clients.dart';
import 'package:nahbar/theme.dart';

import 'support/fake_api.dart';
import 'support/me.dart';

const _sizes = [Size(320, 900), Size(1280, 900)];

const _note = 'gleicher Haushalt wie Frau Meier';

Map<String, dynamic> _price(
  String id, {
  String from = '2027-03-01',
  String? to,
  int cents = 250,
  String note = _note,
}) => {
  'id': id,
  'clientId': 'c1',
  'serviceTypeId': 's-anfahrt',
  'serviceTypeName': 'Anfahrtspauschale',
  'amountCents': cents,
  'validFrom': from,
  'validTo': to,
  'note': note,
};

/// Picks [day] in the calendar of the date field that starts with [label].
Future<void> _pickDay(WidgetTester tester, String label, DateTime day) async {
  await tester.tap(find.textContaining(label));
  await tester.pumpAndSettle();
  final today = DateTime.now();
  final months = (day.year - today.year) * 12 + day.month - today.month;
  for (var i = 0; i < months.abs(); i++) {
    await tester.tap(
      find.byTooltip(months > 0 ? 'Nächster Monat' : 'Vorheriger Monat'),
    );
    await tester.pumpAndSettle();
  }
  await tester.tap(find.text('${day.day}').first);
  await tester.tap(find.text('OK'));
  await tester.pumpAndSettle();
}

/// A session of [role] whose API keeps the agreements of the client `c1`.
class _Backend {
  _Backend({
    this.role = 'office',
    List<Map<String, dynamic>> prices = const [],
    this.refuse,
  }) : prices = [...prices];

  final String role;
  final List<Map<String, dynamic>> prices;

  /// Refuses saving an agreement, e.g. for an overlap.
  final FakeHttpError? refuse;
  final sent = <String, Object?>{};
  late final api = FakeApi(_respond);

  Map<String, dynamic> _respond(RequestOptions request) {
    final key =
        '${request.method} ${request.uri.path.replaceFirst('/api/v1', '')}';
    if (request.method != 'GET') sent[key] = request.data;
    switch (key) {
      case 'POST /auth/login':
        return {'token': 'token'};
      case 'GET /me':
        return {
          'id': 'u',
          'name': 'Test Person',
          'email': 'p@x.de',
          ...meAccess(role),
          'tenantId': 't',
          'tenantName': 'Betrieb',
          'team': 'Team A',
        };
      case 'GET /clients':
        return {
          'items': [
            {
              'id': 'c1',
              'firstName': 'Heinz',
              'lastName': 'Meier',
              'birthDate': '1940-01-01',
              'status': 'active',
            },
          ],
        };
      case 'GET /service-types':
        return {
          'items': [
            {
              'id': 's-anfahrt',
              'name': 'Anfahrtspauschale',
              'category': 'Pauschale',
              'priceCents': 500,
              'active': true,
              'billingUnit': 'per_visit',
              'unit': 'Einsatz',
            },
            {
              'id': 's-hour',
              'name': 'Einzelbetreuung',
              'category': 'Betreuung',
              'priceCents': 3900,
              'active': true,
              'billingUnit': 'hourly',
              'unit': 'hour',
            },
          ],
        };
      case 'GET /clients/c1/addon-prices':
        return {'items': prices};
      case 'POST /clients/c1/addon-prices':
        if (refuse != null) throw refuse!;
        final created = {
          ..._price('new'),
          ...(request.data as Map).cast<String, dynamic>(),
          'id': 'new',
          'clientId': 'c1',
          'serviceTypeName': 'Anfahrtspauschale',
        };
        prices.add(created);
        return created;
      case 'PUT /clients/c1/addon-prices/p1':
        final changed = {
          ..._price('p1'),
          ...(request.data as Map).cast<String, dynamic>(),
        };
        prices
          ..clear()
          ..add(changed);
        return changed;
      case 'DELETE /clients/c1/addon-prices/p1':
        prices.clear();
        return {};
    }
    return {'items': []};
  }

  Future<AppState> signIn() async {
    final state = api.state();
    addTearDown(state.dispose);
    expect(await state.connect('p@x.de', 'pw'), isTrue, reason: state.error);
    return state;
  }
}

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  late AppState original;
  setUp(() => original = appState);
  tearDown(() => appState = original);

  test('the summary names service, amount, period and note', () {
    final open = clientAddonPriceFromJson(_price('p1'));
    expect(
      open.summary,
      'Anfahrtspauschale · ${euro(250, precise: true)} je Einsatz · '
      'ab 01.03.2027 · $_note',
    );

    final closed = clientAddonPriceFromJson(
      _price('p2', to: '2027-03-31', note: ''),
    );
    expect(
      closed.summary,
      'Anfahrtspauschale · ${euro(250, precise: true)} je Einsatz · '
      '01.03.2027 bis 31.03.2027',
    );
  });

  test('the API answer maps to an agreement', () {
    final ClientAddonPrice price = clientAddonPriceFromJson(
      _price('p1', to: '2027-06-30'),
    );

    expect(price.serviceTypeId, 's-anfahrt');
    expect(price.amountCents, 250);
    expect(price.validFrom, DateTime(2027, 3, 1));
    expect(price.validTo, DateTime(2027, 6, 30));
    expect(price.note, _note);
  });

  for (final size in _sizes) {
    final width = size.width.toInt();

    group('at $width px', () {
      Future<_Backend> open(
        WidgetTester tester, {
        String role = 'office',
        List<Map<String, dynamic>> prices = const [],
        FakeHttpError? refuse,
      }) async {
        final backend = _Backend(role: role, prices: prices, refuse: refuse);
        appState = (await tester.runAsync(backend.signIn))!;
        tester.view.physicalSize = size;
        tester.view.devicePixelRatio = 1;
        addTearDown(tester.view.reset);
        await tester.pumpWidget(
          MaterialApp(
            theme: buildNahbarTheme(),
            home: Scaffold(
              body: SingleChildScrollView(
                child: ClientAddonPricesCard(client: appState.clients.single),
              ),
            ),
          ),
        );
        await tester.pumpAndSettle();
        return backend;
      }

      final summary =
          'Anfahrtspauschale · ${euro(250, precise: true)} je Einsatz · '
          'ab 01.03.2027 · $_note';

      testWidgets('the office sees the agreement and the buttons', (
        tester,
      ) async {
        await open(tester, prices: [_price('p1')]);

        expect(find.text('Abrechnung'), findsOneWidget);
        expect(find.text(summary), findsOneWidget);
        expect(find.widgetWithText(TextButton, 'Vereinbarung'), findsOneWidget);
        expect(find.byTooltip('Vereinbarung bearbeiten'), findsOneWidget);
        expect(tester.takeException(), isNull);
      });

      // Story: anfahrtspauschale: Verwaltung sieht die Vereinbarung nur
      testWidgets('Verwaltung sees the agreement but cannot change it', (
        tester,
      ) async {
        await open(tester, role: 'verwaltung', prices: [_price('p1')]);

        expect(find.text(summary), findsOneWidget);
        expect(find.widgetWithText(TextButton, 'Vereinbarung'), findsNothing);
        expect(find.byTooltip('Vereinbarung bearbeiten'), findsNothing);
        expect(tester.takeException(), isNull);
      });

      testWidgets('says so when the catalogue price applies', (tester) async {
        await open(tester);

        expect(
          find.textContaining('Es gilt der Preis aus dem Katalog'),
          findsOneWidget,
        );
      });

      // Story: anfahrtspauschale: Vereinbarung in der Kundenseite anlegen
      testWidgets('the office agrees an amount for the client', (tester) async {
        final backend = await open(tester);

        await tester.tap(find.widgetWithText(TextButton, 'Vereinbarung'));
        await tester.pumpAndSettle();
        expect(find.text('Vereinbarung anlegen'), findsOneWidget);
        // The only flat service is preselected, and only flat services are offered.
        expect(find.text('Anfahrtspauschale'), findsOneWidget);
        expect(find.text('Einzelbetreuung'), findsNothing);
        await tester.enterText(
          find.widgetWithText(TextField, 'Betrag je Einsatz in €'),
          '2,50',
        );
        await _pickDay(tester, 'Gültig ab', DateTime(2027, 3, 1));
        await tester.enterText(
          find.widgetWithText(TextField, 'Notiz (optional)'),
          _note,
        );
        await tester.tap(find.widgetWithText(FilledButton, 'Anlegen'));
        await tester.pumpAndSettle();

        expect(backend.sent['POST /clients/c1/addon-prices'], {
          'serviceTypeId': 's-anfahrt',
          'amountCents': 250,
          'validFrom': '2027-03-01',
          'validTo': null,
          'note': _note,
        });
        expect(find.text('Vereinbarung anlegen'), findsNothing);
        expect(find.text(summary), findsOneWidget);
        expect(tester.takeException(), isNull);
      });

      testWidgets('an amount that is no euro value stays in the dialog', (
        tester,
      ) async {
        final backend = await open(tester);

        await tester.tap(find.widgetWithText(TextButton, 'Vereinbarung'));
        await tester.pumpAndSettle();
        await tester.enterText(
          find.widgetWithText(TextField, 'Betrag je Einsatz in €'),
          'viel',
        );
        await tester.tap(find.widgetWithText(FilledButton, 'Anlegen'));
        await tester.pumpAndSettle();

        expect(find.text('Gib einen Betrag in Euro an.'), findsOneWidget);
        expect(backend.sent, isNot(contains('POST /clients/c1/addon-prices')));
      });

      testWidgets('an overlapping period is refused with the API text', (
        tester,
      ) async {
        await open(
          tester,
          refuse: const FakeHttpError(422, {
            'error': 'Bitte Zusatzleistung, Betrag und Zeitraum prüfen.',
            'fields': {'validFrom': 'overlap'},
            'messages': {
              'validFrom': 'Der Zeitraum überschneidet sich mit einer bestehenden Vereinbarung.',
            },
          }),
        );

        await tester.tap(find.widgetWithText(TextButton, 'Vereinbarung'));
        await tester.pumpAndSettle();
        await tester.enterText(
          find.widgetWithText(TextField, 'Betrag je Einsatz in €'),
          '2,50',
        );
        await tester.tap(find.widgetWithText(FilledButton, 'Anlegen'));
        await tester.pumpAndSettle();

        expect(find.textContaining('überschneidet sich'), findsOneWidget);
        expect(find.text('Vereinbarung anlegen'), findsOneWidget);
      });

      testWidgets('changes an agreement and ends it', (tester) async {
        final backend = await open(tester, prices: [_price('p1')]);

        await tester.tap(find.byTooltip('Vereinbarung bearbeiten'));
        await tester.pumpAndSettle();
        await tester.tap(find.text('Ändern').last);
        await tester.pumpAndSettle();
        expect(find.text('Vereinbarung ändern'), findsOneWidget);
        await tester.enterText(
          find.widgetWithText(TextField, 'Betrag je Einsatz in €'),
          '3',
        );
        await tester.tap(find.widgetWithText(FilledButton, 'Speichern'));
        await tester.pumpAndSettle();

        expect(backend.sent['PUT /clients/c1/addon-prices/p1'], {
          'serviceTypeId': 's-anfahrt',
          'amountCents': 300,
          'validFrom': '2027-03-01',
          'validTo': null,
          'note': _note,
        });
        expect(
          find.textContaining('${euro(300, precise: true)} je Einsatz'),
          findsOneWidget,
        );
        expect(tester.takeException(), isNull);
      });

      testWidgets('deletes an agreement after asking', (tester) async {
        final backend = await open(tester, prices: [_price('p1')]);

        await tester.tap(find.byTooltip('Vereinbarung bearbeiten'));
        await tester.pumpAndSettle();
        await tester.tap(find.text('Löschen').last);
        await tester.pumpAndSettle();
        expect(find.text('Vereinbarung löschen?'), findsOneWidget);
        await tester.tap(find.widgetWithText(TextButton, 'Abbrechen'));
        await tester.pumpAndSettle();
        expect(
          backend.sent,
          isNot(contains('DELETE /clients/c1/addon-prices/p1')),
        );

        await tester.tap(find.byTooltip('Vereinbarung bearbeiten'));
        await tester.pumpAndSettle();
        await tester.tap(find.text('Löschen').last);
        await tester.pumpAndSettle();
        await tester.tap(find.widgetWithText(FilledButton, 'Löschen'));
        await tester.pumpAndSettle();

        expect(backend.sent, contains('DELETE /clients/c1/addon-prices/p1'));
        expect(
          find.textContaining('Es gilt der Preis aus dem Katalog'),
          findsOneWidget,
        );
        expect(tester.takeException(), isNull);
      });

      testWidgets('the client page shows the card to those who read invoices', (
        tester,
      ) async {
        final backend = _Backend(prices: [_price('p1')]);
        appState = (await tester.runAsync(backend.signIn))!;
        tester.view.physicalSize = Size(size.width, 2400);
        tester.view.devicePixelRatio = 1;
        addTearDown(tester.view.reset);
        await tester.pumpWidget(
          MaterialApp(
            theme: buildNahbarTheme(),
            home: const Scaffold(
              body: ClientDetailPage(clientId: 'c1', tab: 'stammdaten'),
            ),
          ),
        );
        await tester.pumpAndSettle();

        expect(
          find.text('Abweichende Vereinbarungen für Zusatzleistungen'),
          findsOneWidget,
        );
        expect(find.textContaining('ab 01.03.2027'), findsOneWidget);
      });
    });
  }
}
