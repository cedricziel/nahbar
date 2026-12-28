import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/screens/client_dialog.dart';
import 'package:nahbar/screens/clients.dart';
import 'package:nahbar/theme.dart';

import 'master_data_test.dart' show field, pumpHost;
import 'support/search_select.dart';
import 'support/fake_api.dart';
import 'support/me.dart';

const _contact = {
  'name': 'Tochter Anna',
  'relation': 'Tochter',
  'phone': '0171 1',
  'email': '',
  'street': 'Angehörigenweg 7',
  'zip': '41460',
  'city': 'Neuss',
  'authorized': false,
};

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  late AppState original;
  setUp(() => original = appState);
  tearDown(() => appState = original);

  for (final width in [320.0, 1280.0]) {
    group('$width px', () {
      late FakeApi api;
      final saved = <Map<String, dynamic>>[];

      Future<void> connect(
        WidgetTester tester, {
        Map<String, dynamic>? rejection,
      }) async {
        saved.clear();
        api = FakeApi((request) {
          switch (request.path) {
            case '/auth/login':
              return {'token': 'test-token'};
            case '/me':
              return {
                'id': 'user',
                'name': 'Büro',
                'email': 'buero@example.de',
                ...meAccess('office'),
                'tenantId': 'tenant',
                'tenantName': 'Testbetrieb',
                'team': '',
              };
            case '/postcodes/lookup':
              return {
                'plz': '40210',
                'places': ['Düsseldorf'],
              };
          }
          if (request.path == '/payers') {
            return {
              'items': [
                for (final (id, name, type) in [
                  ('p1', 'Sozialamt', 'social_welfare'),
                  ('p2', 'AOK Rheinland', 'pflegekasse'),
                  ('p3', 'Private Pflege', 'private_insurance'),
                ])
                  {'id': id, 'name': name, 'type': type, 'active': true},
              ],
            };
          }
          if (request.path == '/clients' && request.method == 'POST') {
            if (rejection != null) throw FakeHttpError(422, rejection);
            final body = request.data as Map<String, dynamic>;
            saved.add(body);
            return {'id': 'c2', ...body};
          }
          if (request.path == '/clients') {
            return {
              'items': [
                {
                  'id': 'c1',
                  'firstName': 'Erika',
                  'lastName': 'Beispiel',
                  'birthDate': '1936-01-12',
                  'careLevel': 2,
                  'billingMode': 'private',
                  'status': 'active',
                  'contacts': [_contact],
                },
              ],
            };
          }
          return {'items': []};
        });
        final state = api.state();
        addTearDown(state.dispose);
        expect(
          await tester.runAsync(() => state.connect('buero@example.de', 'x')),
          isTrue,
        );
        appState = state;
      }

      Future<void> openNew(
        WidgetTester tester, {
        Map<String, dynamic>? rejection,
      }) async {
        await connect(tester, rejection: rejection);
        await pumpHost(
          tester,
          (context) => showClientDialog(context),
          size: Size(width, 900),
        );
        await tester.enterText(field('Vorname'), 'Erika');
        await tester.enterText(field('Nachname'), 'Muster');
        await tester.enterText(field('Geburtsdatum'), '12011936');
        await tester.testTextInput.receiveAction(TextInputAction.next);
        await tester.pumpAndSettle();
      }

      Future<void> tap(WidgetTester tester, String text) async {
        await tester.ensureVisible(find.text(text));
        await tester.tap(find.text(text));
        await tester.pumpAndSettle();
      }

      Future<void> type(WidgetTester tester, String label, String text) async {
        await tester.ensureVisible(field(label));
        await tester.enterText(field(label), text);
        await tester.runAsync(
          () => Future<void>.delayed(const Duration(milliseconds: 50)),
        );
        await tester.pumpAndSettle();
      }

      double top(WidgetTester tester, String label) =>
          tester.getTopLeft(find.text(label).first).dy;

      // Story: kunden-eingabehilfen: Anschrift eines Angehörigen speichern
      // Story: kunden-eingabehilfen: Ort zur Postleitzahl eines Kontakts
      testWidgets('a contact takes an address and the place of its code', (
        tester,
      ) async {
        await openNew(tester);
        await tap(tester, 'Kontakt hinzufügen');
        await type(tester, 'Name', 'Tochter Anna');
        await type(tester, 'Straße (optional)', 'Angehörigenweg 7');
        await type(tester, 'PLZ (optional)', '40210');
        await tap(tester, 'Anlegen');

        final contact = (saved.single['contacts'] as List).single as Map;
        expect(contact['street'], 'Angehörigenweg 7');
        expect(contact['zip'], '40210');
        expect(contact['city'], 'Düsseldorf');
        expect(saved.single['city'], '', reason: 'only the contact is filled');
        expect(tester.takeException(), isNull);
      });

      // Story: kunden-eingabehilfen: Unbrauchbare Postleitzahl eines Kontakts
      testWidgets('a rejected contact postal code shows at its field', (
        tester,
      ) async {
        await openNew(
          tester,
          rejection: {
            'error': 'validation failed',
            'fields': {'contacts[0].zip': 'invalid'},
          },
        );
        await tap(tester, 'Kontakt hinzufügen');
        await type(tester, 'Name', 'Tochter Anna');
        await type(tester, 'PLZ (optional)', '4146');
        await tap(tester, 'Anlegen');

        expect(
          tester
              .widget<TextField>(field('PLZ (optional)'))
              .decoration!
              .errorText,
          isNotNull,
        );
      });

      // Story: kunden-eingabehilfen: Anschrift eines Angehörigen speichern
      testWidgets('the client page shows the address of a contact', (
        tester,
      ) async {
        await connect(tester);
        tester.view.physicalSize = Size(width, 2400);
        tester.view.devicePixelRatio = 1;
        addTearDown(tester.view.reset);
        await tester.pumpWidget(
          MaterialApp(
            theme: buildNahbarTheme(),
            home: const ClientDetailPage(clientId: 'c1'),
          ),
        );
        await tester.pumpAndSettle();

        await tester.ensureVisible(find.text('Kontakte'));
        await tester.pumpAndSettle();
        await tester.tap(find.text('Kontakte'));
        await tester.pumpAndSettle();

        expect(
          find.textContaining('Angehörigenweg 7, 41460 Neuss'),
          findsOneWidget,
        );
      });

      // Story: erstgespraech: Rechnungs-E-Mail und Versicherungsart bei den Stammdaten
      testWidgets(
        'billing e-mail and insurance kind sit with the master data',
        (tester) async {
          await openNew(tester);

          expect(find.text('E-Mail für Rechnungen'), findsOneWidget);
          expect(find.text('Versicherungsart'), findsOneWidget);
          expect(
            top(tester, 'E-Mail für Rechnungen'),
            greaterThan(top(tester, 'Telefon')),
          );
          expect(
            top(tester, 'E-Mail für Rechnungen'),
            lessThan(top(tester, 'Kostenträger')),
          );
          expect(
            top(tester, 'Versicherungsart'),
            greaterThan(top(tester, 'Versichertennummer')),
          );
          expect(
            top(tester, 'Versicherungsart'),
            lessThan(top(tester, 'Erstgespräch')),
          );

          await type(tester, 'E-Mail für Rechnungen', 'rechnung@example.org');
          await tap(tester, 'Anlegen');
          expect(saved.single['billingEmail'], 'rechnung@example.org');
        },
      );

      // Story: erstgespraech: Rechnungs-E-Mail und Versicherungsart bei den Stammdaten
      testWidgets('payer, insurance number and billing type come in order', (
        tester,
      ) async {
        await openNew(tester);
        final order = [
          'Kostenträger',
          'Versichertennummer',
          'Abrechnungsart',
          'Versicherungsart',
        ].map((label) => top(tester, label)).toList();
        expect(order, [...order]..sort());
      });

      // Story: erstgespraech: Versicherungsart aus dem Kostenträger
      testWidgets('the insurance kind follows the payer and stays editable', (
        tester,
      ) async {
        String kind() => tester
            .state<FormFieldState<String>>(
              find.widgetWithText(
                DropdownButtonFormField<String>,
                'Versicherungsart',
              ),
            )
            .value!;
        await openNew(tester);
        expect(kind(), '', reason: 'the first payer says nothing about it');

        await searchAndSelect(tester, field('Kostenträger'), 'AOK Rheinland');
        expect(kind(), 'statutory');
        await searchAndSelect(tester, field('Kostenträger'), 'Private Pflege');
        expect(kind(), 'private');
        await searchAndSelect(tester, field('Kostenträger'), 'Sozialamt');
        expect(kind(), 'private', reason: 'a Sozialamt says nothing about it');

        await tester.ensureVisible(find.text('Versicherungsart'));
        await tester.tap(find.text('Privat'));
        await tester.pumpAndSettle();
        await tester.tap(find.text('Gesetzlich').last);
        await tester.pumpAndSettle();
        await tap(tester, 'Anlegen');
        expect(saved.single['insuranceKind'], 'statutory');
      });

      // Story: erstgespraech: Abgelehnte Angaben bei den Stammdaten
      testWidgets('server errors reach the moved fields', (tester) async {
        await openNew(
          tester,
          rejection: {
            'error': 'validation failed',
            'fields': {'billingEmail': 'invalid', 'insuranceKind': 'invalid'},
            'messages': {
              'billingEmail': 'Rechnungsadresse prüfen.',
              'insuranceKind': 'Versicherungsart prüfen.',
            },
          },
        );
        await tap(tester, 'Anlegen');

        expect(find.text('Rechnungsadresse prüfen.'), findsOneWidget);
        expect(find.text('Versicherungsart prüfen.'), findsOneWidget);
      });

      // Story: doppelbesetzung: Neuer Kunde beginnt mit einer Kraft
      testWidgets('a new client is not asked for two carers', (tester) async {
        await openNew(tester);
        await tester.ensureVisible(find.text('Besuchsrhythmus'));
        await tap(tester, 'Kein Rhythmus');
        await tester.tap(find.text('Wöchentlich').last);
        await tester.pumpAndSettle();

        expect(find.text('Braucht 2 Kräfte'), findsNothing);
      });
    });
  }
}
