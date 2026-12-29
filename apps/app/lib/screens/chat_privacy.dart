import 'package:material_ui/material_ui.dart';

import '../api_client.dart';
import '../app_state.dart';
import '../buttons.dart';
import '../models.dart';
import '../privacy_model.dart';
import '../theme.dart';
import '../widgets.dart';

/// How long the tenant keeps chat messages. Without a period nothing is
/// deleted.
class ChatRetentionCard extends StatefulWidget {
  const ChatRetentionCard({super.key, this.state});

  /// Defaults to the global app state.
  final AppState? state;

  @override
  State<ChatRetentionCard> createState() => _ChatRetentionCardState();
}

class _ChatRetentionCardState extends State<ChatRetentionCard> {
  late final AppState _app = widget.state ?? appState;
  final _months = TextEditingController();
  String? _error, _failure;
  int? _current;
  bool _loaded = false, _saving = false, _saved = false;

  bool get _canEdit => _app.can('mandant.verwalten');

  @override
  void initState() {
    super.initState();
    _load();
  }

  @override
  void dispose() {
    _months.dispose();
    super.dispose();
  }

  Future<void> _load() async {
    try {
      final months = await _app.chatRetentionMonths();
      if (!mounted) return;
      setState(() {
        _months.text = months == null ? '' : '$months';
        _current = months;
        _loaded = true;
      });
    } on ApiError catch (error) {
      if (mounted) setState(() => _failure = error.message);
    }
  }

  Future<void> _save() async {
    final text = _months.text.trim();
    final months = int.tryParse(text);
    final valid =
        text.isEmpty || (months != null && months >= 1 && months <= 360);
    setState(() {
      _saved = false;
      _failure = null;
      _error = valid ? null : '1 bis 360 Monate, oder leer.';
    });
    if (!valid) return;
    // Setting or shortening a period deletes what is there already.
    if (months != null && (_current == null || months < _current!)) {
      final ok = await confirmAction(
        context,
        title: _current == null ? 'Frist einstellen?' : 'Frist verkürzen?',
        message:
            'Auch vorhandene Nachrichten werden gelöscht: jede Unterhaltung, '
            'deren jüngste Nachricht älter als $months '
            '${months == 1 ? 'Monat' : 'Monate'} ist. Der erste Lauf folgt '
            'innerhalb eines Tages. Das lässt sich nicht rückgängig machen.',
        confirmLabel: 'Frist speichern',
      );
      if (!ok || !mounted) return;
    }
    setState(() => _saving = true);
    try {
      await _app.setChatRetention(months);
      _current = months;
      if (mounted) setState(() => _saved = true);
    } on ApiError catch (error) {
      if (mounted) setState(() => _failure = error.message);
    } finally {
      if (mounted) setState(() => _saving = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    return SectionCard(
      title: 'Chatnachrichten',
      subtitle:
          'Ohne Frist bleiben Nachrichten unbegrenzt erhalten. Mit Frist wird '
          'eine Unterhaltung samt Antworten gelöscht, sobald ihre jüngste '
          'Nachricht älter ist.',
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          TextField(
            key: const ValueKey('chat-retention'),
            controller: _months,
            enabled: _loaded && _canEdit && !_saving,
            keyboardType: TextInputType.number,
            decoration: InputDecoration(
              labelText: 'Aufbewahrung',
              helperText: 'Leer: unbegrenzt',
              suffixText: 'Monate',
              errorText: _error,
            ),
          ),
          if (_failure != null) ...[
            const SizedBox(height: 10),
            WarningNotice(_failure!),
          ],
          if (_canEdit) ...[
            const SizedBox(height: 14),
            Row(
              children: [
                AppButton.primary(
                  onPressed: _loaded ? _save : null,
                  label: 'Speichern',
                  busy: _saving,
                ),
                if (_saved) ...[
                  const SizedBox(width: 12),
                  Flexible(
                    child: Text('Gespeichert.', style: context.smallText),
                  ),
                ],
              ],
            ),
          ],
        ],
      ),
    );
  }
}

/// Searches the messages of all rooms for data protection requests and
/// deletes hits. Every search and deletion is logged with its reason.
class ChatPrivacySearchCard extends StatefulWidget {
  const ChatPrivacySearchCard({super.key, this.state, this.initialQuery = ''});

  /// Defaults to the global app state.
  final AppState? state;

  /// The name to search for, when the user came from a person's record.
  final String initialQuery;

  @override
  State<ChatPrivacySearchCard> createState() => _ChatPrivacySearchCardState();
}

class _ChatPrivacySearchCardState extends State<ChatPrivacySearchCard> {
  late final AppState _app = widget.state ?? appState;
  late final _query = TextEditingController(text: widget.initialQuery);
  final _reason = TextEditingController();
  String? _queryError, _reasonError, _failure;

  /// The hits shown, the term that found them and the reason of that search,
  /// under which one of them is deleted.
  ({ChatPrivacyHits hits, String query, String reason})? _result;
  bool _busy = false;

  @override
  void dispose() {
    _query.dispose();
    _reason.dispose();
    super.dispose();
  }

