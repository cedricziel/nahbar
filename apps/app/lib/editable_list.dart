import 'package:flutter/material.dart';

import 'theme.dart';
import 'widgets.dart';

/// Widest the entries and their controls grow, so the switch and the menu stay
/// near the text on a wide screen. Narrower screens use the full width.
const editableListMaxWidth = 640.0;

/// One entry of an [EditableList]. [id] is the caller's own identity for a
/// saved entry and null for one that is new; the list keeps a stable [key]
/// per entry while it is edited and moved.
@immutable
class EditableListItem {
  EditableListItem({this.id, required this.label, this.active = true})
    : key = id ?? Object();

  const EditableListItem._(this.id, this.label, this.active, this.key);

  final String? id;
  final String label;
  final bool active;
  final Object key;

  EditableListItem copyWith({String? label, bool? active}) =>
      EditableListItem._(id, label ?? this.label, active ?? this.active, key);

  /// Whether both stand for the same saved state, ignoring surrounding space.
  bool sameAs(EditableListItem other) =>
      id == other.id &&
      label.trim() == other.label.trim() &&
      active == other.active;
}

enum _RowAction { up, down, remove }

/// A compact, reorderable list of named entries that can be renamed,
/// deactivated, sorted and removed, with an add row and a save footer.
///
/// The list is controlled: it shows [items] and reports every change through
/// [onChanged]. Pass [saved] and [onSave] to get the footer, whose save action
/// stays disabled until [items] differ from [saved]. Rows are dragged by their
/// handle or moved with the row menu, which is the keyboard alternative.
class EditableList extends StatefulWidget {
  const EditableList({
    super.key,
    required this.items,
    required this.onChanged,
    this.errors = const {},
    this.editable = true,
    this.itemHint = 'Eintrag',
    this.emptyText = 'Noch keine Einträge.',
    this.saved,
    this.onSave,
    this.onDiscard,
    this.saving = false,
    this.error,
  });

  static const duplicateMessage = 'Diesen Eintrag gibt es schon.';
  static const requiredMessage = 'Bitte einen Text eingeben.';

  final List<EditableListItem> items;
  final ValueChanged<List<EditableListItem>> onChanged;

  /// Problem texts under the rows, by index in [items].
  final Map<int, String> errors;

  /// False renders a plain list without controls.
  final bool editable;
  final String itemHint;
  final String emptyText;

  /// The last saved state; [items] that differ from it are unsaved changes.
  final List<EditableListItem>? saved;
  final VoidCallback? onSave;

  /// Resets to [saved]; the caller replaces [items] with it.
  final VoidCallback? onDiscard;
  final bool saving;

  /// A problem with the list as a whole, shown above the footer.
  final String? error;

  /// What is wrong with [items] before they are sent, by index: an empty
  /// label, or one an earlier entry already has (ignoring case).
  static Map<int, String> problems(List<EditableListItem> items) {
    final seen = <String>{};
    return {
      for (final (index, item) in items.indexed)
        if (item.label.trim().isEmpty)
          index: requiredMessage
        else if (!seen.add(item.label.trim().toLowerCase()))
          index: duplicateMessage,
    };
  }

  @override
  State<EditableList> createState() => _EditableListState();
}

class _EditableListState extends State<EditableList> {
  final _controllers = <Object, TextEditingController>{};
  final _newEntry = TextEditingController();
  final _newEntryFocus = FocusNode();
  bool _adding = false;
  String? _newEntryError;

  List<EditableListItem> get _items => widget.items;

  bool get _dirty {
    final saved = widget.saved;
    if (saved == null) return false;
    return saved.length != _items.length ||
        [for (final (i, item) in _items.indexed) item.sameAs(saved[i])]
            .contains(false);
  }

  @override
  void initState() {
    super.initState();
    _syncControllers();
    _newEntryFocus.addListener(_collapseWhenIdle);
  }

