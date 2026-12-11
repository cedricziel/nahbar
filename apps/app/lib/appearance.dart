import 'package:flutter/material.dart';
import 'package:shared_preferences/shared_preferences.dart';

const _prefix = 'appearance.';

String _name(ThemeMode mode) => mode.name;

ThemeMode _parse(String? name) => ThemeMode.values.firstWhere(
  (mode) => mode.name == name,
  orElse: () => ThemeMode.system,
);

/// The appearance each person chose, kept on this device only.
///
/// Keyed by user so a shared device never hands one person's choice to the
/// next; nothing is sent to the server.
class AppearanceStore {
  Future<ThemeMode> load(String userId) async {
    try {
      final prefs = await SharedPreferences.getInstance();
      return _parse(prefs.getString('$_prefix$userId'));
    } on Object {
      return ThemeMode.system;
    }
  }

  Future<void> save(String userId, ThemeMode mode) async {
    try {
      final prefs = await SharedPreferences.getInstance();
      await prefs.setString('$_prefix$userId', _name(mode));
    } on Object {
      // The choice still holds for this session when storage is unavailable.
    }
  }
}
