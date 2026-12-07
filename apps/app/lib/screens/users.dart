import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:intl/intl.dart';

import '../roles_model.dart';
import '../api_client.dart';
import '../app_state.dart';
import '../theme.dart';
import '../widgets.dart';
import 'form_dialog.dart';
import 'roles.dart' show beyondOwnRights;

const roleLabels = {
  'office': 'Admin',
  'buero': 'Admin',
  'pdl': 'Pflegedienstleitung',
  'teamlead': 'Teamleitung',
  'field': 'Betreuungskraft',
  'client': 'Kundin/Kunde',
};

/// German text for a refused change of a login's roles.
String userRolesErrorText(ApiError error) => switch (error) {
  ApiError(reason: 'last_office') =>
    'Mindestens ein aktiver Zugang muss die Rolle „Admin“ '
        'behalten.',
  ApiError(reason: 'role_kind') =>
    'Diese Rollen passen nicht zum Zugang: Kundenzugänge erhalten nur '
        'Kundenrollen, alle anderen nur Rollen für Personal.',
  ApiError(status: 403) => beyondOwnRights,
  _ => error.message,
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
  late final Future<RoleChoices> _choices = _app.getAssignableRoles();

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
    if (mounted) _reload();
  }

  /// The roles of [choices] the signed-in user may grant.
  RoleChoices _grantable(RoleChoices choices) =>
      whereRoles(choices, (r) => mayGrant(_app.access, r));

  Future<void> _create(List<UserAccount> users) async {
    final choices = _grantable(await _choices);
    if (!mounted) return;
    final created = await showDialog<CreatedUser>(
      context: context,
      builder: (_) =>
          _CreateUserDialog(app: _app, choices: choices, users: users),
    );
    if (created == null || !mounted) return;
    _reload();
    await _showAccessResult(
      context,
      created.user.name,
      link: created.invitation.link,
      delivery: created.invitation.delivery,
    );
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
      if (mounted) await _showAccessResult(context, user.name, link: link);
    });
  }

  Future<void> _resend(UserAccount user) async {
    final ok = await _confirm(
      'Einladung erneut senden?',
      '${user.name} erhält eine neue Einladung. Der bisherige Link wird ungültig.',
      'Erneut senden',
    );
    if (!ok) return;
    await _run(() async {
      final result = await _app.resendInvitation(user.id);
      if (mounted) {
        await _showAccessResult(
          context,
          user.name,
          link: result.link,
          delivery: result.delivery,
        );
      }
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

  Future<void> _changeRoles(UserAccount user) async {
    final choices = _grantable(await _choices);
    if (!mounted) return;
    final saved = await showDialog<bool>(
      context: context,
      builder: (_) => _UserRolesDialog(
        app: _app,
        user: user,
        choices: whereRoles(choices, (r) => r.kind == user.kind),
      ),
    );
    if (saved == true) _reload();
  }

  Future<bool> _confirm(String title, String text, String action) =>
      confirmAction(context, title: title, message: text, confirmLabel: action);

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
                    onResend: () => _resend(user),
                    onToggleBlocked: () => _toggleBlocked(user),
                    onChangeRoles: () => _changeRoles(user),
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
    required this.onResend,
    required this.onToggleBlocked,
    required this.onChangeRoles,
  });

  final UserAccount user;
  final VoidCallback onReset, onResend, onToggleBlocked, onChangeRoles;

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
                Text(_status, style: AppText.small),
                const SizedBox(height: 4),
                Wrap(
                  spacing: 4,
                  runSpacing: 4,
                  children: [
                    for (final role in user.roles)
                      StatusChip(role.name, NahbarColors.teal),
                  ],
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
                  value: onChangeRoles,
                  child: const Text('Rollen ändern'),
                ),
                if (user.active)
                  PopupMenuItem(
                    value: user.hasPassword ? onReset : onResend,
                    child: Text(
                      user.hasPassword
                          ? 'Passwort zurücksetzen'
                          : 'Einladung erneut senden',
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

/// Picks assignable roles while preserving single- and multi-role policies.
class RolePicker extends StatelessWidget {
  const RolePicker({
    super.key,
    required this.choices,
    required this.selected,
    required this.onChanged,
    this.errorText,
  });

  final RoleChoices choices;
  final List<String> selected;
  final ValueChanged<List<String>>? onChanged;
  final String? errorText;

  @override
  Widget build(BuildContext context) {
    final roles = choices.roles;
    final options = {
      for (final role in roles)
        if (choices.single || !selected.contains(role.key)) role.key: role.name,
    };
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        SearchSelect<String>(
          label: choices.single ? 'Rolle' : 'Rollen',
          value: choices.single ? selected.firstOrNull : null,
          options: options,
          clearLabel: choices.single && roles.isNotEmpty ? 'Keine Rolle' : null,
          helperText: roles.isEmpty
              ? 'Keine Rolle, die du vergeben darfst.'
              : null,
          errorText: errorText,
          onChanged: onChanged == null || options.isEmpty
              ? null
              : (key) => onChanged!(
                  key == null
                      ? []
                      : choices.single
                      ? [key]
                      : [...selected, key],
                ),
        ),
        if (!choices.single && selected.isNotEmpty) ...[
          const SizedBox(height: 6),
          Wrap(
            spacing: 6,
            runSpacing: 6,
            children: [
              for (final role in roles)
                if (selected.contains(role.key))
                  InputChip(
                    label: Text(role.name),
                    onDeleted: onChanged == null
                        ? null
                        : () => onChanged!(
                            selected.where((key) => key != role.key).toList(),
                          ),
                    deleteButtonTooltipMessage: '${role.name} entfernen',
                  ),
            ],
          ),
        ],
      ],
    );
  }
}

class _UserRolesDialog extends StatefulWidget {
  const _UserRolesDialog({
    required this.app,
    required this.user,
    required this.choices,
  });

  final AppState app;
  final UserAccount user;
  final RoleChoices choices;

  @override
  State<_UserRolesDialog> createState() => _UserRolesDialogState();
}

class _UserRolesDialogState extends State<_UserRolesDialog> {
  late var _selected = [for (final r in widget.user.roles) r.key];
  bool _saving = false;
  String? _error;

  Future<void> _save() async {
    if (_selected.isEmpty) return;
    setState(() {
      _saving = true;
      _error = null;
    });
    final error = await tryApi(
      () => widget.app.setUserRoles(widget.user.id, _selected),
    );
    if (!mounted) return;
    if (error == null) return Navigator.pop(context, true);
    setState(() {
      _saving = false;
      _error = userRolesErrorText(error);
    });
  }

  @override
  Widget build(BuildContext context) => FormDialog(
    title: 'Rollen von ${widget.user.name}',
    saveLabel: 'Speichern',
    saving: _saving,
    onSave: _save,
    error: _error,
    children: [
      RolePicker(
        choices: widget.choices,
        selected: _selected,
        onChanged: _saving ? null : (keys) => setState(() => _selected = keys),
        errorText: _selected.isEmpty ? 'Mindestens eine Rolle wählen.' : null,
      ),
    ],
  );
}

class _CreateUserDialog extends StatefulWidget {
  const _CreateUserDialog({
    required this.app,
    required this.choices,
    required this.users,
  });

  final AppState app;
  final RoleChoices choices;
  final List<UserAccount> users;

  @override
  State<_CreateUserDialog> createState() => _CreateUserDialogState();
}

class _CreateUserDialogState extends State<_CreateUserDialog> {
  final _email = TextEditingController();

  /// The kinds the signed-in user may grant a role of, staff first.
  late final _kinds = [
    for (final kind in roleKindLabels.keys)
      if (widget.choices.roles.any((r) => r.kind == kind)) kind,
  ];
  late String _kind = _kinds.firstOrNull ?? 'personal';
  late List<String> _roles = _defaultRoles();
  String? _personId;
  ApiError? _error;
  bool _saving = false;

  bool get _isClient => _kind == 'kunde';

  RoleChoices get _kindChoices =>
      whereRoles(widget.choices, (r) => r.kind == _kind);

  /// The usual role for a new login of the kind, when it may be granted.
  List<String> _defaultRoles() {
    final usual = _isClient ? 'kunde' : 'betreuungskraft';
    return [if (_kindChoices.roles.any((r) => r.key == usual)) usual];
  }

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
        roles: _roles,
        employeeId: _isClient ? null : _personId,
        clientId: _isClient ? _personId : null,
      );
      if (mounted) Navigator.pop(context, created);
    } on ApiError catch (error) {
      if (!mounted) return;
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
    final error = _error;
    return AlertDialog(
      title: const Text('Zugang anlegen'),
      insetPadding: const EdgeInsets.symmetric(horizontal: 12, vertical: 24),
      content: SizedBox(
        width: 420,
        child: SingleChildScrollView(
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              if (_kinds.length > 1) ...[
                SegmentedButton<String>(
                  showSelectedIcon: false,
                  segments: [
                    for (final kind in _kinds)
                      ButtonSegment(
                        value: kind,
                        label: Text(roleKindLabels[kind]!),
                      ),
                  ],
                  selected: {_kind},
                  onSelectionChanged: (kind) => setState(() {
                    _kind = kind.single;
                    _personId = null;
                    _roles = _defaultRoles();
                  }),
                ),
                const SizedBox(height: 12),
              ],
              SearchSelect<String>(
                label: _isClient ? 'Kundin/Kunde' : 'Mitarbeiter:in',
                key: ValueKey(personField),
                value: _personId,
                options: {for (final p in people) p.id: p.name},
                errorText: error?.fieldMessage(personField),
                helperText: people.isEmpty
                    ? 'Alle haben bereits einen Zugang.'
                    : null,
                onChanged: _saving || people.isEmpty
                    ? null
                    : (id) => setState(() => _personId = id),
              ),
              const SizedBox(height: 12),
              RolePicker(
                choices: _kindChoices,
                selected: _roles,
                onChanged: _saving
                    ? null
                    : (keys) => setState(() => _roles = keys),
                errorText: error == null || error.fields.isEmpty
                    ? null
                    : error.fieldMessage('roles') ?? error.fieldMessage('role'),
              ),
              const SizedBox(height: 12),
              TextField(
                controller: _email,
                keyboardType: TextInputType.emailAddress,
                autocorrect: false,
                decoration: InputDecoration(
                  labelText: 'E-Mail-Adresse für die Anmeldung',
                  errorText: error?.fieldMessage('email'),
                ),
              ),
              if (error != null && error.fields.isEmpty) ...[
                const SizedBox(height: 12),
                Text(
                  userRolesErrorText(error),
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
          onPressed: _saving || _personId == null || _roles.isEmpty
              ? null
              : _save,
          child: const Text('Zugang anlegen'),
        ),
      ],
    );
  }
}

Future<void> _showAccessResult(
  BuildContext context,
  String name, {
  PasswordLink? link,
  Map<DeliveryChannel, String> delivery = const {},
}) {
  final url = link?.url(Uri.base).toString();
  return showDialog<void>(
    context: context,
    barrierDismissible: link == null,
    builder: (context) => AlertDialog(
      title: Text(switch (link?.purpose) {
        'reset' => 'Link zum Zurücksetzen',
        'invite' => 'Einladungslink',
        _ => 'Einladung für $name',
      }),
      scrollable: true,
      insetPadding: const EdgeInsets.symmetric(horizontal: 12, vertical: 24),
      content: SizedBox(
        width: 460,
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            for (final entry in delivery.entries)
              if (_deliveryLabel(entry.value) case final status?)
                Text(
                  '${entry.key == DeliveryChannel.email ? 'E-Mail' : 'SMS'} · $status',
                ),
            if (link != null && url != null) ...[
              if (delivery.isNotEmpty) const SizedBox(height: 12),
              Text(
                'Gib diesen Link persönlich an $name weiter. Damit legt $name '
                'ein eigenes Passwort fest. Der Link gilt einmal, bis '
                '${_expiry.format(link.expiresAt)}, und wird nur jetzt angezeigt.',
              ),
              const SizedBox(height: 12),
              Container(
                padding: const EdgeInsets.all(10),
                decoration: BoxDecoration(
                  color: NahbarColors.paper,
                  borderRadius: BorderRadius.circular(10),
                  border: Border.all(color: NahbarColors.border),
                ),
                child: SelectableText(url, key: const Key('password-link')),
              ),
            ],
          ],
        ),
      ),
      actions: [
        if (url != null)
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

String? _deliveryLabel(String status) => switch (status) {
  'sent' => 'Gesendet',
  'failed' => 'Fehlgeschlagen',
  'missing' => 'Nicht hinterlegt',
  _ => null,
};
