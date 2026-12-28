import 'dart:typed_data';

import 'package:dio/dio.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:go_router/go_router.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/capture.dart';
import 'package:nahbar/screens/field.dart';
import 'package:nahbar/theme.dart';
import 'package:shared_preferences/shared_preferences.dart';
import 'package:signature/signature.dart';

import 'support/attachment_backend.dart';

class FakeCapture implements CaptureSource {
  final photoBytes = Uint8List.fromList(List.filled(120, 1));
  final voiceBytes = Uint8List.fromList(List.filled(80, 2));
  bool microphoneAllowed = true;

  @override
  Future<CapturedFile?> takePhoto() async =>
      CapturedFile(filename: 'foto-1.jpg', bytes: photoBytes);

  @override
  Future<bool> startVoice() async => microphoneAllowed;

  @override
  Future<CapturedFile?> stopVoice() async =>
      CapturedFile(filename: 'sprachmemo-1.m4a', bytes: voiceBytes);
}

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));
  setUp(() => SharedPreferences.setMockInitialValues({}));

  late AppState original;
  setUp(() => original = appState);
  tearDown(() => appState = original);

  Future<AttachmentBackend> openVisit(
    WidgetTester tester, {
    String status = 'in_progress',
  }) async {
    final backend = AttachmentBackend()..status = status;
    appState = (await tester.runAsync(() => signedIn(backend)))!;
    captureSource = FakeCapture();
    tester.view.physicalSize = const Size(320, 1800);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    final router = GoRouter(
      initialLocation: '/visits/v1',
      routes: [
        GoRoute(path: '/field', builder: (_, _) => const Text('Tagesplan')),
        GoRoute(
          path: '/visits/:id',
          builder: (_, state) =>
              VisitDetailPage(visitId: state.pathParameters['id']!),
        ),
      ],
    );
    await tester.pumpWidget(
      MaterialApp.router(theme: buildNahbarTheme(), routerConfig: router),
    );
    await tester.pumpAndSettle();
    return backend;
  }

  testWidgets('signature, notes, photo and voice memo reach the API', (
    tester,
  ) async {
    final backend = await openVisit(tester);

    await tester.enterText(find.byType(TextField), 'Spaziergang im Park');
    await tester.drag(find.byType(Signature), const Offset(100, 30));
    await tester.pump();

    await tester.tap(find.text('Foto'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Sprachmemo'));
    await tester.pumpAndSettle();
    expect(find.text('Aufnahme beenden'), findsOneWidget);
    await tester.tap(find.text('Aufnahme beenden'));
    await tester.pumpAndSettle();

    expect(backend.uploads, hasLength(2));
    final files = backend.uploads.map(
      (r) => (r.data as FormData).files.single.value,
    );
    expect(files.map((f) => f.filename), ['foto-1.jpg', 'sprachmemo-1.m4a']);
    expect(files.map((f) => f.length), [120, 80]);
    expect(
      backend.uploads.map((r) => r.headers['Idempotency-Key']).toSet(),
      hasLength(2),
      reason: 'each capture has its own key',
    );
    expect(find.text('1 Foto · 1 Sprachmemo'), findsOneWidget);

    await tester.tap(find.text('Einsatz abschließen'));
    await tester.runAsync(
      () => Future<void>.delayed(const Duration(seconds: 1)),
    );
    await tester.pumpAndSettle();

    final sent = backend.checkouts.single.data as Map<String, dynamic>;
    expect(sent['notes'], 'Spaziergang im Park');
    expect(sent['signatureData'], startsWith('data:image/png;base64,'));
    expect(find.text('Tagesplan'), findsOneWidget, reason: 'back to the plan');
    expect(tester.takeException(), isNull, reason: 'no overflow at 320 px');
  });

  // Story: feldapp: Anhang vor dem Einsatzstart
  testWidgets('a planned visit cannot take files yet', (tester) async {
    final backend = await openVisit(tester, status: 'planned');

    expect(find.textContaining('nach dem Start'), findsOneWidget);
    await tester.tap(find.text('Foto'), warnIfMissed: false);
    await tester.pumpAndSettle();
    expect(backend.uploads, isEmpty);
  });

  testWidgets('a denied microphone is explained', (tester) async {
    await openVisit(tester);
    (captureSource as FakeCapture).microphoneAllowed = false;

    await tester.tap(find.text('Sprachmemo'));
    await tester.pumpAndSettle();

    expect(find.textContaining('Mikrofon'), findsOneWidget);
    expect(find.text('Aufnahme beenden'), findsNothing);
  });
}
