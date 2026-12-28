import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/access.dart';
import 'package:nahbar/api_mapping.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/care_demand_model.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/open_demand_model.dart';
import 'package:nahbar/screens/care_demand_plan.dart';
import 'package:nahbar/screens/clients.dart';
import 'package:nahbar/screens/schedule.dart';
import 'package:nahbar/theme.dart';

import 'support/search_select.dart';

// Scenarios of openspec/changes/bedarf-einsaetze, tasks 3.1 to 3.4: the
// Einsätze on the client page and in their dialog, planning from an Einsatz
// and the series dialog.

const _daily = CareDemand(
  pattern: 'daily',
  dailyKind: 'every_n',
  intervalDays: 1,
  minutes: 45,
);

Client _client({List<CareSlot> slots = const [], CareDemand? demand}) => Client(
  id: 'c1',
  firstName: 'Werner',
  lastName: 'Müller',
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
  careDemand: demand ?? (slots.isEmpty ? null : slots.first.demand),
  careSlots: slots,
);

const _morning = CareSlot(
  id: 's1',
  position: 1,
  label: 'morgens',
  demand: _daily,
  timeFrom: '08:00',
  employeeId: 'e1',
  employeeName: 'Petra Kaiser',
);
const _evening = CareSlot(
  id: 's2',
  position: 2,
  label: 'abends',
  demand: CareDemand(
    pattern: 'daily',
    dailyKind: 'every_n',
    intervalDays: 1,
    minutes: 30,
  ),
  timeFrom: '17:30',
  timeTo: '19:00',
);

class _PlanState extends AppState {
  _PlanState(this.slot, {this.answer});
  final OpenDemand slot;
  final SubstituteSuggestions? answer;
  final asked = <CareSeriesChoice>[];
  final planned = <CareSeriesChoice>[];

  @override
  Future<List<OpenDemand>> openDemand(DateTime monday) async => [slot];

