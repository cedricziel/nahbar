import 'package:flutter/material.dart';

import '../access.dart';
import '../api_client.dart';
import '../app_state.dart';
import '../buttons.dart';
import '../roles_model.dart';
import '../theme.dart';
import '../widgets.dart';
import '../form_dialog.dart';

/// German text for a 403 on granting or editing roles.
const beyondOwnRights =
    'Das gibt mehr Rechte, als du selbst hast, und ist dir nicht erlaubt.';

/// German text for a refused role change.
String roleErrorText(ApiError error, {RoleInfo? role}) => switch (error) {
  ApiError(status: 403) => beyondOwnRights,
  ApiError(reason: 'role_in_use') =>
    '„${role?.name}“ ist noch Zugängen zugeordnet. '
        'Nimm die Rolle diesen Zugängen zuerst weg.',
  _ => error.message,
};

/// The tenant's system and custom roles with their permissions per module.
/// System roles are read-only and can be copied into a custom role.
class RolesCard extends StatefulWidget {
  const RolesCard({super.key, this.state});

  /// Defaults to the global app state.
  final AppState? state;

  @override
  State<RolesCard> createState() => _RolesCardState();
}

typedef _RolesData = ({PermissionCatalog catalog, List<RoleInfo> roles});

class _RolesCardState extends State<RolesCard> {
  late final AppState _app = widget.state ?? appState;
  late Future<_RolesData> _data = _load();

  Future<_RolesData> _load() async {
    final catalog = _app.getPermissions();
    // Awaited after the catalog; ignore() keeps a second failure from
    // surfacing as an uncaught error.
    final roles = _app.getRoles()..ignore();
    return (catalog: await catalog, roles: await roles);
  }

  void _reload() => setState(() {
    _data = _load();
  });

  Future<void> _edit(PermissionCatalog catalog, {RoleInfo? from}) async {
    final saved = await showDialog<bool>(
      context: context,
      barrierDismissible: false,
      builder: (_) => RoleDialog(app: _app, catalog: catalog, from: from),
    );
    if (saved == true) _reload();
  }

  Future<void> _delete(RoleInfo role) async {
    final ok = await confirmAction(
      context,
      title: '„${role.name}“ löschen?',
      message: 'Die Rolle verschwindet für den ganzen Betrieb.',
      confirmLabel: 'Löschen',
    );
    if (!ok) return;
    try {
      await _app.deleteRole(role.key);
      _reload();
    } on ApiError catch (error) {
      if (mounted) {
        showNotice(
          context,
          roleErrorText(error, role: role),
          kind: NoticeKind.error,
        );
      }
    }
  }

  @override
  Widget build(BuildContext context) => FutureBuilder<_RolesData>(
    future: _data,
    builder: (context, snapshot) => SectionCard(
      title: 'Rollen',
      subtitle:
          'Was eine Rolle sehen und tun darf. Systemrollen sind fest, '
          'eigene Rollen legst du hier an.',
      action: TextButton.icon(
        onPressed: snapshot.data == null
            ? null
            : () => _edit(snapshot.data!.catalog),
        icon: const Icon(Icons.add, size: 16),
        label: const Text('Rolle anlegen'),
      ),
      child: switch (snapshot) {
        AsyncSnapshot(error: ApiError(status: 404)) => const EmptyState(
          icon: Icons.update,
          title: 'Noch nicht verfügbar',
          message: 'Eigene Rollen gibt es, sobald der Server aktualisiert ist.',
        ),
        _ when snapshot.hasError => LoadError(
          title: 'Die Rollen konnten nicht geladen werden.',
          error: snapshot.error,
          onRetry: _reload,
        ),
        _ when !snapshot.hasData => const SoftProgress.loading(),
        _ => _list(snapshot.data!),
      },
    ),
  );

  Widget _list(_RolesData data) => Material(
    type: MaterialType.transparency,
    child: Column(
      children: [
        for (final (i, role) in data.roles.indexed) ...[
          if (i > 0) Divider(height: 1, color: context.colors.border),
          _RoleTile(
            role: role,
            catalog: data.catalog,
            onOpen: () => _edit(data.catalog, from: role),
            onDelete: () => _delete(role),
          ),
        ],
      ],
    ),
  );
}

class _RoleTile extends StatelessWidget {
  const _RoleTile({
    required this.role,
    required this.catalog,
    required this.onOpen,
    required this.onDelete,
  });

  final RoleInfo role;
  final PermissionCatalog catalog;

  /// Copies a system role or edits a custom one.
  final VoidCallback onOpen;
  final VoidCallback onDelete;

