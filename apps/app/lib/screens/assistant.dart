import 'dart:convert';

import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

import '../access.dart';
import '../api_client.dart';
import '../api_mapping.dart';
import '../app_state.dart';
import '../models.dart';
import '../theme.dart';
import '../widgets.dart';
import 'connected_apps.dart';

class AssistantPage extends StatefulWidget {
  const AssistantPage({super.key});

  @override
  State<AssistantPage> createState() => _AssistantPageState();
}

class _AssistantPageState extends State<AssistantPage> {
  final _input = TextEditingController();
  final _scroll = ScrollController();
  final List<ChatMessage> _messages = [];
  bool _sending = false;
  final _confirming = <String>{};
  AssistantCapabilities? _capabilities;
  Object? _capabilitiesError;

  @override
  void initState() {
    super.initState();
    _startConversation();
    if (appState.connected) _loadCapabilities();
  }

  void _retryCapabilities() {
    setState(() => _capabilitiesError = null);
    _loadCapabilities();
  }

  Future<void> _loadCapabilities() async {
    try {
      final capabilities = await appState.assistantCapabilities();
      if (mounted) setState(() => _capabilities = capabilities);
    } on ApiError catch (error) {
      if (mounted) setState(() => _capabilitiesError = error);
    }
  }

  void _startConversation() {
    _messages
      ..clear()
      ..addAll([
        ChatMessage.assistant(
          'Guten Morgen, ${appState.userName.split(' ').first}. Ich arbeite mit deinen Rechten und kann Kunden, Einsätze, Budgets, Urlaub, Rechnungen und Fahrtkosten prüfen. Was möchtest du wissen?',
        ),
        if (!appState.connected) ...[
          ChatMessage.user('Zeige mir die Budget-Warnungen.'),
          _run('Zeige mir die Budget-Warnungen.'),
          ChatMessage.user('Welche Einsätze sind heute geplant?'),
          _run('Welche Einsätze sind heute geplant?'),
        ],
      ]);
    _confirming.clear();
  }

  @override
  void dispose() {
    _input.dispose();
    _scroll.dispose();
    super.dispose();
  }

  Future<void> _send([String? prompt]) async {
    final text = (prompt ?? _input.text).trim();
    if (text.isEmpty || _sending) return;
    final live = appState.connected;
    final history = [
      for (final message in _messages)
        {
          'role': message.isUser ? 'user' : 'assistant',
          'content': message.text,
        },
    ];
    final userMessage = ChatMessage.user(text);
    setState(() {
      _messages.add(userMessage);
      _input.clear();
      _sending = live;
    });
    if (live) {
      final sent = await runApiAction(context, () async {
        final response = await appState.assistantChat(text, history);
        if (!mounted) return;
        setState(
          () => _messages.add(
            ChatMessage.assistant(
              response['reply'] as String,
              calls: jsonRows(response['toolCalls'])
                  .map(_toolCallFromJson)
                  .toList(),
              pending: jsonRows(response['pendingActions'])
                  .map(PendingAction.fromJson)
                  .toList(),
            ),
          ),
        );
      });
      if (!mounted) return;
      setState(() {
        _sending = false;
        if (!sent) {
          _messages.remove(userMessage);
          if (_input.text.isEmpty) _input.text = text;
        }
      });
    } else {
      final answer = _run(text);
      setState(() => _messages.add(answer));
    }
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (_scroll.hasClients) {
        _scroll.animateTo(
          _scroll.position.maxScrollExtent,
          duration: const Duration(milliseconds: 250),
          curve: Curves.easeOut,
        );
      }
    });
  }

  AssistantToolCall _toolCallFromJson(Json call) => AssistantToolCall(
    call['name'] as String,
    const JsonEncoder.withIndent('  ').convert(call['result']),
    error: call['error'] as String?,
  );

  Future<void> _confirm(ChatMessage message, PendingAction action) async {
    if (_confirming.contains(action.id)) return;
    setState(() => _confirming.add(action.id));
    var done = false;
    await runApiAction(context, () async {
      final response = await appState.assistantConfirm(action.id);
      done = true;
      if (!mounted) return;
      setState(() {
        message.pending.remove(action);
        _messages.add(
          ChatMessage.assistant(
            response['reply'] as String,
            call: _toolCallFromJson(Json.from(response['toolCall'] as Map)),
          ),
        );
      });
    });
    if (!mounted) return;
    setState(() {
      _confirming.remove(action.id);
      // A failed request leaves the card in place so the user can retry or dismiss it.
      if (!done && action.expired) message.pending.remove(action);
    });
  }

  ChatMessage _run(String text) {
    final reply = AssistantEngine().handle(text);
    return ChatMessage.assistant(reply.text, call: reply.call);
  }

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.all(24),
      child: LayoutBuilder(
        builder: (context, constraints) {
          final wide = constraints.maxWidth > 1050;
          final chat = Container(
            decoration: BoxDecoration(
              color: Colors.white,
              borderRadius: BorderRadius.circular(18),
              border: Border.all(color: NahbarColors.border),
            ),
            child: Column(
              children: [
                _ChatHeader(
                  capabilities: _capabilities,
                  onReset: _sending ? null : () => setState(_startConversation),
                ),
                const Divider(height: 1),
                Expanded(
                  child: ListView.builder(
                    controller: _scroll,
                    padding: const EdgeInsets.all(20),
                    itemCount: _messages.length + 1,
                    itemBuilder: (context, i) => i == 0
                        ? AssistantStatusNotice(
                            capabilities: _capabilities,
                            error: _capabilitiesError,
                            onRetry: _retryCapabilities,
                          )
                        : _MessageBubble(
                            message: _messages[i - 1],
                            busy: _confirming,
                            onConfirm: _confirm,
                            onDismiss: (message, action) =>
                                setState(() => message.pending.remove(action)),
                          ),
                  ),
                ),
                if (_sending) const SoftProgress.loading(),
                _Suggestions(onPick: _send),
                _Composer(controller: _input, onSend: _sending ? null : _send),
              ],
            ),
          );
          final aside = _AssistantAside(capabilities: _capabilities);
          if (!wide) {
            return Column(
              children: [
                Expanded(child: chat),
                const SizedBox(height: 16),
                OutlinedButton.icon(
                  onPressed: () => showDialog<void>(
                    context: context,
                    builder: (context) => Dialog(
                      child: SizedBox(
                        width: MediaQuery.sizeOf(context).width > 480
                            ? 440
                            : MediaQuery.sizeOf(context).width - 48,
                        height: 520,
                        child: Padding(
                          padding: const EdgeInsets.all(16),
                          child: aside,
                        ),
                      ),
                    ),
                  ),
                  icon: const Icon(Icons.settings_outlined),
                  label: const Text('Tools und MCP-Zugang'),
                ),
              ],
            );
          }
          return Row(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Expanded(flex: 3, child: chat),
              const SizedBox(width: 16),
              SizedBox(width: 340, child: aside),
            ],
          );
        },
      ),
    );
  }
}

