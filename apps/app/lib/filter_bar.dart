import 'dart:math' as math;

import 'package:material_ui/material_ui.dart';

import 'buttons.dart';
import 'models.dart';
import 'search_select.dart';
import 'text_match.dart';
import 'theme.dart';
import 'two_weeks_model.dart';

/// Steps through calendar months with previous and next buttons around the
/// month's name. [month] and the value passed to [onChanged] are the first day
/// of a month. [min] and [max] (any day of the first and last month allowed)
/// grey out the step beyond them; [showToday] adds a "Heute" button for the
/// current month, [showLabel] false drops the name where the page already
/// shows it, and [enabled] false greys the buttons out while a load runs. The
/// buttons are keyed `<keyPrefix>-prev`, `<keyPrefix>-next` and
/// `<keyPrefix>-today`.
class MonthStepper extends StatelessWidget {
  const MonthStepper({
    super.key,
    required this.month,
    required this.onChanged,
    this.keyPrefix = 'month',
    this.min,
    this.max,
    this.enabled = true,
    this.showLabel = true,
    this.showToday = false,
  });

  final String keyPrefix;
  final DateTime month;
  final ValueChanged<DateTime> onChanged;
  final DateTime? min;
  final DateTime? max;
  final bool enabled;
  final bool showLabel;
  final bool showToday;

  static int _index(DateTime d) => d.year * 12 + d.month;

  bool _allows(DateTime m) =>
      (min == null || _index(m) >= _index(min!)) &&
      (max == null || _index(m) <= _index(max!));

  DateTime _shifted(int months) => DateTime(month.year, month.month + months);

  VoidCallback? _stepTo(DateTime target) =>
      enabled && _allows(target) ? () => onChanged(target) : null;

  @override
  Widget build(BuildContext context) {
    final now = DateTime.now();
    final current = DateTime(now.year, now.month);
    return Row(
      mainAxisSize: MainAxisSize.min,
      children: [
        AppIconButton(
          key: Key('$keyPrefix-prev'),
          tooltip: 'Vorheriger Monat',
          icon: Icons.chevron_left,
          size: ButtonSize.small,
          onPressed: _stepTo(_shifted(-1)),
        ),
        if (showLabel)
          Flexible(
            child: Text(
              monthDe(month),
              style: AppText.body.copyWith(fontWeight: FontWeight.w700),
              overflow: TextOverflow.ellipsis,
            ),
          ),
        AppIconButton(
          key: Key('$keyPrefix-next'),
          tooltip: 'Nächster Monat',
          icon: Icons.chevron_right,
          size: ButtonSize.small,
          onPressed: _stepTo(_shifted(1)),
        ),
        if (showToday)
          AppButton.tertiary(
            key: Key('$keyPrefix-today'),
            label: 'Heute',
            onPressed: _stepTo(current),
            size: ButtonSize.small,
          ),
      ],
    );
  }
}

/// Previous, "Heute" and next buttons with an optional [label] behind them;
/// the base of the week, week-pair and day steppers. The buttons are keyed
/// `<keyPrefix>-prev`, `<keyPrefix>-today` and `<keyPrefix>-next`; a null
/// callback greys the buttons out while a load runs.
class _StepperBar extends StatelessWidget {
  const _StepperBar({
    required this.keyPrefix,
    required this.previousTooltip,
    required this.nextTooltip,
    required this.onPrevious,
    required this.onToday,
    required this.onNext,
    this.label,
  });

  final String keyPrefix;
  final String previousTooltip;
  final String nextTooltip;
  final VoidCallback? onPrevious;
  final VoidCallback? onToday;
  final VoidCallback? onNext;
  final String? label;

  @override
  Widget build(BuildContext context) {
    return Row(
      mainAxisSize: MainAxisSize.min,
      children: [
        AppIconButton(
          key: Key('$keyPrefix-prev'),
          tooltip: previousTooltip,
          onPressed: onPrevious,
          icon: Icons.chevron_left,
          size: ButtonSize.small,
        ),
        AppButton.tertiary(
          key: Key('$keyPrefix-today'),
          label: 'Heute',
          onPressed: onToday,
          size: ButtonSize.small,
        ),
        AppIconButton(
          key: Key('$keyPrefix-next'),
          tooltip: nextTooltip,
          onPressed: onNext,
          icon: Icons.chevron_right,
          size: ButtonSize.small,
        ),
        if (label case final text?)
          Flexible(
            child: Padding(
              padding: const EdgeInsets.only(left: AppSpacing.sm),
              child: Text(
                text,
                style: context.labelText,
                overflow: TextOverflow.ellipsis,
              ),
            ),
          ),
      ],
    );
  }
}