  @override
  Widget build(BuildContext context) {
    final grants = role.grants;
    final users = role.userCount == 1
        ? '1 Zugang'
        : '${role.userCount} Zugänge';
    return ExpansionTile(
      key: ValueKey('role-${role.key}'),
      tilePadding: EdgeInsets.zero,
      childrenPadding: const EdgeInsets.only(bottom: 12),
      expandedCrossAxisAlignment: CrossAxisAlignment.start,
      title: Text(role.name, style: AppText.h3),
      subtitle: Padding(
        padding: const EdgeInsets.only(top: 4),
        child: Wrap(
          spacing: 6,
          runSpacing: 4,
          crossAxisAlignment: WrapCrossAlignment.center,
          children: [
            role.system
                ? StatusChip('Systemrolle', context.colors.muted)
                : StatusChip('Eigene Rolle', context.colors.teal),
            Text(
              '${roleKindLabels[role.kind] ?? role.kind} · $users',
              style: context.smallText,
            ),
          ],
        ),
      ),
      children: [
        for (final module in catalog.modules)
          if (module.permissions.where((p) => grants.containsKey(p.key))
              case final held when held.isNotEmpty) ...[
            Padding(
              padding: const EdgeInsets.only(top: 8, bottom: 2),
              child: Text(module.name, style: context.labelText),
            ),
            for (final p in held)
              Text(
                p.scopes.isEmpty
                    ? p.name
                    : '${p.name} · ${catalog.scopeLabel(grants[p.key]!)}',
                style: context.smallText,
              ),
          ],
        const SizedBox(height: 10),
        Wrap(
          spacing: 8,
          runSpacing: 8,
          children: role.system
              ? [
                  OutlinedButton.icon(
                    onPressed: onOpen,
                    icon: const Icon(Icons.copy, size: 16),
                    label: const Text('Als eigene Rolle kopieren'),
                  ),
                ]
              : [
                  AppButton.secondary(
                    onPressed: onOpen,
                    icon: Icons.edit_outlined,
                    label: 'Bearbeiten',
                    size: ButtonSize.small,
                  ),
                  AppButton.tertiary(
                    onPressed: onDelete,
                    icon: Icons.delete_outline,
                    label: 'Löschen',
                    size: ButtonSize.small,
                    tone: ButtonTone.destructive,
                  ),
                ],
        ),
      ],
    );
  }
}

/// A role key from its name: lower case, umlauts spelled out, other
/// characters as dashes, as `^[a-z][a-z0-9_-]{1,39}$` wants it.
String roleKeyFor(String name) {
  var key = name.toLowerCase();
  for (final (from, to) in const [
    ('ä', 'ae'),
    ('ö', 'oe'),
    ('ü', 'ue'),
    ('ß', 'ss'),
  ]) {
    key = key.replaceAll(from, to);
  }
  key = key
      .replaceAll(RegExp(r'[^a-z0-9_-]+'), '-')
      .replaceAll(RegExp(r'^[^a-z]+|-+$'), '');
  return key.length > 40 ? key.substring(0, 40) : key;
}

/// Creates a custom role, copies [from] when it is a system role, or edits
/// [from] when it is a custom one. Offers only permissions the signed-in
/// user holds, each up to the user's own scope; the API checks again.
class RoleDialog extends StatefulWidget {
  const RoleDialog({
    super.key,
    required this.app,
    required this.catalog,
    this.from,
  });

  final AppState app;
  final PermissionCatalog catalog;
  final RoleInfo? from;

  @override
  State<RoleDialog> createState() => _RoleDialogState();
}

class _RoleDialogState extends State<RoleDialog> {
  late final RoleInfo? _editing = widget.from?.system == false
      ? widget.from
      : null;
  late final _name = TextEditingController(
    text: switch (widget.from) {
      null => '',
      final RoleInfo r when r.system => 'Kopie von ${r.name}',
      final RoleInfo r => r.name,
    },
  );
  late final _key = TextEditingController(
    text: _editing?.key ?? roleKeyFor(_name.text),
  );
  late bool _keyTouched = _editing != null;
  late String _kind = widget.from?.kind ?? 'personal';
  late final Map<String, Scope> _grants = {...?widget.from?.grants};
  bool _saving = false;
  ApiError? _error;

  Access get _actor => widget.app.access;

  @override
  void dispose() {
    _name.dispose();
    _key.dispose();
    super.dispose();
  }

  /// The grants in catalog order, as the API stores them.
  List<String> get _permissions => [
    for (final module in widget.catalog.modules)
      for (final p in module.permissions)
        if (_grants[p.key] case final scope?)
          p.scopes.isEmpty ? p.key : '${p.key}:${scope.name}',
  ];

  Future<void> _save() async {
    setState(() {
      _saving = true;
      _error = null;
    });
    final error = await tryApi(
      () => _editing == null
          ? widget.app.createRole(
              key: _key.text.trim(),
              name: _name.text.trim(),
              kind: _kind,
              permissions: _permissions,
            )
          : widget.app.updateRole(
              _editing.key,
              name: _name.text.trim(),
              permissions: _permissions,
            ),
    );
    if (!mounted) return;
    if (error == null) return Navigator.pop(context, true);
    setState(() {
      _saving = false;
      _error = error;
    });
  }

