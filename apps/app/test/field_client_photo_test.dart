import 'dart:convert';
import 'dart:typed_data';

import 'package:dio/dio.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/router.dart';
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

Map<String, dynamic> _visit(
  String id,
  String clientId,
  String name,
  int hour, {
  bool photo = false,
}) {
  final today = DateTime.now();
  return {
    'id': id,
    'clientId': clientId,
    'clientName': name,
    'plannedStart': DateTime(
      today.year,
      today.month,
      today.day,
      hour,
    ).toIso8601String(),
    'plannedEnd': DateTime(
      today.year,
      today.month,
      today.day,
      hour + 1,
    ).toIso8601String(),
    'status': 'planned',
    'publishState': 'published',
    'clientHasPhoto': photo,
    if (photo) 'clientPhotoVersion': '7',
  };
}

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  late AppState original;
  setUp(() => original = appState);
  tearDown(() => appState = original);

  for (final width in [320.0, 1280.0]) {
    // Story: kundenfoto: Petra erkennt Frau Meier
    testWidgets('${width.toInt()} px: the visit card shows the photo only '
        'when the response says so', (tester) async {
      final fetched = <String>[];
      final dio = Dio();
      dio.interceptors.add(
        InterceptorsWrapper(
          onRequest: (request, handler) {
            Response<dynamic> ok(dynamic data) =>
                Response(requestOptions: request, data: data);
            final path = request.uri.path.replaceFirst('/api/v1', '');
            if (path.endsWith('/photo')) {
              fetched.add(path);
              return handler.resolve(ok(_png.toList()));
            }
            handler.resolve(switch (path) {
              '/auth/login' => ok({'token': 'token'}),
              '/me' => ok({
                'id': 'user',
                'name': 'Petra Weber',
                'email': 'petra@example.de',
                ...meAccess('field'),
                'tenantId': 'tenant',
                'tenantName': 'Testbetrieb',
                'team': '',
              }),
              '/visits' => ok({
                'items': [
                  _visit('v1', 'c1', 'Erika Meier', 9, photo: true),
                  _visit('v2', 'c2', 'Karl Krause', 11),
                ],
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
      await tester.runAsync(() => state.connect('petra@example.de', 'x'));
      appState = state;
      tester.view.physicalSize = Size(width, 1600);
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);

      final router = createRouter('/field');
      addTearDown(router.dispose);
      await tester.pumpWidget(
        MaterialApp.router(theme: buildNahbarTheme(), routerConfig: router),
      );
      await tester.pumpAndSettle();

      final meier = find.ancestor(
        of: find.text('Erika Meier'),
        matching: find.byType(Row),
      );
      expect(
        find.descendant(of: meier.first, matching: find.byType(Image)),
        findsOneWidget,
        reason: 'Frau Meier shows her photo',
      );
      final krause = find.ancestor(
        of: find.text('Karl Krause'),
        matching: find.byType(Row),
      );
      expect(
        find.descendant(of: krause.first, matching: find.byType(Image)),
        findsNothing,
      );
      expect(
        find.descendant(of: krause.first, matching: find.text('KK')),
        findsOneWidget,
        reason: 'without a photo the initials stay',
      );
      expect(find.byType(Avatar), findsWidgets);
      expect(fetched, ['/clients/c1/photo'], reason: 'only Frau Meier');
    });
  }
}
