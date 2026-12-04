import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:intl/intl.dart';

import '../api_client.dart';
import '../app_state.dart';
import '../theme.dart';
import '../widgets.dart';

const roleLabels = {
  'office': 'Büro',
  'pdl': 'Pflegedienstleitung',
  'teamlead': 'Teamleitung',
  'field': 'Betreuungskraft',
  'client': 'Kundin/Kunde',
};

/// Roles a user with [actorRole] may grant; mirrors the API's limits.
List<String> grantableRoles(String actorRole) => switch (actorRole) {
  'office' => const ['office', 'pdl', 'teamlead', 'field', 'client'],
  'pdl' => const ['teamlead', 'field', 'client'],
  _ => const [],
};

final _expiry = DateFormat('dd.MM.yyyy, HH:mm', 'de_DE');

/// Lists the tenant's logins and lets office and pdl users invite people,
/// block logins, change roles and hand out reset links.
class UsersCard extends StatefulWidget {
  const UsersCard({super.key, this.state});

  /// Defaults to the global app state.
  final AppState? state;

  @override
  State<UsersCard> createState() => _UsersCardState();
}

class _UsersCardState extends State<UsersCard> {
  late final AppState _app = widget.state ?? appState;
  late Future<List<UserAccount>> _users = _app.getUsers();

  String get _actorRole => _app.currentUser?.role ?? 'office';

  void _reload() => setState(() {
    _users = _app.getUsers();
  });

  Future<void> _run(Future<void> Function() action) async {
    try {
      await action();
    } on ApiError catch (error) {
      if (mounted) {
        ScaffoldMessenger.of(context)
            .showSnackBar(SnackBar(content: Text(error.message)));
      }
    }
    _reload();
  }

  Future<void> _create(List<UserAccount> users) async {
    final created = await showDialog<({UserAccount user, PasswordLink link})>(
      context: context,
      builder: (_) => _CreateUserDialog(
        app: _app,
        roles: grantableRoles(_actorRole),
        users: users,
      ),
    );
    if (created == null || !mounted) return;
    _reload();
    await showPasswordLink(context, created.link, created.user.name);
  }

  Future<void> _reset(UserAccount user) async {
    final ok = await _confirm(
      'Passwort zurücksetzen?',
      'Das bisherige Passwort von ${user.name} gilt sofort nicht mehr, und alle '
          'Sitzungen enden. Du erhältst einen Link, mit dem ${user.name} ein '
          'neues Passwort festlegt.',
      'Zurücksetzen',
    );
    if (!ok) return;
    await _run(() async {
      final link = await _app.resetUserPassword(user.id);
      if (mounted) await showPasswordLink(context, link, user.name);
    });
  }

  Future<void> _toggleBlocked(UserAccount user) async {
    if (user.active &&
        !await _confirm(
          'Zugang sperren?',
          '${user.name} wird sofort abgemeldet und kann sich nicht mehr anmelden.',
          'Sperren',
        )) {
      return;
    }
    await _run(() => _app.setUserBlocked(user.id, blocked: user.active));
  }

  Future<void> _changeRole(UserAccount user) async {
    final family = user.role == 'client'
        ? const ['client']
        : grantableRoles(_actorRole).where((r) => r != 'client').toList();
    final role = await showDialog<String>(
      context: context,
      builder: (context) => SimpleDialog(
        title: Text('Rolle von ${user.name}'),
        children: [
          for (final r in family)
            SimpleDialogOption(
              onPressed: () => Navigator.pop(context, r),
              child: Row(
                children: [
                  Icon(
                    r == user.role
                        ? Icons.radio_button_checked
                        : Icons.radio_button_unchecked,
                    size: 18,
                  ),
                  const SizedBox(width: 10),
                  Text(roleLabels[r] ?? r),
                ],
              ),
            ),
        ],
      ),
    );
    if (role == null || role == user.role) return;
    await _run(() => _app.changeUserRole(user.id, role));
  }

  Future<bool> _confirm(String title, String text, String action) async =>
      await showDialog<bool>(
        context: context,
        builder: (context) => AlertDialog(
          title: Text(title),
          content: Text(text),
          actions: [
            TextButton(
              onPressed: () => Navigator.pop(context, false),
              child: const Text('Abbrechen'),
            ),
            FilledButton(
              onPressed: () => Navigator.pop(context, true),
              child: Text(action),
            ),
          ],
        ),
      ) ??
      false;

