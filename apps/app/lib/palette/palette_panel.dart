import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

import '../theme.dart';
import 'folding.dart';
import 'palette_index.dart';
import 'palette_item.dart';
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
  PaletteItem? picked;
  try {
    picked = await showGeneralDialog<PaletteItem>(
      context: context,
      barrierDismissible: true,
      barrierLabel: 'Befehlspalette schließen',
      barrierColor: Colors.black38,
      transitionDuration: const Duration(milliseconds: 120),
      pageBuilder: (_, _, _) =>
          PalettePanel(index: paletteIndexer.index, initialQuery: initialQuery),
    );
  } finally {
    _isOpen = false;
  }
  if (picked != null && context.mounted) picked.run(context);
}

/// [text] with the characters in [spans] set in bold, in the accent colour.
Text highlighted(String text, List<Span> spans, TextStyle style) {
  final marked = style.copyWith(
    fontWeight: FontWeight.w800,
    color: NahbarColors.teal,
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

class PalettePanel extends StatefulWidget {
  const PalettePanel({super.key, required this.index, this.initialQuery = ''});

  final PaletteIndex index;
  final String initialQuery;

  @override
  State<PalettePanel> createState() => _PalettePanelState();
}

class _PalettePanelState extends State<PalettePanel> {
  late final _controller = TextEditingController(text: widget.initialQuery);
  final _rowKeys = <int, GlobalKey>{};
  late List<PaletteGroup> _groups = widget.index.query(widget.initialQuery);
  var _active = 0;
  var _closed = false;

  List<PaletteHit> get _hits => [for (final g in _groups) ...g.hits];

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
    _groups = widget.index.query(text);
    _active = 0;
  });

  void _move(int to) {
    final last = _hits.length - 1;
    if (last < 0) return;
    setState(() => _active = to.clamp(0, last));
    WidgetsBinding.instance.addPostFrameCallback((_) {
      final row = _rowKeys[_active]?.currentContext;
      if (row != null) Scrollable.ensureVisible(row);
    });
  }

  void _choose(int position) {
    final hits = _hits;
    if (_closed || position >= hits.length) return;
    _closed = true;
    Navigator.of(context).pop(hits[position].item);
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
    if (_closed) return;
    _closed = true;
    Navigator.of(context).pop();
  }

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final hits = _hits;
    var position = 0;
    return CallbackShortcuts(
      bindings: {
        const SingleActivator(LogicalKeyboardKey.arrowDown): () =>
            _move(_active + 1),
        const SingleActivator(LogicalKeyboardKey.arrowUp): () =>
            _move(_active - 1),
        const SingleActivator(LogicalKeyboardKey.home): () => _move(0),
        const SingleActivator(LogicalKeyboardKey.end): () =>
            _move(hits.length - 1),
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
                      child: TextField(
                        controller: _controller,
                        autofocus: true,
                        onChanged: _search,
                        onSubmitted: (_) => _choose(_active),
                        textInputAction: TextInputAction.go,
                        decoration: const InputDecoration(
                          hintText: 'Seite, Kunde, Mitarbeiter:in, Rechnung …',
                          prefixIcon: Icon(Icons.search),
                          border: InputBorder.none,
                          enabledBorder: InputBorder.none,
                          focusedBorder: InputBorder.none,
                        ),
                      ),
                    ),
                    const Divider(height: 1),
                    if (hits.isEmpty)
                      Padding(
                        padding: const EdgeInsets.all(24),
                        child: Semantics(
                          liveRegion: true,
                          child: Text(_emptyText, style: AppText.small),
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
                                    group.section.label,
                                    style: AppText.label,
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

  Widget _row(PaletteHit hit, int position) {
    final item = hit.item;
    final active = position == _active;
    final label = item.detail.isEmpty
        ? '${item.section.label}: ${item.title}'
        : '${item.section.label}: ${item.title}, ${item.detail}';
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
          color: active ? NahbarColors.tealSoft : null,
          padding: const EdgeInsets.symmetric(horizontal: 20, vertical: 8),
          child: Row(
            children: [
              Icon(item.icon, size: 20, color: NahbarColors.muted),
              const SizedBox(width: 12),
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    highlighted(
                      item.title,
                      hit.titleSpans,
                      const TextStyle(
                        fontSize: 14,
                        fontWeight: FontWeight.w600,
                      ),
                    ),
                    if (item.detail.isNotEmpty)
                      highlighted(item.detail, hit.detailSpans, AppText.small),
                  ],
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
            border: Border.all(color: NahbarColors.border),
            borderRadius: BorderRadius.circular(5),
          ),
          child: Text(keys, style: AppText.small),
        ),
        const SizedBox(width: 6),
        Text(label, style: AppText.small),
      ],
    );
  }
}
