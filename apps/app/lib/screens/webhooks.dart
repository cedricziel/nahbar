import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:go_router/go_router.dart';

import '../api_client.dart';
import '../app_state.dart';
import '../models.dart';
import '../theme.dart';
import '../webhooks_model.dart';
import '../widgets.dart';

/// Where the webhook detail page lives.
String webhookPath(String id) => '/settings/webhooks/$id';

String _eventCount(int n) => n == 1 ? '1 Ereignistyp' : '$n Ereignistypen';

String _when(DateTime at) => '${dateDe(at)}, ${timeDe(at)}';

Future<bool> _confirm(
  BuildContext context,
  String title,
  String text,
  String action,
) async =>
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

/// Lists the tenant's webhook subscriptions. Office users create, pause and
/// open them here; everything else happens on the detail page.
class WebhooksCard extends StatefulWidget {
  const WebhooksCard({super.key, this.state});

  /// Defaults to the global app state.
  final AppState? state;

  @override
  State<WebhooksCard> createState() => _WebhooksCardState();
}

class _WebhooksCardState extends State<WebhooksCard> {
  late final AppState _app = widget.state ?? appState;
  late Future<List<WebhookSubscription>> _hooks = _app.getWebhooks();

  void _reload() => setState(() {
    _hooks = _app.getWebhooks();
  });

  Future<void> _create() async {
    final created = await showDialog<WebhookWithSecret>(
      context: context,
      builder: (_) => WebhookFormDialog(app: _app),
    );
    if (created == null || !mounted) return;
    _reload();
    await showWebhookSecret(context, created.secret, rotated: false);
  }

  Future<void> _toggle(WebhookSubscription hook, bool active) async {
    await runApiAction(
      context,
      () => _app.updateWebhook(hook.id, active: active),
    );
    if (mounted) _reload();
  }

  Future<void> _open(WebhookSubscription hook) async {
    await context.push<void>(webhookPath(hook.id));
    if (mounted) _reload();
  }

  @override
  Widget build(BuildContext context) =>
      FutureBuilder<List<WebhookSubscription>>(
        future: _hooks,
        builder: (context, snapshot) {
          final hooks = snapshot.data ?? const <WebhookSubscription>[];
          return SectionCard(
            title: 'Webhooks',
            subtitle: 'Ereignisse aus Matthias an Systeme außerhalb senden',
            action: TextButton.icon(
              onPressed: snapshot.hasData ? _create : null,
              icon: const Icon(Icons.add, size: 16),
              label: const Text('Webhook anlegen'),
            ),
            child: switch (snapshot) {
              _ when snapshot.hasError => Text(
                '${snapshot.error}',
                style: const TextStyle(color: NahbarColors.rose),
              ),
              _ when !snapshot.hasData => const LinearProgressIndicator(),
              _ when hooks.isEmpty => const Text(
                'Noch keine Webhooks angelegt.',
                style: AppText.small,
              ),
              _ => Column(
                children: [
                  for (final hook in hooks)
                    _WebhookRow(
                      hook: hook,
                      onOpen: () => _open(hook),
                      onToggle: (active) => _toggle(hook, active),
                    ),
                ],
              ),
            },
          );
        },
      );
}

class _WebhookRow extends StatelessWidget {
  const _WebhookRow({
    required this.hook,
    required this.onOpen,
    required this.onToggle,
  });

  final WebhookSubscription hook;
  final VoidCallback onOpen;
  final ValueChanged<bool> onToggle;

  @override
  Widget build(BuildContext context) => Container(
    decoration: const BoxDecoration(
      border: Border(bottom: BorderSide(color: NahbarColors.border)),
    ),
    child: Row(
      children: [
        Expanded(
          child: InkWell(
            onTap: onOpen,
            child: Padding(
              padding: const EdgeInsets.symmetric(vertical: 10),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(
                    hook.url,
                    overflow: TextOverflow.ellipsis,
                    style: const TextStyle(fontWeight: FontWeight.w600),
                  ),
                  Text(
                    '${_eventCount(hook.eventTypes.length)} · '
                    '${hook.active ? 'Aktiv' : 'Pausiert'}',
                    style: AppText.small,
                  ),
                ],
              ),
            ),
          ),
        ),
        Semantics(
          label: '${hook.url} aktiv',
          child: Switch(value: hook.active, onChanged: onToggle),
        ),
      ],
    ),
  );
}

/// Creates a subscription, or edits [existing]. Pops the [WebhookWithSecret]
/// of a create, or null for an edit, which the caller reads from the API.
class WebhookFormDialog extends StatefulWidget {
  const WebhookFormDialog({super.key, required this.app, this.existing});

