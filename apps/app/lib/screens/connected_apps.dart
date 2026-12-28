import 'package:material_ui/material_ui.dart';

import '../api_client.dart';
import '../access.dart' show Scope, systemRoleNames;
import '../app_state.dart';
import '../models.dart';
import '../buttons.dart';
import '../theme.dart';
import '../widgets.dart';
import 'users.dart' show roleLabels;

/// The MCP apps connected through OAuth. Everyone sees their own; office and
/// pdl users see the whole tenant's and may disconnect any of them.
class ConnectedApps extends StatefulWidget {
  const ConnectedApps({super.key});

  @override
  State<ConnectedApps> createState() => _ConnectedAppsState();
}

class _ConnectedAppsState extends State<ConnectedApps> {
  late Future<List<ConnectedApp>> _apps = appState.getConnectedApps();
  bool _busy = false;

  void _reload() => setState(() {
    _apps = appState.getConnectedApps();
  });

  Future<void> _disconnect(ConnectedApp app) async {
    final confirmed = await confirmAction(
      context,
      title: 'App trennen?',
      message:
          '„${app.clientName}“ verliert sofort den Zugriff auf nahbar. '
          'Der Name stammt von der App selbst und wurde nicht geprüft.',
      confirmLabel: 'Trennen',
    );
    if (!mounted || !confirmed) return;
    setState(() => _busy = true);
    await runApiAction(context, () async {
      await appState.disconnectApp(app.id);
      if (mounted) _reload();
    });
    if (mounted) setState(() => _busy = false);
  }

  String _subtitle(ConnectedApp app) {
    final used = switch (app.lastUsedAt) {
      final at? => 'Zuletzt genutzt: ${dateDe(at)}, ${timeDe(at)}',
      null => 'Noch nie genutzt',
    };
    final roles = app.userRoles.isEmpty
        ? roleLabels[app.userRole] ?? app.userRole
        : app.userRoles.map((key) => systemRoleNames[key] ?? key).join(', ');
    final owner = appState.can('zugaenge.verwalten', scope: Scope.alle)
        ? '${app.userName} ($roles) · '
        : '';
    return '$owner${app.redirectHost} · Verbunden am ${dateDe(app.connectedAt)} · $used';
  }

  @override
  Widget build(BuildContext context) => FutureBuilder<List<ConnectedApp>>(
    future: _apps,
    builder: (context, snapshot) {
      if (snapshot.connectionState != ConnectionState.done) {
        return const SoftProgress.loading();
      }
      if (snapshot.hasError) {
        return Row(
          children: [
            const Expanded(
              child: Text('Verbundene Apps konnten nicht geladen werden.'),
            ),
            AppButton.tertiary(onPressed: _reload, label: 'Erneut laden'),
          ],
        );
      }
      final apps = snapshot.data ?? const [];
      if (apps.isEmpty) {
        return Text(
          'Keine App verbunden. Trage die Adresse oben in ChatGPT oder Claude als Connector ein.',
          style: context.smallText,
        );
      }
      return Column(
        children: [
          for (final app in apps)
            ListTile(
              contentPadding: EdgeInsets.zero,
              dense: true,
              title: Text(app.clientName),
              subtitle: Text(_subtitle(app)),
              trailing: AppIconButton(
                onPressed: _busy ? null : () => _disconnect(app),
                tooltip: 'App trennen',
                icon: Icons.link_off,
                size: ButtonSize.small,
                tone: ButtonTone.destructive,
              ),
            ),
        ],
      );
    },
  );
}