  @override
  void didUpdateWidget(EditableList oldWidget) {
    super.didUpdateWidget(oldWidget);
    _syncControllers();
  }

  @override
  void dispose() {
    for (final controller in _controllers.values) {
      controller.dispose();
    }
    _newEntry.dispose();
    _newEntryFocus.dispose();
    super.dispose();
  }

  void _syncControllers() {
    final keys = {for (final item in _items) item.key};
    _controllers.removeWhere((key, controller) {
      if (keys.contains(key)) return false;
      controller.dispose();
      return true;
    });
    for (final item in _items) {
      final controller = _controllers.putIfAbsent(
        item.key,
        () => TextEditingController(text: item.label),
      );
      if (controller.text != item.label) controller.text = item.label;
    }
  }

  void _collapseWhenIdle() {
    if (_newEntryFocus.hasFocus || _newEntry.text.isNotEmpty) return;
    if (_adding) {
      setState(() {
        _adding = false;
        _newEntryError = null;
      });
    }
  }

  void _replace(int index, EditableListItem item) => widget.onChanged([
    for (final (i, other) in _items.indexed) i == index ? item : other,
  ]);

  void _move(int from, int to) {
    if (to < 0 || to >= _items.length || to == from) return;
    final next = [..._items];
    next.insert(to, next.removeAt(from));
    widget.onChanged(next);
  }

  void _remove(int index) {
    final removed = _items[index];
    final messenger = ScaffoldMessenger.maybeOf(context);
    widget.onChanged([..._items]..removeAt(index));
    showNotice(
      context,
      removed.label.trim().isEmpty
          ? 'Eintrag entfernt'
          : '„${removed.label.trim()}“ entfernt',
      messenger: messenger,
      onAction: () {
        if (!mounted) return;
        final next = [..._items];
        next.insert(index.clamp(0, next.length), removed);
        widget.onChanged(next);
      },
    );
  }

  void _openAddRow() {
    setState(() => _adding = true);
    WidgetsBinding.instance.addPostFrameCallback(
      (_) => _newEntryFocus.requestFocus(),
    );
  }

  void _add() {
    final text = _newEntry.text.trim();
    final String? problem;
    if (text.isEmpty) {
      problem = EditableList.requiredMessage;
    } else if (_items.any(
      (item) => item.label.trim().toLowerCase() == text.toLowerCase(),
    )) {
      problem = EditableList.duplicateMessage;
    } else {
      problem = null;
    }
    if (problem != null) {
      setState(() => _newEntryError = problem);
      _newEntryFocus.requestFocus();
      return;
    }
    _newEntry.clear();
    setState(() => _newEntryError = null);
    widget.onChanged([..._items, EditableListItem(label: text)]);
    _newEntryFocus.requestFocus();
  }