  final AppState app;
  final WebhookSubscription? existing;

  @override
  State<WebhookFormDialog> createState() => _WebhookFormDialogState();
}

class _WebhookFormDialogState extends State<WebhookFormDialog> {
  late final _url = TextEditingController(text: widget.existing?.url);
  late final Set<String> _selected = {...?widget.existing?.eventTypes};
  late final Future<List<WebhookEventType>> _catalog = widget.app
      .getWebhookEventTypes();
  ApiError? _error;
  bool _saving = false;

  bool get _editing => widget.existing != null;

  @override
  void dispose() {
    _url.dispose();
    super.dispose();
  }

  Future<void> _save() async {
    setState(() {
      _saving = true;
      _error = null;
    });
    try {
      final url = _url.text.trim();
      final types = _selected.toList()..sort();
      final existing = widget.existing;
      final created = existing == null
          ? await widget.app.createWebhook(url, types)
          : await widget.app.updateWebhook(
              existing.id,
              url: url,
              eventTypes: types,
            );
      if (mounted) Navigator.pop(context, created);
    } on ApiError catch (error) {
      setState(() {
        _error = error;
        _saving = false;
      });
    }
  }

  void _toggleAll(List<WebhookEventType> types, bool on) => setState(() {
    for (final type in types) {
      on ? _selected.add(type.type) : _selected.remove(type.type);
    }
  });

  @override
  Widget build(BuildContext context) {
    final urlError = _error?.fields['url'] == null
        ? null
        : 'Erlaubt ist nur eine HTTPS-Adresse, die öffentlich erreichbar ist.';
    final typesError = _error?.fields['eventTypes'] == null
        ? null
        : 'Wähle mindestens einen Ereignistyp.';
    final canSave =
        !_saving && _url.text.trim().isNotEmpty && _selected.isNotEmpty;
    return AlertDialog(
      insetPadding: const EdgeInsets.symmetric(horizontal: 16, vertical: 24),
      contentPadding: const EdgeInsets.fromLTRB(16, 16, 16, 0),
      title: Text(_editing ? 'Webhook bearbeiten' : 'Webhook anlegen'),
      content: SizedBox(
        width: 460,
        child: SingleChildScrollView(
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              if (!_editing) ...[
                const WarningNotice(
                  'Datenschutz: Die Adresse erhält Personendaten, etwa Namen '
                  'und Einsatzdaten. Der Empfänger ist damit '
                  'Auftragsverarbeiter deines Betriebs. Schließe vorher einen '
                  'Vertrag zur Auftragsverarbeitung ab.',
                  icon: Icons.privacy_tip_outlined,
                ),
                const SizedBox(height: 14),
              ],
              TextField(
                controller: _url,
                keyboardType: TextInputType.url,
                autocorrect: false,
                onChanged: (_) => setState(() {}),
                decoration: InputDecoration(
                  labelText: 'Adresse des Empfängers',
                  hintText: 'https://example.org/webhook',
                  errorText: urlError,
                ),
              ),
              const SizedBox(height: 16),
              const Text('EREIGNISSE', style: AppText.label),
              if (typesError != null)
                Text(
                  typesError,
                  style: const TextStyle(color: NahbarColors.rose),
                ),
              FutureBuilder<List<WebhookEventType>>(
                future: _catalog,
                builder: (context, snapshot) => switch (snapshot) {
                  _ when snapshot.hasError => Text(
                    '${snapshot.error}',
                    style: const TextStyle(color: NahbarColors.rose),
                  ),
                  _ when !snapshot.hasData => const Padding(
                    padding: EdgeInsets.symmetric(vertical: 12),
                    child: LinearProgressIndicator(),
                  ),
                  _ => Column(
                    children: [
                      for (final group in groupEventTypes(snapshot.data!))
                        _EventGroup(
                          entity: group.entity,
                          types: group.types,
                          selected: _selected,
                          onChanged: (type, on) => setState(
                            () => on
                                ? _selected.add(type)
                                : _selected.remove(type),
                          ),
                          onAll: (on) => _toggleAll(group.types, on),
                        ),
                    ],
                  ),
                },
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
          onPressed: canSave ? _save : null,
          child: Text(_editing ? 'Speichern' : 'Anlegen'),
        ),
      ],
    );
  }
}

/// The event types of one entity: a header that selects all of them and one
/// checkbox with the API's description per type.
class _EventGroup extends StatelessWidget {
  const _EventGroup({
    required this.entity,
    required this.types,
    required this.selected,
    required this.onChanged,
    required this.onAll,
  });

