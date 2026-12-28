import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/access.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/care_demand_model.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/open_demand_model.dart';
import 'package:nahbar/screens/care_demand_plan.dart';
import 'package:nahbar/screens/schedule.dart';
import 'package:nahbar/theme.dart';

import 'support/search_select.dart';

// Scenarios of openspec/changes/doppelbesetzung, task 5.1: the planning page
// with two seats, the series dialog and „2. Kraft hinzufügen“.

class _PlanState extends AppState {
  final asked = <CareSeriesChoice>[];
  final planned = <CareSeriesChoice>[];

  @override
  Future<List<OpenDemand>> openDemand(DateTime monday) async => [
    OpenDemand(
      clientId: 'c1',
      clientName: 'Herr Krause',
      city: 'Essen',
      demand: const CareDemand(
        visits: 1,
        intervalWeeks: 1,
        minutes: 120,
        staff: 2,
      ),
      neededVisits: 1,
      plannedVisits: 0,
      neededMinutes: 120,
      plannedMinutes: 0,
    ),
  ];

  @override
  Future<SubstituteSuggestions> careCandidates(
    Client client,
    CareSeriesChoice choice,
  ) async {
    asked.add(choice);
    return SubstituteSuggestions(
      items: [
        for (final (id, name) in [
          ('e1', 'Petra Schulz'),
          ('e2', 'Sandra Koch'),
          ('e3', 'Claudia Berg'),
        ])
          if (id != choice.excludeEmployeeId)
            SubstituteSuggestion(employeeId: id, employeeName: name),
      ],
    );
  }

  @override
  Future<List<String>> planCareDemand(
    Client client,
    CareSeriesChoice choice,
  ) async {
    planned.add(choice);
    return const [];
  }
}

