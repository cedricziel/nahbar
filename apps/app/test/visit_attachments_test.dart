import 'dart:convert';
import 'dart:typed_data';

import 'package:dio/dio.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/audio_playback.dart';
import 'package:nahbar/download.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/screens/schedule.dart';
import 'package:nahbar/screens/visit_attachments.dart';
import 'package:nahbar/theme.dart';

import 'support/fake_audio.dart';
import 'support/me.dart';

const _createdAt = '2026-12-04T08:15:00Z';

final _png = base64Decode(
  'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg==',
);

Map<String, dynamic> _attachment(String id, String kind, String name) => {
  'id': id,
  'visitId': 'v1',
  'kind': kind,
  'contentType': kind == 'photo' ? 'image/png' : 'audio/webm',
  'filename': name,
  'sizeBytes': 122880,
  'createdAt': _createdAt,
};

/// An office session whose API lists [items] for visit v1 and serves each
/// attachment's bytes; [requested] records the downloaded paths.
({AppState state, List<String> requested, List<Download> saved}) _office(
  List<Map<String, dynamic>> items,
) {
  final requested = <String>[];
  final saved = <Download>[];
  final dio = Dio();
  dio.interceptors.add(
    InterceptorsWrapper(
      onRequest: (request, handler) {
        Response<dynamic> ok(dynamic data, [Map<String, List<String>>? h]) =>
            Response(
              requestOptions: request,
              data: data,
              headers: h == null ? null : Headers.fromMap(h),
            );
        switch (request.path) {
          case '/auth/login':
            return handler.resolve(ok({'token': 'token'}));
          case '/me':
            return handler.resolve(
              ok({
                'id': 'user',
                'name': 'Sabine Weber',
                'email': 'office@matthias.de',
                ...meAccess('office'),
                'tenantId': 'tenant',
                'tenantName': 'Testbetrieb',
                'team': '',
              }),
            );
          case '/visits/v1/attachments':
            return handler.resolve(ok({'items': items}));
        }
        if (request.path.startsWith('/visits/v1/attachments/')) {
          requested.add(request.path);
          final id = request.path.split('/').last;
          final item = items.firstWhere((i) => i['id'] == id);
          return handler.resolve(
            ok(Uint8List.fromList(_png), {
              'content-type': [item['contentType'] as String],
              'content-disposition': [
                'attachment; filename="${item['filename']}"',
              ],
            }),
          );
        }
        handler.resolve(ok({'items': []}));
      },
    ),
  );
  final state = AppState(
    api: ApiClient(dio: dio, baseUrl: 'http://localhost:8080/api/v1'),
    saver: (file) async => saved.add(file),
  );
  return (state: state, requested: requested, saved: saved);
}

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  Future<void> pump(WidgetTester tester, AppState state, Size size) async {
    tester.view.physicalSize = size;
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    await tester.pumpWidget(
      MaterialApp(
        theme: buildNahbarTheme(),
        home: Scaffold(
          body: SingleChildScrollView(
            child: VisitAttachmentList(visitId: 'v1', state: state),
          ),
        ),
      ),
    );
    await tester.pumpAndSettle();
  }

  Future<AppState> connected(
    WidgetTester tester,
    ({AppState state, List<String> requested, List<Download> saved}) office,
  ) async {
    addTearDown(office.state.dispose);
    await tester.runAsync(
      () => office.state.connect('office@matthias.de', 'pw'),
    );
    return office.state;
  }

  String stamp() {
    final at = DateTime.parse(_createdAt).toLocal();
    return '${dateShort(at)} ${timeDe(at)}';
  }

  for (final size in [const Size(320, 700), const Size(1280, 900)]) {
    // Story: feldapp: Anhänge im Büro ansehen
    testWidgets(
      'lists photos and voice memos with kind, size and time at ${size.width.toInt()} px',
      (tester) async {
        final office = _office([
          _attachment('a1', 'photo', 'Wunde_links.png'),
          _attachment('a2', 'voice', 'sprachmemo.webm'),
        ]);
        final state = await connected(tester, office);

        await pump(tester, state, size);

        expect(find.text('Wunde_links.png'), findsOneWidget);
        expect(find.text('Foto · 120 KB · ${stamp()}'), findsOneWidget);
        expect(find.text('sprachmemo.webm'), findsOneWidget);
        expect(find.text('Sprachmemo · 120 KB · ${stamp()}'), findsOneWidget);
        expect(find.byIcon(Icons.mic_none), findsOneWidget);
        expect(office.requested, ['/visits/v1/attachments/a1']);
        expect(tester.takeException(), isNull);
      },
    );
  }

  // Story: feldapp: Anhänge im Büro ansehen
  testWidgets('a photo is downloaded with the session', (tester) async {
    final office = _office([_attachment('a1', 'photo', 'Wunde_links.png')]);
    final state = await connected(tester, office);
    await pump(tester, state, const Size(320, 700));

    await tester.tap(find.byTooltip('Herunterladen'));
    await tester.pumpAndSettle();

    expect(office.saved.single.name, 'Wunde_links.png');
    expect(office.saved.single.mimeType, 'image/png');
  });

  // Story: feldapp: Anhänge im Büro ansehen
  testWidgets('the Dienstplan opens the attachments of a visit', (
    tester,
  ) async {
    final office = _office([_attachment('a1', 'photo', 'Wunde_links.png')]);
    appState = await connected(tester, office);
    addTearDown(() => appState = AppState());
    final slot = Assignment(
      id: 's1',
      clientName: 'Anna Muster',
      employeeId: 'e1',
      weekday: 1,
      start: '08:00',
      end: '10:00',
      serviceName: 'Einzelbetreuung',
      color: 0xFF2E7D6B,
      visitId: 'v1',
    );
    tester.view.physicalSize = const Size(800, 900);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    await tester.pumpWidget(
      MaterialApp(
        theme: buildNahbarTheme(),
        home: Builder(
          builder: (context) => TextButton(
            onPressed: () =>
                showSlotActions(context, slot, DateTime(2026, 12, 7)),
            child: const Text('öffnen'),
          ),
        ),
      ),
    );

    await tester.tap(find.text('öffnen'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Fotos und Sprachmemos'));
    await tester.pumpAndSettle();

    expect(find.text('Fotos und Sprachmemos · Anna Muster'), findsOneWidget);
    expect(find.text('Wunde_links.png'), findsOneWidget);
  });

  // Story: feldapp: Anhänge im Büro ansehen
  testWidgets('a voice memo is downloaded with the session', (tester) async {
    final office = _office([_attachment('a2', 'voice', 'sprachmemo.webm')]);
    final state = await connected(tester, office);
    await pump(tester, state, const Size(320, 700));

    await tester.tap(find.byTooltip('Herunterladen'));
    await tester.pumpAndSettle();

    expect(office.saved.single.name, 'sprachmemo.webm');
    expect(office.saved.single.mimeType, 'audio/webm');
  });

  // Story: feldapp: Sprachmemo in der App anhören
  testWidgets('a voice memo plays in the app with the session', (tester) async {
    final audio = FakeAudio();
    audioBackend = () => audio;
    addTearDown(() => audioBackend = DeviceAudio.new);
    final office = _office([_attachment('a2', 'voice', 'sprachmemo.webm')]);
    final state = await connected(tester, office);
    await pump(tester, state, const Size(320, 700));
    expect(office.requested, isEmpty);

    await tester.tap(find.byTooltip('Abspielen'));
    await tester.pumpAndSettle();

    expect(office.requested, ['/visits/v1/attachments/a2']);
    expect(audio.opened?.mimeType, 'audio/webm');
    expect(audio.calls, ['open', 'play']);
    expect(find.byTooltip('Pause'), findsOneWidget);
    expect(tester.takeException(), isNull);
  });

  // Story: feldapp: Anhänge im Büro ansehen
  testWidgets('tapping a photo opens a preview', (tester) async {
    final office = _office([_attachment('a1', 'photo', 'Wunde_links.png')]);
    final state = await connected(tester, office);
    await pump(tester, state, const Size(320, 700));

    await tester.tap(find.text('Wunde_links.png'));
    await tester.pumpAndSettle();

    expect(find.byType(InteractiveViewer), findsOneWidget);
    expect(
      office.requested,
      hasLength(1),
      reason: 'the preview reuses the thumbnail',
    );
  });

  testWidgets('says so when a visit has no attachments', (tester) async {
    final state = await connected(tester, _office([]));
    await pump(tester, state, const Size(320, 700));

    expect(
      find.text('Zu diesem Einsatz gibt es keine Fotos oder Sprachmemos.'),
      findsOneWidget,
    );
  });

  test('file sizes read like people write them', () {
    expect(fileSize(512), '512 B');
    expect(fileSize(122880), '120 KB');
    expect(fileSize(1468006), '1,4 MB');
  });
}
