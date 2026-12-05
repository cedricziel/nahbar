import 'package:flutter/material.dart';

import '../api_client.dart';
import '../app_state.dart';
import '../modules_model.dart';
import '../theme.dart';
import '../widgets.dart';

/// The tenant's modules with a switch each. A switch is disabled while a
/// prerequisite is off or an active module still needs it.
class ModulesCard extends StatefulWidget {
  const ModulesCard({super.key, this.state});

  /// Defaults to the global app state.
  final AppState? state;

  @override
  State<ModulesCard> createState() => _ModulesCardState();
}

class _ModulesCardState extends State<ModulesCard> {
  late final AppState _app = widget.state ?? appState;
  late Future<List<ModuleState>> _modules = _app.getModules();
  String? _switching;

  void _reload() => setState(() {
    _modules = _app.getModules();
  });

  Future<void> _switch(
    ModuleState module,
    bool enabled,
    String Function(Iterable<String>) names,
  ) async {
    if (!enabled &&
        !await confirmAction(
          context,
          title: '${module.name} ausschalten?',
          message:
              'Die Seiten und Funktionen von ${module.name} verschwinden für '
              'alle Zugänge des Betriebs. Es werden keine Daten gelöscht: '
              'Schaltest du das Modul wieder ein, ist alles wieder da.',
          confirmLabel: 'Ausschalten',
        )) {
      return;
    }
    if (!mounted) return;
    setState(() => _switching = module.key);
    try {
      final modules = await _app.switchModule(module.key, enabled: enabled);
      if (mounted) {
        setState(() {
          _modules = Future.value(modules);
        });
      }
    } on ApiError catch (error) {
      if (!mounted) return;
      final blocking = names([
        for (final key in error.details['modules'] as List? ?? const []) '$key',
      ]);
      final text = switch (error.reason) {
        'module_in_use' =>
          '${module.name} wird noch gebraucht von: $blocking. '
              'Bitte diese Module zuerst ausschalten.',
        'module_prerequisite_inactive' =>
          '${module.name} braucht: $blocking. '
              'Bitte diese Module zuerst einschalten.',
        'core_module' => 'Der Kern ist immer eingeschaltet.',
        _ => error.message,
      };
      ScaffoldMessenger.of(context).showSnackBar(SnackBar(content: Text(text)));
      _reload();
    } finally {
      if (mounted) setState(() => _switching = null);
    }
  }

  @override
  Widget build(BuildContext context) => FutureBuilder<List<ModuleState>>(
    future: _modules,
    builder: (context, snapshot) => SectionCard(
      title: 'Module',
      subtitle:
          'Funktionen für den ganzen Betrieb ein- und ausschalten. '
          'Ausschalten löscht keine Daten.',
      child: switch (snapshot) {
        _ when snapshot.hasError => LoadError(
          title: 'Die Module konnten nicht geladen werden.',
          error: snapshot.error,
          onRetry: _reload,
        ),
        _ when !snapshot.hasData => const LinearProgressIndicator(),
        _ => _list(snapshot.data!),
      },
    ),
  );

  Widget _list(List<ModuleState> modules) {
    final byKey = {for (final m in modules) m.key: m};
    String names(Iterable<String> keys) =>
        keys.map((k) => byKey[k]?.name ?? k).join(', ');
    // SectionCard paints its own background; the tiles need a Material
    // above it for their ink.
    return Material(
      type: MaterialType.transparency,
      child: Column(
        children: [
          for (final (i, m) in modules.indexed) ...[
            if (i > 0) const Divider(height: 1, color: NahbarColors.border),
            _ModuleTile(
              module: m,
              prerequisites: names(m.requires.where((r) => r != 'kern')),
              hint: _hint(m, modules, names),
              busy: _switching != null,
              onChanged: (on) => _switch(m, on, names),
            ),
          ],
        ],
      ),
    );
  }

  /// Why the switch is locked, or why an enabled module is inactive; null
  /// when neither applies.
  static ({String text, bool locked})? _hint(
    ModuleState m,
    List<ModuleState> modules,
    String Function(Iterable<String>) names,
  ) {
    if (m.key == 'kern') return (text: 'Immer eingeschaltet', locked: true);
    final off = inactivePrerequisites(m, modules);
    final users = activeDependents(m, modules);
    if (!m.enabled && off.isNotEmpty) {
      return (text: 'Erst ${names(off)} einschalten', locked: true);
    }
    if (m.enabled && users.isNotEmpty) {
      return (
        text: 'Wird gebraucht von ${names(users)}; diese zuerst ausschalten',
        locked: true,
      );
    }
    if (m.enabled && !m.active) {
      return (
        text: 'Inaktiv, bis ${names(off)} eingeschaltet ist',
        locked: false,
      );
    }
    return null;
  }
}

class _ModuleTile extends StatelessWidget {
  const _ModuleTile({
    required this.module,
    required this.prerequisites,
    required this.hint,
    required this.busy,
    required this.onChanged,
  });

  final ModuleState module;
  final String prerequisites;
  final ({String text, bool locked})? hint;
  final bool busy;
  final ValueChanged<bool> onChanged;

  @override
  Widget build(BuildContext context) {
    return SwitchListTile(
      key: ValueKey('module-${module.key}'),
      contentPadding: EdgeInsets.zero,
      value: module.enabled,
      onChanged: busy || (hint?.locked ?? false) ? null : onChanged,
      title: Text(module.name, style: AppText.h3),
      subtitle: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(module.description, style: AppText.small),
          if (prerequisites.isNotEmpty)
            Text('Setzt voraus: $prerequisites', style: AppText.small),
          if (hint case (:final text, locked: _)?)
            Text(
              text,
              style: AppText.small.copyWith(color: NahbarColors.amber),
            ),
        ],
      ),
    );
  }
}
