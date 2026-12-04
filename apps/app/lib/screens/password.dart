import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../api_client.dart';
import '../app_state.dart';
import '../theme.dart';

const _minLength = 10;

/// German explanation of a refused password change.
String passwordErrorText(ApiError error) => switch (error.status) {
  429 => 'Zu viele Versuche. Bitte warte einige Minuten.',
  400 => switch (error.message) {
    final m when m.contains('at least') =>
      'Das Passwort braucht mindestens $_minLength Zeichen.',
    final m when m.contains('exceed') =>
      'Das Passwort ist zu lang. Bitte wähle ein kürzeres.',
    final m when m.contains('too common') =>
      'Dieses Passwort ist zu verbreitet. Bitte wähle ein anderes.',
    final m when m.contains('link') =>
      'Der Link ist ungültig, abgelaufen oder wurde schon benutzt. '
          'Bitte im Büro einen neuen anfordern.',
    final m when m.contains('current password') =>
      'Das bisherige Passwort stimmt nicht.',
    _ => error.message,
  },
  _ => error.message,
};

/// Checks the new password locally before the API applies its full policy.
String? _localProblem(String password, String repeated) {
  if (password.characters.length < _minLength) {
    return 'Das Passwort braucht mindestens $_minLength Zeichen.';
  }
  if (password != repeated) return 'Die beiden Eingaben stimmen nicht überein.';
  return null;
}

/// New password plus repetition, shared by both forms.
class _NewPasswordFields extends StatelessWidget {
  const _NewPasswordFields({required this.password, required this.repeated});

  final TextEditingController password, repeated;

  @override
  Widget build(BuildContext context) => Column(
    mainAxisSize: MainAxisSize.min,
    crossAxisAlignment: CrossAxisAlignment.stretch,
    children: [
      TextField(
        controller: password,
        obscureText: true,
        autofillHints: const [AutofillHints.newPassword],
        decoration: const InputDecoration(
          labelText: 'Neues Passwort',
          helperText: 'Mindestens $_minLength Zeichen, kein gängiges Passwort',
        ),
      ),
      const SizedBox(height: 12),
      TextField(
        controller: repeated,
        obscureText: true,
        autofillHints: const [AutofillHints.newPassword],
        decoration: const InputDecoration(
          labelText: 'Neues Passwort wiederholen',
        ),
      ),
    ],
  );
}

/// Public page behind an invitation or reset link.
class SetPasswordPage extends StatefulWidget {
  const SetPasswordPage({super.key, required this.token, this.state});

  final String token;

  /// Defaults to the global app state.
  final AppState? state;

  @override
  State<SetPasswordPage> createState() => _SetPasswordPageState();
}

class _SetPasswordPageState extends State<SetPasswordPage> {
  final _password = TextEditingController();
  final _repeated = TextEditingController();
  String? _problem;
  bool _saving = false;
  bool _done = false;

  @override
  void dispose() {
    _password.dispose();
    _repeated.dispose();
    super.dispose();
  }

