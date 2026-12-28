import 'dart:async';
import 'dart:convert';

import 'package:dio/dio.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/capture.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/offline_queue.dart';
import 'package:nahbar/router.dart';
import 'package:nahbar/screens/field.dart';
import 'package:shared_preferences/shared_preferences.dart';
import 'package:signature/signature.dart';

import 'story.dart';

void main() {
  setUpStories();

  // Story: feldapp: Einsatz im Funkloch
  testWidgets('Einsatz im Funkloch', (tester) async {
    tester.view.physicalSize = const Size(360, 2400);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    // The other stories share the Matthias tenant's planned visits.
    const email = 'field@nahbar-essen.de';
    final server = await storyApi(email);
    final dio = Dio();
    var reachable = true;
    final acknowledged = <String>[];
    dio.interceptors.add(
      InterceptorsWrapper(
        onResponse: (response, handler) {
          if (response.requestOptions.headers['Idempotency-Key']
              case final String key) {
            acknowledged.add(key);
          }
          handler.next(response);
        },
        onRequest: (request, handler) {
          if (reachable) {
            handler.next(request);
          } else {
            handler.reject(
              DioException(
                requestOptions: request,
                type: DioExceptionType.connectionError,
              ),
            );
          }
        },
      ),
    );
    final originalState = appState;
    final originalCapture = captureSource;
    final capture = _StoryCamera();
    appState = AppState(api: ApiClient(dio: dio));
    captureSource = capture;
    try {
      await signIn(tester, email);
      final visit = appState.visits.lastWhere(
        (visit) => visit.status == 'planned' && visit.minutes > 35,
      );
      final userId = appState.currentUser!.id;
      final store = OfflineStore();
      final visitsBefore = (await server.visits())
          .map((visit) => visit.id)
          .toSet();
      unawaited(appRouter.push<void>('/visits/${visit.id}'));
      final start = find.widgetWithText(FilledButton, 'Einsatz starten');
      await pumpUntilFound(tester, start);

      reachable = false;
      await tester.ensureVisible(start);
      await tester.tap(start);
      await pumpUntilFound(tester, find.text('Läuft'));
      await pumpUntil(tester, () => !appState.online, 'den API-Ausfall');

      await tester.tap(find.text('Foto'));
      await pumpUntilFound(tester, find.text('1 warten auf Verbindung'));
      const notes = 'E2E Spaziergang im Funkloch';
      await tester.enterText(
        find.widgetWithText(
          TextField,
          'z. B. Arztfahrt, Einkauf, Begleitung …',
        ),
        notes,
      );
      await tester.drag(find.byType(Signature), const Offset(100, 30));
      final finish = find.text('Einsatz abschließen');
      await tester.ensureVisible(finish);
      await tester.tap(finish);
      final comment = find.widgetWithText(
        TextField,
        'Kommentar zur Abweichung',
      );
      await pumpUntilFound(tester, comment);
      const deviation = 'E2E Einsatz auf Wunsch verkürzt';
      await tester.enterText(comment, deviation);
      await tester.pump();
      await tester.tap(find.widgetWithText(FilledButton, 'Einsatz beenden'));

      final pending = find.text('3 Erfassungen warten auf Verbindung');
      await pumpUntilFound(tester, pending);
      final prefs = await SharedPreferences.getInstance();
      await prefs.reload();
      final stored = await store.load(userId);
      expect(stored.queue.map((mutation) => mutation.action), [
        VisitAction.checkIn,
        VisitAction.attachment,
        VisitAction.checkOut,
      ]);
      expect(
        stored.queue.map((mutation) => mutation.key).toSet(),
        hasLength(3),
      );
      final checkout = stored.queue.last.payload;
      expect(checkout['notes'], notes);
      expect(checkout['signatureData'], startsWith('data:image/png;base64,'));
      final photo = stored.queue[1];
      expect(await store.loadFile(userId, photo.key), capture.bytes);
      expect((await server.visit(visit.id)).status, 'planned');
      expect(await server.attachments(visit.id), isEmpty);

      unawaited(appRouter.push<void>('/visits/${visit.id}'));
      final pendingDetail = find.text(
        'Lokal gespeichert. Wartet auf Synchronisation.',
      );
      await pumpUntilFound(tester, pendingDetail);
      await tester.ensureVisible(find.byType(CapturedSignature));
      expect(find.byKey(const ValueKey('visit-signature')), findsOneWidget);

      reachable = true;
      await pumpUntil(
        tester,
        () => pendingDetail.evaluate().isEmpty,
        'die automatische Übertragung',
      );
      expect(find.text('1 Foto'), findsOneWidget);

      expect(acknowledged, stored.queue.map((mutation) => mutation.key));
      final synced = await server.visit(visit.id);
      expect(synced.status, 'completed');
      expect(synced.actualStart, isNotNull);
      expect(synced.actualEnd, isNotNull);
      expect(synced.notes, notes);
      expect(synced.signatureData, checkout['signatureData']);
      expect(synced.deviationComment, deviation);
      expect(
        (await server.visits()).map((visit) => visit.id),
        unorderedEquals(visitsBefore),
      );
      final attachment = (await server.attachments(visit.id)).single;
      expect(attachment.filename, 'e2e-funkloch.png');
      expect(attachment.sizeBytes, capture.bytes.length);
      expect((await store.load(userId)).queue, isEmpty);
      expect(await store.loadFile(userId, photo.key), isNull);
      expect(appState.conflicts, isEmpty);
    } finally {
      await appState.signOut();
      appState.dispose();
      appState = originalState;
      captureSource = originalCapture;
      dio.close(force: true);
    }
  });

  // Story: feldapp: Kommentar in der App abfragen
  testWidgets('Kommentar in der App abfragen', (tester) async {
    tester.view.physicalSize = const Size(360, 2400);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    await signIn(tester, 'feld@matthias.de');
    // A planned visit that is longer than the deviation limit, so stopping it
    // right after the start is off the plan by more than 30 minutes.
    bool startable(Visit visit) =>
        visit.status == 'planned' &&
        visit.end.difference(visit.start) > const Duration(minutes: 35);
    await pumpUntil(
      tester,
      () => appState.visits.any(startable),
      'a planned visit of the field employee',
    );
    final visit = appState.visits.firstWhere(startable);
    unawaited(appState.startVisit(visit.id));
    await pumpUntil(tester, () => appState.pendingSync == 0, 'the check-in');

    unawaited(appRouter.push<void>('/visits/${visit.id}'));
    await pumpUntilFound(tester, find.text('Einsatz abschließen'));
    await tester.ensureVisible(find.text('Einsatz abschließen'));
    await tester.tap(find.text('Einsatz abschließen'));
    await pumpUntilFound(tester, find.text('Kommentar zur Abweichung'));

    expect(find.textContaining('Minuten kürzer als geplant'), findsOneWidget);
    final end = find.widgetWithText(FilledButton, 'Einsatz beenden');
    expect(tester.widget<FilledButton>(end).onPressed, isNull);
    await tester.enterText(
      find.widgetWithText(TextField, 'Kommentar zur Abweichung'),
      'Frau Meier war nicht zu Hause',
    );
    await tester.pump();
    expect(tester.widget<FilledButton>(end).onPressed, isNotNull);
    await tester.tap(find.text('Abbrechen'));
    await pumpUntil(
      tester,
      () => find.text('Kommentar zur Abweichung').evaluate().isEmpty,
      'den geschlossenen Kommentardialog',
    );
  });
}

class _StoryCamera implements CaptureSource {
  final bytes = base64Decode(
    'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAACklEQVR4nGNgAAIA'
    'AAUAAXpeqz8AAAAASUVORK5CYII=',
  );

  @override
  Future<CapturedFile> takePhoto() async =>
      CapturedFile(filename: 'e2e-funkloch.png', bytes: bytes);

  @override
  Future<bool> startVoice() async => false;

  @override
  Future<CapturedFile?> stopVoice() async => null;
}
