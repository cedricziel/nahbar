import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:go_router/go_router.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/navigation.dart';
import 'package:nahbar/screens/field.dart';
import 'package:nahbar/theme.dart';
import 'package:shared_preferences/shared_preferences.dart';

import 'support/attachment_backend.dart';

void main() {
  const address = 'Musterstraße 12, 40210 Düsseldorf';

  group('mapsUri', () {
    test('Android asks the installed maps app through a geo: URI', () {
      final uri = mapsUri(address, platform: TargetPlatform.android);
      expect(uri.scheme, 'geo');
      expect(
        uri.toString(),
        'geo:0,0?q=Musterstra%C3%9Fe%2012%2C%2040210%20D%C3%BCsseldorf',
      );
    });

    test('iOS opens Apple Maps with driving directions', () {
      final uri = mapsUri(address, platform: TargetPlatform.iOS);
      expect(uri.host, 'maps.apple.com');
      expect(uri.queryParameters, {'daddr': address, 'dirflg': 'd'});
    });

    test('the web falls back to a maps URL that works in any browser', () {
      final uri = mapsUri(address, platform: TargetPlatform.android, web: true);
      expect(uri.host, 'www.google.com');
      expect(uri.path, '/maps/dir/');
      expect(uri.queryParameters, {'api': '1', 'destination': address});
    });

    test('characters with a meaning in URLs stay part of the address', () {
      final uri = mapsUri('Haus A&B #5', platform: TargetPlatform.android);
      expect(uri.toString(), 'geo:0,0?q=Haus%20A%26B%20%235');
      final web = mapsUri('Haus A&B #5', platform: TargetPlatform.linux);
      expect(web.queryParameters['destination'], 'Haus A&B #5');
    });
  });

  group('openNavigation', () {
    tearDown(() => urlOpener = launchExternally);

    test('opens the address and reports success', () async {
      Uri? opened;
      urlOpener = (uri) async {
        opened = uri;
        return true;
      };
      expect(
        await openNavigation(address, platform: TargetPlatform.iOS),
        isTrue,
      );
      expect(opened?.host, 'maps.apple.com');
    });

    test('falls back to the web URL when no maps app handles geo:', () async {
      final tried = <Uri>[];
      urlOpener = (uri) async {
        tried.add(uri);
        return uri.scheme != 'geo';
      };
      expect(
        await openNavigation(address, platform: TargetPlatform.android),
        isTrue,
      );
      expect(tried.map((u) => u.scheme), ['geo', 'https']);
    });

    test('reports failure when nothing opens', () async {
      urlOpener = (_) async => false;
      expect(
        await openNavigation(address, platform: TargetPlatform.android),
        isFalse,
      );
    });
  });

  // Story: feldapp: Route öffnen
  testWidgets('Navigation on the visit screen opens the client address', (
    tester,
  ) async {
    SharedPreferences.setMockInitialValues({});
    await initializeDateFormatting('de_DE');
    final original = appState;
    addTearDown(() => appState = original);
    appState = (await tester.runAsync(() => signedIn(AttachmentBackend())))!;
    final opened = <Uri>[];
    urlOpener = (uri) async {
      opened.add(uri);
      return true;
    };
    addTearDown(() => urlOpener = launchExternally);
    tester.view.physicalSize = const Size(320, 1800);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    await tester.pumpWidget(
      MaterialApp.router(
        theme: buildNahbarTheme(),
        routerConfig: GoRouter(
          initialLocation: '/visits/v1',
          routes: [
            GoRoute(
              path: '/visits/:id',
              builder: (_, state) =>
                  VisitDetailPage(visitId: state.pathParameters['id']!),
            ),
          ],
        ),
      ),
    );
    await tester.pumpAndSettle();

    await tester.tap(find.text('Navigation'));
    await tester.pumpAndSettle();

    expect(opened, hasLength(1));
    expect(opened.single.toString(), contains('Weg%201'));
    expect(tester.takeException(), isNull);
  });

  for (final width in [320.0, 1280.0]) {
    // Story: feldapp: Keine Karten-App
    testWidgets('without a maps app the browser opens, else a notice shows at '
        '${width.toInt()} px', (tester) async {
      SharedPreferences.setMockInitialValues({});
      await initializeDateFormatting('de_DE');
      final original = appState;
      addTearDown(() => appState = original);
      appState = (await tester.runAsync(() => signedIn(AttachmentBackend())))!;
      final tried = <Uri>[];
      var browserWorks = true;
      urlOpener = (uri) async {
        tried.add(uri);
        return uri.scheme != 'geo' && browserWorks;
      };
      addTearDown(() => urlOpener = launchExternally);
      tester.view.physicalSize = Size(width, 1800);
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);
      await tester.pumpWidget(
        MaterialApp.router(
          theme: buildNahbarTheme(),
          routerConfig: GoRouter(
            initialLocation: '/visits/v1',
            routes: [
              GoRoute(
                path: '/visits/:id',
                builder: (_, state) =>
                    VisitDetailPage(visitId: state.pathParameters['id']!),
              ),
            ],
          ),
        ),
      );
      await tester.pumpAndSettle();
      const message = 'Es konnte keine Karten-App geöffnet werden.';

      await tester.tap(find.text('Navigation'));
      await tester.pumpAndSettle();
      expect(tried.map((u) => u.scheme), ['geo', 'https']);
      expect(find.text(message), findsNothing);

      browserWorks = false;
      tried.clear();
      await tester.tap(find.text('Navigation'));
      await tester.pumpAndSettle();
      expect(tried.map((u) => u.scheme), ['geo', 'https']);
      expect(find.text(message), findsOneWidget);
    });
  }
}