  Future<void> _submit() async {
    final problem = _localProblem(_password.text, _repeated.text);
    setState(() => _problem = problem);
    if (problem != null) return;
    setState(() => _saving = true);
    try {
      await (widget.state ?? appState).setPasswordWithLink(
        widget.token,
        _password.text,
      );
      setState(() => _done = true);
    } on ApiError catch (error) {
      setState(() => _problem = passwordErrorText(error));
    } finally {
      if (mounted) setState(() => _saving = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      backgroundColor: NahbarColors.sand,
      body: Center(
        child: SingleChildScrollView(
          padding: const EdgeInsets.all(16),
          child: ConstrainedBox(
            constraints: const BoxConstraints(maxWidth: 420),
            child: Card(
              child: Padding(
                padding: const EdgeInsets.all(20),
                child: Column(
                  mainAxisSize: MainAxisSize.min,
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    const Text('Passwort festlegen', style: AppText.h2),
                    const SizedBox(height: 8),
                    if (_done) ...[
                      const Text(
                        'Dein Passwort ist gespeichert. Du kannst dich jetzt '
                        'mit deiner E-Mail-Adresse anmelden.',
                      ),
                      const SizedBox(height: 16),
                      FilledButton(
                        onPressed: () => context.go('/login'),
                        child: const Text('Zur Anmeldung'),
                      ),
                    ] else if (widget.token.isEmpty)
                      const Text(
                        'Der Link ist unvollständig. Bitte öffne ihn genau so, '
                        'wie du ihn erhalten hast.',
                      )
                    else ...[
                      const Text(
                        'Lege ein eigenes Passwort für deinen Zugang fest. Der '
                        'Link funktioniert nur einmal.',
                        style: AppText.small,
                      ),
                      const SizedBox(height: 12),
                      _NewPasswordFields(
                        password: _password,
                        repeated: _repeated,
                      ),
                      if (_problem != null) ...[
                        const SizedBox(height: 12),
                        Text(
                          _problem!,
                          style: const TextStyle(color: NahbarColors.rose),
                        ),
                      ],
                      const SizedBox(height: 16),
                      FilledButton(
                        onPressed: _saving ? null : _submit,
                        child: const Text('Passwort speichern'),
                      ),
                    ],
                  ],
                ),
              ),
            ),
          ),
        ),
      ),
    );
  }
}

/// Lets the signed-in user replace their password. Other sessions end.
Future<void> showChangePassword(BuildContext context, {AppState? state}) =>
    showDialog<void>(
      context: context,
      builder: (_) => _ChangePasswordDialog(app: state ?? appState),
    );

class _ChangePasswordDialog extends StatefulWidget {
  const _ChangePasswordDialog({required this.app});

  final AppState app;

  @override
  State<_ChangePasswordDialog> createState() => _ChangePasswordDialogState();
}

class _ChangePasswordDialogState extends State<_ChangePasswordDialog> {
  final _current = TextEditingController();
  final _password = TextEditingController();
  final _repeated = TextEditingController();
  String? _problem;
  bool _saving = false;

  @override
  void dispose() {
    _current.dispose();
    _password.dispose();
    _repeated.dispose();
    super.dispose();
  }

  Future<void> _submit() async {
    final problem = _current.text.isEmpty
        ? 'Bitte gib dein bisheriges Passwort ein.'
        : _localProblem(_password.text, _repeated.text);
    setState(() => _problem = problem);
    if (problem != null) return;
    setState(() => _saving = true);
    try {
      await widget.app.changePassword(_current.text, _password.text);
      if (!mounted) return;
      final messenger = ScaffoldMessenger.maybeOf(context);
      Navigator.pop(context);
      messenger?.showSnackBar(
        const SnackBar(
          content: Text(
            'Passwort geändert. Andere Geräte sind jetzt abgemeldet.',
          ),
        ),
      );
    } on ApiError catch (error) {
      setState(() {
        _problem = passwordErrorText(error);
        _saving = false;
      });
    }
  }

  @override
  Widget build(BuildContext context) => AlertDialog(
    title: const Text('Passwort ändern'),
    content: SizedBox(
      width: 400,
      child: SingleChildScrollView(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            TextField(
              controller: _current,
              obscureText: true,
              autofillHints: const [AutofillHints.password],
              decoration: const InputDecoration(
                labelText: 'Bisheriges Passwort',
              ),
            ),
            const SizedBox(height: 12),
            _NewPasswordFields(password: _password, repeated: _repeated),
            if (_problem != null) ...[
              const SizedBox(height: 12),
              Text(_problem!, style: const TextStyle(color: NahbarColors.rose)),
            ],
          ],
        ),
      ),
    ),
    actions: [
      TextButton(
        onPressed: () => Navigator.pop(context),
        child: const Text('Abbrechen'),
      ),
      FilledButton(
        onPressed: _saving ? null : _submit,
        child: const Text('Ändern'),
      ),
    ],
  );
}