  final String entity;
  final List<WebhookEventType> types;
  final Set<String> selected;
  final void Function(String type, bool on) onChanged;
  final ValueChanged<bool> onAll;

  @override
  Widget build(BuildContext context) {
    final count = types.where((t) => selected.contains(t.type)).length;
    return ExpansionTile(
      tilePadding: EdgeInsets.zero,
      childrenPadding: EdgeInsets.zero,
      shape: const Border(),
      collapsedShape: const Border(),
      initiallyExpanded: count > 0,
      title: Text(
        '${webhookEntityLabel(entity)} ($count/${types.length})',
        style: const TextStyle(fontWeight: FontWeight.w600),
      ),
      children: [
        CheckboxListTile(
          dense: true,
          contentPadding: EdgeInsets.zero,
          controlAffinity: ListTileControlAffinity.leading,
          value: count == types.length ? true : (count == 0 ? false : null),
          tristate: true,
          onChanged: (_) => onAll(count != types.length),
          title: Text('Alle ${webhookEntityLabel(entity)}-Ereignisse'),
        ),
        for (final type in types)
          CheckboxListTile(
            dense: true,
            contentPadding: EdgeInsets.zero,
            controlAffinity: ListTileControlAffinity.leading,
            value: selected.contains(type.type),
            onChanged: (on) => onChanged(type.type, on ?? false),
            title: Text(type.type),
            subtitle: Text(type.description),
          ),
      ],
    );
  }
}

/// Shows a secret once, with a copy button. The API cannot show it again, so
/// the dialog says so and cannot be dismissed by a tap beside it.
Future<void> showWebhookSecret(
  BuildContext context,
  String secret, {
  required bool rotated,
}) => showDialog<void>(
  context: context,
  barrierDismissible: false,
  builder: (context) => AlertDialog(
    insetPadding: const EdgeInsets.symmetric(horizontal: 16, vertical: 24),
    title: Text(rotated ? 'Neues Geheimnis' : 'Webhook angelegt'),
    content: SizedBox(
      width: 460,
      child: SingleChildScrollView(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            const Text(
              'Trage dieses Geheimnis beim Empfänger ein. Damit prüft er die '
              'Signatur der Ereignisse. Es wird nur jetzt angezeigt und lässt '
              'sich später nicht mehr abrufen, nur durch ein neues ersetzen.',
            ),
            const SizedBox(height: 12),
            Container(
              padding: const EdgeInsets.all(10),
              decoration: BoxDecoration(
                color: const Color(0xFFFBFAF7),
                borderRadius: BorderRadius.circular(10),
                border: Border.all(color: NahbarColors.border),
              ),
              child: SelectableText(secret, key: const Key('webhook-secret')),
            ),
          ],
        ),
      ),
    ),
    actions: [
      TextButton.icon(
        onPressed: () => Clipboard.setData(ClipboardData(text: secret)),
        icon: const Icon(Icons.copy, size: 15),
        label: const Text('Geheimnis kopieren'),
      ),
      FilledButton(
        onPressed: () => Navigator.pop(context),
        child: const Text('Fertig'),
      ),
    ],
  ),
);

/// One subscription: its settings, the actions on it and its delivery log.
class WebhookDetailPage extends StatefulWidget {
  const WebhookDetailPage({super.key, required this.webhookId, this.state});

  final String webhookId;

  /// Defaults to the global app state.
  final AppState? state;

  @override
  State<WebhookDetailPage> createState() => _WebhookDetailPageState();
}

class _WebhookDetailPageState extends State<WebhookDetailPage> {
  late final AppState _app = widget.state ?? appState;
  late Future<WebhookSubscription> _hook = _app.getWebhook(widget.webhookId);
  late Future<List<WebhookDelivery>> _deliveries = _app.getWebhookDeliveries(
    widget.webhookId,
  );

  void _reload() => setState(() {
    _hook = _app.getWebhook(widget.webhookId);
    _deliveries = _app.getWebhookDeliveries(widget.webhookId);
  });

  void _leave() {
    if (Navigator.canPop(context)) {
      Navigator.pop(context);
    } else {
      context.go('/settings');
    }
  }

  void _say(String text) =>
      ScaffoldMessenger.of(context).showSnackBar(SnackBar(content: Text(text)));

  Future<void> _edit(WebhookSubscription hook) async {
    final saved = await showDialog<Object>(
      context: context,
      builder: (_) => WebhookFormDialog(app: _app, existing: hook),
    );
    if (saved != null && mounted) _reload();
  }

