import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import 'app_state.dart';

/// Signs out and returns to the login screen. Captures that have not reached
/// the server are deleted with the sign-out, so the user confirms that first.
Future<void> signOutAndLeave(BuildContext context, {AppState? state}) async {
  final session = state ?? appState;
  final unsent = session.queue.length;
  if (unsent > 0) {
    final confirmed = await showDialog<bool>(
      context: context,
      builder: (dialogContext) => AlertDialog(
        title: const Text('Trotzdem abmelden?'),
        content: Text(
          unsent == 1
              ? 'Eine Erfassung wurde noch nicht übertragen. '
                    'Beim Abmelden wird sie von diesem Gerät gelöscht.'
              : '$unsent Erfassungen wurden noch nicht übertragen. '
                    'Beim Abmelden werden sie von diesem Gerät gelöscht.',
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(dialogContext, false),
            child: const Text('Abbrechen'),
          ),
          FilledButton(
            onPressed: () => Navigator.pop(dialogContext, true),
            child: const Text('Abmelden und löschen'),
          ),
        ],
      ),
    );
    if (confirmed != true) return;
  }
  await session.signOut();
  if (context.mounted) context.go('/login');
}
