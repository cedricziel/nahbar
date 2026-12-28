import 'dart:async';

import 'package:material_ui/material_ui.dart';
import 'package:flutter/services.dart';

import '../theme.dart';
import 'folding.dart';
import '../app_state.dart';
import 'palette_index.dart';
import 'palette_item.dart';
import 'palette_recents.dart';
import 'palette_scope.dart';

var _isOpen = false;

/// Whether the palette is showing.
bool get paletteIsOpen => _isOpen;

/// Shows the palette over the current page and runs the entry the person
/// picks. Does nothing while it is already open.
Future<void> openPalette(
  BuildContext context, {
  String initialQuery = '',
}) async {
  if (_isOpen) return;
  _isOpen = true;
  final user = paletteUser(appState);
  PaletteChoice? picked;
  try {
    final recent = await paletteRecents.load(user);
    if (!context.mounted) return;
    picked = await showGeneralDialog<PaletteChoice>(
      context: context,
      barrierDismissible: true,
      barrierLabel: 'Befehlspalette schließen',
      barrierColor: context.colors.scrim,
      transitionDuration: const Duration(milliseconds: 120),
      pageBuilder: (_, _, _) => PalettePanel(
        index: paletteIndexer.index,
        initialQuery: initialQuery,
        recent: recent,
      ),
    );
  } finally {
    _isOpen = false;
  }
  if (picked == null || !context.mounted) return;
  if (picked.item.remember) {
    unawaited(paletteRecents.record(user, picked.item.key));
  }
  picked.run(context);
}

/// [text] with the characters in [spans] set in bold, in the accent colour.
Text highlighted(
  BuildContext context,
  String text,
  List<Span> spans,
  TextStyle style,
) {
  final marked = style.copyWith(
    fontWeight: FontWeight.w800,
    color: context.colors.teal,
  );
  final parts = <TextSpan>[];
  var at = 0;
  for (final span in spans) {
    if (span.start > at) {
      parts.add(TextSpan(text: text.substring(at, span.start)));
    }
    parts.add(
      TextSpan(text: text.substring(span.start, span.end), style: marked),
    );
    at = span.end;
  }
  if (at < text.length) parts.add(TextSpan(text: text.substring(at)));
  return Text.rich(
    TextSpan(style: style, children: parts),
    maxLines: 1,
    overflow: TextOverflow.ellipsis,
  );
}

final _titleStyle = AppText.body.copyWith(fontWeight: FontWeight.w600);

class PalettePanel extends StatefulWidget {
  const PalettePanel({
    super.key,
    required this.index,
    this.initialQuery = '',
    this.recent = const [],
  });

  final PaletteIndex index;
  final String initialQuery;

  /// Keys of the entries opened last, newest first, shown for a blank query.
  final List<String> recent;

  @override
  State<PalettePanel> createState() => _PalettePanelState();
}

class _PalettePanelState extends State<PalettePanel> {
  late final _controller = TextEditingController(text: widget.initialQuery);
  final _rowKeys = <int, GlobalKey>{};
  late List<PaletteGroup> _groups = widget.index.query(
    widget.initialQuery,
    recent: widget.recent,
  );
  var _active = 0;
  var _closed = false;

  /// The entry whose context actions are listed instead of the hits.
  PaletteHit? _acting;
  var _activeHit = 0;

  List<PaletteHit> get _hits => [for (final g in _groups) ...g.hits];

  int get _count => _acting?.item.actions.length ?? _hits.length;

  @override
  void initState() {
    super.initState();
    _isOpen = true;
  }

  @override
  void dispose() {
    _isOpen = false;
    _controller.dispose();
    super.dispose();
  }

  void _search(String text) => setState(() {
    _groups = widget.index.query(text, recent: widget.recent);
    _acting = null;
    _active = 0;
  });

  void _move(int to) {
    final last = _count - 1;
    if (last < 0) return;
    setState(() => _active = to.clamp(0, last));
    WidgetsBinding.instance.addPostFrameCallback((_) {
      final row = _rowKeys[_active]?.currentContext;
      if (row != null) Scrollable.ensureVisible(row);
    });
  }

  void _choose(int position) {
    final acting = _acting;
    if (_closed || position >= _count) return;
    _closed = true;
    Navigator.of(context).pop(
      acting == null
          ? PaletteChoice(_hits[position].item)
          : PaletteChoice(acting.item, acting.item.actions[position]),
    );
  }