  String? get _keyError => switch (_error) {
    ApiError(status: 409) => 'Diesen Schlüssel gibt es schon.',
    ApiError(fields: {'key': _}) =>
      'Klein beginnen; nur a–z, 0–9, - und _; 2 bis 40 Zeichen. '
          'Namen von Systemrollen sind vergeben.',
    _ => null,
  };

  String? get _generalError => switch (_error) {
    null => null,
    ApiError(status: 409) => null,
    ApiError(fields: final f) when f.isNotEmpty =>
      f.containsKey('permissions')
          ? 'Bitte mindestens eine gültige Berechtigung wählen.'
          : null,
    final error => roleErrorText(error),
  };

  @override
  Widget build(BuildContext context) {
    final creating = _editing == null;
    return FormDialog(
      title: creating ? 'Rolle anlegen' : 'Rolle bearbeiten',
      saveLabel: creating ? 'Rolle anlegen' : 'Speichern',
      saving: _saving,
      onSave: _save,
      error: _generalError,
      children: [
        TextField(
          controller: _name,
          decoration: InputDecoration(
            labelText: 'Name',
            errorText: _error?.fieldMessage('name'),
          ),
          onChanged: (name) {
            if (!_keyTouched) _key.text = roleKeyFor(name);
          },
        ),
        if (creating) ...[
          TextField(
            controller: _key,
            decoration: InputDecoration(
              labelText: 'Schlüssel',
              helperText: 'Für Schnittstellen; später nicht änderbar',
              errorText: _keyError,
            ),
            onChanged: (_) => _keyTouched = true,
          ),
          Text('Für welche Zugänge?', style: context.labelText),
          SegmentedButton<String>(
            showSelectedIcon: false,
            segments: [
              for (final MapEntry(:key, :value) in roleKindLabels.entries)
                ButtonSegment(value: key, label: Text(value)),
            ],
            selected: {_kind},
            onSelectionChanged: (kind) => setState(() => _kind = kind.single),
          ),
          if (_error?.fieldMessage('kind') case final text?)
            Text(text, style: TextStyle(color: context.colors.rose)),
        ] else
          Text(
            'Für ${roleKindLabels[_kind] ?? _kind}',
            style: context.smallText,
          ),
        Text('Berechtigungen', style: context.labelText),
        for (final module in widget.catalog.modules) _module(module),
      ],
    );
  }

  Widget _module(PermissionModule module) {
    final count = module.permissions
        .where((p) => _grants.containsKey(p.key))
        .length;
    return Material(
      type: MaterialType.transparency,
      child: ExpansionTile(
        key: ValueKey('module-${module.key}'),
        tilePadding: EdgeInsets.zero,
        initiallyExpanded: count > 0,
        title: Text(module.name, style: AppText.h3),
        subtitle: Text(
          '$count von ${module.permissions.length} gewählt',
          style: context.smallText,
        ),
        children: [for (final p in module.permissions) _permission(p)],
      ),
    );
  }

  Widget _permission(PermissionInfo p) {
    final held = _actor.scopeOf(p.key);
    final chosen = _grants[p.key];
    final scopes = [
      for (final s in p.scopes)
        if (held != null && s.index <= held.index) s,
    ];
    return CheckboxListTile(
      key: ValueKey('permission-${p.key}'),
      contentPadding: EdgeInsets.zero,
      controlAffinity: ListTileControlAffinity.leading,
      value: chosen != null,
      onChanged: held == null
          ? null
          : (on) => setState(() {
              if (on!) {
                // The narrowest scope first; widening is a deliberate step.
                _grants[p.key] = scopes.isEmpty
                    ? Scope.alle
                    : scopes.reduce((a, b) => a.index < b.index ? a : b);
              } else {
                _grants.remove(p.key);
              }
            }),
      title: Text(p.name),
      subtitle: switch ((held, chosen)) {
        (null, _) => Text('Hast du selbst nicht', style: context.smallText),
        (_, final scope?) when p.scopes.isNotEmpty => DropdownButton<Scope>(
          key: ValueKey('scope-${p.key}'),
          value: scopes.contains(scope) ? scope : null,
          isExpanded: true,
          isDense: true,
          hint: Text(widget.catalog.scopeLabel(scope)),
          items: [
            for (final s in scopes)
              DropdownMenuItem(
                value: s,
                child: Text(widget.catalog.scopeLabel(s)),
              ),
          ],
          onChanged: (s) => setState(() => _grants[p.key] = s!),
        ),
        _ => null,
      },
    );
  }
}