class _ChatHeader extends StatelessWidget {
  const _ChatHeader({required this.capabilities, required this.onReset});
  final AssistantCapabilities? capabilities;
  final VoidCallback? onReset;

  @override
  Widget build(BuildContext context) {
    final allowed = capabilities?.tools.length ?? allowedTools().length;
    final status = !appState.connected
        ? 'Demo'
        : switch (capabilities?.llm) {
            true => 'Live · KI',
            false => 'Live · Stichwörter',
            null => 'Live',
          };
    return Padding(
      padding: const EdgeInsets.all(18),
      child: Row(
        children: [
          Container(
            width: 44,
            height: 44,
            decoration: BoxDecoration(
              gradient: const LinearGradient(
                colors: [NahbarColors.tealDark, NahbarColors.teal],
              ),
              borderRadius: BorderRadius.circular(13),
            ),
            child: const Icon(
              Icons.auto_awesome,
              color: Colors.white,
              size: 21,
            ),
          ),
          const SizedBox(width: 11),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Row(
                  children: [
                    const Flexible(
                      child: Text(
                        'Nahbar Assistent',
                        overflow: TextOverflow.ellipsis,
                        style: TextStyle(
                          fontSize: 16,
                          fontWeight: FontWeight.w700,
                        ),
                      ),
                    ),
                    if (MediaQuery.sizeOf(context).width > 500) ...[
                      const SizedBox(width: 8),
                      StatusChip(status, NahbarColors.teal),
                    ],
                  ],
                ),
                Text(
                  '${appState.role} · $allowed von ${assistantTools.length} Tools freigegeben',
                  style: AppText.small,
                ),
              ],
            ),
          ),
          IconButton(
            tooltip: 'Neue Unterhaltung',
            onPressed: onReset,
            icon: const Icon(
              Icons.refresh,
              size: 18,
              color: NahbarColors.muted,
            ),
          ),
        ],
      ),
    );
  }
}

/// Says up front when no language model is configured, so keyword-only
/// answers do not look like a broken assistant, and when the status failed.
class AssistantStatusNotice extends StatelessWidget {
  const AssistantStatusNotice({
    super.key,
    this.capabilities,
    this.error,
    this.onRetry,
  });
  final AssistantCapabilities? capabilities;
  final Object? error;
  final VoidCallback? onRetry;

  @override
  Widget build(BuildContext context) {
    final String text;
    if (error != null) {
      text = 'Der Status des Assistenten konnte nicht geladen werden.';
    } else if (capabilities?.llm == false) {
      text = 'Kein Sprachmodell eingerichtet. Der Assistent erkennt feste Stichwörter wie Budget, Urlaub, Rechnungen, Einsätze, Fahrtkosten oder Auslastung.';
    } else {
      return const SizedBox.shrink();
    }
    return Container(
      margin: const EdgeInsets.only(bottom: 16),
      padding: const EdgeInsets.all(12),
      decoration: BoxDecoration(
        color: NahbarColors.tealSoft,
        borderRadius: BorderRadius.circular(12),
      ),
      child: Wrap(
        crossAxisAlignment: WrapCrossAlignment.center,
        spacing: 8,
        children: [
          Text(text, style: AppText.small),
          if (error != null && onRetry != null)
            TextButton(
              onPressed: onRetry,
              child: const Text('Erneut versuchen'),
            ),
        ],
      ),
    );
  }
}

class _MessageBubble extends StatelessWidget {
  const _MessageBubble({
    required this.message,
    required this.busy,
    required this.onConfirm,
    required this.onDismiss,
  });
  final ChatMessage message;
  final Set<String> busy;
  final void Function(ChatMessage, PendingAction) onConfirm;
  final void Function(ChatMessage, PendingAction) onDismiss;

