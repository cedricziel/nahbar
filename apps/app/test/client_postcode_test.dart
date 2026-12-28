import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/screens/client_dialog.dart';

import 'master_data_test.dart' show field, pumpHost;
import 'support/fake_api.dart';
import 'support/me.dart';
import 'support/search_select.dart';

const _places = <String, List<String>>{
  '40210': ['Düsseldorf'],
  '41460': ['Neuss'],
  '01945': ['Grünewald', 'Guteborn', 'Ruhland'],
  '00000': [],
};

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  late AppState original;
  setUp(() => original = appState);
  tearDown(() => appState = original);

  for (final width in [320.0, 1280.0]) {
    group('$width px', () {
      late FakeApi api;

      Future<void> openDialog(
        WidgetTester tester, {
        bool fail = false,
        bool existing = false,
      }) async {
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
              if (fail) throw const FakeHttpError(500);
              final plz = (request.data as Map)['plz'];
              return {'plz': plz, 'places': _places[plz] ?? <String>[]};
            case '/clients':
              return {
                'items': [
                  if (existing)
                    {
                      'id': 'c1',
                      'firstName': 'Erika',
                      'lastName': 'Meier',
                      'birthDate': '1936-01-12',
                      'careLevel': 2,
                      'billingMode': 'private',
                      'budgetCents': 13100,
                      'status': 'active',
                      'zip': '41460',
                      'city': 'Neuss',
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
        await pumpHost(
          tester,
          (context) => showClientDialog(
            context,
            existing: existing ? appState.clients.single : null,
          ),
          size: Size(width, 900),
        );
      }

      Future<void> typeZip(WidgetTester tester, String zip) async {
        await tester.enterText(field('Postleitzahl'), zip);
        await tester.runAsync(
          () => Future<void>.delayed(const Duration(milliseconds: 50)),
        );
        await tester.pumpAndSettle();
      }

      String city(WidgetTester tester) =>
          tester.widget<TextField>(field('Ort')).controller!.text;

      List<String> lookups() =>
          api.calls.where((call) => call.contains('/postcodes/')).toList();

      // Story: kunden-eingabehilfen: Ort wird gefüllt
      testWidgets('a unique postal code fills the empty place', (tester) async {
        await openDialog(tester);
        expect(
          city(tester),
          isEmpty,
          reason: 'a new client starts without a place',
        );

        await typeZip(tester, '40210');

        expect(city(tester), 'Düsseldorf');
        expect(lookups(), ['POST /api/v1/postcodes/lookup']);
        expect(
          api.calls.where((call) => call.contains('40210')),
          isEmpty,
          reason: 'the code travels in the body, not in the address',
        );
      });

      // Story: kunden-eingabehilfen: Postleitzahl mit mehreren Orten
      testWidgets('several places are offered and the chosen one is set', (
        tester,
      ) async {
        await openDialog(tester);

        await typeZip(tester, '01945');
        expect(city(tester), isEmpty, reason: 'nothing is guessed');
        final select = find.descendant(
          of: find.byKey(const Key('postcode-places')),
          matching: find.byType(TextField),
        );
        expect(select, findsOneWidget);
        await tester.ensureVisible(select);
        await tester.pumpAndSettle();
        await tester.tap(select);
        await tester.pumpAndSettle();
        for (final place in ['Grünewald', 'Guteborn', 'Ruhland']) {
          expect(find.widgetWithText(MenuItemButton, place), findsOneWidget);
        }
        await searchAndSelect(tester, select, 'Guteborn');

        expect(city(tester), 'Guteborn');
      });

      // Story: kunden-eingabehilfen: Unbekannte Postleitzahl
      testWidgets('an unknown postal code leaves the place free', (
        tester,
      ) async {
        await openDialog(tester);

        await typeZip(tester, '00000');

        expect(city(tester), isEmpty);
        expect(find.byKey(const Key('postcode-places')), findsNothing);
        expect(find.textContaining('Zur Postleitzahl gehört'), findsNothing);
        expect(find.text('Ungültige Eingabe'), findsNothing);
        expect(find.text('Bitte prüfe die markierten Felder.'), findsNothing);
        await tester.enterText(field('Ort'), 'Musterdorf');
        expect(city(tester), 'Musterdorf');
        expect(lookups(), hasLength(1));
      });

      // Story: kunden-eingabehilfen: Ort bereits eingetragen
      testWidgets(
        'a place that is already there is kept and the suggestion shown',
        (tester) async {
          await openDialog(tester);
          await tester.enterText(field('Ort'), 'Neuss');

          await typeZip(tester, '40210');

          expect(city(tester), 'Neuss');
          expect(
            find.text('Zur Postleitzahl gehört: Düsseldorf'),
            findsOneWidget,
          );

          await tester.tap(find.text('Zur Postleitzahl gehört: Düsseldorf'));
          await tester.pumpAndSettle();
          expect(city(tester), 'Düsseldorf');
          expect(find.textContaining('Zur Postleitzahl gehört'), findsNothing);
        },
      );

      testWidgets('a place that matches the code gets no suggestion', (
        tester,
      ) async {
        await openDialog(tester);
        await tester.enterText(field('Ort'), 'düsseldorf');

        await typeZip(tester, '40210');

        expect(lookups(), hasLength(1));
        expect(city(tester), 'düsseldorf');
        expect(find.textContaining('Zur Postleitzahl gehört'), findsNothing);
      });

      testWidgets('a place filled in follows the next postal code', (
        tester,
      ) async {
        await openDialog(tester);

        await typeZip(tester, '40210');
        await typeZip(tester, '41460');

        expect(city(tester), 'Neuss');
        await tester.enterText(field('Ort'), 'Meerbusch');
        await typeZip(tester, '40210');
        expect(city(tester), 'Meerbusch', reason: 'typed by hand, so kept');
        expect(
          find.text('Zur Postleitzahl gehört: Düsseldorf'),
          findsOneWidget,
        );
      });

      testWidgets('only five digits ask for places', (tester) async {
        await openDialog(tester);

        await typeZip(tester, '4021');
        await typeZip(tester, '4021A');
        await typeZip(tester, '402100');

        expect(lookups(), isEmpty);
        expect(city(tester), isEmpty);

        await typeZip(tester, '40210');
        expect(lookups(), hasLength(1));
      });

      testWidgets('a failing lookup leaves the place free without a message', (
        tester,
      ) async {
        await openDialog(tester, fail: true);

        await typeZip(tester, '40210');

        expect(lookups(), hasLength(1));
        expect(city(tester), isEmpty);
        expect(find.text('Bitte prüfe die markierten Felder.'), findsNothing);
        expect(tester.takeException(), isNull);
      });

      testWidgets('opening a client does not look anything up', (tester) async {
        await openDialog(tester, existing: true);

        expect(lookups(), isEmpty);
        expect(city(tester), 'Neuss');

        await typeZip(tester, '40210');
        expect(city(tester), 'Neuss');
        expect(
          find.text('Zur Postleitzahl gehört: Düsseldorf'),
          findsOneWidget,
        );
      });
    });
  }
}