/// Steps through calendar weeks with previous and next buttons and a "Heute"
/// button; [week] and the value passed to [onChanged] are Mondays. A [label]
/// follows the buttons, [enabled] false greys them out while a load runs.
class WeekStepper extends StatelessWidget {
  const WeekStepper({
    super.key,
    required this.week,
    required this.onChanged,
    this.label,
    this.enabled = true,
  });

  final DateTime week;
  final ValueChanged<DateTime> onChanged;
  final String? label;
  final bool enabled;

  /// The Monday of the week that contains [day].
  static DateTime mondayOf(DateTime day) =>
      DateTime(day.year, day.month, day.day - (day.weekday - 1));

  DateTime _shifted(int weeks) =>
      DateTime(week.year, week.month, week.day + weeks * 7);

  @override
  Widget build(BuildContext context) => _StepperBar(
    keyPrefix: 'week',
    previousTooltip: 'Vorherige Woche',
    nextTooltip: 'Nächste Woche',
    onPrevious: enabled ? () => onChanged(_shifted(-1)) : null,
    onToday: enabled ? () => onChanged(mondayOf(DateTime.now())) : null,
    onNext: enabled ? () => onChanged(_shifted(1)) : null,
    label: label,
  );
}

/// Steps through single days with previous and next buttons and a "Heute"
/// button; [day] and the value passed to [onChanged] are dates at midnight.
/// The date itself is the label, [enabled] false greys the buttons out.
class DayStepper extends StatelessWidget {
  const DayStepper({
    super.key,
    required this.day,
    required this.onChanged,
    this.enabled = true,
  });

  final DateTime day;
  final ValueChanged<DateTime> onChanged;
  final bool enabled;

  DateTime _shifted(int days) => DateTime(day.year, day.month, day.day + days);

  @override
  Widget build(BuildContext context) => _StepperBar(
    keyPrefix: 'day',
    previousTooltip: 'Vorheriger Tag',
    nextTooltip: 'Nächster Tag',
    onPrevious: enabled ? () => onChanged(_shifted(-1)) : null,
    onToday: enabled ? () => onChanged(_today()) : null,
    onNext: enabled ? () => onChanged(_shifted(1)) : null,
    label: dateDe(day),
  );

  static DateTime _today() {
    final now = DateTime.now();
    return DateTime(now.year, now.month, now.day);
  }
}

/// The default width of the labelled filter controls.
const filterFieldWidth = 168.0;

/// Width that the arrow of a [SearchSelect] takes on the desktop; the
/// icons of the other filter controls are centred in the same slot.
const _filterIconSlot = kMinInteractiveDimension;

/// A labelled drop-down whose first entry, with the empty value, means "all".
class FilterDropdown extends StatelessWidget {
  const FilterDropdown({
    super.key,
    required this.label,
    required this.value,
    required this.options,
    required this.onChanged,
    this.width = filterFieldWidth,
  });

  final String label;
  final String value;
  final double width;

  /// Value to display text; the empty value is added as "Alle".
  final Map<String, String> options;
  final ValueChanged<String> onChanged;

  @override
  Widget build(BuildContext context) {
    return SizedBox(
      width: width,
      height: AppControlHeight.filter,
      child: InputDecorator(
        decoration: InputDecoration(
          labelText: label,
          isDense: true,
          contentPadding: filterControlPadding.copyWith(
            // The outline adds its gap padding of 4.
            right: (_filterIconSlot - AppIconSize.md) / 2 - 4,
          ),
        ),
        child: DropdownButtonHideUnderline(
          child: DropdownButton<String>(
            isExpanded: true,
            isDense: true,
            value: options.containsKey(value) ? value : '',
            style: context.filterControlStyle,
            iconSize: AppIconSize.md,
            iconEnabledColor: Theme.of(context).colorScheme.onSurfaceVariant,
            items: [
              const DropdownMenuItem(value: '', child: Text('Alle')),
              for (final entry in options.entries)
                DropdownMenuItem(
                  value: entry.key,
                  child: Text(entry.value, overflow: TextOverflow.ellipsis),
                ),
            ],
            onChanged: (v) => onChanged(v ?? ''),
          ),
        ),
      ),
    );
  }
}

/// Free-text filter of a filter row, built like the other filter controls:
/// label in the border, [AppControlHeight.filter] tall, icon at the end. The
/// search shortcuts of `PaletteHost` focus it through [focusOnPage].
/// [FilterSearchField.column] filters one table column and leaves the
/// shortcuts to the search of the page.
class FilterSearchField extends StatefulWidget {
  const FilterSearchField({
    super.key,
    required this.hint,
    required this.onChanged,
    this.width = filterFieldWidth,
  }) : label = 'Suche',
       value = null,
       autofocus = false,
       onSubmitted = null;