  @override
  Widget build(BuildContext context) {
    final isUser = message.isUser;
    return Align(
      alignment: isUser ? Alignment.centerRight : Alignment.centerLeft,
      child: Container(
        constraints: const BoxConstraints(maxWidth: 720),
        margin: const EdgeInsets.only(bottom: 12),
        child: Column(
          crossAxisAlignment: isUser
              ? CrossAxisAlignment.end
              : CrossAxisAlignment.start,
          children: [
            if (!isUser)
              Padding(
                padding: const EdgeInsets.only(bottom: 5),
                child: Row(
                  mainAxisSize: MainAxisSize.min,
                  children: [
                    const Icon(
                      Icons.auto_awesome,
                      size: 13,
                      color: NahbarColors.teal,
                    ),
                    const SizedBox(width: 5),
                    Text(
                      'Assistent',
                      style: TextStyle(
                        fontSize: 10.5,
                        fontWeight: FontWeight.w700,
                        color: NahbarColors.teal,
                      ),
                    ),
                  ],
                ),
              ),
            Container(
              padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 11),
              decoration: BoxDecoration(
                color: isUser ? NahbarColors.teal : const Color(0xFFF4F2EC),
                borderRadius: BorderRadius.only(
                  topLeft: const Radius.circular(14),
                  topRight: const Radius.circular(14),
                  bottomLeft: Radius.circular(isUser ? 14 : 4),
                  bottomRight: Radius.circular(isUser ? 4 : 14),
                ),
              ),
              child: Text(
                message.text,
                style: TextStyle(
                  fontSize: 13,
                  height: 1.5,
                  color: isUser ? Colors.white : NahbarColors.ink,
                ),
              ),
            ),
            for (final call in message.calls) ...[
              const SizedBox(height: 7),
              _ToolCallCard(call: call),
            ],
            for (final action in message.pending) ...[
              const SizedBox(height: 7),
              PendingActionCard(
                action: action,
                busy: busy.contains(action.id),
                onConfirm: () => onConfirm(message, action),
                onDismiss: () => onDismiss(message, action),
              ),
            ],
          ],
        ),
      ),
    );
  }
}

/// A write the assistant's model asked for. Nothing has run; the user decides.
class PendingActionCard extends StatelessWidget {
  const PendingActionCard({
    super.key,
    required this.action,
    required this.onConfirm,
    required this.onDismiss,
    this.busy = false,
  });
  final PendingAction action;
  final bool busy;
  final VoidCallback onConfirm;
  final VoidCallback onDismiss;

  @override
  Widget build(BuildContext context) {
    const color = NahbarColors.amber;
    final expired = action.expired;
    return Container(
      constraints: const BoxConstraints(maxWidth: 560),
      padding: const EdgeInsets.all(12),
      decoration: BoxDecoration(
        color: color.withValues(alpha: 0.06),
        borderRadius: BorderRadius.circular(12),
        border: Border.all(color: color.withValues(alpha: 0.18)),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Wrap(
            spacing: 8,
            runSpacing: 4,
            crossAxisAlignment: WrapCrossAlignment.center,
            children: [
              Text(
                action.label,
                style: const TextStyle(
                  fontSize: 12.5,
                  fontWeight: FontWeight.w700,
                  color: color,
                ),
              ),
              StatusChip(
                expired ? 'abgelaufen' : 'wartet auf Bestätigung',
                color,
              ),
            ],
          ),
          const SizedBox(height: 7),
          for (final line in action.details)
            Text(
              line,
              style: const TextStyle(
                fontSize: 11.5,
                color: NahbarColors.muted,
                height: 1.4,
              ),
            ),
          const SizedBox(height: 10),
          Wrap(
            spacing: 8,
            runSpacing: 6,
            children: [
              FilledButton(
                onPressed: expired || busy ? null : onConfirm,
                child: const Text('Bestätigen'),
              ),
              OutlinedButton(
                onPressed: busy ? null : onDismiss,
                child: const Text('Verwerfen'),
              ),
            ],
          ),
        ],
      ),
    );
  }
}

class _ToolCallCard extends StatelessWidget {
  const _ToolCallCard({required this.call});
  final AssistantToolCall call;

  @override
  Widget build(BuildContext context) {
    final ok = call.error == null;
    final color = ok ? NahbarColors.teal : NahbarColors.rose;
    return Container(
      constraints: const BoxConstraints(maxWidth: 560),
      padding: const EdgeInsets.all(12),
      decoration: BoxDecoration(
        color: color.withValues(alpha: 0.06),
        borderRadius: BorderRadius.circular(12),
        border: Border.all(color: color.withValues(alpha: 0.18)),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              Container(
                width: 26,
                height: 26,
                decoration: BoxDecoration(
                  color: color.withValues(alpha: 0.12),
                  borderRadius: BorderRadius.circular(7),
                ),
                child: Icon(
                  ok ? Icons.bolt : Icons.block,
                  size: 15,
                  color: color,
                ),
              ),
              const SizedBox(width: 8),
              Flexible(
                child: Text(
                  call.name,
                  overflow: TextOverflow.ellipsis,
                  style: TextStyle(
                    fontSize: 11.5,
                    fontWeight: FontWeight.w700,
                    color: color,
                  ),
                ),
              ),
              const SizedBox(width: 8),
              StatusChip(ok ? 'ausgeführt' : 'blockiert', color),
            ],
          ),
          const SizedBox(height: 7),
          Text(
            ok ? call.summary : call.error!,
            style: const TextStyle(
              fontSize: 11.5,
              color: NahbarColors.muted,
              height: 1.4,
            ),
          ),
        ],
      ),
    );
  }
}