  @override
  Widget build(BuildContext context) {
    return FutureBuilder<List<UserAccount>>(
      future: _users,
      builder: (context, snapshot) {
        final users = snapshot.data ?? const <UserAccount>[];
        return SectionCard(
          title: 'Benutzer & Zugänge',
          subtitle: 'Wer sich anmelden darf und mit welcher Rolle',
          action: TextButton.icon(
            onPressed: snapshot.hasData ? () => _create(users) : null,
            icon: const Icon(Icons.person_add_alt, size: 16),
            label: const Text('Zugang anlegen'),
          ),
          child: switch (snapshot) {
            _ when snapshot.hasError => Text(
              '${snapshot.error}',
              style: const TextStyle(color: NahbarColors.rose),
            ),
            _ when !snapshot.hasData => const LinearProgressIndicator(),
            _ => Column(
              children: [
                for (final user in users)
                  _UserRow(
                    user: user,
                    onReset: () => _reset(user),
                    onToggleBlocked: () => _toggleBlocked(user),
                    onChangeRole: () => _changeRole(user),
                  ),
              ],
            ),
          },
        );
      },
    );
  }
}

class _UserRow extends StatelessWidget {
  const _UserRow({
    required this.user,
    required this.onReset,
    required this.onToggleBlocked,
    required this.onChangeRole,
  });

  final UserAccount user;
  final VoidCallback onReset, onToggleBlocked, onChangeRole;

  String get _status => switch (user) {
    UserAccount(active: false) => 'Gesperrt',
    UserAccount(linkExpiresAt: final at?) =>
      'Link offen bis ${_expiry.format(at)}',
    UserAccount(hasPassword: false) => 'Kein Passwort',
    _ => 'Aktiv',
  };

  @override
  Widget build(BuildContext context) {
    return Container(
      padding: const EdgeInsets.symmetric(vertical: 10),
      decoration: const BoxDecoration(
        border: Border(bottom: BorderSide(color: NahbarColors.border)),
      ),
      child: Row(
        children: [
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  user.name,
                  style: const TextStyle(fontWeight: FontWeight.w600),
                ),
                Text(
                  user.email,
                  overflow: TextOverflow.ellipsis,
                  style: AppText.small,
                ),
                Text(
                  '${roleLabels[user.role] ?? user.role} · $_status',
                  style: AppText.small,
                ),
              ],
            ),
          ),
          if (user.manageable)
            PopupMenuButton<VoidCallback>(
              tooltip: 'Aktionen für ${user.name}',
              onSelected: (action) => action(),
              itemBuilder: (_) => [
                PopupMenuItem(
                  value: onChangeRole,
                  child: const Text('Rolle ändern'),
                ),
                if (user.active)
                  PopupMenuItem(
                    value: onReset,
                    child: Text(
                      user.hasPassword
                          ? 'Passwort zurücksetzen'
                          : 'Neuen Einladungslink erzeugen',
                    ),
                  ),
                PopupMenuItem(
                  value: onToggleBlocked,
                  child: Text(user.active ? 'Sperren' : 'Entsperren'),
                ),
              ],
            ),
        ],
      ),
    );
  }
}

class _CreateUserDialog extends StatefulWidget {
  const _CreateUserDialog({
    required this.app,
    required this.roles,
    required this.users,
  });

  final AppState app;
  final List<String> roles;
  final List<UserAccount> users;

  @override
  State<_CreateUserDialog> createState() => _CreateUserDialogState();
}

class _CreateUserDialogState extends State<_CreateUserDialog> {
  final _email = TextEditingController();
  late String _role = widget.roles.contains('field')
      ? 'field'
      : widget.roles.first;
  String? _personId;
  ApiError? _error;
  bool _saving = false;

  bool get _isClient => _role == 'client';

  /// People of the chosen kind who have no login yet.
  List<({String id, String name})> get _people {
    final linked = {
      for (final u in widget.users) ...[?u.employeeId, ?u.clientId],
    };
    final people = _isClient
        ? [for (final c in widget.app.clients) (id: c.id, name: c.name)]
        : [for (final e in widget.app.employees) (id: e.id, name: e.name)];
    return people.where((p) => !linked.contains(p.id)).toList()
      ..sort((a, b) => a.name.compareTo(b.name));
  }