  Future<void> _setActive(WebhookSubscription hook, bool active) async {
    await runApiAction(
      context,
      () => _app.updateWebhook(hook.id, active: active),
    );
    if (mounted) _reload();
  }

  Future<void> _test(WebhookSubscription hook) async {
    final queued = await runApiAction(
      context,
      () => _app.sendTestWebhook(hook.id),
    );
    if (!mounted) return;
    if (queued) _say('Testereignis ist in der Warteschlange.');
    _reload();
  }

  Future<void> _rotate(WebhookSubscription hook) async {
    final ok = await _confirm(
      context,
      'Geheimnis rotieren?',
      'Das bisherige Geheimnis gilt sofort nicht mehr. Der Empfänger '
          'verwirft Ereignisse, bis du ihm das neue Geheimnis gibst.',
      'Rotieren',
    );
    if (!ok || !mounted) return;
    WebhookWithSecret? rotated;
    await runApiAction(context, () async {
      rotated = await _app.rotateWebhookSecret(hook.id);
    });
    if (rotated == null || !mounted) return;
    await showWebhookSecret(context, rotated!.secret, rotated: true);
    if (mounted) _reload();
  }

  Future<void> _delete(WebhookSubscription hook) async {
    final ok = await _confirm(
      context,
      'Webhook löschen?',
      'Der Empfänger erhält keine Ereignisse mehr. Das Zustellprotokoll '
          'wird mit gelöscht.',
      'Löschen',
    );
    if (!ok || !mounted) return;
    final deleted = await runApiAction(
      context,
      () => _app.deleteWebhook(hook.id),
    );
    if (deleted && mounted) _leave();
  }

  Future<void> _retry(WebhookDelivery delivery) async {
    final queued = await runApiAction(
      context,
      () => _app.retryWebhookDelivery(widget.webhookId, delivery.id),
    );
    if (!mounted) return;
    if (queued) _say('Zustellung wird erneut versucht.');
    _reload();
  }

  @override
  Widget build(BuildContext context) => Scaffold(
    backgroundColor: NahbarColors.sand,
    body: SafeArea(
      child: Column(
        children: [
          Container(
            height: 64,
            padding: const EdgeInsets.symmetric(horizontal: 4),
            color: Colors.white,
            child: Row(
              children: [
                IconButton(
                  tooltip: 'Zurück',
                  onPressed: _leave,
                  icon: const Icon(Icons.arrow_back),
                ),
                const Expanded(
                  child: Text(
                    'Webhook',
                    style: TextStyle(fontSize: 17, fontWeight: FontWeight.w700),
                  ),
                ),
              ],
            ),
          ),
          Expanded(
            child: FutureBuilder<WebhookSubscription>(
              future: _hook,
              builder: (context, snapshot) => switch (snapshot) {
                _ when snapshot.hasError => Padding(
                  padding: const EdgeInsets.all(16),
                  child: Text(
                    '${snapshot.error}',
                    style: const TextStyle(color: NahbarColors.rose),
                  ),
                ),
                _ when !snapshot.hasData => const LinearProgressIndicator(),
                _ => ListView(
                  padding: const EdgeInsets.all(16),
                  children: [
                    _SettingsCard(
                      hook: snapshot.data!,
                      onEdit: () => _edit(snapshot.data!),
                      onActive: (on) => _setActive(snapshot.data!, on),
                      onTest: () => _test(snapshot.data!),
                      onRotate: () => _rotate(snapshot.data!),
                      onDelete: () => _delete(snapshot.data!),
                    ),
                    const SizedBox(height: 16),
                    _DeliveryLog(
                      deliveries: _deliveries,
                      onRefresh: _reload,
                      onRetry: _retry,
                    ),
                  ],
                ),
              },
            ),
          ),
        ],
      ),
    ),
  );
}

class _SettingsCard extends StatelessWidget {
  const _SettingsCard({
    required this.hook,
    required this.onEdit,
    required this.onActive,
    required this.onTest,
    required this.onRotate,
    required this.onDelete,
  });

  final WebhookSubscription hook;
  final VoidCallback onEdit, onTest, onRotate, onDelete;
  final ValueChanged<bool> onActive;