  const FilterSearchField.column({
    super.key,
    required this.label,
    required String this.value,
    required this.onChanged,
    this.width = filterFieldWidth,
    this.autofocus = false,
    this.onSubmitted,
  }) : hint = 'enthält …';

  final String label;

  /// The text the owner holds; null leaves the text to the field.
  final String? value;

  /// Takes the focus once it appears, even inside an open menu.
  final bool autofocus;
  final VoidCallback? onSubmitted;

  /// What the search covers, e.g. „Name oder Ort“.
  final String hint;
  final ValueChanged<String> onChanged;
  final double width;

  static final _mounted = <_FilterSearchFieldState>[];

  /// Focuses the search field of the page on top and selects its text. False
  /// when that page has none, or a dialog covers it.
  static bool focusOnPage() {
    final field = _mounted.where((field) => field._onTop).lastOrNull;
    field?._focusAndSelect();
    return field != null;
  }

  @override
  State<FilterSearchField> createState() => _FilterSearchFieldState();
}

class _FilterSearchFieldState extends State<FilterSearchField> {
  late final _controller = TextEditingController(text: widget.value);
  final _focus = FocusNode();

  @override
  void initState() {
    super.initState();
    if (widget.value == null) FilterSearchField._mounted.add(this);
    if (widget.autofocus) {
      WidgetsBinding.instance.addPostFrameCallback((_) {
        if (mounted) _focusAndSelect();
      });
    }
  }

  @override
  void didUpdateWidget(FilterSearchField oldWidget) {
    super.didUpdateWidget(oldWidget);
    final value = widget.value;
    if (value != null && value != _controller.text) _controller.text = value;
  }

  @override
  void dispose() {
    FilterSearchField._mounted.remove(this);
    _focus.dispose();
    _controller.dispose();
    super.dispose();
  }

  /// Whether every route around the field, the shell's included, is the
  /// current one of its navigator.
  bool get _onTop {
    var route = ModalRoute.of(context);
    while (route != null) {
      if (!route.isCurrent) return false;
      final navigator = route.navigator;
      route = navigator == null ? null : ModalRoute.of(navigator.context);
    }
    return true;
  }

  void _focusAndSelect() {
    _focus.requestFocus();
    _controller.selection = TextSelection(
      baseOffset: 0,
      extentOffset: _controller.text.length,
    );
  }

  @override
  Widget build(BuildContext context) => SizedBox(
    width: widget.width,
    height: AppControlHeight.filter,
    child: TextField(
      controller: _controller,
      focusNode: _focus,
      onChanged: widget.onChanged,
      onSubmitted: switch (widget.onSubmitted) {
        final submit? => (_) => submit(),
        null => null,
      },
      style: context.filterControlStyle,
      textAlignVertical: TextAlignVertical.center,
      decoration: InputDecoration(
        labelText: widget.label,
        floatingLabelBehavior: FloatingLabelBehavior.always,
        hintText: widget.hint,
        hintStyle: context.filterControlStyle.copyWith(
          color: context.colors.muted,
        ),
        isDense: true,
        contentPadding: filterControlPadding,
        suffixIcon: Icon(
          Icons.search,
          size: AppIconSize.md,
          color: Theme.of(context).colorScheme.onSurfaceVariant,
        ),
        // The height also makes the drawn outline fill the control.
        suffixIconConstraints: const BoxConstraints(
          minWidth: _filterIconSlot,
          minHeight: AppControlHeight.filter,
        ),
      ),
    ),
  );
}

/// The filter of one table column, opened from an icon in its heading. Without
/// [options] it takes free text; more than five options get a search field.
/// A null [value] means "all"; the empty string is a value like any other.
class ColumnFilterButton extends StatefulWidget {
  const ColumnFilterButton({
    super.key,
    required this.label,
    required this.value,
    required this.onChanged,
    this.options,
  });

  final String label;
  final String? value;
  final Map<String, String>? options;
  final ValueChanged<String?> onChanged;

  @override
  State<ColumnFilterButton> createState() => _ColumnFilterButtonState();
}

class _ColumnFilterButtonState extends State<ColumnFilterButton> {
  static const _width = 260.0;
  static const _itemHeight = AppControlHeight.filter;
  static const _visibleItems = 7;

  final _menu = MenuController();
  String _query = '';