  @override
  Future<SubstituteSuggestions> careCandidates(
    Client client,
    CareSeriesChoice choice,
  ) async {
    asked.add(choice);
    return answer ??
        const SubstituteSuggestions(
          items: [
            SubstituteSuggestion(
              employeeId: 'e1',
              employeeName: 'Petra Kaiser',
              reasons: ['Stammkraft'],
            ),
            SubstituteSuggestion(
              employeeId: 'e2',
              employeeName: 'Claudia Berg',
            ),
          ],
          preselectedEmployeeId: 'e1',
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

OpenDemand _openMorning() => const OpenDemand(
  clientId: 'c1',
  clientName: 'Werner Müller',
  city: 'Essen',
  demand: _daily,
  neededVisits: 7,
  plannedVisits: 0,
  neededMinutes: 315,
  plannedMinutes: 0,
  slotId: 's1',
  slotLabel: 'morgens',
  timeFrom: '08:00',
  employeeId: 'e1',
  employeeName: 'Petra Kaiser',
);

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  group('CareSlot', () {
    test('words its label, time and regular carer', () {
      expect(_morning.displayLabel, 'morgens');
      expect(_morning.timeLabel, 'ab 08:00');
      expect(_evening.timeLabel, '17:30–19:00');
      expect(const CareSlot(position: 3).displayLabel, 'Einsatz 3');
      expect(_morning.summary, contains('Stammkraft Petra Kaiser'));
      expect(_evening.summary, contains('17:30–19:00'));
    });

    test('a slot without label, time and carer is plain', () {
      expect(CareSlot(demand: _daily).isPlain, isTrue);
      expect(const CareSlot(label: 'Einsatz 1').isPlain, isTrue);
      expect(_morning.isPlain, isFalse);
      expect(_evening.isPlain, isFalse);
    });

    test('a client with only a demand shows it as one plain slot', () {
      final client = _client(demand: _daily);

      expect(client.slots.single.isPlain, isTrue);
      expect(client.slots.single.demand, _daily);
    });

    test('is read from and written to the API shape', () {
      final slot = careSlotFromJson({
        'id': 's1',
        'position': 2,
        'label': 'abends',
        'pattern': 'daily',
        'dailyKind': 'every_n',
        'intervalDays': 1,
        'minutes': 30,
        'timeFrom': '17:30',
        'timeTo': '19:00',
        'employeeId': 'e1',
        'employeeName': 'Petra Kaiser',
        'employeeActive': false,
      });

      expect(slot.position, 2);
      expect(slot.demand.minutes, 30);
      expect(slot.timeLabel, '17:30–19:00');
      expect(slot.employeeLabel, 'Petra Kaiser (ausgeschieden)');
      final body = careSlotToJson(slot);
      expect(body['label'], 'abends');
      expect(body['timeFrom'], '17:30');
      expect(body['employeeId'], 'e1');
      expect(body['pattern'], 'daily');
    });
  });

  for (final width in [320.0, 1280.0]) {
    group('${width.toInt()} px', () {
      void size(WidgetTester tester) {
        tester.view.physicalSize = Size(width, 2400);
        tester.view.devicePixelRatio = 1;
        addTearDown(tester.view.reset);
      }

      late AppState original;
      setUp(() => original = appState);
      tearDown(() {
        if (!identical(appState, original)) appState.dispose();
        appState = original;
      });

      void openOffice(Client client) {
        appState = AppState()
          ..openDemo(
            name: 'Test Person',
            demoRole: 'office',
            access: Access.systemRole('buero'),
          );
        appState.visits.clear();
        appState.clients
          ..clear()
          ..add(client);
      }

      Future<void> pumpClient(WidgetTester tester) async {
        size(tester);
        await tester.pumpWidget(
          MaterialApp(
            theme: buildNahbarTheme(),
            home: ListenableBuilder(
              listenable: appState,
              builder: (_, _) =>
                  ClientDetailPage(clientId: 'c1', tab: 'stammdaten'),
            ),
          ),
        );
        await tester.pumpAndSettle();
      }

      // Story: betreuungsbedarf: Morgens und abends erfassen
      testWidgets('the client page lists every Einsatz with time and regular '
          'carer', (tester) async {
        openOffice(_client(slots: const [_morning, _evening]));
        await pumpClient(tester);

        expect(find.text('Betreuungsbedarf · morgens'), findsOneWidget);
        expect(find.text('Betreuungsbedarf · abends'), findsOneWidget);
        expect(find.textContaining('ab 08:00'), findsOneWidget);
        expect(find.textContaining('Stammkraft Petra Kaiser'), findsOneWidget);
        expect(find.textContaining('17:30–19:00'), findsOneWidget);
        expect(
          find.byTooltip('morgens bearbeiten oder entfernen'),
          findsOneWidget,
        );
        expect(find.text('Einsatz hinzufügen'), findsOneWidget);
        expect(tester.takeException(), isNull);
      });

      testWidgets('one plain Einsatz looks as before and offers another', (
        tester,
      ) async {
        openOffice(
          _client(
            slots: const [CareSlot(id: 's1', demand: _daily)],
          ),
        );
        await pumpClient(tester);

        expect(find.text('Betreuungsbedarf'), findsOneWidget);
        expect(find.textContaining('Betreuungsbedarf ·'), findsNothing);
        expect(find.byTooltip('Betreuungsbedarf bearbeiten'), findsOneWidget);
        expect(find.text('Einsatz hinzufügen'), findsOneWidget);
        expect(tester.takeException(), isNull);
      });

      testWidgets('the fifth Einsatz is not offered', (tester) async {
        openOffice(
          _client(
            slots: [
              for (var i = 1; i <= 4; i++)
                CareSlot(
                  id: 's$i',
                  position: i,
                  label: 'Einsatz $i x',
                  demand: _daily,
                ),
            ],
          ),
        );
        await pumpClient(tester);

        expect(find.text('Einsatz hinzufügen'), findsNothing);
      });

      testWidgets('adds an Einsatz with a window and a regular carer', (
        tester,
      ) async {
        openOffice(_client(slots: const [_morning]));
        final carer = appState.employees.first;
        await pumpClient(tester);

        await tester.tap(find.text('Einsatz hinzufügen'));
        await tester.pumpAndSettle();
        await tester.enterText(
          find.widgetWithText(
            TextField,
            'Bezeichnung (optional, z. B. „morgens“)',
          ),
          'abends',
        );
        expect(find.byKey(const Key('care-slot-from')), findsOneWidget);
        expect(find.byKey(const Key('care-slot-to')), findsNothing);
        await searchAndSelect(
          tester,
          find.descendant(
            of: find.byKey(const Key('care-slot-carer')),
            matching: find.byType(TextField),
          ),
          carer.name,
        );
        await tester.tap(find.text('Speichern'));
        await tester.pumpAndSettle();

        final slots = appState.clients.single.slots;
        expect(slots.map((s) => s.label), ['morgens', 'abends']);
        expect(slots.last.employeeId, carer.id);
        expect(find.text('Betreuungsbedarf · abends'), findsOneWidget);
        expect(tester.takeException(), isNull);
      });

      testWidgets('removing an Einsatz asks first', (tester) async {
        openOffice(_client(slots: const [_morning, _evening]));
        await pumpClient(tester);

        await tester.tap(find.byTooltip('abends bearbeiten oder entfernen'));
        await tester.pumpAndSettle();
        await tester.tap(find.text('Entfernen'));
        await tester.pumpAndSettle();
        expect(find.text('abends entfernen?'), findsOneWidget);
        await tester.tap(find.text('Entfernen'));
        await tester.pumpAndSettle();

        expect(appState.clients.single.slots.map((s) => s.label), ['morgens']);
        expect(find.text('Betreuungsbedarf · abends'), findsNothing);
      });

      // Story: betreuungsbedarf: Einsatz mit Stammkraft einplanen
      testWidgets('planning an Einsatz starts at its time and preselects the '
          'regular carer', (tester) async {
        size(tester);
        final state = _PlanState(_openMorning());
        state.clients
          ..clear()
          ..add(_client(slots: const [_morning, _evening]));
        await tester.pumpWidget(
          MaterialApp(
            theme: buildNahbarTheme(),
            home: Scaffold(
              body: CareDemandPlanPage(
                clientId: 'c1',
                slotId: 's1',
                initialWeek: DateTime(2099, 12, 9),
                state: state,
              ),
            ),
          ),
        );
        await tester.pumpAndSettle();

        expect(state.asked.first.slotId, 's1');
        expect(state.asked.first.start, '08:00');
        expect(find.text('Petra Kaiser'), findsWidgets);
        expect(find.textContaining('morgens'), findsWidgets);
        await tester.tap(find.byKey(const Key('plan-series')));
        await tester.pumpAndSettle();

        expect(state.planned.single.employeeId, 'e1');
        expect(state.planned.single.slotId, 's1');
        expect(state.planned.single.toJson()['slotId'], 's1');
      });

      // Story: betreuungsbedarf: Stammkraft mit Konflikt
      testWidgets('says why the regular carer is not preselected', (
        tester,
      ) async {
        size(tester);
        final state = _PlanState(
          _openMorning(),
          answer: const SubstituteSuggestions(
            items: [
              SubstituteSuggestion(
                employeeId: 'e2',
                employeeName: 'Claudia Berg',
              ),
            ],
            preselectHint: 'Petra ist um 08:00 schon eingeplant',
          ),
        );
        state.clients
          ..clear()
          ..add(_client(slots: const [_morning, _evening]));
        await tester.pumpWidget(
          MaterialApp(
            theme: buildNahbarTheme(),
            home: Scaffold(
              body: CareDemandPlanPage(
                clientId: 'c1',
                slotId: 's1',
                initialWeek: DateTime(2099, 12, 9),
                state: state,
              ),
            ),
          ),
        );
        await tester.pumpAndSettle();

        expect(
          find.text('Petra ist um 08:00 schon eingeplant'),
          findsOneWidget,
        );
        expect(
          tester
              .widget<FilledButton>(find.byKey(const Key('plan-series')))
              .onPressed,
          isNull,
        );
      });

      testWidgets('the series dialog asks for the Einsatz of a client with '
          'several', (tester) async {
        size(tester);
        openOffice(_client(slots: const [_morning, _evening]));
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

        expect(find.text('Einsatz'), findsOneWidget);
        await tester.tap(find.text('Einsatz speichern'));
        await tester.pumpAndSettle();

        final saved = appState.assignments.last;
        expect(saved.clientId, 'c1');
        expect(saved.careSlotId, isNull);
      });

      testWidgets('the series dialog does not ask a client with one Einsatz', (
        tester,
      ) async {
        size(tester);
        openOffice(_client(slots: const [_morning]));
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

        expect(find.text('Einsatz'), findsNothing);
      });
    });
  }
}