  @override
  void dispose() {
    _email.dispose();
    super.dispose();
  }

  Future<void> _save() async {
    setState(() {
      _saving = true;
      _error = null;
    });
    try {
      final created = await widget.app.createUser(
        email: _email.text.trim(),
        role: _role,
        employeeId: _isClient ? null : _personId,
        clientId: _isClient ? _personId : null,
      );
      if (mounted) Navigator.pop(context, created);
    } on ApiError catch (error) {
      setState(() {
        _error = error;
        _saving = false;
      });
    }
  }

  @override
  Widget build(BuildContext context) {
    final people = _people;
    final personField = _isClient ? 'clientId' : 'employeeId';
    return AlertDialog(
      title: const Text('Zugang anlegen'),
      content: SizedBox(
        width: 420,
        child: SingleChildScrollView(
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              DropdownButtonFormField<String>(
                initialValue: _role,
                isExpanded: true,
                decoration: const InputDecoration(labelText: 'Rolle'),
                items: [
                  for (final r in widget.roles)
                    DropdownMenuItem(value: r, child: Text(roleLabels[r]!)),
                ],
                onChanged: (r) => setState(() {
                  if ((r == 'client') != _isClient) _personId = null;
                  _role = r!;
                }),
              ),
              const SizedBox(height: 12),
              DropdownButtonFormField<String>(
                key: ValueKey(personField),
                initialValue: _personId,
                isExpanded: true,
                decoration: InputDecoration(
                  labelText: _isClient
                      ? 'Kundin/Kunde'
                      : 'Mitarbeiterin/Mitarbeiter',
                  errorText: _error?.fieldMessage(personField),
                  helperText: people.isEmpty
                      ? 'Alle haben bereits einen Zugang.'
                      : null,
                ),
                items: [
                  for (final p in people)
                    DropdownMenuItem(value: p.id, child: Text(p.name)),
                ],
                onChanged: (id) => setState(() => _personId = id),
              ),
              const SizedBox(height: 12),
              TextField(
                controller: _email,
                keyboardType: TextInputType.emailAddress,
                autocorrect: false,
                decoration: InputDecoration(
                  labelText: 'E-Mail-Adresse für die Anmeldung',
                  errorText: _error?.fieldMessage('email'),
                ),
              ),
              if (_error != null && _error!.fields.isEmpty) ...[
                const SizedBox(height: 12),
                Text(
                  _error!.message,
                  style: const TextStyle(color: NahbarColors.rose),
                ),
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
          onPressed: _saving || _personId == null ? null : _save,
          child: const Text('Anlegen und Link erzeugen'),
        ),
      ],
    );
  }
}

/// Shows a password link once, with a copy button. The API cannot show the
/// link again, so the dialog says so.
Future<void> showPasswordLink(
  BuildContext context,
  PasswordLink link,
  String name, {
  Uri? appBase,
}) {
  final url = link.url(appBase ?? Uri.base).toString();
  final invite = link.purpose == 'invite';
  return showDialog<void>(
    context: context,
    barrierDismissible: false,
    builder: (context) => AlertDialog(
      title: Text(invite ? 'Einladungslink' : 'Link zum Zurücksetzen'),
      content: SizedBox(
        width: 460,
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(
              'Gib diesen Link persönlich an $name weiter. Damit legt $name '
              'ein eigenes Passwort fest. Der Link gilt einmal, bis '
              '${_expiry.format(link.expiresAt)}, und wird nur jetzt angezeigt.',
            ),
            const SizedBox(height: 12),
            Container(
              padding: const EdgeInsets.all(10),
              decoration: BoxDecoration(
                color: const Color(0xFFFBFAF7),
                borderRadius: BorderRadius.circular(10),
                border: Border.all(color: NahbarColors.border),
              ),
              child: SelectableText(url, key: const Key('password-link')),
            ),
          ],
        ),
      ),
      actions: [
        TextButton.icon(
          onPressed: () => Clipboard.setData(ClipboardData(text: url)),
          icon: const Icon(Icons.copy, size: 15),
          label: const Text('Link kopieren'),
        ),
        FilledButton(
          onPressed: () => Navigator.pop(context),
          child: const Text('Fertig'),
        ),
      ],
    ),
  );
}