  @override
  Widget build(BuildContext context) {
    final active = widget.value != null;
    return MenuAnchor(
      controller: _menu,
      onOpen: () => setState(() => _query = ''),
      menuChildren: [
        SizedBox(
          width: _width,
          child: switch (widget.options) {
            null => _textField(),
            final options => _optionList(options),
          },
        ),
      ],
      builder: (context, menu, _) => AppIconButton.toggle(
        icon: active ? Icons.filter_alt : Icons.filter_alt_outlined,
        tooltip: '${widget.label} filtern',
        selected: active,
        onPressed: () => menu.isOpen ? menu.close() : menu.open(),
      ),
    );
  }

  Widget _textField() => Padding(
    padding: const EdgeInsets.all(AppSpacing.md),
    child: FilterSearchField.column(
      label: widget.label,
      value: widget.value ?? '',
      onChanged: (text) => widget.onChanged(text.trim().isEmpty ? null : text),
      autofocus: true,
      onSubmitted: _menu.close,
    ),
  );

  Widget _optionList(Map<String, String> options) {
    final query = _query.trim();
    final items = <({String? value, String label})>[
      if (query.isEmpty) (value: null, label: 'Alle'),
      for (final MapEntry(:key, :value) in options.entries)
        if (query.isEmpty || containsText(value, query))
          (value: key, label: value),
    ];
    return Column(
      mainAxisSize: MainAxisSize.min,
      children: [
        if (options.length > 5)
          Padding(
            padding: const EdgeInsets.all(AppSpacing.md),
            child: FilterSearchField.column(
              label: widget.label,
              value: _query,
              onChanged: (text) => setState(() => _query = text),
              width: _width,
              autofocus: true,
            ),
          ),
        if (items.isEmpty)
          Padding(
            padding: const EdgeInsets.all(AppSpacing.md),
            child: Text('Keine Treffer', style: context.smallText),
          )
        else
          SizedBox(
            width: _width,
            height: _itemHeight * math.min(items.length, _visibleItems),
            child: ListView.builder(
              // The menu around it already scrolls the primary controller.
              primary: false,
              padding: EdgeInsets.zero,
              itemExtent: _itemHeight,
              itemCount: items.length,
              itemBuilder: (context, index) => _option(items[index]),
            ),
          ),
      ],
    );
  }

  Widget _option(({String? value, String label}) option) {
    final selected = option.value == widget.value;
    return Semantics(
      selected: selected,
      child: MenuItemButton(
        // Hovering an option must not take the focus from the search field.
        requestFocusOnHover: false,
        trailingIcon: selected
            ? Icon(
                Icons.check,
                size: AppIconSize.sm,
                color: context.colors.teal,
              )
            : null,
        onPressed: () => widget.onChanged(option.value),
        child: SizedBox(
          width: _width - 72,
          child: Text(
            option.label,
            maxLines: 1,
            overflow: TextOverflow.ellipsis,
          ),
        ),
      ),
    );
  }
}

class FilterSearchSelect extends StatelessWidget {
  const FilterSearchSelect({
    super.key,
    required this.label,
    required this.value,
    required this.options,
    required this.onChanged,
    this.clearLabel = 'Alle',
    this.width = filterFieldWidth,
  });

  final String label;
  final String value;
  final double width;
  final Map<String, String> options;
  final ValueChanged<String> onChanged;

  /// The entry that clears the filter, e.g. „Alle Teams“.
  final String clearLabel;

  @override
  Widget build(BuildContext context) => SizedBox(
    width: width,
    child: SearchSelect<String>(
      dense: true,
      label: label,
      value: options.containsKey(value) ? value : null,
      options: options,
      clearLabel: clearLabel,
      onChanged: (v) => onChanged(v ?? ''),
    ),
  );
}

/// The collapsible „Filter“ card above a list or calendar: [children] are its
/// filter controls, a „N aktiv“ hint under the title shows how many of them
/// are set ([activeCount]) and „Zurücksetzen“ ([onReset]) clears them. The card
/// starts open while a filter is active.
class FilterPanel extends StatelessWidget {
  const FilterPanel({
    super.key,
    required this.activeCount,
    required this.onReset,
    required this.children,
  });

  final int activeCount;
  final VoidCallback onReset;
  final List<Widget> children;

