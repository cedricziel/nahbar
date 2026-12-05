import 'package:nahbar/access.dart';

/// The access fields of `/me` for a login holding the system role behind
/// [legacyRole], e.g. `office` or `field`, with every module active.
Map<String, dynamic> meAccess(String legacyRole) {
  final key = legacyRoleKeys[legacyRole] ?? legacyRole;
  return {
    'kind': key == 'kunde' ? 'kunde' : 'personal',
    'roles': [
      {'key': key, 'name': systemRoleNames[key]},
    ],
    'permissions': systemRolePermissions(key),
    'modules': allModules.toList(),
  };
}
