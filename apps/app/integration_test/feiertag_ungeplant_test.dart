import 'package:dio/dio.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/router.dart';

import 'story.dart';

void main() {
  setUpStories();

  // Story: planungsrhythmus: Ungeplanter Einsatz im Dienstplan
  for (final width in [320.0, 1280.0]) {
    testWidgets('Ungeplanter Einsatz im Dienstplan bei $width px', (
      tester,
    ) async {
      final office = await storyApi('demo@matthias.de');
      final cleanup = Dio();
      final remover = ApiClient(dio: cleanup)..token = office.token;
      final clients = (await office.clients())
          .where((c) => c.status == 'active')
          .take(3)
          .toList();
      // Thomas Teamleitung sees one team, so the carer comes from his view.
      final lead = await storyApi('team@matthias.de');
      final carer = (await lead.employees()).firstWhere((e) => e.active);
      final service = (await office.serviceTypes()).firstWhere((s) => s.active);
      expect(clients, hasLength(3));

      // Three Monday series that skip holidays, at night so no demo series
      // of the carer overlaps; Ostermontag 2027 is the 29th of March.
      for (final (index, client) in clients.indexed) {
        final created = await office.createAssignment(
          Assignment(
            id: '',
            clientName: client.name,
            employeeId: carer.id,
            weekday: 1,
            start: '0${index + 3}:00',
            end: '0${index + 3}:45',
            serviceName: service.name,
            color: 0xFF0F766E,
            clientId: client.id,
            serviceTypeId: service.id,
            weekdays: const [1],
            skipHolidays: true,
          ),
          DateTime(2027, 3, 22),
        );
        addTearDown(
          () => cleanup.delete<void>('/assignments/${created.assignment.id}'),
        );
      }
      expect(remover.token, isNotNull);

      tester.view.physicalSize = Size(width, 1600);
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);
      await signIn(tester, 'team@matthias.de');
      // The first refresh after sign-in reloads the current week and would
      // replace the one asked for, so it settles before the week opens.
      await tester.runAsync(
        () => Future<void>.delayed(const Duration(seconds: 3)),
      );
      appRouter.go('/schedule?date=2027-03-29');
      await tester.runAsync(
        () => Future<void>.delayed(const Duration(seconds: 2)),
      );
      await tester.runAsync(() => appState.loadSchedule(DateTime(2027, 3, 29)));
      await tester.pump();
      await pumpUntilFound(tester, find.text('3 ungeplante Einsätze'));

      await tester.tap(find.byKey(const Key('unplanned-hint')));
      // Not pumpAndSettle: the progress bar keeps animating while it loads.
      await tester.pump();
      await tester.pump(const Duration(milliseconds: 400));

      final first = find.textContaining('03:00');
      expect(first, findsWidgets);
      final top = tester.getRect(first.first).top;
      expect(
        top,
        inInclusiveRange(0, 1600),
        reason: 'the first one is in view',
      );
      expect(find.textContaining('Ungeplant – Feiertag'), findsWidgets);
    });
  }
}
