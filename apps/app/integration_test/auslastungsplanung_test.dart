import 'package:dio/dio.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nahbar/router.dart';
import 'package:nahbar/screens/planning_board_page.dart';
import 'package:nahbar/two_weeks_model.dart';

import 'story.dart';

const _apiUrl = String.fromEnvironment('API_URL', defaultValue: '/api/v1');

void main() {
  setUpStories();

  // Story: auslastungsplanung: Karte in eine mögliche Zelle ziehen
  testWidgets('Karte in eine mögliche Zelle ziehen', (tester) async {
    final office = await storyApi('demo@matthias.de');
    final lead = await storyApi('team@matthias.de');
    final api = Dio(
      BaseOptions(
        baseUrl: _apiUrl,
        headers: {'Authorization': 'Bearer ${office.token}'},
      ),
    );
    final team = (await lead.employees()).firstWhere((e) => e.active).team;
    final service = (await office.serviceTypes()).firstWhere((s) => s.active);
    final suffix = DateTime.now().millisecondsSinceEpoch.toString();

    // A carer of Nicole's team without any series, and a client whose
    // weekly Einsatz asks for a visit in the morning.
    final employee = {
      'firstName': 'Story',
      'lastName': 'Kraft $suffix',
      'email': '',
      'employmentType': 'part_time',
      'weeklyHours': 20,
      'vacationDays': 30,
      'qualifications': <String>[],
      'team': team,
      'location': 'Düsseldorf',
      'homeAddress': 'Testweg 2, 40217 Düsseldorf',
      'startDate': '2025-01-01',
      'active': true,
    };
    final carerId =
        (await api.post<Map<String, dynamic>>(
              '/employees',
              data: employee,
            )).data!['id']
            as String;
    addTearDown(() async {
      await api.put<void>(
        '/employees/$carerId',
        data: {...employee, 'active': false},
      );
    });
    final client = {
      'firstName': 'Story',
      'lastName': 'Helga $suffix',
      'birthDate': '1940-01-01',
      'careLevel': 1,
      'street': 'Teststraße 1',
      'zip': '40217',
      'city': 'Düsseldorf',
      'billingMode': 'private',
      'status': 'active',
      'contacts': <String>[],
    };
    final clientId =
        (await api.post<Map<String, dynamic>>(
              '/clients',
              data: client,
            )).data!['id']
            as String;
    addTearDown(() async {
      final series = await api.get<Map<String, dynamic>>(
        '/assignments',
        queryParameters: {'clientId': clientId},
      );
      for (final row in series.data!['items'] as List) {
        await api.delete<void>('/assignments/${(row as Map)['id']}');
      }
      await api.put<void>(
        '/clients/$clientId',
        data: {...client, 'status': 'ended'},
      );
    });
    final slotId =
        (await api.post<Map<String, dynamic>>(
              '/clients/$clientId/care-demand/slots',
              data: {
                'label': 'vormittags',
                'visits': 1,
                'intervalWeeks': 1,
                'minutes': 120,
                'timeFrom': '10:00',
                'timeTo': '13:00',
                'serviceTypeId': service.id,
              },
            )).data!['id']
            as String;

    tester.view.physicalSize = const Size(1280, 1800);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    await signIn(tester, 'team@matthias.de');
    // The first refresh after sign-in would replace the route, so it settles.
    await tester.runAsync(
      () => Future<void>.delayed(const Duration(seconds: 3)),
    );
    // A pair of weeks that lies ahead, as no cell of a past day is possible.
    final ahead = DateTime.now().add(const Duration(days: 14));
    appRouter.go(PlanningBoardPage.location(weekPairStart(ahead)));
    await pumpUntilFound(tester, find.byKey(Key('pick-$slotId')));

    await tester.ensureVisible(find.byKey(Key('pick-$slotId')));
    await tester.tap(find.byKey(Key('pick-$slotId')));
    // The new carer has no visits yet, so every day of them is possible.
    final target = '$carerId-a-2';
    await pumpUntilFound(tester, find.byKey(Key('possible-$target')));

    final cell = find.byKey(Key('cell-$target'));
    await tester.ensureVisible(cell);
    await tester.pump();

    final gesture = await tester.startGesture(
      tester.getCenter(find.byKey(Key('drag-$slotId'))),
    );
    await tester.pump();
    await gesture.moveBy(const Offset(0, 40));
    await tester.pump();
    await gesture.moveTo(tester.getCenter(cell));
    await tester.pump();
    await gesture.up();
    await pumpUntilFound(tester, find.byKey(const Key('drop-bar')));
    await pumpUntil(
      tester,
      () => tester
          .widget<FilledButton>(find.byKey(const Key('drop-confirm')))
          .enabled,
      'the confirmation to be enabled',
    );

    await tester.tap(find.byKey(const Key('drop-confirm')));
    await pumpUntil(
      tester,
      () => find.byKey(const Key('drop-bar')).evaluate().isEmpty,
      'the series to be planned',
    );

    // The card is gone and the series stands on the cell and in the API.
    expect(find.byKey(Key('pick-$slotId')), findsNothing);
    expect(
      find.descendant(
        of: find.byKey(Key('cell-$target')),
        matching: find.textContaining('Helga $suffix'),
      ),
      findsOneWidget,
    );
    final stored = await api.get<Map<String, dynamic>>(
      '/assignments',
      queryParameters: {'clientId': clientId},
    );
    final items = stored.data!['items'] as List;
    expect(items, hasLength(1));
    expect((items.single as Map)['employeeId'], carerId);
    expect((items.single as Map)['weekday'], 2);
  });
}