class _Suggestions extends StatelessWidget {
  const _Suggestions({required this.onPick});
  final ValueChanged<String> onPick;

  @override
  Widget build(BuildContext context) {
    return Container(
      padding: const EdgeInsets.fromLTRB(16, 10, 16, 6),
      decoration: const BoxDecoration(
        border: Border(top: BorderSide(color: NahbarColors.border)),
      ),
      child: _chipLayout(context, [
        for (final s in [...assistantExamples(), 'Was kannst du?'])
          ActionChip(
            label: Text(s),
            onPressed: () => onPick(s),
            labelStyle: const TextStyle(
              fontSize: 10.5,
              fontWeight: FontWeight.w600,
            ),
            backgroundColor: Colors.white,
            side: const BorderSide(color: NahbarColors.border),
            shape: RoundedRectangleBorder(
              borderRadius: BorderRadius.circular(8),
            ),
          ),
      ]),
    );
  }

  /// Phones get one scrolling row so the chips leave room for the messages.
  Widget _chipLayout(BuildContext context, List<Widget> chips) {
    if (MediaQuery.sizeOf(context).width > 600) {
      return Wrap(spacing: 6, runSpacing: 6, children: chips);
    }
    return SingleChildScrollView(
      scrollDirection: Axis.horizontal,
      child: Row(spacing: 6, children: chips),
    );
  }
}

class _Composer extends StatelessWidget {
  const _Composer({required this.controller, required this.onSend});
  final TextEditingController controller;
  final VoidCallback? onSend;

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.fromLTRB(16, 6, 16, 16),
      child: Row(
        children: [
          Expanded(
            child: TextField(
              controller: controller,
              onSubmitted: (_) => onSend?.call(),
              decoration: const InputDecoration(
                hintText: 'Frage den Assistenten … z. B. „Genehmige den Urlaub von Sabine Vogt“',
                prefixIcon: Icon(Icons.chat_bubble_outline, size: 17),
              ),
            ),
          ),
          const SizedBox(width: 8),
          IconButton.filled(
            tooltip: 'Senden',
            onPressed: onSend,
            icon: const Icon(Icons.arrow_upward, size: 18),
            style: IconButton.styleFrom(
              backgroundColor: NahbarColors.teal,
              foregroundColor: Colors.white,
            ),
          ),
        ],
      ),
    );
  }
}

class _AssistantAside extends StatelessWidget {
  const _AssistantAside({required this.capabilities});
  final AssistantCapabilities? capabilities;

  @override
  Widget build(BuildContext context) {
    final allowed =
        capabilities?.tools.toSet() ?? {for (final t in allowedTools()) t.name};
    return SingleChildScrollView(
      child: Column(
        children: [
          SectionCard(
            title: 'Verfügbare Tools',
            subtitle: '${allowed.length} für ${appState.role} freigegeben',
            child: Column(
              children: [
                for (final t in assistantTools)
                  Padding(
                    padding: const EdgeInsets.symmetric(vertical: 6),
                    child: Row(
                      children: [
                        Icon(
                          allowed.contains(t.name)
                              ? Icons.check_circle
                              : Icons.lock_outline,
                          size: 15,
                          color: allowed.contains(t.name)
                              ? NahbarColors.green
                              : NahbarColors.muted,
                        ),
                        const SizedBox(width: 8),
                        Expanded(
                          child: Column(
                            crossAxisAlignment: CrossAxisAlignment.start,
                            children: [
                              Text(
                                t.name,
                                style: const TextStyle(
                                  fontSize: 11.5,
                                  fontWeight: FontWeight.w700,
                                ),
                              ),
                              Text(
                                t.description,
                                maxLines: 2,
                                overflow: TextOverflow.ellipsis,
                                style: const TextStyle(
                                  fontSize: 10,
                                  color: NahbarColors.muted,
                                  height: 1.35,
                                ),
                              ),
                            ],
                          ),
                        ),
                      ],
                    ),
                  ),
              ],
            ),
          ),
          const SizedBox(height: 14),
          SectionCard(
            title: 'MCP-Zugang',
            subtitle: 'Für Claude, ChatGPT oder eigene Assistenten',
            action: const StatusChip('OAuth', NahbarColors.violet),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                const Text('Endpunkt', style: AppText.label),
                const SizedBox(height: 5),
                const _CodeBox(_mcpEndpoint),
                const SizedBox(height: 10),
                const Text('Verbundene Apps', style: AppText.label),
                const SizedBox(height: 5),
                if (appState.connected)
                  const ConnectedApps()
                else
                  const Text('Nach der Anmeldung sichtbar.'),
                const SizedBox(height: 10),
                const Text(
                  'Authentifizierung per Schlüssel',
                  style: AppText.label,
                ),
                const SizedBox(height: 5),
                _CodeBox('Authorization: Bearer nk_…'),
                const SizedBox(height: 12),
                if (appState.can('zugaenge.verwalten', scope: Scope.alle)) ...[
                  SizedBox(
                    width: double.infinity,
                    child: FilledButton.icon(
                      onPressed: appState.connected
                          ? () => showMcpKeys(context)
                          : null,
                      icon: const Icon(Icons.key_outlined, size: 16),
                      label: const Text('API-Schlüssel verwalten'),
                    ),
                  ),
                  const SizedBox(height: 8),
                ],
                const Text(
                  'Der Schlüssel erbt die Rolle des Benutzers. Werkzeuge werden im MCP-Server nach denselben Rechten gefiltert.',
                  style: TextStyle(
                    fontSize: 10.5,
                    color: NahbarColors.muted,
                    height: 1.4,
                  ),
                ),
              ],
            ),
          ),
          const SizedBox(height: 14),
          Container(
            padding: const EdgeInsets.all(14),
            decoration: BoxDecoration(
              color: NahbarColors.tealSoft,
              borderRadius: BorderRadius.circular(14),
              border: Border.all(
                color: NahbarColors.teal.withValues(alpha: 0.18),
              ),
            ),
            child: const Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Icon(
                  Icons.verified_user_outlined,
                  size: 18,
                  color: NahbarColors.teal,
                ),
                SizedBox(width: 9),
                Expanded(
                  child: Text(
                    'Jeder Tool-Aufruf wird mit Benutzer, Rolle und Argumenten im Audit-Trail protokolliert.',
                    style: TextStyle(
                      fontSize: 11,
                      color: Color(0xFF0B4F49),
                      height: 1.45,
                    ),
                  ),
                ),
              ],
            ),
          ),
        ],
      ),
    );
  }
}

