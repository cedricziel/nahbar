import 'package:material_ui/material_ui.dart';
import 'package:go_router/go_router.dart';

import 'app_state.dart';
import 'palette/palette_recents.dart';
import 'widgets.dart';

/// Signs out and returns to the login screen. Captures and chat messages that
/// have not reached the server are deleted with the sign-out, so the user
/// confirms that first.
Future<void> signOutAndLeave(BuildContext context, {AppState? state}) async {
  final session = state ?? appState;
  final captures = session.queue.length;
  final messages = await session.unsentChatCount();
  if (!context.mounted) return;
  if (captures + messages > 0) {
    final confirmed = await confirmAction(
      context,
      title: 'Trotzdem abmelden?',
      message: [
        if (captures == 1) 'Eine Erfassung wurde noch nicht übertragen.',
        if (captures > 1) '$captures Erfassungen wurden noch nicht übertragen.',
        if (messages == 1) 'Eine Nachricht wurde noch nicht gesendet.',
        if (messages > 1) '$messages Nachrichten wurden noch nicht gesendet.',
        captures + messages == 1
            ? 'Beim Abmelden wird sie von diesem Gerät gelöscht.'
            : 'Beim Abmelden werden sie von diesem Gerät gelöscht.',
      ].join(' '),
      confirmLabel: 'Abmelden und löschen',
    );
    if (!confirmed) return;
  }
  await session.signOut();
  await paletteRecents.clearAll();
  if (context.mounted) context.go('/login');
}
