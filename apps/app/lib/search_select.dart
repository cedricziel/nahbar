import 'package:material_ui/material_ui.dart';
import 'package:flutter/services.dart';

import 'text_match.dart';
import 'theme.dart';

/// A searchable form field. [options] maps submitted values to visible labels.
/// Set [clearLabel] to offer an explicit choice that submits null.
class SearchSelect<T extends Object> extends FormField<T> {
  SearchSelect({
    super.key,
    required this.label,
    required T? value,
    required this.options,
    required this.onChanged,
    this.clearLabel,
    this.helperText,
    this.optionBuilder,
    this.dense = false,
    String? errorText,
    super.validator,
    super.onSaved,
    super.autovalidateMode,
  }) : super(
         initialValue: value,
         enabled: onChanged != null,
         forceErrorText: errorText,
         builder: (state) => (state as _SearchSelectState<T>)._buildField(),
       );

  final String label;
  final Map<T, String> options;
  final ValueChanged<T?>? onChanged;
  final String? clearLabel;
  final String? helperText;
  final Widget Function(T)? optionBuilder;

  /// The control of a filter row: [AppControlHeight.filter] high, in the
  /// [AppText.filterControl] style, like the other filter controls.
  final bool dense;

  @override
  FormFieldState<T> createState() => _SearchSelectState<T>();
}

class _SearchSelectState<T extends Object> extends FormFieldState<T> {
  SearchSelect<T> get _select => widget as SearchSelect<T>;

  late final _controller = TextEditingController(text: _selectedLabel);
  late final _focus = FocusNode(onKeyEvent: _handleKey);
  final _menu = MenuController();

  String get _selectedLabel =>
      _select.options[value] ??
      (value == null ? _select.clearLabel : null) ??
      '';

  @override
  void initState() {
    super.initState();
    _focus.addListener(_handleFocus);
  }

  @override
  void didUpdateWidget(SearchSelect<T> oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (value != widget.initialValue) {
      setValue(widget.initialValue);
      _restoreLabel();
    } else if (oldWidget.options[value] != _select.options[value] ||
        oldWidget.clearLabel != _select.clearLabel) {
      if (!_focus.hasFocus) _restoreLabel();
    }
    if (!widget.enabled && oldWidget.enabled) {
      _menu.close();
      _restoreLabel();
    }
  }

  @override
  void reset() {
    super.reset();
    _restoreLabel();
    _select.onChanged?.call(value);
  }

  @override
  void dispose() {
    _focus.dispose();
    _controller.dispose();
    super.dispose();
  }

  KeyEventResult _handleKey(FocusNode _, KeyEvent event) {
    if (event is! KeyDownEvent) return KeyEventResult.ignored;
    if (event.logicalKey == LogicalKeyboardKey.escape && _menu.isOpen) {
      _menu.close();
      _restoreLabel();
      return KeyEventResult.handled;
    }
    if (event.logicalKey == LogicalKeyboardKey.arrowDown && !_menu.isOpen) {
      _menu.open();
      return KeyEventResult.handled;
    }
    return KeyEventResult.ignored;
  }

  void _handleFocus() {
    if (_focus.hasFocus) {
      final text = _controller.text;
      WidgetsBinding.instance.addPostFrameCallback((_) {
        if (mounted && _focus.hasFocus && _controller.text == text) {
          _controller.selection = TextSelection(
            baseOffset: 0,
            extentOffset: text.length,
          );
        }
      });
    } else {
      _menu.close();
      _restoreLabel();
    }
  }

  void _restoreLabel() {
    final text = _selectedLabel;
    if (_controller.text == text) return;
    _controller.value = TextEditingValue(
      text: text,
      selection: TextSelection.collapsed(offset: text.length),
    );
  }

