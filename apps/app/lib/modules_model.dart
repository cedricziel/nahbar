import 'access.dart';
import 'api_mapping.dart';

/// A module as the tenant uses it. [enabled] means not switched off; [active]
/// also needs every prerequisite active.
class ModuleState {
  const ModuleState({
    required this.key,
    required this.name,
    required this.requires,
    required this.enabled,
    required this.active,
  });

  ModuleState.fromJson(Json data)
    : key = data['key'] as String,
      name = data['name'] as String,
      requires = [for (final r in data['requires'] as List? ?? const []) '$r'],
      enabled = data['enabled'] as bool,
      active = data['active'] as bool;

  final String key;
  final String name;
  final List<String> requires;
  final bool enabled;
  final bool active;

  String get description => moduleCatalog[key]?.description ?? '';
}

/// The modules of [moduleCatalog] with [disabled] switched off, worked out as
/// the API does: a module is active when enabled and its prerequisites are.
List<ModuleState> moduleStatesFor(Set<String> disabled) {
  bool isActive(String key) =>
      !disabled.contains(key) &&
      (moduleCatalog[key]?.requires ?? const []).every(isActive);
  return [
    for (final MapEntry(:key, :value) in moduleCatalog.entries)
      ModuleState(
        key: key,
        name: value.name,
        requires: value.requires,
        enabled: !disabled.contains(key),
        active: isActive(key),
      ),
  ];
}

/// The prerequisites of [module] that are not active.
List<String> inactivePrerequisites(
  ModuleState module,
  Iterable<ModuleState> modules,
) => [
  for (final r in module.requires)
    if (!modules.any((m) => m.key == r && m.active)) r,
];

/// The active modules that require [module].
List<String> activeDependents(
  ModuleState module,
  Iterable<ModuleState> modules,
) => [
  for (final m in modules)
    if (m.active && m.requires.contains(module.key)) m.key,
];
