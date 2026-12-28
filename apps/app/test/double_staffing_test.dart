import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/access.dart';
import 'package:nahbar/api_mapping.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/care_demand_model.dart';
import 'package:nahbar/open_demand_model.dart';
import 'package:nahbar/screens/clients.dart';
import 'package:nahbar/screens/open_demand.dart';
import 'package:nahbar/screens/schedule.dart';
import 'package:nahbar/theme.dart';
import 'package:nahbar/widgets.dart';

import 'schedule_publish_test.dart' show makeState;
import 'support/me.dart';

// Scenarios of openspec/changes/doppelbesetzung, task 5.1.

class _OpenState extends AppState {
  _OpenState(this.rows);
  final List<OpenDemand> rows;

  @override
  Future<List<OpenDemand>> openDemand(DateTime monday) async => rows;
}

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  group('the API shape', () {
    test('a demand that needs two carers keeps its staff', () {
      final demand = careDemandFromJson({
        'visits': 1,
        'intervalWeeks': 1,
        'minutes': 120,
        'staff': 2,
      });
      expect(demand?.needsTwo, isTrue);
      expect(demand?.label, 'wöchentlich 1x, je 120 Minuten, 2 Kräfte');
      expect(careDemandToJson(demand)['staff'], 2);
    });

    test('a demand of only two carers is not empty', () {
      expect(const CareDemand(staff: 2).isEmpty, isFalse);
      expect(const CareDemand().isEmpty, isTrue);
      expect(careDemandFromJson({'staff': 2}), const CareDemand(staff: 2));
      expect(careDemandFromJson({'staff': 1}), isNull);
    });

    test('a series names its partner', () {
      final series = assignmentFromJson({
        'id': 'a1',
        'weekday': 1,
        'staffingPairId': 'p1',
        'partnerEmployeeId': 'e2',
        'partnerEmployeeName': 'Sandra Koch',
        'partnerMissing': false,
      });
      expect(series.doubleStaffed, isTrue);
      expect(series.partnerFirstName, 'Sandra');
      expect(series.partnerMissing, isFalse);
      expect(
        assignmentFromJson({'id': 'a2', 'weekday': 1}).doubleStaffed,
        isFalse,
      );
    });

    test('an open demand row carries the staff and the open seats', () {
      final row = openDemandFromJson({
        'clientId': 'c1',
        'clientName': 'Herr Krause',
        'city': 'Essen',
        'visits': 1,
        'intervalWeeks': 1,
        'minutes': 120,
        'staff': 2,
        'incompletePairs': 1,
        'neededVisitsPerWeek': 1,
        'plannedVisitsPerWeek': 0,
        'neededMinutesPerWeek': 120,
        'plannedMinutesPerWeek': 0,
      });
      expect(row.demand.staff, 2);
      expect(row.incompletePairs, 1);
    });
  });

  group('chips', () {
    testWidgets('name the other carer and the open seat', (tester) async {
      await tester.pumpWidget(
        MaterialApp(
          theme: buildNahbarTheme(),
          home: Scaffold(
            body: Column(
              children: [
                StatusChip.doubleStaffed('Sandra'),
                const StatusChip.partnerMissing(),
              ],
            ),
          ),
        ),
      );
      expect(find.text('2 Kräfte · Sandra'), findsOneWidget);
      expect(find.text('2. Kraft fehlt'), findsOneWidget);
    });
  });

  for (final width in [320.0, 1280.0]) {
    group('at ${width.toInt()} px', () {
      void size(WidgetTester tester, [double height = 1400]) {
        tester.view.physicalSize = Size(width, height);
        tester.view.devicePixelRatio = 1;
        addTearDown(tester.view.reset);
      }

      // Story: doppelbesetzung: Doppelbesetzung im Dienstplan
      testWidgets('the schedule shows both carers and the open seat', (
        tester,
      ) async {
        final state = makeState((request) {
          switch (request.path) {
            case '/auth/login':
              return {'token': 'test-token'};
            case '/me':
              return {
                'id': 'user',
                'name': 'Nicole Weber',
                'email': 'demo@matthias.de',
                ...meAccess('office'),
                'tenantId': 'tenant',
                'tenantName': 'Testbetrieb',
                'team': '',
              };
            case '/employees':
              return {
                'items': [
                  {
                    'id': 'e1',
                    'firstName': 'Petra',
                    'lastName': 'Schulz',
                    'active': true,
                  },
                ],
              };
            case '/schedule':
              Map<String, dynamic> slot(
                String id,
                int weekday,
                Map<String, dynamic> extra,
              ) => {
                'id': id,
                'clientId': 'c1',
                'clientName': 'Herr Krause',
                'employeeId': 'e1',
                'serviceTypeId': 's1',
                'serviceName': 'Einzelbetreuung',
                'weekday': weekday,
                'startTime': '10:00',
                'endTime': '12:00',
                'validFrom': '2027-01-04',
                'validTo': '',
                'publishState': 'published',
                ...extra,
              };
              return {
                'assignments': [
                  slot('a1', 1, {
                    'staffingPairId': 'p1',
                    'partnerEmployeeId': 'e2',
                    'partnerEmployeeName': 'Sandra Koch',
                    'partnerMissing': false,
                  }),
                  slot('a2', 4, {
                    'staffingPairId': 'p2',
                    'partnerEmployeeId': null,
                    'partnerEmployeeName': null,
                    'partnerMissing': true,
                  }),
                ],
              };
            default:
              return {'items': []};
          }
        });
        addTearDown(state.dispose);
        await tester.runAsync(
          () => state.connect('demo@matthias.de', 'demo1234'),
        );
        final original = appState;
        appState = state;
        addTearDown(() => appState = original);
        size(tester);
        await tester.pumpWidget(
          MaterialApp(
            theme: buildNahbarTheme(),
            home: Scaffold(
              body: AnimatedBuilder(
                animation: appState,
                builder: (_, _) => const SchedulePage(),
              ),
            ),
          ),
        );
        await tester.runAsync(
          () => Future<void>.delayed(const Duration(milliseconds: 200)),
        );
        await tester.pumpAndSettle();

        Future<void> day(String label) async {
          if (width < 900) {
            await tester.tap(find.text(label).first);
            await tester.pumpAndSettle();
          }
        }

        await day('Mo');
        expect(find.textContaining('2 Kräfte · Sandra'), findsWidgets);
        await day('Do');
        expect(find.textContaining('2. Kraft fehlt'), findsWidgets);
        expect(tester.takeException(), isNull);
      });

      // Story: doppelbesetzung: Bedarf mit zwei Kräften erfassen
      testWidgets('the demand dialog saves a client that needs two carers', (
        tester,
      ) async {
        appState.openDemo(
          name: 'Test Person',
          demoRole: 'office',
          access: Access.systemRole('buero'),
        );
        appState.visits.clear();
        appState.clients[0] = appState.clients.first.withCareDemand(
          const CareDemand(visits: 2, intervalWeeks: 1, minutes: 90),
        );
        size(tester, 2400);
        await tester.pumpWidget(
          MaterialApp(
            theme: buildNahbarTheme(),
            home: ListenableBuilder(
              listenable: appState,
              builder: (_, _) => ClientDetailPage(
                clientId: appState.clients.first.id,
                tab: 'stammdaten',
              ),
            ),
          ),
        );
        await tester.pumpAndSettle();

        await tester.tap(find.byTooltip('Betreuungsbedarf bearbeiten'));
        await tester.pumpAndSettle();
        await tester.tap(find.text('Braucht 2 Kräfte'));
        await tester.pumpAndSettle();
        await tester.tap(find.text('Speichern'));
        await tester.pumpAndSettle();

        expect(appState.clients.first.careDemand?.staff, 2);
        expect(
          find.text('wöchentlich 2x, je 90 Minuten, 2 Kräfte'),
          findsOneWidget,
        );
        expect(tester.takeException(), isNull);
      });

      // Story: doppelbesetzung: Doppelbesetzter Bedarf mit nur einer Kraft
      testWidgets('the open demand lists the staff and the open seat', (
        tester,
      ) async {
        OpenDemand row(String name, int staff, int incomplete) => OpenDemand(
          clientId: 'c-$name',
          clientName: name,
          city: 'Essen',
          demand: CareDemand(
            visits: 1,
            intervalWeeks: 1,
            minutes: 120,
            staff: staff,
          ),
          neededVisits: 1,
          plannedVisits: 0,
          neededMinutes: 120,
          plannedMinutes: 0,
          incompletePairs: incomplete,
        );
        final state = _OpenState([
          row('Herr Krause', 2, 1),
          row('Frau Meier', 1, 0),
        ]);
        addTearDown(state.dispose);
        size(tester, 4000);
        await tester.pumpWidget(
          MaterialApp(
            theme: buildNahbarTheme(),
            home: Scaffold(
              body: OpenDemandPage(
                state: state,
                initialWeek: DateTime(2027, 1, 4),
              ),
            ),
          ),
        );
        await tester.pumpAndSettle();

        expect(
          find.textContaining(RegExp(r'^kräfte$', caseSensitive: false)),
          findsWidgets,
        );
        expect(find.text('2. Kraft fehlt'), findsOneWidget);
        expect(find.text('Herr Krause'), findsOneWidget);
        expect(tester.takeException(), isNull);
      });
    });
  }
}