  Widget _buildField() {
    final select = _select;
    final theme = Theme.of(context);
    return SizedBox(
      width: double.infinity,
      height: select.dense ? AppControlHeight.filter : null,
      child: DropdownMenu<({T? value})>(
        textStyle: select.dense ? context.filterControlStyle : null,
        controller: _controller,
        focusNode: _focus,
        menuController: _menu,
        enabled: select.enabled,
        enableFilter: true,
        expandedInsets: EdgeInsets.zero,
        menuHeight: 280,
        scrollPadding: EdgeInsets.zero,
        textInputAction: TextInputAction.done,
        inputDecorationTheme: select.dense
            ? theme.inputDecorationTheme.copyWith(
                isDense: true,
                contentPadding: filterControlPadding,
              )
            : theme.inputDecorationTheme,
        decorationBuilder: (_, _) => InputDecoration(
          labelText: select.label,
          helperText: select.helperText,
          helperMaxLines: 2,
          errorText: errorText,
          errorMaxLines: 3,
          isDense: true,
        ),
        dropdownMenuEntries: [
          if (select.clearLabel case final label?)
            DropdownMenuEntry(value: (value: null), label: label),
          for (final entry in select.options.entries)
            DropdownMenuEntry(
              value: (value: entry.key),
              label: entry.value,
              labelWidget:
                  select.optionBuilder?.call(entry.key) ??
                  Text(entry.value, overflow: TextOverflow.ellipsis),
            ),
          if (select.options.isEmpty && select.clearLabel == null)
            const DropdownMenuEntry(
              value: (value: null),
              label: 'Keine Optionen verfügbar',
              enabled: false,
            ),
        ],
        filterCallback: (entries, query) {
          final matches = entries
              .where((entry) => containsText(entry.label, query))
              .toList();
          return matches.isEmpty
              ? [
                  DropdownMenuEntry<({T? value})>(
                    value: (value: null),
                    label: 'Keine Treffer',
                    enabled: false,
                  ),
                ]
              : matches;
        },
        onSelected: (entry) {
          if (entry == null) {
            _restoreLabel();
            return;
          }
          didChange(entry.value);
          _select.onChanged?.call(entry.value);
        },
      ),
    );
  }
}

/// Picks several values from a long list: a [SearchSelect] adds a value, the
/// chosen ones stand below as chips that remove themselves. A chosen value
/// that [options] no longer offers (a deactivated list entry) stays chosen,
/// labelled by [labelOf], until the user removes it.
class MultiSearchSelect<T extends Object> extends StatelessWidget {
  const MultiSearchSelect({
    super.key,
    required this.label,
    required this.options,
    required this.selected,
    required this.onChanged,
    this.labelOf,
    this.fixed = const [],
    this.errorText,
  });

  final String label;

  /// The values on offer, keyed by value and labelled for display.
  final Map<T, String> options;
  final List<T> selected;
  final ValueChanged<List<T>> onChanged;

  /// Label of a chosen value that is not in [options]; defaults to its text.
  final String Function(T)? labelOf;

  /// Labels of chips that are always part of the choice and cannot be removed,
  /// shown before the chosen ones.
  final List<String> fixed;
  final String? errorText;

  String _chipLabel(T value) =>
      options[value] ?? labelOf?.call(value) ?? '$value';

  @override
  Widget build(BuildContext context) {
    final open = {
      for (final option in options.entries)
        if (!selected.contains(option.key)) option.key: option.value,
    };
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        SearchSelect<T>(
          label: label,
          value: null,
          options: open,
          errorText: errorText,
          onChanged: open.isEmpty
              ? null
              : (value) {
                  if (value != null) onChanged([...selected, value]);
                },
        ),
        if (fixed.isNotEmpty || selected.isNotEmpty)
          Padding(
            padding: const EdgeInsets.only(top: 8),
            child: Wrap(
              spacing: 6,
              runSpacing: 4,
              children: [
                for (final label in fixed) Chip(label: Text(label)),
                for (final value in selected)
                  InputChip(
                    label: Text(_chipLabel(value)),
                    onDeleted: () => onChanged([
                      for (final other in selected)
                        if (other != value) other,
                    ]),
                    deleteButtonTooltipMessage:
                        '${_chipLabel(value)} entfernen',
                  ),
              ],
            ),
          ),
      ],
    );
  }
}