  String? _checkReason(String reason, String query) {
    if (reason.isEmpty) return 'Bitte den Anlass angeben.';
    if (reason.characters.length > 200) return 'Höchstens 200 Zeichen.';
    if (query.isNotEmpty &&
        reason.toLowerCase().contains(query.toLowerCase())) {
      return 'Der Anlass darf den Suchbegriff nicht enthalten.';
    }
    return null;
  }

  Future<void> _search() async {
    final query = _query.text.trim(), reason = _reason.text.trim();
    setState(() {
      _failure = null;
      _queryError = query.characters.length < 3
          ? 'Mindestens 3 Zeichen.'
          : null;
      _reasonError = _checkReason(reason, query);
    });
    if (_queryError != null || _reasonError != null) return;
    await _fetch(query, reason);
  }

  Future<void> _fetch(String query, String reason) async {
    setState(() => _busy = true);
    try {
      final hits = await _app.searchChatForPrivacy(query, reason);
      if (!mounted) return;
      setState(() => _result = (hits: hits, query: query, reason: reason));
    } on ApiError catch (error) {
      if (mounted) {
        setState(() {
          _result = null;
          // The server also refuses single words of the term.
          if (error.fields.containsKey('reason')) {
            _reasonError =
                'Der Anlass darf keinen Teil des Suchbegriffs enthalten.';
          } else {
            _failure = error.message;
          }
        });
      }
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _delete(ChatPrivacyHit hit) async {
    final (:hits, :query, :reason) = _result!;
    final ok = await confirmAction(
      context,
      title: 'Nachricht löschen?',
      message:
          'Sie verschwindet für alle. Im Raum bleibt der Vermerk, dass eine '
          'Nachricht gelöscht wurde. Anlass im Protokoll: $reason',
      confirmLabel: 'Nachricht löschen',
    );
    if (!ok || !mounted) return;
    final done = await runApiAction(
      context,
      () => _app.deleteChatPrivacyHit(hit.id, reason),
    );
    if (!done || !mounted) return;
    final left = [
      for (final other in hits.items)
        if (other.id != hit.id) other,
    ];
    // Older hits move up once all that were shown are gone.
    if (left.isEmpty && hits.total > 1) return _fetch(query, reason);
    setState(
      () => _result = (
        hits: (items: left, total: hits.total - 1),
        query: query,
        reason: reason,
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final hits = _result?.hits;
    return SectionCard(
      title: 'Chat durchsuchen',
      subtitle:
          'Für Anfragen von Betroffenen, über alle Räume. Suchen und Löschen '
          'werden mit Anlass protokolliert, der Suchbegriff nicht.',
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          TextField(
            key: const ValueKey('chat-search-query'),
            controller: _query,
            enabled: !_busy,
            decoration: InputDecoration(
              labelText: 'Suchbegriff',
              errorText: _queryError,
            ),
            onSubmitted: (_) => _search(),
          ),
          const SizedBox(height: 10),
          TextField(
            key: const ValueKey('chat-search-reason'),
            controller: _reason,
            enabled: !_busy,
            decoration: InputDecoration(
              labelText: 'Anlass',
              helperText: 'Ohne Namen, etwa „Löschersuchen vom 02.12.“',
              helperMaxLines: 2,
              errorText: _reasonError,
              errorMaxLines: 2,
            ),
            onSubmitted: (_) => _search(),
          ),
          if (_failure != null) ...[
            const SizedBox(height: 10),
            WarningNotice(_failure!),
          ],
          const SizedBox(height: 14),
          Align(
            alignment: Alignment.centerLeft,
            child: AppButton.primary(
              onPressed: _search,
              label: 'Suchen',
              icon: Icons.search,
              busy: _busy,
            ),
          ),
          if (hits != null) ...[
            const SizedBox(height: 14),
            Text(switch (hits.total) {
              0 => 'Keine Treffer.',
              final total when total > hits.items.length =>
                '$total Treffer, angezeigt werden die neuesten '
                    '${hits.items.length}.',
              final total => '$total Treffer',
            }, style: context.smallText),
            for (final hit in hits.items) ...[
              const Divider(height: 24),
              _Hit(hit: hit, onDelete: () => _delete(hit)),
            ],
          ],
        ],
      ),
    );
  }
}

class _Hit extends StatelessWidget {
  const _Hit({required this.hit, required this.onDelete});

  final ChatPrivacyHit hit;
  final VoidCallback onDelete;

  @override
  Widget build(BuildContext context) {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(
          [
            hit.roomName,
            if (hit.roomArchived) 'archiviert',
            if (hit.reply) 'Antwort',
            hit.author,
            dateTimeDe(hit.at),
          ].join(' · '),
          style: context.smallText,
        ),
        const SizedBox(height: 4),
        SelectableText(hit.text),
        AppButton.tertiary(
          onPressed: onDelete,
          label: 'Löschen',
          icon: Icons.delete_outline,
          size: ButtonSize.small,
          tone: ButtonTone.destructive,
        ),
      ],
    );
  }
}
