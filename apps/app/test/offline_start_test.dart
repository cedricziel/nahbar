import 'dart:io';
import 'dart:typed_data';

import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/router.dart';
import 'package:nahbar/theme.dart';
import 'package:shared_preferences/shared_preferences.dart';

import 'support/attachment_backend.dart';

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));
  setUp(() => SharedPreferences.setMockInitialValues({}));

  final worker = File('web/sw.js').readAsStringSync();

  for (final width in [320.0, 1280.0]) {
    // Story: feldapp: Start ohne Netz
    testWidgets('without a network the app says "Offline", queues new '
        'captures and keeps the API out of the device cache at '
        '${width.toInt()} px', (tester) async {
      final original = appState;
      addTearDown(() => appState = original);
      final backend = AttachmentBackend();
      appState = (await tester.runAsync(() => signedIn(backend)))!;
      backend.up = false;
      await tester.runAsync(
        () => appState.attachFile(
          'v1',
          kind: AttachmentKind.photo,
          filename: 'foto.jpg',
          bytes: List.filled(10, 1).toUint8List(),
        ),
      );
      tester.view.physicalSize = Size(width, 900);
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);
      final router = createRouter('/field');
      addTearDown(router.dispose);
      await tester.pumpWidget(
        MaterialApp.router(theme: buildNahbarTheme(), routerConfig: router),
      );
      await tester.pumpAndSettle();

      expect(find.text('Offline'), findsOneWidget);
      expect(find.text('Online'), findsNothing);
      expect(appState.pendingSync, 1);
      expect(
        worker,
        contains('api|mcp|oauth|healthz|readyz|\\.well-known'),
        reason: 'API answers never enter the cache',
      );
      expect(
        worker,
        contains('await cache.match(request)'),
        reason: 'a failed fetch is answered from the stored copy',
      );
    });
  }
}

extension on List<int> {
  Uint8List toUint8List() => Uint8List.fromList(this);
}
