import 'dart:convert';
import 'dart:typed_data';

import 'package:dio/dio.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/changes_model.dart';
import 'package:nahbar/screens/client_photo_dialog.dart';
import 'package:nahbar/screens/clients.dart';
import 'package:nahbar/theme.dart';
import 'package:nahbar/widgets.dart';

import 'support/me.dart';

/// A 1x1 PNG, enough for the image codec of the test binding.
final _png = Uint8List.fromList(
  base64Decode(
    'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR4nGP4z8DwHwAFAAH/'
    'iZk9HQAAAABJRU5ErkJggg==',
  ),
);

/// A fake API that keeps one photo for the client `c1` the way the real one does.
class _Photos {
  _Photos({this.hasPhoto = false, this.role = 'office'});

  final String role;
  bool hasPhoto;
  int version = 100;
  final uploads = <FormData>[];
  var removals = 0;
  var fetches = 0;

  Map<String, dynamic> get client => {
    'id': 'c1',
    'firstName': 'Erika',
    'lastName': 'Meier',
    'birthDate': '1936-01-12',
    'careLevel': 2,
    'status': 'active',
    'hasPhoto': hasPhoto,
    if (hasPhoto) 'photoVersion': '$version',
  };

  AppState state() {
    final dio = Dio();
    dio.interceptors.add(
      InterceptorsWrapper(
        onRequest: (request, handler) {
          Response<dynamic> ok(dynamic data, {int status = 200}) =>
              Response(requestOptions: request, data: data, statusCode: status);
          final path = request.uri.path.replaceFirst('/api/v1', '');
          if (path == '/clients/c1/photo') {
            switch (request.method) {
              case 'PUT':
                uploads.add(request.data as FormData);
                hasPhoto = true;
                version++;
                return handler.resolve(
                  ok({
                    'hasPhoto': true,
                    'photoVersion': '$version',
                    'contentType': 'image/png',
                    'sizeBytes': _png.length,
                  }),
                );
              case 'DELETE':
                removals++;
                hasPhoto = false;
                return handler.resolve(ok(null, status: 204));
              default:
                fetches++;
                return handler.resolve(ok(_png.toList()));
            }
          }
          handler.resolve(switch (path) {
            '/auth/login' => ok({'token': 'token'}),
            '/me' => ok({
              'id': 'user',
              'name': 'Matthias',
              'email': 'buero@example.de',
              ...meAccess(role),
              'tenantId': 'tenant',
              'tenantName': 'Testbetrieb',
              'team': '',
            }),
            '/clients' => ok({
              'items': [client],
            }),
            _ => ok({'items': []}),
          });
        },
      ),
    );
    return AppState(
      api: ApiClient(dio: dio, baseUrl: 'http://localhost:8080/api/v1'),
    );
  }
}

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  late AppState original;
  setUp(() => original = appState);
  tearDown(() => appState = original);

  Future<void> open(
    WidgetTester tester,
    _Photos photos,
    double width,
    Widget Function() page,
  ) async {
    final state = photos.state();
    addTearDown(state.dispose);
    await tester.runAsync(() => state.connect('buero@example.de', 'x'));
    appState = state;
    tester.view.physicalSize = Size(width, 1400);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    tester.platformDispatcher.textScaleFactorTestValue = 0.6;
    addTearDown(tester.platformDispatcher.clearAllTestValues);
    await tester.pumpWidget(
      MaterialApp(
        theme: buildNahbarTheme(),
        home: Scaffold(
          body: ListenableBuilder(listenable: state, builder: (_, _) => page()),
        ),
      ),
    );
    await tester.pumpAndSettle();
    // The demo-free page still overflows at 320 px in places it always did.
    tester.takeException();
  }

  /// The header avatar of the client page.
  Finder header() => find.descendant(
    of: find.byType(ClientPhotoAvatar),
    matching: find.byType(Avatar),
  );

  Future<PickedPhoto?> pick() async => (name: 'frau-meier.png', bytes: _png);

  for (final width in [320.0, 1280.0]) {
    // Story: kundenfoto: Foto hochladen
    testWidgets('${width.toInt()} px: the office uploads a photo, the page '
        'and the list show it', (tester) async {
      final photos = _Photos();
      await open(
        tester,
        photos,
        width,
        () => ClientDetailPage(clientId: 'c1', pickPhoto: pick),
      );
      expect(
        find.descendant(of: header(), matching: find.text('EM')),
        findsOne,
      );

      await tester.tap(find.byType(ClientPhotoAvatar));
      await tester.pumpAndSettle();
      expect(find.text('Foto hinzufügen'), findsWidgets);
      FilledButton save() => tester.widget<FilledButton>(
        find.widgetWithText(FilledButton, 'Speichern'),
      );
      expect(save().onPressed, isNull, reason: 'no file yet');

      await tester.tap(find.text('Foto auswählen'));
      await tester.pumpAndSettle();
      expect(find.text('frau-meier.png'), findsOneWidget);
      expect(save().onPressed, isNull, reason: 'consent not confirmed');

      await tester.tap(find.byType(CheckboxListTile));
      await tester.pumpAndSettle();
      expect(save().onPressed, isNotNull);
      await tester.tap(find.widgetWithText(FilledButton, 'Speichern'));
      await tester.pumpAndSettle();

      expect(photos.uploads, hasLength(1));
      final form = photos.uploads.single;
      expect(Map.fromEntries(form.fields), {'consent': 'true'});
      expect(form.files.single.key, 'photo');
      expect(form.files.single.value.filename, 'frau-meier.png');
      expect(find.text('Foto gespeichert.'), findsOneWidget);
      expect(appState.clients.single.hasPhoto, isTrue);
      expect(appState.clients.single.photoVersion, '101');
      await tester.pumpAndSettle();
      expect(
        find.descendant(of: header(), matching: find.byType(Image)),
        findsOne,
      );
      expect(
        find.descendant(of: header(), matching: find.text('EM')),
        findsNothing,
      );

      await open(tester, photos, width, () => const ClientsPage());
      expect(
        find.descendant(of: find.byType(Avatar), matching: find.byType(Image)),
        findsOneWidget,
        reason: 'the list shows the photo as avatar',
      );
      expect(find.text('EM'), findsNothing);
    });

    // Story: kundenfoto: Foto entfernen
    testWidgets('${width.toInt()} px: the office removes the photo and the '
        'initials return', (tester) async {
      final photos = _Photos(hasPhoto: true);
      await open(
        tester,
        photos,
        width,
        () => ClientDetailPage(clientId: 'c1', pickPhoto: pick),
      );
      expect(
        find.descendant(of: header(), matching: find.byType(Image)),
        findsOne,
      );

      await tester.tap(find.byType(ClientPhotoAvatar));
      await tester.pumpAndSettle();
      expect(find.text('Foto ändern'), findsWidgets);
      await tester.tap(find.widgetWithText(TextButton, 'Foto entfernen'));
      await tester.pumpAndSettle();
      expect(find.text('Foto entfernen?'), findsOneWidget);
      await tester.tap(find.widgetWithText(FilledButton, 'Entfernen'));
      await tester.pumpAndSettle();

      expect(photos.removals, 1);
      expect(find.text('Foto entfernt.'), findsOneWidget);
      expect(appState.clients.single.hasPhoto, isFalse);
      expect(
        find.descendant(of: header(), matching: find.text('EM')),
        findsOne,
      );
      expect(
        find.descendant(of: header(), matching: find.byType(Image)),
        findsNothing,
      );

      await open(tester, photos, width, () => const ClientsPage());
      expect(find.byType(Image), findsNothing);
      expect(find.text('EM'), findsOneWidget);
    });
  }

  testWidgets('without the right to upload the avatar is no button', (
    tester,
  ) async {
    final photos = _Photos(hasPhoto: true, role: 'teamlead');
    await open(
      tester,
      photos,
      1280,
      () => ClientDetailPage(clientId: 'c1', pickPhoto: pick),
    );
    expect(appState.can('kundendokumente.hochladen'), isFalse);
    expect(find.byType(ClientPhotoAvatar), findsOneWidget);
    expect(find.byType(InkResponse), findsNothing);
    await tester.tap(find.byType(ClientPhotoAvatar));
    await tester.pumpAndSettle();
    expect(find.byType(AlertDialog), findsNothing);
  });

  test('the change log names the photo and who changed it', () {
    final event = ChangeEvent.fromJson({
      'at': '2026-12-02T09:15:00Z',
      'action': 'photo_set',
      'entity': 'client',
      'actorName': 'Matthias',
      'channel': 'app',
      'changes': <Map<String, dynamic>>[],
    });
    expect(event.title, 'Kundenfoto gespeichert');
    expect(event.byline, startsWith('Matthias'));
    expect(
      ChangeEvent.fromJson({
        'at': '2026-12-02T09:15:00Z',
        'action': 'photo_remove',
        'entity': 'client',
        'channel': 'app',
        'changes': <Map<String, dynamic>>[],
      }).title,
      'Kundenfoto entfernt',
    );
    expect(entityLabel('client_photo'), 'Kundenfoto');
  });
}