const _mcpEndpoint = 'https://nahbar.58lab.org/mcp';

void showMcpKeys(BuildContext context) {
  showDialog<void>(
    context: context,
    barrierDismissible: false,
    builder: (_) => const _McpKeysDialog(),
  );
}

String _lastUse(ApiKey key) => switch (key.lastUsedAt) {
  final at? => 'Zuletzt genutzt: ${dateDe(at)}, ${timeDe(at)}',
  null => 'Noch nie genutzt',
};

class _McpKeysDialog extends StatefulWidget {
  const _McpKeysDialog();

  @override
  State<_McpKeysDialog> createState() => _McpKeysDialogState();
}

class _McpKeysDialogState extends State<_McpKeysDialog> {
  final _name = TextEditingController();
  final _allowedIps = TextEditingController();
  late Future<List<ApiKey>> _keys = appState.getApiKeys();
  String? _newKey;
  bool _saving = false;

  @override
  void dispose() {
    _name.dispose();
    _allowedIps.dispose();
    super.dispose();
  }

  Future<void> _create() async {
    final name = _name.text.trim();
    if (name.isEmpty || _saving) return;
    setState(() => _saving = true);
    await runApiAction(context, () async {
      final key = await appState.createApiKey(
        name,
        allowedCidrs: [
          for (final entry in _allowedIps.text.split(RegExp(r'[,\s]+')))
            if (entry.isNotEmpty) entry,
        ],
      );
      if (!mounted) return;
      setState(() {
        _newKey = key;
        _keys = appState.getApiKeys();
        _name.clear();
        _allowedIps.clear();
      });
    });
    if (mounted) setState(() => _saving = false);
  }

  Future<void> _revoke(ApiKey key) async {
    final confirmed = await confirmAction(
      context,
      title: 'API-Schlüssel widerrufen?',
      message: 'Verbindungen mit „${key.name}“ verlieren den Zugriff.',
      confirmLabel: 'Widerrufen',
    );
    if (!mounted || !confirmed) return;
    setState(() => _saving = true);
    await runApiAction(context, () async {
      await appState.deleteApiKey(key.id);
      if (mounted) setState(() => _keys = appState.getApiKeys());
    });
    if (mounted) setState(() => _saving = false);
  }

  @override
  Widget build(BuildContext context) => PopScope(
    canPop: !_saving,
    child: AlertDialog(
      title: const Text('MCP-Zugang'),
      scrollable: true,
      content: ConstrainedBox(
        constraints: const BoxConstraints(maxWidth: 480),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            const _CodeBox(_mcpEndpoint),
            const SizedBox(height: 14),
            if (_newKey case final key?) ...[
              const Text(
                'Kopiere den Schlüssel jetzt. Er wird nur einmal angezeigt.',
              ),
              const SizedBox(height: 6),
              _CodeBox(key),
              TextButton.icon(
                onPressed: () => Clipboard.setData(ClipboardData(text: key)),
                icon: const Icon(Icons.copy, size: 15),
                label: const Text('Schlüssel kopieren'),
              ),
            ],
            const Text('API-Schlüssel', style: AppText.label),
            FutureBuilder<List<ApiKey>>(
              future: _keys,
              builder: (context, snapshot) {
                if (snapshot.connectionState != ConnectionState.done) {
                  return const SoftProgress.loading();
                }
                if (snapshot.hasError) {
                  return Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text('${snapshot.error}'),
                      TextButton(
                        onPressed: () =>
                            setState(() => _keys = appState.getApiKeys()),
                        child: const Text('Erneut laden'),
                      ),
                    ],
                  );
                }
                final keys = snapshot.data ?? const [];
                if (keys.isEmpty) {
                  return const Text('Keine API-Schlüssel vorhanden.');
                }
                return Column(
                  children: [
                    for (final key in keys)
                      ListTile(
                        contentPadding: EdgeInsets.zero,
                        title: Text(key.name),
                        subtitle: Text(
                          'Erstellt am ${dateDe(key.createdAt)} · ${_lastUse(key)}'
                          '${key.allowedCidrs.isEmpty ? '' : ' · nur ${key.allowedCidrs.join(', ')}'}',
                        ),
                        trailing: IconButton(
                          onPressed: _saving ? null : () => _revoke(key),
                          tooltip: 'Schlüssel widerrufen',
                          icon: const Icon(Icons.delete_outline),
                        ),
                      ),
                  ],
                );
              },
            ),
            const SizedBox(height: 12),
            TextField(
              controller: _name,
              enabled: !_saving,
              decoration: const InputDecoration(
                labelText: 'Name des neuen Schlüssels',
              ),
              onChanged: (_) => setState(() {}),
              onSubmitted: (_) => _create(),
            ),
            const SizedBox(height: 8),
            TextField(
              controller: _allowedIps,
              enabled: !_saving,
              decoration: const InputDecoration(
                labelText: 'Erlaubte IP-Adressen (optional)',
                helperText: 'Komma-getrennt, z. B. 203.0.113.0/24. Leer = jede Adresse.',
              ),
            ),
            const SizedBox(height: 8),
            FilledButton.icon(
              onPressed: _saving || _name.text.trim().isEmpty ? null : _create,
              icon: const Icon(Icons.key_outlined, size: 16),
              label: Text(
                _saving ? 'Bitte warten …' : 'API-Schlüssel erzeugen',
              ),
            ),
          ],
        ),
      ),
      actions: [
        TextButton(
          onPressed: _saving ? null : () => Navigator.pop(context),
          child: const Text('Schließen'),
        ),
      ],
    ),
  );
}

