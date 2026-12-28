import 'dart:convert';
import 'dart:typed_data';

import 'package:dio/dio.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/api_mapping.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/screens/clients.dart';
import 'package:nahbar/theme.dart';
import 'package:nahbar/widgets.dart';

import 'support/csv_capture.dart';
import 'support/me.dart';

/// A 1x1 PNG, enough for the image codec of the test binding.
final _png = Uint8List.fromList(
  base64Decode(
    'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR4nGP4z8DwHwAFAAH/'
    'iZk9HQAAAABJRU5ErkJggg==',
  ),
);

Future<void> _pump(WidgetTester tester, double width, Widget page) async {
  tester.view.physicalSize = Size(width, 1400);
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.reset);
  tester.platformDispatcher.textScaleFactorTestValue = 0.6;
  addTearDown(tester.platformDispatcher.clearAllTestValues);
  await tester.pumpWidget(
    MaterialApp(
      theme: buildNahbarTheme(),
      home: Scaffold(body: Center(child: page)),
    ),
  );
  await tester.pump();
}

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  late AppState original;
  setUp(() => original = demoSavingFiles().original);
  tearDown(() => appState = original);

  test('clients and visits carry the photo and its version from the API', () {
    final client = clientFromJson({
      'id': 'c1',
      'birthDate': '1936-01-12',
      'hasPhoto': true,
      'photoVersion': '1796882465527150',
    });
    expect(client.hasPhoto, isTrue);
    expect(client.photoVersion, '1796882465527150');
    expect(client.withCareDemand(null).photoVersion, '1796882465527150');
    final without = clientFromJson({'id': 'c2', 'birthDate': '1936-01-12'});
    expect(without.hasPhoto, isFalse);
    expect(without.photoVersion, isEmpty);

    final visit = visitFromJson({
      'id': 'v1',
      'plannedStart': '2026-12-01T08:00:00Z',
      'plannedEnd': '2026-12-01T09:00:00Z',
      'clientHasPhoto': true,
      'clientPhotoVersion': '42',
    });
    expect(visit.clientHasPhoto, isTrue);
    expect(visit.clientPhotoVersion, '42');
    expect(visit.copyWith(status: 'completed').clientPhotoVersion, '42');
    expect(
      visitFromJson({
        'id': 'v2',
        'plannedStart': '2026-12-01T08:00:00Z',
        'plannedEnd': '2026-12-01T09:00:00Z',
      }).clientHasPhoto,
      isFalse,
    );
  });

  test(
    'the photo is fetched once per version and only when there is one',
    () async {
      final fetched = <String>[];
      final dio = Dio();
      dio.interceptors.add(
        InterceptorsWrapper(
          onRequest: (request, handler) {
            final path = request.uri.path.replaceFirst('/api/v1', '');
            Response<dynamic> ok(dynamic data) =>
                Response(requestOptions: request, data: data);
            if (path == '/clients/c1/photo') {
              fetched.add(path);
              return handler.resolve(ok(_png.toList()));
            }
            handler.resolve(switch (path) {
              '/auth/login' => ok({'token': 'token'}),
              '/me' => ok({
                'id': 'user',
                'name': 'Büro',
                'email': 'buero@example.de',
                ...meAccess('office'),
                'tenantId': 'tenant',
                'tenantName': 'Testbetrieb',
                'team': '',
              }),
              _ => ok({'items': []}),
            });
          },
        ),
      );
      final state = AppState(
        api: ApiClient(dio: dio, baseUrl: 'http://localhost:8080/api/v1'),
      );
      addTearDown(state.dispose);
      await state.connect('buero@example.de', 'x');

      expect(state.clientPhoto('c1', hasPhoto: false, version: ''), isNull);
      expect(fetched, isEmpty);
      final first = state.clientPhoto('c1', hasPhoto: true, version: '1');
      expect(await first, _png);
      expect(await state.clientPhoto('c1', hasPhoto: true, version: '1'), _png);
      expect(
        fetched,
        hasLength(1),
        reason: 'the same version comes from cache',
      );
      await state.clientPhoto('c1', hasPhoto: true, version: '2');
      expect(fetched, hasLength(2), reason: 'a replaced photo is fetched anew');
    },
  );

  for (final width in [320.0, 1280.0]) {
    // Story: kundenfoto: Ohne Foto bleiben Initialen
    testWidgets('${width.toInt()} px: a client without a photo keeps the '
        'initials as avatar in the list', (tester) async {
      expect(appState.clients, isNotEmpty);
      expect(appState.clients.any((c) => c.hasPhoto), isFalse);
      await tester.binding.setSurfaceSize(Size(width, 1400));
      addTearDown(() => tester.binding.setSurfaceSize(null));
      tester.view.physicalSize = Size(width, 1400);
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);
      await tester.pumpWidget(
        MaterialApp(
          theme: buildNahbarTheme(),
          home: const Scaffold(body: ClientsPage()),
        ),
      );
      await tester.pumpAndSettle();

      final avatars = tester.widgetList<Avatar>(find.byType(Avatar)).toList();
      expect(avatars, isNotEmpty);
      for (final avatar in avatars) {
        expect(avatar.photo, isNull, reason: 'no photo is requested');
      }
      final first = appState.clients.first;
      expect(
        find.descendant(
          of: find.byType(Avatar).first,
          matching: find.text(initials(first.firstName, first.lastName)),
        ),
        findsOneWidget,
      );
      expect(find.byType(Image), findsNothing);
    });

    testWidgets('${width.toInt()} px: the avatar shows the picture and falls '
        'back to the initials', (tester) async {
      await _pump(
        tester,
        width,
        Avatar(initials: 'EM', photo: Future.value(_png)),
      );
      await tester.pump();
      expect(find.byType(Image), findsOneWidget);
      expect(find.text('EM'), findsNothing);

      await _pump(
        tester,
        width,
        Avatar(initials: 'EM', photo: Future.value(Uint8List(0))),
      );
      await tester.pump();
      await tester.pump();
      expect(find.text('EM'), findsOneWidget);

      final offline = Future<Uint8List>.error('offline')..ignore();
      await _pump(tester, width, Avatar(initials: 'EM', photo: offline));
      await tester.pump();
      expect(find.text('EM'), findsOneWidget);

      final pending = Future<Uint8List>.delayed(
        const Duration(seconds: 1),
        () => _png,
      );
      await _pump(tester, width, Avatar(initials: 'EM', photo: pending));
      expect(find.text('EM'), findsOneWidget, reason: 'while it loads');
      await tester.pump(const Duration(seconds: 2));
      expect(find.text('EM'), findsNothing);
    });
  }
}