  @override
  Widget build(BuildContext context) => Align(
    alignment: Alignment.topLeft,
    child: ConstrainedBox(
      constraints: const BoxConstraints(maxWidth: editableListMaxWidth),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          if (_items.isEmpty)
            Padding(
              padding: const EdgeInsets.symmetric(vertical: AppSpacing.sm),
              child: Text(widget.emptyText, style: AppText.small),
            ),
          if (widget.editable)
            ReorderableListView(
              shrinkWrap: true,
              physics: const NeverScrollableScrollPhysics(),
              buildDefaultDragHandles: false,
              onReorderItem: _move,
              children: [
                for (final (index, item) in _items.indexed)
                  _EntryRow(
                    key: ValueKey(item.key),
                    index: index,
                    last: index == _items.length - 1,
                    item: item,
                    controller: _controllers[item.key]!,
                    hint: widget.itemHint,
                    error: widget.errors[index],
                    onLabel: (text) =>
                        _replace(index, item.copyWith(label: text)),
                    onActive: (active) =>
                        _replace(index, item.copyWith(active: active)),
                    onAction: (action) => switch (action) {
                      _RowAction.up => _move(index, index - 1),
                      _RowAction.down => _move(index, index + 1),
                      _RowAction.remove => _remove(index),
                    },
                  ),
              ],
            )
          else
            for (final item in _items) _ReadOnlyRow(item: item),
          if (widget.editable) ...[
            _AddRow(
              adding: _adding,
              controller: _newEntry,
              focus: _newEntryFocus,
              hint: widget.itemHint,
              error: _newEntryError,
              onOpen: _openAddRow,
              onSubmit: _add,
              onChanged: (_) {
                if (_newEntryError != null) {
                  setState(() => _newEntryError = null);
                }
              },
            ),
            if (widget.onSave != null) _footer(),
          ],
        ],
      ),
    ),
  );

  Widget _footer() {
    final dirty = _dirty;
    return Padding(
      padding: const EdgeInsets.only(top: AppSpacing.lg),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          if (widget.error case final message?)
            Padding(
              padding: const EdgeInsets.only(bottom: AppSpacing.sm),
              child: Text(
                message,
                style: const TextStyle(color: NahbarColors.rose),
              ),
            ),
          Wrap(
            alignment: WrapAlignment.end,
            crossAxisAlignment: WrapCrossAlignment.center,
            spacing: AppSpacing.sm,
            runSpacing: AppSpacing.sm,
            children: [
              if (dirty)
                const Text('Ungespeicherte Änderungen', style: AppText.small),
              if (widget.onDiscard != null)
                TextButton(
                  onPressed: dirty && !widget.saving ? widget.onDiscard : null,
                  child: const Text('Verwerfen'),
                ),
              FilledButton(
                onPressed: dirty && !widget.saving ? widget.onSave : null,
                child: Text(widget.saving ? 'Wird gespeichert …' : 'Speichern'),
              ),
            ],
          ),
        ],
      ),
    );
  }
}

/// Room of the drag handle, which the add row keeps free to line up with the
/// entries.
const _handleWidth = 36.0;

/// Viewport width from which a deactivated entry also carries a chip; narrower
/// rows keep to the muted text and the switch so the field keeps its room.
const _chipMinWidth = 420.0;

PopupMenuItem<_RowAction> _menuItem(
  _RowAction action,
  String label,
  IconData icon, {
  bool enabled = true,
}) => PopupMenuItem(
  value: action,
  enabled: enabled,
  child: Row(
    children: [
      Icon(icon, size: AppIconSize.md),
      const SizedBox(width: AppSpacing.sm),
      Text(label),
    ],
  ),
);

class _EntryRow extends StatelessWidget {
  const _EntryRow({
    super.key,
    required this.index,
    required this.last,
    required this.item,
    required this.controller,
    required this.hint,
    required this.error,
    required this.onLabel,
    required this.onActive,
    required this.onAction,
  });

  final int index;
  final bool last;
  final EditableListItem item;
  final TextEditingController controller;
  final String hint;
  final String? error;
  final ValueChanged<String> onLabel;
  final ValueChanged<bool> onActive;
  final ValueChanged<_RowAction> onAction;

