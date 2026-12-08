import 'dart:convert';
import 'dart:io';
import 'dart:typed_data';

import 'package:flutter_test/flutter_test.dart';

/// Width and height from the PNG header.
(int, int) pngSize(File file) {
  final bytes = ByteData.sublistView(file.readAsBytesSync(), 16, 24);
  return (bytes.getUint32(0), bytes.getUint32(4));
}

void main() {
  final manifest = jsonDecode(
    File('web/manifest.json').readAsStringSync(),
  ) as Map<String, dynamic>;
  final index = File('web/index.html').readAsStringSync();

  group('web manifest', () {
    // Story: feldapp: Installation
    // Story: feldapp: Installation auf Android und iOS
    test('describes an installable app called Nahbar', () {
      expect(manifest['name'], 'Nahbar');
      expect(manifest['short_name'], 'Nahbar');
      expect(manifest['display'], 'standalone');
      expect(manifest['start_url'], isNotEmpty);
      expect(manifest['lang'], 'de');
      expect(manifest['theme_color'], '#0F766E');
      expect(manifest['background_color'], isNotEmpty);
      expect(manifest['description'], isNot(contains('Flutter')));
    });

    test('ships 192 and 512 px icons, also as maskable, that exist', () {
      final icons = (manifest['icons'] as List).cast<Map<String, dynamic>>();
      for (final size in [192, 512]) {
        for (final purpose in [null, 'maskable']) {
          final icon = icons.singleWhere(
            (i) => i['sizes'] == '${size}x$size' && i['purpose'] == purpose,
          );
          final file = File('web/${icon['src']}');
          expect(
            file.existsSync(),
            isTrue,
            reason: '${icon['src']} is missing',
          );
          expect(pngSize(file), (size, size), reason: icon['src'] as String);
        }
      }
    });
  });

  // Story: feldapp: Installation auf Android und iOS
  test('index.html links the manifest and names the app', () {
    expect(index, contains('<link rel="manifest" href="manifest.json">'));
    expect(index, contains('name="mobile-web-app-capable" content="yes"'));
    expect(
      index,
      contains('rel="apple-touch-icon" href="icons/apple-touch-icon.png"'),
    );
    expect(index, contains('<title>Nahbar</title>'));
    expect(index, contains('name="theme-color" content="#0F766E"'));
    expect(index, contains('apple-mobile-web-app-title" content="Nahbar"'));
    expect(index, isNot(contains('A new Flutter project')));
  });

  group('offline start and updates', () {
    final bootstrap = File('web/flutter_bootstrap.js').readAsStringSync();
    final worker = File('web/sw.js').readAsStringSync();

    test('the bootstrap registers the service worker', () {
      expect(bootstrap, contains('serviceWorker.register("sw.js")'));
    });

    test('the service worker never caches the API', () {
      expect(worker, contains('api|mcp|oauth|healthz|readyz|\\.well-known'));
      expect(worker, contains("request.method !== 'GET'"));
    });

    test('the build directory version-web.sh fills in drives the loader', () {
      // deploy/hive/version-web.sh replaces exactly these lines.
      expect(bootstrap, contains('\nconst BUILD_DIR = "";\n'));
      expect(bootstrap, contains('entrypointBaseUrl: BUILD_DIR,'));
      expect(bootstrap, contains('assetBase: BUILD_DIR || undefined,'));
      expect(
        bootstrap,
        contains('canvasKitBaseUrl: BUILD_DIR + "canvaskit/",'),
      );
      expect(worker, contains("\nconst CACHE = 'nahbar-app';\n"));
    });

    // Story: feldapp: Neue Version
    test('a new service worker drops the caches of older builds', () {
      expect(worker, contains("name.startsWith('nahbar-') && name !== CACHE"));
      expect(worker, contains('caches.delete(name)'));
    });

    // Story: feldapp: Startbildschirm
    test('a splash shows until the first frame', () {
      expect(index, contains('<div id="splash">'));
      expect(bootstrap, contains('"flutter-first-frame"'));
      expect(bootstrap, contains('getElementById("splash")?.remove()'));
    });
  });

  group('no external fonts', () {
    test('the theme uses a bundled font', () {
      final pubspec = File('pubspec.yaml').readAsStringSync();
      expect(pubspec, contains('family: Roboto'));
      expect(pubspec, isNot(contains('google_fonts')));
      for (final weight in ['Regular', 'Medium', 'Bold']) {
        expect(File('assets/fonts/Roboto-$weight.ttf').existsSync(), isTrue);
      }
    });

    test('the bootstrap keeps the engine off fonts.gstatic.com', () {
      final bootstrap = File('web/flutter_bootstrap.js').readAsStringSync();
      expect(bootstrap, contains('fontFallbackBaseUrl'));
      expect(bootstrap, isNot(contains('gstatic.com')));
    });

    // Story: feldapp: Installation
    test('no web file loads a remote stylesheet, script or font', () {
      final remote = RegExp(r'(src|href)\s*=\s*"https?://[^"]*"');
      expect(remote.allMatches(index), isEmpty);
    });
  });
}