  bool get _caretAtEnd {
    final selection = _controller.selection;
    return !selection.isValid ||
        (selection.isCollapsed &&
            selection.baseOffset == _controller.text.length);
  }

  bool _showActions() {
    final hits = _hits;
    if (_acting != null || _active >= hits.length) return false;
    if (hits[_active].item.actions.isEmpty) return false;
    setState(() {
      _acting = hits[_active];
      _activeHit = _active;
      _active = 0;
    });
    return true;
  }

  bool _showHits() {
    if (_acting == null) return false;
    setState(() {
      _acting = null;
      _active = _activeHit < _hits.length ? _activeHit : 0;
    });
    return true;
  }

  KeyEventResult _onKey(FocusNode node, KeyEvent event) {
    if (event is! KeyDownEvent) return KeyEventResult.ignored;
    final key = event.logicalKey;
    final handled = switch (key) {
      LogicalKeyboardKey.arrowRight => _caretAtEnd && _showActions(),
      LogicalKeyboardKey.arrowLeft => _showHits(),
      LogicalKeyboardKey.tab => _showActions() || true,
      _ => false,
    };
    return handled ? KeyEventResult.handled : KeyEventResult.ignored;
  }

  String get _emptyText {
    final (scope, rest) = PaletteScope.parse(_controller.text);
    return rest.isEmpty && scope.prefix != null
        ? scope.emptyHint
        : 'Keine Treffer für „${_controller.text.trim()}“';
  }

  void _usePrefix(String prefix) {
    _controller.value = TextEditingValue(
      text: prefix,
      selection: TextSelection.collapsed(offset: prefix.length),
    );
    _search(prefix);
  }