  @override
  Widget build(BuildContext context) {
    final position = 'Eintrag ${index + 1}';
    final roomForChip = MediaQuery.sizeOf(context).width >= _chipMinWidth;
    return Padding(
      padding: const EdgeInsets.symmetric(vertical: AppSpacing.xs),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Row(
            children: [
              ReorderableDragStartListener(
                index: index,
                child: const SizedBox(
                  width: _handleWidth,
                  height: _handleWidth,
                  child: Tooltip(
                    message: 'Zum Sortieren ziehen',
                    child: Icon(
                      Icons.drag_indicator,
                      size: AppIconSize.lg,
                      color: NahbarColors.muted,
                    ),
                  ),
                ),
              ),
              Expanded(
                child: Semantics(
                  label: position,
                  child: TextField(
                    controller: controller,
                    onChanged: onLabel,
                    style: TextStyle(
                      color: item.active ? null : NahbarColors.muted,
                    ),
                    decoration: InputDecoration(
                      hintText: hint,
                      isDense: true,
                      contentPadding: const EdgeInsets.symmetric(
                        horizontal: AppSpacing.md,
                        vertical: AppSpacing.sm,
                      ),
                    ),
                  ),
                ),
              ),
              if (!item.active && roomForChip) ...[
                const SizedBox(width: AppSpacing.sm),
                const StatusChip('Deaktiviert', NahbarColors.muted),
              ],
              Semantics(
                label: '$position aktiv',
                child: Tooltip(
                  message: item.active ? 'Aktiv' : 'Deaktiviert',
                  child: Switch(
                    value: item.active,
                    onChanged: onActive,
                    materialTapTargetSize: MaterialTapTargetSize.shrinkWrap,
                  ),
                ),
              ),
              PopupMenuButton<_RowAction>(
                tooltip: 'Weitere Aktionen',
                onSelected: onAction,
                itemBuilder: (_) => [
                  _menuItem(
                    _RowAction.up,
                    'Nach oben',
                    Icons.arrow_upward,
                    enabled: index > 0,
                  ),
                  _menuItem(
                    _RowAction.down,
                    'Nach unten',
                    Icons.arrow_downward,
                    enabled: !last,
                  ),
                  _menuItem(
                    _RowAction.remove,
                    'Entfernen',
                    Icons.delete_outline,
                  ),
                ],
              ),
            ],
          ),
          if (error case final message?)
            Padding(
              padding: const EdgeInsets.only(
                left: _handleWidth,
                top: AppSpacing.xs,
              ),
              child: Text(
                message,
                style: AppText.small.copyWith(color: NahbarColors.rose),
              ),
            ),
        ],
      ),
    );
  }
}

class _ReadOnlyRow extends StatelessWidget {
  const _ReadOnlyRow({required this.item});
  final EditableListItem item;

  @override
  Widget build(BuildContext context) => Padding(
    padding: const EdgeInsets.symmetric(vertical: AppSpacing.sm),
    child: Row(
      children: [
        Flexible(
          child: Text(
            item.label,
            style: TextStyle(color: item.active ? null : NahbarColors.muted),
          ),
        ),
        if (!item.active) ...[
          const SizedBox(width: AppSpacing.sm),
          const StatusChip('Deaktiviert', NahbarColors.muted),
        ],
      ],
    ),
  );
}

class _AddRow extends StatelessWidget {
  const _AddRow({
    required this.adding,
    required this.controller,
    required this.focus,
    required this.hint,
    required this.error,
    required this.onOpen,
    required this.onSubmit,
    required this.onChanged,
  });

  final bool adding;
  final TextEditingController controller;
  final FocusNode focus;
  final String hint;
  final String? error;
  final VoidCallback onOpen;
  final VoidCallback onSubmit;
  final ValueChanged<String> onChanged;

  @override
  Widget build(BuildContext context) => Padding(
    padding: const EdgeInsets.only(left: _handleWidth, top: AppSpacing.xs),
    child: adding
        ? TextField(
            controller: controller,
            focusNode: focus,
            onChanged: onChanged,
            onEditingComplete: onSubmit,
            decoration: InputDecoration(
              hintText: 'Neuer $hint',
              isDense: true,
              errorText: error,
              contentPadding: const EdgeInsets.symmetric(
                horizontal: AppSpacing.md,
                vertical: AppSpacing.sm,
              ),
              suffixIcon: IconButton(
                tooltip: 'Hinzufügen',
                onPressed: onSubmit,
                icon: const Icon(Icons.add, size: AppIconSize.lg),
              ),
            ),
          )
        : Align(
            alignment: Alignment.centerLeft,
            child: TextButton.icon(
              onPressed: onOpen,
              icon: const Icon(Icons.add, size: AppIconSize.md),
              label: Text('$hint hinzufügen'),
            ),
          ),
  );
}
