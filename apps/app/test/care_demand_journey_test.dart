import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:go_router/go_router.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/care_demand_model.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/open_demand_model.dart';
import 'package:nahbar/screens/care_demand_plan.dart';
import 'package:nahbar/screens/open_demand.dart';
import 'package:nahbar/theme.dart';

import 'support/search_select.dart';

/// The open demand of two clients that plans like the API: planning a client
/// takes it off the list the next time the list is loaded.
class _Planning extends AppState {
  final _open = <OpenDemand>[
    _row(
      'c-lange',
      'Renate Lange',
      const CareDemand(visits: 2, intervalWeeks: 1, minutes: 90),
    ),
    _row(
      'c-mueller',
      'Werner Müller',
      const CareDemand(visits: 1, intervalWeeks: 2, minutes: 180),
    ),
  ];
  final planned = <(String, CareSeriesChoice)>[];

  @override
  Future<List<OpenDemand>> openDemand(DateTime monday) async => [..._open];

  @override
  Future<SubstituteSuggestions> careCandidates(
    Client client,
    CareSeriesChoice choice,
  ) async => const SubstituteSuggestions(
    items: [
      SubstituteSuggestion(
        employeeId: 'e1',
        employeeName: 'Anna Bauer',
        reasons: ['bevorzugt'],
      ),
    ],
  );

  @override
  Future<List<String>> planCareDemand(
    Client client,
    CareSeriesChoice choice,
  ) async {
    planned.add((client.id, choice));
    _open.removeWhere((row) => row.clientId == client.id);
    return const [];
  }
}

OpenDemand _row(String id, String name, CareDemand demand) {
  final needed = demand.visits! / demand.intervalWeeks!;
  return OpenDemand(
    clientId: id,
    clientName: name,
    city: 'Kierspe',
    demand: demand,
    neededVisits: needed,
    plannedVisits: 0,
    neededMinutes: needed * demand.minutes!,
    plannedMinutes: 0,
  );
}

Client _client(String id, String first, String last) => Client(
  id: id,
  firstName: first,
  lastName: last,
  birthDate: DateTime(1940),
  careLevel: 3,
  street: 'Weg 1',
  zip: '58566',
  city: 'Kierspe',
  phone: '',
  payer: '',
  payerId: '',
  billingMode: 'Selbstzahler',
  insuranceNumber: '',
  usedCents: 0,
  status: 'active',
  plannedHours: 0,
  actualHours: 0,
);

/// Milestone 7.3 of the change betreuungsbedarf as one walk through the real
/// pages and routes: the list of the open demand, the plan page of a client,
/// two weekdays and a carer, save, and the list without the client. The API
/// half of the milestone is TestJourneyBetreuungsbedarf in apps/api.
void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  for (final width in [320.0, 1280.0]) {
    testWidgets('${width.toInt()} px: Nicole plans Renate Lange with two '
        'weekdays and she leaves the open demand', (tester) async {
      tester.view.physicalSize = Size(width, 4000);
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);
      final state = _Planning();
      state.clients
        ..clear()
        ..addAll([
          _client('c-lange', 'Renate', 'Lange'),
          _client('c-mueller', 'Werner', 'Müller'),
        ]);
      final monday = DateTime(2099, 12, 7);
      // The routes as lib/router.dart builds them: a page is keyed by its query.
      final router = GoRouter(
        initialLocation: OpenDemandPage.location(monday),
        routes: [
          GoRoute(
            path: OpenDemandPage.path,
            builder: (_, route) => Scaffold(
              body: OpenDemandPage(
                key: ValueKey(route.uri.query),
                state: state,
                initialWeek: monday,
              ),
            ),
          ),
          GoRoute(
            path: CareDemandPlanPage.path,
            builder: (_, route) => Scaffold(
              body: CareDemandPlanPage(
                key: ValueKey(route.uri.query),
                clientId: route.pathParameters['clientId']!,
                initialWeek: monday,
                state: state,
              ),
            ),
          ),
        ],
      );
      await tester.pumpWidget(
        MaterialApp.router(theme: buildNahbarTheme(), routerConfig: router),
      );
      await tester.pumpAndSettle();
      expect(find.text('Renate Lange'), findsOneWidget);
      expect(find.text('Werner Müller'), findsOneWidget);

      await tester.tap(find.text('Renate Lange'));
      await tester.pumpAndSettle();
      expect(find.text('Einplanen'), findsOneWidget);
      for (final weekday in [1, 4]) {
        final chip = find.byKey(Key('weekday-$weekday'));
        await tester.ensureVisible(chip);
        await tester.tap(chip);
        await tester.pumpAndSettle();
      }
      await tester.tap(find.text('Beginn wählen'));
      await tester.pumpAndSettle();
      await tester.tap(find.text('OK'));
      await tester.pumpAndSettle();
      expect(find.textContaining('Ende: 10:30 Uhr'), findsOneWidget);
      await searchAndSelect(
        tester,
        find.descendant(
          of: find.byKey(const Key('employee')),
          matching: find.byType(TextField),
        ),
        'Anna Bauer',
      );
      await tester.tap(find.byKey(const Key('plan-series')));
      await tester.pumpAndSettle();

      final (clientId, choice) = state.planned.single;
      expect(clientId, 'c-lange');
      expect(choice.weekdays, [1, 4]);
      expect(choice.employeeId, 'e1');
      expect(find.textContaining('1 von 1 Kunden'), findsOneWidget);
      expect(find.text('Renate Lange'), findsNothing);
      expect(find.text('Werner Müller'), findsOneWidget);
    });
  }
}