  void _close() {
    if (_showHits() || _closed) return;
    _closed = true;
    Navigator.of(context).pop();
  }

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final acting = _acting;
    var position = 0;
    return CallbackShortcuts(
      bindings: {
        const SingleActivator(LogicalKeyboardKey.arrowDown): () =>
            _move(_active + 1),
        const SingleActivator(LogicalKeyboardKey.arrowUp): () =>
            _move(_active - 1),
        const SingleActivator(LogicalKeyboardKey.home): () => _move(0),
        const SingleActivator(LogicalKeyboardKey.end): () => _move(_count - 1),
        const SingleActivator(LogicalKeyboardKey.enter): () => _choose(_active),
        const SingleActivator(LogicalKeyboardKey.numpadEnter): () =>
            _choose(_active),
        const SingleActivator(LogicalKeyboardKey.escape): _close,
      },
      child: SafeArea(
        child: Align(
          alignment: Alignment.topCenter,
          child: Padding(
            padding: const EdgeInsets.fromLTRB(16, 64, 16, 16),
            child: ConstrainedBox(
              constraints: const BoxConstraints(maxWidth: 640, maxHeight: 560),
              child: Material(
                color: theme.colorScheme.surface,
                elevation: 12,
                borderRadius: BorderRadius.circular(14),
                clipBehavior: Clip.antiAlias,
                child: Column(
                  mainAxisSize: MainAxisSize.min,
                  children: [
                    Padding(
                      padding: const EdgeInsets.fromLTRB(16, 6, 16, 6),
                      child: Focus(
                        onKeyEvent: _onKey,
                        child: TextField(
                          controller: _controller,
                          autofocus: true,
                          onChanged: _search,
                          onSubmitted: (_) => _choose(_active),
                          textInputAction: TextInputAction.go,
                          decoration: const InputDecoration(
                            hintText:
                                'Seite, Kunde, Mitarbeiter:in, Rechnung …',
                            prefixIcon: Icon(Icons.search),
                            border: InputBorder.none,
                            enabledBorder: InputBorder.none,
                            focusedBorder: InputBorder.none,
                          ),
                        ),
                      ),
                    ),
                    const Divider(height: 1),
                    if (acting != null)
                      _actions(acting)
                    else if (_hits.isEmpty)
                      Padding(
                        padding: const EdgeInsets.all(24),
                        child: Semantics(
                          liveRegion: true,
                          child: Text(_emptyText, style: context.smallText),
                        ),
                      )
                    else
                      Flexible(
                        child: SingleChildScrollView(
                          padding: const EdgeInsets.symmetric(vertical: 6),
                          child: Column(
                            crossAxisAlignment: CrossAxisAlignment.stretch,
                            children: [
                              for (final group in _groups) ...[
                                Padding(
                                  padding: const EdgeInsets.fromLTRB(
                                    20,
                                    10,
                                    20,
                                    4,
                                  ),
                                  child: Text(
                                    group.title,
                                    style: context.labelText,
                                  ),
                                ),
                                for (final hit in group.hits)
                                  _row(hit, position++),
                              ],
                            ],
                          ),
                        ),
                      ),
                    const Divider(height: 1),
                    _Footer(onPrefix: _usePrefix),
                  ],
                ),
              ),
            ),
          ),
        ),
      ),
    );
  }

  Widget _actions(PaletteHit entry) => Flexible(
    child: SingleChildScrollView(
      padding: const EdgeInsets.symmetric(vertical: 6),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          InkWell(
            onTap: _showHits,
            child: Padding(
              padding: const EdgeInsets.fromLTRB(20, 10, 20, 4),
              child: Text('← ${entry.item.title}', style: context.labelText),
            ),
          ),
          for (final (i, action) in entry.item.actions.indexed)
            _rowShell(
              i,
              label: '${entry.item.title}: ${action.label}',
              icon: action.icon,
              title: Text(action.label, style: _titleStyle),
            ),
        ],
      ),
    ),
  );

  Widget _row(PaletteHit hit, int position) {
    final item = hit.item;
    return _rowShell(
      position,
      label: item.detail.isEmpty
          ? '${item.section.label}: ${item.title}'
          : '${item.section.label}: ${item.title}, ${item.detail}',
      icon: item.icon,
      title: highlighted(context, item.title, hit.titleSpans, _titleStyle),
      detail: item.detail.isEmpty
          ? null
          : highlighted(
              context,
              item.detail,
              hit.detailSpans,
              context.smallText,
            ),
    );
  }

  Widget _rowShell(
    int position, {
    required String label,
    required IconData icon,
    required Widget title,
    Widget? detail,
  }) {
    final active = position == _active;
    return Semantics(
      key: _rowKeys.putIfAbsent(position, GlobalKey.new),
      button: true,
      selected: active,
      label: label,
      excludeSemantics: true,
      onTap: () => _choose(position),
      child: InkWell(
        onTap: () => _choose(position),
        child: Container(
          color: active ? context.colors.tealSoft : null,
          padding: const EdgeInsets.symmetric(horizontal: 20, vertical: 8),
          child: Row(
            children: [
              Icon(icon, size: 20, color: context.colors.muted),
              const SizedBox(width: 12),
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [title, ?detail],
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}

class _Footer extends StatelessWidget {
  const _Footer({required this.onPrefix});

  final void Function(String prefix) onPrefix;

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.symmetric(horizontal: 20, vertical: 10),
      child: Wrap(
        spacing: 16,
        runSpacing: 4,
        children: [
          const _KeyHint('↑↓', 'Navigieren'),
          const _KeyHint('↵', 'Öffnen'),
          const _KeyHint('→', 'Aktionen'),
          const _KeyHint('Esc', 'Schließen'),
          for (final scope in PaletteScope.values)
            if (scope.prefix case final prefix?)
              InkWell(
                onTap: () => onPrefix(prefix),
                borderRadius: BorderRadius.circular(5),
                child: Semantics(
                  button: true,
                  label: '${scope.label} suchen, Präfix $prefix',
                  excludeSemantics: true,
                  child: _KeyHint(prefix, scope.label),
                ),
              ),
        ],
      ),
    );
  }
}

class _KeyHint extends StatelessWidget {
  const _KeyHint(this.keys, this.label);

  final String keys;
  final String label;

  @override
  Widget build(BuildContext context) {
    return Row(
      mainAxisSize: MainAxisSize.min,
      children: [
        Container(
          padding: const EdgeInsets.symmetric(horizontal: 6, vertical: 1),
          decoration: BoxDecoration(
            border: Border.all(color: context.colors.border),
            borderRadius: BorderRadius.circular(5),
          ),
          child: Text(keys, style: context.smallText),
        ),
        const SizedBox(width: 6),
        Text(label, style: context.smallText),
      ],
    );
  }
}