  @override
  Widget build(BuildContext context) => Container(
    decoration: BoxDecoration(
      color: context.colors.paper,
      borderRadius: AppRadius.lg,
      border: Border.all(color: context.colors.border),
    ),
    child: ExpansionTile(
      shape: const Border(),
      collapsedShape: const Border(),
      leading: const Icon(Icons.filter_list, size: AppIconSize.md),
      title: const Text('Filter'),
      subtitle: activeCount > 0
          ? Text(
              '$activeCount aktiv',
              style: AppText.filterChip.copyWith(
                fontWeight: FontWeight.w700,
                color: context.colors.teal,
              ),
            )
          : null,
      initiallyExpanded: activeCount > 0,
      childrenPadding: const EdgeInsets.fromLTRB(
        AppSpacing.lg,
        0,
        AppSpacing.lg,
        AppSpacing.md,
      ),
      expandedAlignment: Alignment.centerLeft,
      children: [
        Wrap(
          spacing: AppSpacing.md,
          runSpacing: AppSpacing.md,
          crossAxisAlignment: WrapCrossAlignment.center,
          children: [
            ...children,
            if (activeCount > 0)
              AppButton.tertiary(
                label: 'Zurücksetzen',
                onPressed: onReset,
                size: ButtonSize.small,
              ),
          ],
        ),
      ],
    ),
  );
}

/// The ways to read the utilization.
enum UtilizationView {
  month('Monat'),
  twoWeeks('Zwei Wochen'),
  board('Planungstafel');

  const UtilizationView(this.label);
  final String label;
}

/// One choice of a [ViewSwitch]: the [value] it selects, its [label] and an
/// optional [icon].
class ViewSegment<T> {
  const ViewSegment(this.value, this.label, {this.icon});

  final T value;
  final String label;
  final IconData? icon;
}

/// Switches between views of one page: one segment per [segments] entry, the
/// one whose value equals [selected] highlighted, [onChanged] told the value
/// of a tapped segment. On a screen too narrow for the labels the switch
/// scales down instead of overflowing. Not for form inputs; they stay a
/// `SegmentedButton` inside their form.
class ViewSwitch<T> extends StatelessWidget {
  const ViewSwitch({
    super.key,
    required this.segments,
    required this.selected,
    required this.onChanged,
  });

  final List<ViewSegment<T>> segments;
  final T selected;
  final ValueChanged<T> onChanged;

  @override
  Widget build(BuildContext context) => FittedBox(
    fit: BoxFit.scaleDown,
    alignment: Alignment.centerLeft,
    child: SegmentedButton<T>(
      showSelectedIcon: false,
      style: SegmentedButton.styleFrom(
        minimumSize: const Size(0, AppControlHeight.viewSwitch),
      ),
      segments: [
        for (final segment in segments)
          ButtonSegment(
            value: segment.value,
            label: Text(segment.label),
            icon: segment.icon == null ? null : Icon(segment.icon),
          ),
      ],
      selected: {selected},
      onSelectionChanged: (selection) => onChanged(selection.single),
    ),
  );
}

/// Switches the utilization between the month, the two-week view and the
/// planning board.
class UtilizationViewSwitch extends StatelessWidget {
  const UtilizationViewSwitch({
    super.key,
    required this.view,
    required this.onChanged,
  });

  final UtilizationView view;
  final ValueChanged<UtilizationView> onChanged;

  @override
  Widget build(BuildContext context) => ViewSwitch<UtilizationView>(
    key: const Key('utilization-view'),
    segments: [for (final v in UtilizationView.values) ViewSegment(v, v.label)],
    selected: view,
    onChanged: onChanged,
  );
}

/// Steps through pairs of an odd and the following calendar week with previous
/// and next buttons and a "Heute" button; [weekA] and the value passed to
/// [onChanged] are the Mondays of week A. The label names both weeks.
class WeekPairStepper extends StatelessWidget {
  const WeekPairStepper({
    super.key,
    required this.weekA,
    required this.onChanged,
    this.enabled = true,
  });

  final DateTime weekA;
  final ValueChanged<DateTime> onChanged;
  final bool enabled;

  @override
  Widget build(BuildContext context) {
    final weekB = DateTime(weekA.year, weekA.month, weekA.day + 7);
    final sunday = DateTime(weekB.year, weekB.month, weekB.day + 6);
    return _StepperBar(
      keyPrefix: 'pair',
      previousTooltip: 'Vorheriges Wochenpaar',
      nextTooltip: 'Nächstes Wochenpaar',
      onPrevious: enabled ? () => onChanged(previousWeekPair(weekA)) : null,
      onToday: enabled ? () => onChanged(weekPairStart(DateTime.now())) : null,
      onNext: enabled ? () => onChanged(nextWeekPair(weekA)) : null,
      label:
          '${calendarWeekLabel(weekA)} und ${calendarWeekLabel(weekB)} · '
          '${dateRangeDe(weekA, sunday)}',
    );
  }
}
