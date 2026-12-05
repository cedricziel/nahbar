import 'package:shared_preferences/shared_preferences.dart';

import '../app_state.dart';

const _prefix = 'nahbar.palette.recents.';
const _maxRecents = 8;

/// Who the recents belong to: the signed-in user, or the demo role.
String paletteUser(AppState state) =>
    state.currentUser?.id ?? 'demo-${state.access.roleNames.join('-')}';

/// The keys of the entries a user opened last, newest first, on this device.
/// Only keys are stored, never names; they are looked up in the current data,
/// so an entry the role may no longer open does not come back.
class PaletteRecents {
  Future<List<String>> load(String user) async {
    try {
      final prefs = await SharedPreferences.getInstance();
      return prefs.getStringList('$_prefix$user') ?? const [];
    } on Object {
      return const [];
    }
  }

  Future<void> record(String user, String key) async {
    try {
      final prefs = await SharedPreferences.getInstance();
      final kept = [
        key,
        ...(prefs.getStringList('$_prefix$user') ?? const []).where(
          (k) => k != key,
        ),
      ];
      await prefs.setStringList(
        '$_prefix$user',
        kept.take(_maxRecents).toList(),
      );
    } on Object {
      // Recents are a convenience; losing one must not block opening an entry.
    }
  }

  /// Removes the recents of every user on this device.
  Future<void> clearAll() async {
    try {
      final prefs = await SharedPreferences.getInstance();
      for (final key in prefs.getKeys().where((k) => k.startsWith(_prefix))) {
        await prefs.remove(key);
      }
    } on Object {
      // Nothing stored, or storage unavailable: nothing to clear.
    }
  }
}

final paletteRecents = PaletteRecents();
