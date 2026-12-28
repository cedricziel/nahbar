import 'package:material_ui/material_ui.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/screens/client_dialog.dart';
import 'package:nahbar/theme.dart';
import 'package:nahbar/screens/client_intake_card.dart';

import 'master_data_test.dart' show field, pumpHost;
import 'support/fake_api.dart';
import 'support/me.dart';
import 'support/search_select.dart';

const _lists = <String, List<String>>{
  'task': ['Saugen', 'Wischen', 'Bad', 'Fenster', 'Küche'],
  'health': ['insulinpflichtig / Unterzuckerung möglich', 'immobil', 'dement'],
  'referral': [
    'Pflegekasse',
    'Pflegeberatung',
    'Hausarzt',
    'Angehörige oder Bekannte',
    'Internet',
    'Zeitung',
    'Sonstiges',
  ],
};

const _invalidEmail =
    'Bitte eine gültige E-Mail-Adresse für Rechnungen eingeben.';

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  late AppState original;
  setUp(() => original = appState);
  tearDown(() => appState = original);

  for (final width in [320.0, 1280.0]) {
    group('$width px', () {
      late FakeApi api;
      final saved = <Map<String, dynamic>>[];

      Future<void> openDialog(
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
          }
          if (request.path.startsWith('/settings/client-choices/')) {
            final kind = request.path.split('/').last;
            return {
              'items': [
                for (final (i, label) in _lists[kind]!.indexed)
                  {
                    'id': '$kind-$i',
                    'label': label,
                    'active': true,
                    'position': i + 1,
                  },
              ],
            };
          }
          if (request.path == '/clients' && request.method == 'POST') {
            if (rejection != null) throw FakeHttpError(422, rejection);
            final body = request.data as Map<String, dynamic>;
            saved.add(body);
            return {'id': 'c1', 'status': 'active', ...body};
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
          (context) => showClientDialog(context),
          size: Size(width, 900),
        );
        await tester.enterText(field('Vorname'), 'Erika');
        await tester.enterText(field('Nachname'), 'Meier');
        await tester.enterText(field('Geburtsdatum'), '12011936');
        await tester.testTextInput.receiveAction(TextInputAction.next);
        await tester.pumpAndSettle();
      }

      Future<void> openSection(WidgetTester tester) async {
        if (width < 600) {
          await tester.ensureVisible(find.text('Erstgespräch'));
          await tester.tap(find.text('Erstgespräch'));
          await tester.pumpAndSettle();
        }
      }

      Future<void> pick(
        WidgetTester tester,
        String label,
        String answer,
      ) async {
        final dropdown = find.widgetWithText(
          DropdownButtonFormField<String>,
          label,
        );
        await tester.ensureVisible(dropdown);
        await tester.tap(dropdown);
        await tester.pumpAndSettle();
        await tester.tap(find.text(answer).last);
        await tester.pumpAndSettle();
      }

      Future<void> pickHomeCare(WidgetTester tester, String answer) =>
          pick(tester, 'Ambulanter Dienst im Haus', answer);

      Future<void> submit(WidgetTester tester) async {
        await tester.ensureVisible(find.text('Anlegen'));
        await tester.tap(find.text('Anlegen'));
        await tester.pumpAndSettle();
      }

      testWidgets('the section is folded on a narrow screen only', (
        tester,
      ) async {
        await openDialog(tester);

        expect(find.text('Erstgespräch'), findsOneWidget);
        expect(
          find.text('Wegbeschreibung'),
          width < 600 ? findsNothing : findsOneWidget,
        );
        await openSection(tester);
        expect(find.text('Wegbeschreibung'), findsOneWidget);
      });

      // Story: erstgespraech: Vorgaben für neue Mandanten
      testWidgets('the dialog offers the lists of the tenant', (tester) async {
        await openDialog(tester);
        await openSection(tester);

        for (final (label, options) in [
          ('Aufgaben', _lists['task']!),
          ('Gesundheitliche Besonderheiten', _lists['health']!),
        ]) {
          final select = field(label);
          await tester.ensureVisible(select);
          await tester.tap(select);
          await tester.pumpAndSettle();
          for (final option in options) {
            expect(
              find.widgetWithText(MenuItemButton, option),
              findsOneWidget,
              reason: '$label offers $option',
            );
          }
          await tester.sendKeyEvent(LogicalKeyboardKey.escape);
          await tester.pumpAndSettle();
        }
      });

      // Story: erstgespraech: Ambulanter Dienst ohne Namen
      testWidgets('the name of the service exists for "ja" only', (
        tester,
      ) async {
        await openDialog(tester);
        await openSection(tester);
        expect(find.text('Name des Dienstes'), findsNothing);

        await pickHomeCare(tester, 'Ja');
        expect(field('Name des Dienstes'), findsOneWidget);
        await tester.enterText(
          field('Name des Dienstes'),
          'Pflegedienst Sonnenschein',
        );

        await pickHomeCare(tester, 'Nein');
        expect(
          find.text('Name des Dienstes'),
          findsNothing,
          reason: 'the dialog offers no name field at "nein"',
        );
        await submit(tester);

        expect(saved, hasLength(1));
        expect(saved.single['homeCareService'], 'no');
        expect(
          saved.single['homeCareServiceName'],
          '',
          reason: 'a name typed before is not sent after "nein"',
        );
      });

      // Story: erstgespraech: Ablageort erfassen
      testWidgets('the place of the Patientenverfügung is kept and shown', (
        tester,
      ) async {
        await openDialog(tester);
        await openSection(tester);
        expect(find.text('Wo liegt sie?'), findsNothing);

        await pick(tester, 'Patientenverfügung vorhanden', 'Ja');
        await tester.enterText(field('Wo liegt sie?'), 'beim Sohn');
        await submit(tester);
        expect(saved.single['advanceDirective'], 'yes');
        expect(saved.single['advanceDirectivePlace'], 'beim Sohn');

        await tester.pumpWidget(
          MaterialApp(
            theme: buildNahbarTheme(),
            home: Scaffold(
              body: SingleChildScrollView(
                child: ClientIntakeCard(client: appState.clients.single),
              ),
            ),
          ),
        );
        await tester.pumpAndSettle();
        expect(find.text('Patientenverfügung'), findsOneWidget);
        expect(find.text('Ja, beim Sohn'), findsOneWidget);
      });

      testWidgets('without a Patientenverfügung no place is sent', (
        tester,
      ) async {
        await openDialog(tester);
        await openSection(tester);
        await pick(tester, 'Patientenverfügung vorhanden', 'Ja');
        await tester.enterText(field('Wo liegt sie?'), 'beim Sohn');
        await pick(tester, 'Patientenverfügung vorhanden', 'Nein');
        expect(find.text('Wo liegt sie?'), findsNothing);
        await submit(tester);
        expect(saved.single['advanceDirective'], 'no');
        expect(saved.single['advanceDirectivePlace'], '');
      });

      // Story: erstgespraech: Ungültige Rechnungs-E-Mail
      testWidgets('the message of the server stands at the field', (
        tester,
      ) async {
        await openDialog(
          tester,
          rejection: {
            'error': 'validation failed',
            'fields': {'billingEmail': 'invalid'},
            'messages': {'billingEmail': _invalidEmail},
          },
        );
        await openSection(tester);
        await tester.enterText(
          field('E-Mail für Rechnungen'),
          'rechnung-at-beispiel.de',
        );
        await submit(tester);

        expect(find.text(_invalidEmail), findsOneWidget);
        expect(find.text('Neuen Kunden anlegen'), findsOneWidget);
      });

      testWidgets('a rejected field opens the folded section', (tester) async {
        await openDialog(
          tester,
          rejection: {
            'error': 'validation failed',
            'fields': {'billingEmail': 'invalid'},
            'messages': {'billingEmail': _invalidEmail},
          },
        );
        await submit(tester);

        expect(find.text(_invalidEmail), findsOneWidget);
      });

      testWidgets('choices and free texts reach the API as typed', (
        tester,
      ) async {
        await openDialog(tester);
        await openSection(tester);

        await pickHomeCare(tester, 'Ja');
        await tester.enterText(
          field('Name des Dienstes'),
          'Pflegedienst Sonnenschein',
        );
        await searchAndSelect(tester, field('Aufgaben'), 'Saugen');
        await searchAndSelect(tester, field('Aufgaben'), 'Bad');
        await tester.enterText(field('Aufgaben, weitere'), 'Blumen gießen');
        await searchAndSelect(
          tester,
          field('Gesundheitliche Besonderheiten'),
          'insulinpflichtig / Unterzuckerung möglich',
        );
        await searchAndSelect(
          tester,
          field('Woher kennen Sie uns?'),
          'Pflegeberatung',
        );
        expect(field('Sonstiges, bitte angeben'), findsNothing);
        await submit(tester);

        expect(saved, hasLength(1));
        final body = saved.single;
        expect(body['homeCareService'], 'yes');
        expect(body['homeCareServiceName'], 'Pflegedienst Sonnenschein');
        expect(body['tasks'], ['Saugen', 'Bad']);
        expect(body['tasksNote'], 'Blumen gießen');
        expect(body['healthNotes'], [
          'insulinpflichtig / Unterzuckerung möglich',
        ]);
        expect(body['referral'], 'Pflegeberatung');
        expect(body['referralNote'], '');
      });

      testWidgets('"Sonstiges" opens a free text', (tester) async {
        await openDialog(tester);
        await openSection(tester);

        await searchAndSelect(
          tester,
          field('Woher kennen Sie uns?'),
          'Sonstiges',
        );
        await tester.enterText(
          field('Sonstiges, bitte angeben'),
          'Aushang im Laden',
        );
        await submit(tester);

        expect(saved.single['referral'], 'Sonstiges');
        expect(saved.single['referralNote'], 'Aushang im Laden');
      });
    });
  }
}
