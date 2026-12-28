import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nahbar/app_update.dart';

void main() {
  group('AppUpdateWatcher', () {
    test(
      'reports an update once the server serves a different build',
      () async {
        final builds = ['"a"', '"a"', '"b"'];
        final watcher = AppUpdateWatcher(() async => builds.removeAt(0));

        await watcher.check();
        await watcher.check();
        expect(watcher.available, isFalse);

        await watcher.check();
        expect(watcher.available, isTrue);
      },
    );

    test('ignores checks that learn nothing, such as while offline', () async {
      final builds = <String?>[null, '"a"', null, '"a"'];
      final watcher = AppUpdateWatcher(() async => builds.removeAt(0));

      for (var i = 0; i < 4; i++) {
        await watcher.check();
      }
      expect(watcher.available, isFalse);
    });

    test('treats a failed check as unknown', () async {
      final watcher = AppUpdateWatcher(() async => throw Exception('offline'));

      await watcher.check();
      expect(watcher.available, isFalse);
    });
  });

  group('AppUpdateScope', () {
    // Story: feldapp: Neue Version
    testWidgets('offers a reload when the app comes back to a new build', (
      tester,
    ) async {
      final builds = ['"a"', '"b"'];
      var reloads = 0;
      await tester.pumpWidget(
        MaterialApp(
          home: AppUpdateScope(
            watcher: AppUpdateWatcher(() async => builds.removeAt(0)),
            onReload: () => reloads++,
            child: const Text('App'),
          ),
        ),
      );
      await tester.pump();
      expect(find.text('Neu laden'), findsNothing);

      tester.binding.handleAppLifecycleStateChanged(AppLifecycleState.paused);
      tester.binding.handleAppLifecycleStateChanged(AppLifecycleState.resumed);
      await tester.pump();

      expect(find.text('Eine neue Version von Nahbar ist da.'), findsOneWidget);
      expect(find.text('App'), findsOneWidget);
      await tester.tap(find.text('Neu laden'));
      expect(reloads, 1);
    });

    testWidgets('checks again on a timer while the app stays open', (
      tester,
    ) async {
      final builds = ['"a"', '"b"'];
      await tester.pumpWidget(
        MaterialApp(
          home: AppUpdateScope(
            watcher: AppUpdateWatcher(() async => builds.removeAt(0)),
            onReload: () {},
            interval: const Duration(minutes: 15),
            child: const Text('App'),
          ),
        ),
      );
      await tester.pump();

      await tester.pump(const Duration(minutes: 15));
      await tester.pump();

      expect(find.text('Neu laden'), findsOneWidget);
    });
  });
}
