import 'dart:io';

import 'package:flutter_test/flutter_test.dart';

void main() {
  final sources = [
    for (final entity in Directory('lib').listSync(recursive: true))
      if (entity is File && entity.path.endsWith('.dart')) entity,
  ];
  String allSources() => sources.map((f) => f.readAsStringSync()).join('\n');

  // Story: fahrtkosten: Keine Daueraufzeichnung
  test(
    'a position is read once at check-in and check-out and never tracked',
    () {
      final code = allSources();

      final geolocatorCalls = RegExp(r'Geolocator\.(\w+)')
          .allMatches(code)
          .map((m) => m.group(1))
          .toSet();
      expect(geolocatorCalls, {
        'checkPermission',
        'requestPermission',
        'getCurrentPosition',
      }, reason: 'no position stream and no last-known position');
      expect(
        RegExp(r'Geolocator\.getCurrentPosition').allMatches(code),
        hasLength(1),
      );

      final field = File('lib/screens/field.dart').readAsStringSync();
      final reads = RegExp(r'await _visitPosition\(\)').allMatches(field);
      expect(reads, hasLength(2), reason: 'check-in and check-out only');
      expect(
        RegExp(
          r'startVisit\([^;]*position|completeVisit\([^;]*position',
          dotAll: true,
        ).allMatches(field),
        isNotEmpty,
      );

      final android = File('android/app/src/main/AndroidManifest.xml')
          .readAsStringSync();
      expect(android, isNot(contains('ACCESS_BACKGROUND_LOCATION')));
      expect(android, isNot(contains('FOREGROUND_SERVICE_LOCATION')));
      final ios = File('ios/Runner/Info.plist').readAsStringSync();
      expect(ios, isNot(contains('UIBackgroundModes')));
    },
  );
}