class _CodeBox extends StatelessWidget {
  const _CodeBox(this.value);
  final String value;

  @override
  Widget build(BuildContext context) {
    return Container(
      width: double.infinity,
      padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 9),
      decoration: BoxDecoration(
        color: NahbarColors.paper,
        borderRadius: BorderRadius.circular(8),
        border: Border.all(color: NahbarColors.border),
      ),
      child: SelectableText(
        value,
        style: const TextStyle(
          fontFamily: 'monospace',
          fontSize: 10.5,
          color: NahbarColors.ink,
        ),
      ),
    );
  }
}

// --- Assistant engine (demo, mirrors the backend tool registry) ---

class ChatMessage {
  ChatMessage._(
    this.isUser,
    this.text, {
    this.calls = const [],
    List<PendingAction> pending = const [],
  }) : pending = List.of(pending);
  factory ChatMessage.user(String text) => ChatMessage._(true, text);
  factory ChatMessage.assistant(
    String text, {
    AssistantToolCall? call,
    List<AssistantToolCall>? calls,
    List<PendingAction> pending = const [],
  }) => ChatMessage._(false, text, calls: calls ?? [?call], pending: pending);

  final bool isUser;
  final String text;
  final List<AssistantToolCall> calls;

  /// Writes the model proposed; removed once confirmed or dismissed.
  final List<PendingAction> pending;
}

class PendingAction {
  const PendingAction({
    required this.id,
    required this.tool,
    required this.arguments,
    required this.expiresAt,
  });
  factory PendingAction.fromJson(Json json) => PendingAction(
    id: json['id'] as String,
    tool: json['tool'] as String,
    arguments: Map<String, dynamic>.from(json['arguments'] as Map? ?? {}),
    expiresAt: DateTime.parse(json['expiresAt'] as String),
  );

  final String id;
  final String tool;
  final Map<String, dynamic> arguments;
  final DateTime expiresAt;

  bool get expired => !expiresAt.isAfter(DateTime.now());

  String get label => _actionLabels[tool] ?? tool;

  List<String> get details => [
    for (final entry in arguments.entries)
      if ('${entry.value}'.isNotEmpty)
        '${_argumentLabels[entry.key] ?? entry.key}: ${entry.value}',
  ];
}

const _actionLabels = {
  'approve_absence': 'Urlaub genehmigen',
  'reject_absence': 'Urlaubsantrag ablehnen',
  'cancel_absence': 'Abwesenheit stornieren',
  'request_absence': 'Abwesenheit beantragen',
  'approve_travel_statement': 'Fahrtkosten genehmigen',
  'reject_travel_statement': 'Fahrtkosten ablehnen',
  'submit_travel_statement': 'Fahrtkosten einreichen',
  'plan_visit': 'Einsatz planen',
  'create_client': 'Kunden anlegen',
};

const _argumentLabels = {
  'employeeName': 'Mitarbeiter:in',
  'absenceId': 'Antrag',
  'statementId': 'Abrechnung',
  'reason': 'Grund',
  'type': 'Art',
  'from': 'Von',
  'to': 'Bis',
  'startDate': 'Beginn',
  'month': 'Monat',
  'note': 'Notiz',
  'clientName': 'Kunde',
  'weekday': 'Wochentag (1 = Montag)',
  'startTime': 'Von',
  'endTime': 'Bis',
  'firstName': 'Vorname',
  'lastName': 'Nachname',
  'careLevel': 'Pflegegrad',
  'city': 'Ort',
  'payerName': 'Kostenträger',
};

class AssistantToolCall {
  AssistantToolCall(this.name, this.summary, {this.error});
  final String name;
  final String summary;
  final String? error;
}

/// A tool of the built-in assistant; it needs [permission] with [scope], as
/// the API's tool of the same name does. Tools without one are open to all.
class AssistantTool {
  const AssistantTool(
    this.name,
    this.description, [
    this.permission,
    this.scope = Scope.eigene,
    this.example,
  ]);
  final String name;
  final String description;
  final String? permission;
  final Scope scope;

  /// A phrase the router understands for this tool; help and the suggestion
  /// chips offer it only to roles that may run the tool.
  final String? example;

  bool allowed(Access access) =>
      permission == null || access.can(permission!, scope: scope);
}

