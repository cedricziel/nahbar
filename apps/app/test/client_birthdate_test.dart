import 'package:dio/dio.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/api_mapping.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/screens/client_dialog.dart';

import 'master_data_test.dart' show field, pumpHost;
import 'schedule_publish_test.dart' show makeState;
import 'support/me.dart';

const invalidMessage = 'Bitte ein gültiges Datum eingeben, z. B. 12011936';
const futureMessage = 'Das Geburtsdatum darf nicht in der Zukunft liegen';

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  for (final width in [320.0, 1280.0]) {
    group('$width px', () {
      final size = Size(width, 900);
      late int before;
      setUp(() => before = appState.clients.length);

      Future<void> openNewClient(WidgetTester tester) async {
        await pumpHost(
          tester,
          (context) => showClientDialog(context),
          size: size,
        );
        await tester.enterText(field('Vorname'), 'Erika');
        await tester.enterText(field('Nachname'), 'Meier');
      }

      Future<void> submit(WidgetTester tester) async {
        await tester.ensureVisible(find.text('Anlegen'));
        await tester.tap(find.text('Anlegen'));
        await tester.pumpAndSettle();
      }

      void forgetCreated() => addTearDown(
        () => appState.clients.removeWhere(
          (c) => c.lastName == 'Meier' && c.firstName == 'Erika',
        ),
      );

      // Story: kunden-eingabehilfen: Geburtsdatum ohne Trennzeichen
      testWidgets('12011936 is stored as 12.01.1936', (tester) async {
        forgetCreated();
        await openNewClient(tester);

        await tester.enterText(field('Geburtsdatum'), '12011936');
        await tester.testTextInput.receiveAction(TextInputAction.next);
        await tester.pumpAndSettle();
        expect(
          tester.widget<TextField>(field('Geburtsdatum')).controller!.text,
          '12.01.1936',
        );
        await submit(tester);

        expect(find.text('Neuen Kunden anlegen'), findsNothing);
        expect(appState.clients, hasLength(before + 1));
        expect(appState.clients.last.lastName, 'Meier');
        expect(appState.clients.last.birthDate, DateTime(1936, 1, 12));
      });

      // Story: kunden-eingabehilfen: Geburtsdatum mit Punkten
      testWidgets('3.7.1941 shows as 03.07.1941', (tester) async {
        forgetCreated();
        await openNewClient(tester);

        await tester.enterText(field('Geburtsdatum'), '3.7.1941');
        await tester.testTextInput.receiveAction(TextInputAction.next);
        await tester.pumpAndSettle();

        expect(
          tester.widget<TextField>(field('Geburtsdatum')).controller!.text,
          '03.07.1941',
        );
      });

      // Story: kunden-eingabehilfen: Unmögliches Datum
      testWidgets('a date that does not exist is refused and not saved', (
        tester,
      ) async {
        forgetCreated();
        await openNewClient(tester);

        for (final text in ['31021936', '120136', '31121899']) {
          await tester.enterText(field('Geburtsdatum'), text);
          await tester.testTextInput.receiveAction(TextInputAction.next);
          await tester.pumpAndSettle();
          expect(find.text(invalidMessage), findsOneWidget, reason: text);

          await submit(tester);
          expect(
            find.text('Neuen Kunden anlegen'),
            findsOneWidget,
            reason: '$text must not be saved',
          );
          expect(appState.clients, hasLength(before), reason: text);
          expect(find.text(invalidMessage), findsOneWidget, reason: text);
        }
      });

      // Story: kunden-eingabehilfen: Geburtsdatum in der Zukunft
      testWidgets('a birth date after today is refused and not saved', (
        tester,
      ) async {
        forgetCreated();
        await openNewClient(tester);
        final tomorrow = DateTime.now().add(const Duration(days: 1));
        final typed = [
          tomorrow.day,
          tomorrow.month,
          tomorrow.year,
        ].map((n) => n.toString().padLeft(2, '0')).join();

        await tester.enterText(field('Geburtsdatum'), typed);
        await tester.testTextInput.receiveAction(TextInputAction.next);
        await tester.pumpAndSettle();
        await submit(tester);

        expect(find.text(futureMessage), findsOneWidget);
        expect(find.text('Neuen Kunden anlegen'), findsOneWidget);
        expect(appState.clients, hasLength(before));
      });

      // Story: kunden-eingabehilfen: Kalender öffnet 1940
      testWidgets('the calendar opens in 1940 and the day fills the field', (
        tester,
      ) async {
        forgetCreated();
        await openNewClient(tester);

        await tester.tap(find.byTooltip('Kalender öffnen'));
        await tester.pumpAndSettle();
        expect(find.text('Januar 1940'), findsOneWidget);
        await tester.tap(find.text('15'));
        await tester.tap(find.text('OK'));
        await tester.pumpAndSettle();

        expect(
          tester.widget<TextField>(field('Geburtsdatum')).controller!.text,
          '15.01.1940',
        );
        await submit(tester);
        expect(appState.clients.last.birthDate, DateTime(1940, 1, 15));
      });
    });
  }

  group('the API refuses a future birth date', () {
    late AppState original;
    setUp(() => original = appState);
    tearDown(() => appState = original);

    testWidgets('the dialog shows the message of the API at the field', (
      tester,
    ) async {
      final today = apiDate(DateTime.now());
      final client = {
        'id': 'c1',
        'firstName': 'Anna',
        'lastName': 'Müller',
        'birthDate': '1940-01-01',
        'careLevel': 2,
        'billingMode': 'private',
        'budgetCents': 13100,
        'status': 'active',
      };
      final state = makeState(
        (request) => switch (request.path) {
          '/auth/login' => {'token': 'test-token'},
          '/me' => {
            'id': 'user',
            'name': 'Büro',
            'email': 'buero@example.de',
            ...meAccess('office'),
            'tenantId': 'tenant',
            'tenantName': 'Testbetrieb',
            'team': '',
          },
          '/clients/c1' when request.method == 'PUT' => throw DioException(
            requestOptions: request,
            response: Response(
              requestOptions: request,
              statusCode: 422,
              data: {
                'error': 'validation failed',
                'fields': {'birthDate': 'future'},
                'messages': {'birthDate': futureMessage},
              },
            ),
          ),
          '/clients' => {
            'items': [client],
          },
          _ => {'items': [], 'today': today},
        },
      );
      addTearDown(state.dispose);
      expect(
        await tester.runAsync(() => state.connect('buero@example.de', 'x')),
        isTrue,
      );
      appState = state;

      await pumpHost(
        tester,
        (context) =>
            showClientDialog(context, existing: appState.clients.single),
        size: const Size(320, 900),
      );
      await tester.ensureVisible(find.text('Speichern'));
      await tester.tap(find.text('Speichern'));
      await tester.runAsync(
        () => Future<void>.delayed(const Duration(milliseconds: 100)),
      );
      await tester.pumpAndSettle();

      expect(find.text(futureMessage), findsOneWidget);
      expect(find.text('Kunden bearbeiten'), findsOneWidget);
    });
  });
}
