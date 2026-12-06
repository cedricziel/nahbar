import 'dart:math';

import 'package:flutter/foundation.dart';
import 'package:shared_preferences/shared_preferences.dart';

/// The random key this installation sends when it signs in or redeems an
/// invitation, so a tenant that requires device approval can tell devices
/// apart. It holds no hardware identifier and survives restarts.
class DeviceIdentity {
  static const _key = 'nahbar.deviceId';
  static String? _cached;

  static Future<String> id() async {
    if (_cached case final id?) return id;
    try {
      final prefs = await SharedPreferences.getInstance();
      final stored = prefs.getString(_key);
      if (stored != null && stored.length >= 8) return _cached = stored;
      final fresh = _random();
      await prefs.setString(_key, fresh);
      return _cached = fresh;
    } on Object {
      // Without storage the key lasts until the app closes.
      return _cached = _random();
    }
  }

  /// A name the office recognises in the device list.
  static String get name {
    if (kIsWeb) return 'Browser';
    return switch (defaultTargetPlatform) {
      TargetPlatform.android => 'Android-Gerät',
      TargetPlatform.iOS => 'iPhone oder iPad',
      TargetPlatform.macOS => 'Mac',
      TargetPlatform.windows => 'Windows-PC',
      TargetPlatform.linux => 'Linux-PC',
      TargetPlatform.fuchsia => 'Gerät',
    };
  }

  static Future<Map<String, String>> fields() async => {
    'deviceId': await id(),
    'deviceName': name,
  };

  @visibleForTesting
  static void reset() => _cached = null;

  static String _random() {
    final rng = Random.secure();
    return List.generate(
      16,
      (_) => rng.nextInt(256).toRadixString(16).padLeft(2, '0'),
    ).join();
  }
}