const assistantTools = [
  AssistantTool(
    'dashboard_summary',
    'Kennzahlen und Auslastung',
    'uebersicht.lesen',
    Scope.team,
    'Wie ist die Auslastung?',
  ),
  AssistantTool(
    'list_clients',
    'Kunden und Budgets',
    'klienten.lesen',
    Scope.alle,
  ),
  AssistantTool(
    'budget_warnings',
    'Kunden ab 80 % Verbrauch',
    'uebersicht.lesen',
    Scope.team,
    'Zeige die Budget-Warnungen',
  ),
  AssistantTool(
    'list_today_visits',
    'Heutige Einsätze',
    'einsaetze.durchfuehren',
    Scope.eigene,
    'Welche Einsätze sind heute?',
  ),
  AssistantTool(
    'list_pending_absences',
    'Offene Urlaubsanträge',
    'abwesenheiten.freigeben',
    Scope.eigene,
    'Zeige Urlaubsanträge',
  ),
  AssistantTool(
    'approve_absence',
    'Urlaub genehmigen',
    'abwesenheiten.freigeben',
    Scope.eigene,
    'Genehmige den Urlaub von Sabine Vogt',
  ),
  AssistantTool(
    'list_open_invoices',
    'Offene Rechnungen',
    'rechnungen.lesen',
    Scope.alle,
    'Zeige offene Rechnungen',
  ),
  AssistantTool(
    'list_trips',
    'Fahrtkosten',
    'fahrten.lesen',
    Scope.team,
    'Zeige Fahrtkosten',
  ),
  AssistantTool(
    'approve_travel_statement',
    'Fahrtkosten freigeben',
    'fahrtkostenabrechnungen.freigeben',
  ),
  AssistantTool('plan_visit', 'Einsatz planen', 'dienstplan.bearbeiten'),
  AssistantTool('create_client', 'Kunde anlegen', 'klienten.bearbeiten'),
  AssistantTool('whoami', 'Eigene Rolle', null, Scope.eigene, 'Wer bin ich?'),
];

List<AssistantTool> allowedTools() =>
    assistantTools.where((t) => t.allowed(appState.access)).toList();

/// Example phrases of the tools the signed-in role may run.
List<String> assistantExamples() => [
  for (final t in allowedTools())
    if (t.example != null) t.example!,
];

/// The reply to "Was kannst du?": the role's tools and examples only.
String assistantHelpText() {
  final names = allowedTools().map((t) => t.name).join(', ');
  final examples = [for (final e in assistantExamples()) '„$e“'];
  final list = examples.length < 2
      ? examples.join()
      : '${examples.take(examples.length - 1).join(', ')} oder ${examples.last}';
  return 'Ich arbeite mit deinen Rechten als ${appState.role}. Verfügbar sind: $names. Frag z. B. $list.';
}

class AssistantReply {
  AssistantReply(this.text, this.call);
  final String text;
  final AssistantToolCall? call;
}

class AssistantEngine {
  AssistantReply handle(String message) {
    final msg = message.toLowerCase();
    final call = _route(msg, message);
    return AssistantReply(call.$1, call.$2);
  }

