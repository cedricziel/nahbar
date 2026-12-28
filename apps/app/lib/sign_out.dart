import 'package:material_ui/material_ui.dart';
import 'package:go_router/go_router.dart';

import 'app_state.dart';
import 'palette/palette_recents.dart';
import 'widgets.dart';

/// Signs out and returns to the login screen. Captures that have not reached
/// the server are deleted with the sign-out, so the user confirms that first.
Future<void> signOutAndLeave(BuildContext context, {AppState? state}) async {
  final session = state ?? appState;
  final unsent = session.queue.length;
  if (unsent > 0) {
    final confirmed = await confirmAction(
      context,
      title: 'Trotzdem abmelden?',
      message: unsent == 1
          ? 'Eine Erfassung wurde noch nicht übertragen. '
                'Beim Abmelden wird sie von diesem Gerät gelöscht.'
          : '$unsent Erfassungen wurden noch nicht übertragen. '
                'Beim Abmelden werden sie von diesem Gerät gelöscht.',
      confirmLabel: 'Abmelden und löschen',
    );
    if (!confirmed) return;
  }
  await session.signOut();
  await paletteRecents.clearAll();
  if (context.mounted) context.go('/login');
}
