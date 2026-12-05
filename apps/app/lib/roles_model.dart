import 'access.dart';
import 'api_mapping.dart';

/// A permission of the catalog. An empty [scopes] means it is granted whole
/// and stored as its bare key; otherwise a grant reads `key:scope`.
class PermissionInfo {
  PermissionInfo.fromJson(Json data)
    : key = data['key'] as String,
      name = data['name'] as String,
      scopes = [
        for (final s in data['scopes'] as List? ?? const [])
          Scope.values.byName(s as String),
      ];

  final String key;
  final String name;
  final List<Scope> scopes;
}

/// The permissions of one module, as `GET /permissions` groups them.
class PermissionModule {
  PermissionModule.fromJson(Json data)
    : key = data['key'] as String,
      name = data['name'] as String,
      permissions = jsonRows(data['permissions'])
          .map(PermissionInfo.fromJson)
          .toList();

  final String key;
  final String name;
  final List<PermissionInfo> permissions;
}

/// What `GET /permissions` lists: the permissions per module and the names
/// of the scopes.
class PermissionCatalog {
  PermissionCatalog.fromJson(Json data)
    : modules = jsonRows(data['items']).map(PermissionModule.fromJson).toList(),
      scopeNames = {
        for (final s in jsonRows(data['scopes']))
          Scope.values.byName(s['key'] as String): s['name'] as String,
      };

  final List<PermissionModule> modules;
  final Map<Scope, String> scopeNames;

  String scopeLabel(Scope scope) => scopeNames[scope] ?? scope.name;
}

/// A system or custom role of the tenant. [permissions] holds grants as the
/// API stores them, `key` or `key:scope`.
class RoleInfo {
  const RoleInfo({
    required this.key,
    required this.name,
    required this.kind,
    required this.permissions,
    this.system = false,
    this.userCount = 0,
  });

  RoleInfo.fromJson(Json data)
    : key = data['key'] as String,
      name = data['name'] as String,
      kind = data['kind'] as String,
      system = data['system'] as bool? ?? false,
      permissions = [for (final p in data['permissions'] as List) '$p'],
      userCount = (data['userCount'] as num?)?.toInt() ?? 0;

  final String key;
  final String name;

  /// `personal` for staff logins, `kunde` for client logins.
  final String kind;
  final bool system;
  final List<String> permissions;
  final int userCount;

  Map<String, Scope> get grants => parseGrants(permissions);
}

const roleKindLabels = {'personal': 'Personal', 'kunde': 'Kundenzugang'};

/// A role as a login carries it.
class RoleRef {
  const RoleRef({required this.key, required this.name, this.system = false});

  RoleRef.fromJson(Json data)
    : key = data['key'] as String,
      name = data['name'] as String,
      system = data['system'] as bool? ?? false;

  final String key;
  final String name;
  final bool system;
}

/// Roles to pick from; with [single] a login holds exactly one.
typedef RoleChoices = ({List<RoleInfo> roles, bool single});

/// The system roles as an API without `/roles` knows them.
final systemRoles = [
  for (final MapEntry(:key, :value) in systemRoleNames.entries)
    RoleInfo(
      key: key,
      name: value,
      kind: systemRoleKind(key),
      system: true,
      permissions: systemRolePermissions(key),
    ),
];

/// The roles of [choices] that pass [keep].
RoleChoices whereRoles(RoleChoices choices, bool Function(RoleInfo) keep) =>
    (roles: choices.roles.where(keep).toList(), single: choices.single);

/// Whether [actor] may hand out [role]: it holds every permission of the
/// role with at least the same scope. The API decides finally.
bool mayGrant(Access actor, RoleInfo role) => actor.covers(role.grants);