Client _client({bool needsTwo = true}) => Client(
  id: 'c1',
  firstName: 'Herr',
  lastName: 'Krause',
  birthDate: DateTime(1940),
  careLevel: 2,
  street: 'Weg 1',
  zip: '45127',
  city: 'Essen',
  phone: '',
  payer: '',
  payerId: '',
  billingMode: 'Selbstzahler',
  insuranceNumber: '',
  usedCents: 0,
  status: 'active',
  plannedHours: 0,
  actualHours: 0,
  careDemand: CareDemand(
    visits: 1,
    intervalWeeks: 1,
    minutes: 120,
    staff: needsTwo ? 2 : 1,
  ),
);

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  for (final width in [320.0, 1280.0]) {
    group('at ${width.toInt()} px', () {
      void size(WidgetTester tester, double height) {
        tester.view.physicalSize = Size(width, height);
        tester.view.devicePixelRatio = 1;
        addTearDown(tester.view.reset);
      }

      // Story: doppelbesetzung: Doppelbesetzten Bedarf einplanen
      testWidgets('the planning page asks for two carers, one after another', (
        tester,
      ) async {
        size(tester, 3200);
        final state = _PlanState();
        addTearDown(state.dispose);
        state.clients
          ..clear()
          ..add(_client());
        await tester.pumpWidget(
          MaterialApp(
            theme: buildNahbarTheme(),
            home: Scaffold(
              body: CareDemandPlanPage(
                clientId: 'c1',
                initialWeek: DateTime(2099, 12, 9),
                state: state,
              ),
            ),
          ),
        );
        await tester.pumpAndSettle();

        final day = find.byKey(const Key('weekday-1'));
        await tester.ensureVisible(day);
        await tester.tap(day);
        await tester.pumpAndSettle();
        await tester.tap(find.text('Beginn wählen'));
        await tester.pumpAndSettle();
        await tester.tap(find.text('OK'));
        await tester.pumpAndSettle();

        expect(find.text('2. Kraft'), findsNothing);
        await searchAndSelect(
          tester,
          find.descendant(
            of: find.byKey(const Key('employee')),
            matching: find.byType(TextField),
          ),
          'Petra Schulz',
        );
        expect(state.asked.last.excludeEmployeeId, 'e1');
        final plan = find.byKey(const Key('plan-series'));
        await tester.ensureVisible(plan);
        expect(
          tester.widget<FilledButton>(plan).onPressed,
          isNull,
          reason: 'the second seat is still open',
        );

        final second = find.descendant(
          of: find.byKey(const Key('second-employee')),
          matching: find.byType(TextField),
        );
        await tester.ensureVisible(second);
        await tester.showKeyboard(second);
        await tester.enterText(second, 'Petra');
        await tester.pumpAndSettle();
        expect(
          find.widgetWithText(MenuItemButton, 'Petra Schulz'),
          findsNothing,
          reason: 'the first carer is no suggestion for the second seat',
        );
        await tester.enterText(second, '');
        await searchAndSelect(tester, second, 'Claudia Berg');
        await tester.ensureVisible(plan);
        await tester.tap(plan);
        await tester.pumpAndSettle();

        final choice = state.planned.single;
        expect(choice.employeeId, 'e1');
        expect(choice.secondEmployeeId, 'e3');
        expect(choice.toJson()['secondEmployeeId'], 'e3');
        expect(tester.takeException(), isNull);
      });

      // Story: doppelbesetzung: Serie mit zwei Kräften anlegen
      testWidgets('the series dialog needs the second carer for a client who '
          'needs two', (tester) async {
        size(tester, 1600);
        final original = appState;
        appState = AppState()
          ..openDemo(
            name: 'Test Person',
            demoRole: 'office',
            access: Access.systemRole('buero'),
          );
        addTearDown(() {
          appState.dispose();
          appState = original;
        });
        appState.clients
          ..clear()
          ..add(_client());
        final before = appState.assignments.length;
        await tester.pumpWidget(
          MaterialApp(
            theme: buildNahbarTheme(),
            home: Scaffold(
              body: Builder(
                builder: (context) => TextButton(
                  onPressed: () => showAssignmentDialog(
                    context,
                    monday: DateTime(2027, 1, 4),
                  ),
                  child: const Text('öffnen'),
                ),
              ),
            ),
          ),
        );
        await tester.tap(find.text('öffnen'));
        await tester.pumpAndSettle();

        expect(find.text('2. Kraft'), findsOneWidget);
        await tester.tap(find.text('Einsatz speichern'));
        await tester.pumpAndSettle();
        expect(find.textContaining('braucht 2 Kräfte'), findsWidgets);
        expect(appState.assignments.length, before);

        final second = find.descendant(
          of: find.byKey(const Key('second-employee')),
          matching: find.byType(TextField),
        );
        await tester.tap(second);
        await tester.pumpAndSettle();
        await tester.tap(find.byType(MenuItemButton).first);
        await tester.pumpAndSettle();
        await tester.tap(find.text('Einsatz speichern'));
        await tester.pumpAndSettle();

        final added = appState.assignments.skip(before).toList();
        expect(added, hasLength(2));
        expect(added[0].staffingPairId, isNotNull);
        expect(added[0].staffingPairId, added[1].staffingPairId);
        expect(added[0].partnerEmployeeId, added[1].employeeId);
        expect(added[1].partnerEmployeeId, added[0].employeeId);
        expect(tester.takeException(), isNull);
      });

      // Story: doppelbesetzung: Zweite Kraft fehlt
      testWidgets('adds a second carer to a series with an open seat', (
        tester,
      ) async {
        size(tester, 1600);
        final original = appState;
        appState = AppState()
          ..openDemo(
            name: 'Test Person',
            demoRole: 'office',
            access: Access.systemRole('buero'),
          );
        addTearDown(() {
          appState.dispose();
          appState = original;
        });
        final slot = appState.assignments.first;
        await tester.pumpWidget(
          MaterialApp(
            theme: buildNahbarTheme(),
            home: Scaffold(
              body: Builder(
                builder: (context) => TextButton(
                  onPressed: () =>
                      showSlotActions(context, slot, DateTime(2027, 1, 4)),
                  child: const Text('öffnen'),
                ),
              ),
            ),
          ),
        );
        await tester.tap(find.text('öffnen'));
        await tester.pumpAndSettle();

        await tester.tap(find.text('2. Kraft hinzufügen'));
        await tester.pumpAndSettle();
        await tester.tap(find.text('Hinzufügen'));
        await tester.pumpAndSettle();
        expect(find.text('Wähle die 2. Kraft.'), findsOneWidget);

        final field = find.descendant(
          of: find.byKey(const Key('second-employee')),
          matching: find.byType(TextField),
        );
        await tester.tap(field);
        await tester.pumpAndSettle();
        final carer = appState.employees
            .firstWhere((e) => e.id == slot.employeeId)
            .name;
        expect(
          find.widgetWithText(MenuItemButton, carer),
          findsNothing,
          reason: 'the carer of the series cannot be its own partner',
        );
        final options = find.byType(MenuItemButton);
        await tester.tap(options.first);
        await tester.pumpAndSettle();
        await tester.tap(find.text('Hinzufügen'));
        await tester.pumpAndSettle();

        expect(
          appState.assignments.where((a) => a.doubleStaffed),
          hasLength(2),
        );
        expect(tester.takeException(), isNull);
      });
    });
  }
}