  (String, AssistantToolCall?) _route(String msg, String original) {
    if (msg.contains('hilfe') || msg.contains('was kannst du')) {
      return (assistantHelpText(), null);
    }

    if (msg.contains('budget')) {
      if (!_allowed('budget_warnings')) return _blocked('budget_warnings');
      final warnings =
          appState.clients
              .where((c) => c.status == 'active' && c.budgetPercent >= 80)
              .toList()
            ..sort((a, b) => b.budgetPercent.compareTo(a.budgetPercent));
      if (warnings.isEmpty) {
        return (
          'Alle Budgets sind im grünen Bereich – keine Warnungen über 80 %.',
          AssistantToolCall('budget_warnings', '0 Warnungen'),
        );
      }
      final top = warnings
          .take(4)
          .map((c) => '${c.name} (${c.budgetPercent.toStringAsFixed(0)} %)')
          .join(', ');
      return (
        '${warnings.length} Kunden liegen über 80 % Budget. Am höchsten: $top. Zusammen sind ${euro(warnings.fold<int>(0, (s, c) => s + c.usedCents))} offen bei ${euro(warnings.fold<int>(0, (s, c) => s + c.account.availableCents))} verfügbar.',
        AssistantToolCall(
          'budget_warnings',
          '${warnings.length} Warnungen, höchster Wert ${warnings.first.budgetPercent.toStringAsFixed(0)} %',
        ),
      );
    }

    if (msg.contains('urlaub') &&
        (msg.contains('genehm') || msg.contains('freig'))) {
      if (!_allowed('approve_absence')) return _blocked('approve_absence');
      var name = '';
      for (final marker in ['von ', 'für ', 'fuer ']) {
        final i = msg.indexOf(marker);
        if (i >= 0) {
          name = original.substring(i + marker.length).trim();
          break;
        }
      }
      final pending = appState.absences
          .where((a) => a.status == 'requested')
          .toList();
      Absence? target;
      for (final a in pending) {
        if (name.isEmpty ||
            a.employeeName.toLowerCase().contains(name.toLowerCase())) {
          target = a;
          break;
        }
      }
      if (target == null) {
        return (
          'Ich habe keinen passenden offenen Urlaubsantrag gefunden.',
          AssistantToolCall(
            'approve_absence',
            'kein Antrag',
            error: 'Kein offener Antrag für „$name“',
          ),
        );
      }
      appState.updateDemoAbsence(target.id, true);
      return (
        'Der Urlaub von ${target.employeeName} (${dateDe(target.start)} – ${dateDe(target.end)}, ${target.days.toStringAsFixed(0)} Tage) wurde genehmigt. Der Saldo wurde aktualisiert.',
        AssistantToolCall(
          'approve_absence',
          '${target.employeeName} genehmigt',
        ),
      );
    }

    if (msg.contains('urlaub') || msg.contains('abwesen')) {
      if (!_allowed('list_pending_absences'))
        return _blocked('list_pending_absences');
      final pending = appState.absences
          .where((a) => a.status == 'requested')
          .toList();
      if (pending.isEmpty)
        return (
          'Es liegen keine offenen Urlaubsanträge vor.',
          AssistantToolCall('list_pending_absences', '0 Anträge'),
        );
      final text = pending
          .map(
            (a) => '${a.employeeName} (${dateDe(a.start)} – ${dateDe(a.end)})',
          )
          .join(', ');
      return (
        '${pending.length} offene Anträge: $text.',
        AssistantToolCall('list_pending_absences', '${pending.length} Anträge'),
      );
    }

    if (msg.contains('rechnung') || msg.contains('mahn')) {
      if (!_allowed('list_open_invoices'))
        return _blocked('list_open_invoices');
      final open = appState.invoices
          .where((i) => i.status == 'issued')
          .toList();
      final overdue = open.where((i) => i.daysOverdue > 0).toList();
      return (
        '${open.length} Rechnungen sind offen, davon ${overdue.length} überfällig. Gesamt offen: ${euro(open.fold<int>(0, (s, i) => s + i.totalCents))}. Die älteste ist ${overdue.isEmpty ? 'nicht überfällig' : '${overdue.first.daysOverdue} Tage überfällig'}.',
        AssistantToolCall(
          'list_open_invoices',
          '${open.length} offen, ${overdue.length} überfällig',
        ),
      );
    }

    if (msg.contains('fahrt') || msg.contains('kilometer')) {
      if (!_allowed('list_trips')) return _blocked('list_trips');
      final km = appState.trips.fold<double>(0, (s, t) => s + t.km);
      final cents = appState.trips.fold<int>(0, (s, t) => s + t.amountCents);
      return (
        'Im laufenden Monat sind ${appState.trips.length} Fahrten mit ${km.toStringAsFixed(1).replaceAll('.', ',')} km erfasst. Erstattung: ${euro(cents)}.',
        AssistantToolCall(
          'list_trips',
          '${appState.trips.length} Fahrten, ${km.toStringAsFixed(1)} km',
        ),
      );
    }

    if (msg.contains('kunde') || msg.contains('klient')) {
      if (!_allowed('list_clients')) return _blocked('list_clients');
      final active = appState.clients
          .where((c) => c.status == 'active')
          .toList();
      return (
        '${active.length} aktive Kunden. Beispiele: ${active.take(4).map((c) => '${c.name} (PG ${c.careLevel})').join(', ')}.',
        AssistantToolCall('list_clients', '${active.length} aktive Kunden'),
      );
    }

    if (msg.contains('termin') ||
        msg.contains('heute') ||
        msg.contains('einsatz')) {
      if (!_allowed('list_today_visits')) return _blocked('list_today_visits');
      final visits = appState.visits;
      final running = visits.where((v) => v.status == 'in_progress').length;
      return (
        'Heute stehen ${visits.length} Einsätze an, $running davon läuft gerade. Nächster Termin: ${visits.first.start.hour}:${visits.first.start.minute.toString().padLeft(2, '0')} bei ${visits.first.clientName}.',
        AssistantToolCall(
          'list_today_visits',
          '${visits.length} Einsätze, $running laufend',
        ),
      );
    }

    if (msg.contains('auslastung') ||
        msg.contains('dashboard') ||
        msg.contains('überblick') ||
        msg.contains('ueberblick')) {
      if (!_allowed('dashboard_summary')) return _blocked('dashboard_summary');
      return (
        'Aktuell: ${appState.clients.where((c) => c.status == 'active').length} aktive Kunden, ${appState.employees.length} Mitarbeitende, ${percent(appState.averageUtilization)} Auslastung, ${appState.openInvoices} offene Rechnungen über ${euro(appState.openInvoiceCents)} und ${appState.pendingAbsences} offene Urlaubsanträge.',
        AssistantToolCall(
          'dashboard_summary',
          'Auslastung ${percent(appState.averageUtilization)}, ${appState.openInvoices} offene Rechnungen',
        ),
      );
    }

    if (!_allowed('whoami')) return _blocked('whoami');
    return (
      'Du bist ${appState.userName} (${appState.role}) im Mandanten ${appState.tenant}. Ich kann dir bei Kunden, Einsätzen, Budgets, Urlaub, Rechnungen und Fahrtkosten helfen.',
      AssistantToolCall('whoami', '${appState.userName} · ${appState.role}'),
    );
  }

  bool _allowed(String name) =>
      assistantTools.firstWhere((t) => t.name == name).allowed(appState.access);

  (String, AssistantToolCall?) _blocked(String name) {
    return (
      'Diese Aktion ist für deine Rolle nicht freigegeben. Der Assistent kann niemals mehr als du selbst.',
      AssistantToolCall(
        name,
        'blockiert',
        error: 'Tool „$name“ ist für ${appState.role} nicht freigegeben.',
      ),
    );
  }
}