  @override
  Widget build(BuildContext context) => SectionCard(
    title: hook.url,
    subtitle: _eventCount(hook.eventTypes.length),
    child: Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (!hook.active && hook.consecutiveFailures > 0) ...[
          WarningNotice(
            'Pausiert nach ${hook.consecutiveFailures} Fehlschlägen in Folge. '
            'Schalte den Webhook wieder ein, wenn der Empfänger erreichbar ist.',
          ),
          const SizedBox(height: 12),
        ],
        Row(
          children: [
            Expanded(
              child: Text(
                hook.active ? 'Aktiv' : 'Pausiert',
                style: const TextStyle(fontWeight: FontWeight.w600),
              ),
            ),
            Switch(value: hook.active, onChanged: onActive),
          ],
        ),
        const SizedBox(height: 8),
        Wrap(
          spacing: 6,
          runSpacing: 4,
          children: [
            for (final type in hook.eventTypes)
              StatusChip(type, NahbarColors.muted),
          ],
        ),
        const SizedBox(height: 14),
        Wrap(
          spacing: 8,
          runSpacing: 8,
          children: [
            OutlinedButton.icon(
              onPressed: onEdit,
              icon: const Icon(Icons.edit_outlined, size: 16),
              label: const Text('Bearbeiten'),
            ),
            OutlinedButton.icon(
              onPressed: onTest,
              icon: const Icon(Icons.send_outlined, size: 16),
              label: const Text('Testereignis senden'),
            ),
            OutlinedButton.icon(
              onPressed: onRotate,
              icon: const Icon(Icons.autorenew, size: 16),
              label: const Text('Geheimnis rotieren'),
            ),
            OutlinedButton.icon(
              onPressed: onDelete,
              style: OutlinedButton.styleFrom(
                foregroundColor: NahbarColors.rose,
              ),
              icon: const Icon(Icons.delete_outline, size: 16),
              label: const Text('Löschen'),
            ),
          ],
        ),
      ],
    ),
  );
}

class _DeliveryLog extends StatelessWidget {
  const _DeliveryLog({
    required this.deliveries,
    required this.onRefresh,
    required this.onRetry,
  });

  final Future<List<WebhookDelivery>> deliveries;
  final VoidCallback onRefresh;
  final ValueChanged<WebhookDelivery> onRetry;

  @override
  Widget build(BuildContext context) => SectionCard(
    title: 'Zustellprotokoll',
    subtitle: 'Die letzten Zustellungen an diese Adresse',
    action: IconButton(
      tooltip: 'Protokoll aktualisieren',
      onPressed: onRefresh,
      icon: const Icon(Icons.refresh, size: 18),
    ),
    child: FutureBuilder<List<WebhookDelivery>>(
      future: deliveries,
      builder: (context, snapshot) => switch (snapshot) {
        _ when snapshot.hasError => Text(
          '${snapshot.error}',
          style: const TextStyle(color: NahbarColors.rose),
        ),
        _ when !snapshot.hasData => const LinearProgressIndicator(),
        _ when snapshot.data!.isEmpty => const Text(
          'Noch keine Zustellungen.',
          style: AppText.small,
        ),
        _ => Column(
          children: [
            for (final d in snapshot.data!)
              _DeliveryRow(delivery: d, onRetry: () => onRetry(d)),
          ],
        ),
      },
    ),
  );
}

class _DeliveryRow extends StatelessWidget {
  const _DeliveryRow({required this.delivery, required this.onRetry});

  final WebhookDelivery delivery;
  final VoidCallback onRetry;

  @override
  Widget build(BuildContext context) {
    final d = delivery;
    final facts = [
      '${d.attempts} ${d.attempts == 1 ? 'Versuch' : 'Versuche'}',
      if (d.lastStatusCode != null) 'HTTP ${d.lastStatusCode}',
      _when(d.lastAttemptAt ?? d.createdAt),
    ];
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
                Wrap(
                  spacing: 8,
                  runSpacing: 4,
                  crossAxisAlignment: WrapCrossAlignment.center,
                  children: [
                    Text(
                      d.eventType,
                      style: const TextStyle(fontWeight: FontWeight.w600),
                    ),
                    switch (d.status) {
                      'succeeded' => const StatusChip(
                        'Zugestellt',
                        NahbarColors.green,
                      ),
                      'failed' => const StatusChip(
                        'Fehlgeschlagen',
                        NahbarColors.rose,
                      ),
                      _ => const StatusChip('Ausstehend', NahbarColors.amber),
                    },
                  ],
                ),
                Text(facts.join(' · '), style: AppText.small),
                if (d.lastError.isNotEmpty)
                  Text(d.lastError, style: AppText.small),
              ],
            ),
          ),
          if (d.failed)
            TextButton(onPressed: onRetry, child: const Text('Erneut senden')),
        ],
      ),
    );
  }
}
