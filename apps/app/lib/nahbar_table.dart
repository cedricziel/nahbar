import 'dart:math' as math;

import 'package:material_ui/material_ui.dart';

import 'buttons.dart';
import 'download.dart';
import 'filter_bar.dart';
import 'search_select.dart';
import 'theme.dart';
import 'widgets.dart';

/// Use a unique [id] per column. A null [compare] means an unsortable column.
/// A null [filterValue] disables filtering. With [filterValue] alone, options
/// come from the full input list. Supply [filterOptions] for fixed values,
/// using nonempty keys. [filterMatch] filters by typed text instead, for
/// values nobody picks from a list, such as a phone number; it gets the row and
/// the trimmed text, see `text_match.dart`.
/// [width] takes precedence over [flex] on wide layouts.
/// Neighbouring columns with the same [group] share a heading band above the
/// column headings; a narrow layout prefixes each label with its group.
/// Columns of one group must all have a [width] or all use [flex].
/// A [summary] puts a total under the column in the closing row of a wide
/// table; a narrow layout keeps the flat list of [NahbarTable.summary].
/// Cells read one default text style; [emphasis] marks the one primary column
/// of a table (ink, semibold). A [numeric] column right-aligns its heading,
/// cells and summary and sets figures of equal width, for amounts, kilometres,
/// hours and counts. A cell that must not wrap uses [EllipsisText].
class NahbarTableColumn<T> {
  const NahbarTableColumn({
    required this.id,
    required this.label,
    required this.cell,
    this.compare,
    this.filterValue,
    this.filterOptions,
    this.filterMatch,
    this.alignment,
    this.width,
    this.flex = 1,
    this.group,
    this.summary,
    this.numeric = false,
    this.emphasis = false,
    this.shortLabel,
  }) : assert(
         filterMatch == null || (filterValue == null && filterOptions == null),
         'A column filters by text or by options, not both',
       );

  /// The trailing column of row actions: no heading, not sortable, and a fixed
  /// [width] with the actions aligned at the start, so they begin at the same
  /// x in every row. An action that is only an icon needs a tooltip.
  factory NahbarTableColumn.actions({
    String id = 'actions',
    required double width,
    required Widget Function(BuildContext, T) cell,
  }) => NahbarTableColumn(id: id, label: '', width: width, cell: cell);

  final String id;
  final String label;
  final Widget Function(BuildContext, T) cell;
  final Comparator<T>? compare;
  final String Function(T)? filterValue;
  final Map<String, String>? filterOptions;
  final bool Function(T row, String query)? filterMatch;

  /// Defaults to the start, or to the end for a [numeric] column.
  final AlignmentGeometry? alignment;
  final double? width;
  final int flex;
  final String? group;
  final String? Function(List<T> rows)? summary;
  final bool numeric;
  final bool emphasis;

  /// Heading of a column too narrow for its [label], which the tooltip then
  /// spells out.
  final String? shortLabel;

  bool get filterable => filterValue != null || filterMatch != null;

  /// Whether [row] passes the column's filter set to [filter].
  bool matches(T row, String filter) =>
      filterMatch?.call(row, filter.trim()) ?? filterValue!(row) == filter;

  AlignmentGeometry get cellAlignment =>
      alignment ?? (numeric ? Alignment.centerRight : Alignment.centerLeft);

  /// Text style of the cells, over the ink colour of the theme.
  TextStyle textStyle(BuildContext context) =>
      (emphasis ? AppText.cellEmphasis : AppText.cell)
          .merge(numeric ? AppText.numeric : null)
          .copyWith(color: context.colors.ink);

  /// The label with its group in front, for layouts without a heading band.
  String get fullLabel => group == null ? label : '$group · $label';
}

/// A scrollable table for a bounded viewport. [pageFilter] combines with the
/// column filters. [summary] and [export] receive all matching rows in display
/// order, including rows that have yet to scroll into view. A wide layout puts
/// the totals of [NahbarTableColumn.summary] under their columns when any
/// column has one, else it lists [summary]; a narrow layout always lists it.
///
/// [pageFilters] always show above the table. On a wide layout each column
/// filter opens from an icon in its heading. In the narrow layout (below
/// [minTableWidth]) they stand above the cards, and two or more column filters
/// that likely need a second row fold behind a „Filter“ button.
class NahbarTable<T> extends StatefulWidget {
  const NahbarTable({
    super.key,
    required this.columns,
    required this.rows,
    required this.title,
    required this.summary,
    required this.empty,
    this.subtitle,
    this.headerBuilder,
    this.footer,
    this.pageFilters = const [],
    this.pageFilter,
    this.export,
    this.exportLabel = 'Export',
    this.exportSave,
    this.onRowTap,
    this.loading = false,
    this.error,
    this.initialSort,
    this.initialAscending = true,
    this.initialFilters = const {},
    this.pageSize = 50,
    this.minTableWidth = 900,
  }) : assert(pageSize > 0);

  final List<NahbarTableColumn<T>> columns;
  final List<T> rows;
  final String title;
  final String? subtitle;
  final List<String> Function(List<T>) summary;
  final EmptyState empty;

  /// Use the supplied button in the page header. Without a header builder, the
  /// button appears with the table controls.
  final Widget Function(BuildContext, List<T>, ExportButton?)? headerBuilder;

  /// Content below the table card that scrolls with the page, such as a note or
  /// a card. With a footer the summary closes the card in the scrolling content
  /// (the page continues below the table); without one it stays pinned to the
  /// bottom of the viewport or, on a short list, directly below the rows.
  final Widget? footer;
  final List<Widget> pageFilters;
  final bool Function(T)? pageFilter;
  final Download Function(List<T>)? export;
  final String exportLabel;

  /// Overrides the default session's file saver.
  final Future<void> Function(Download)? exportSave;
  final void Function(BuildContext, T)? onRowTap;
  final bool loading;
  final LoadError? error;

  /// Defaults to the first sortable column.
  final String? initialSort;
  final bool initialAscending;

  /// Column filters set when the table appears, by column id and filter value.
  final Map<String, String> initialFilters;
  final int pageSize;
  final double minTableWidth;

  @override
  State<NahbarTable<T>> createState() => _NahbarTableState<T>();
}

class _NahbarTableState<T> extends State<NahbarTable<T>> {
  /// Narrowest a column filter gets in the unfolded grid of a narrow table.
  static const _minControlWidth = 140.0;

  final _scroll = ScrollController();
  late final _filters = <String, String>{...widget.initialFilters};
  late String? _sortId = widget.initialSort;
  late bool _ascending = widget.initialAscending;
  late int _limit = widget.pageSize;
  int _resultCount = 0;
  bool _filtersOpen = false;

  @override
  void initState() {
    super.initState();
    _scroll.addListener(_loadMore);
  }

  @override
  void dispose() {
    _scroll.dispose();
    super.dispose();
  }

  @override
  void didUpdateWidget(NahbarTable<T> oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (widget.pageSize != oldWidget.pageSize) _limit = widget.pageSize;
    _filters.removeWhere(
      (id, _) => !widget.columns.any((col) => col.id == id && col.filterable),
    );
  }

  void _loadMore() {
    if (_limit < _resultCount && _scroll.position.extentAfter < 320) {
      setState(() => _limit += widget.pageSize);
    }
  }

  void _setFilter(String id, String? value) {
    setState(() {
      if (value == null) {
        _filters.remove(id);
      } else {
        _filters[id] = value;
      }
      _limit = widget.pageSize;
    });
  }

  NahbarTableColumn<T>? get _sortColumn {
    final sortable = widget.columns.where((column) => column.compare != null);
    return sortable.where((column) => column.id == _sortId).firstOrNull ??
        sortable.firstOrNull;
  }

  List<T> _displayRows(NahbarTableColumn<T>? sortColumn) {
    final pageFilter = widget.pageFilter;
    final activeColumns = widget.columns.where(
      (column) => _filters.containsKey(column.id),
    );
    final indexed = widget.rows.indexed
        .where(
          (entry) =>
              (pageFilter?.call(entry.$2) ?? true) &&
              activeColumns.every(
                (column) => column.matches(entry.$2, _filters[column.id]!),
              ),
        )
        .toList();
    final compare = sortColumn?.compare;
    if (compare != null) {
      indexed.sort((a, b) {
        final order = _ascending ? compare(a.$2, b.$2) : compare(b.$2, a.$2);
        return order == 0 ? a.$1.compareTo(b.$1) : order;
      });
    }
    return List.unmodifiable(indexed.map((entry) => entry.$2));
  }

  Map<String, String> _options(NahbarTableColumn<T> column) {
    if (column.filterMatch != null) return const {};
    final fixed = column.filterOptions;
    if (fixed != null) return fixed;
    final value = column.filterValue!;
    final values = widget.rows.map(value).toSet().toList()
      ..sort((a, b) => a.toLowerCase().compareTo(b.toLowerCase()));
    return {
      for (final option in values)
        option: option.isEmpty ? 'Ohne Angabe' : option,
    };
  }

  Widget _filterControl(
    NahbarTableColumn<T> column,
    Map<String, String> options,
    double width,
  ) {
    final value = _filters[column.id];
    final key = ValueKey(column.id);
    if (column.filterMatch != null) {
      return FilterSearchField.column(
        key: key,
        width: width,
        label: column.label,
        value: value ?? '',
        onChanged: (text) =>
            _setFilter(column.id, text.trim().isEmpty ? null : text),
      );
    }
    if (column.filterOptions != null && options.length <= 5) {
      return FilterDropdown(
        key: key,
        width: width,
        label: column.label,
        value: value ?? '',
        options: options,
        onChanged: (value) =>
            _setFilter(column.id, value.isEmpty ? null : value),
      );
    }
    return SizedBox(
      key: key,
      width: width,
      child: SearchSelect<String>(
        dense: true,
        label: column.label,
        value: value,
        options: options,
        clearLabel: 'Alle',
        onChanged: (value) => _setFilter(column.id, value),
      ),
    );
  }

  /// Heading of a wide column with its filter; the icon goes before the label
  /// of a [NahbarTableColumn.numeric] column, which stays flush with its cells.
  Widget _filterHeading(
    NahbarTableColumn<T> column,
    Map<String, String>? options,
  ) {
    final heading = _heading(column, compact: false);
    if (options == null) return heading;
    final filter = ColumnFilterButton(
      key: ValueKey('filter-${column.id}'),
      label: column.fullLabel,
      value: _filters[column.id],
      options: column.filterMatch == null ? options : null,
      onChanged: (value) => _setFilter(column.id, value),
    );
    return Row(
      mainAxisSize: MainAxisSize.min,
      // Keeps a tap on the filter from landing on the sort target.
      spacing: AppSpacing.xs,
      children: [
        if (column.numeric) filter,
        Flexible(child: heading),
        if (!column.numeric) filter,
      ],
    );
  }

  Widget _heading(NahbarTableColumn<T> column, {required bool compact}) {
    final label = compact ? column.fullLabel : column.label.toUpperCase();
    final text = EllipsisText(
      label,
      style: context.labelText,
      shortText: compact ? null : column.shortLabel?.toUpperCase(),
      tooltip: column.fullLabel,
    );
    if (column.compare == null) return text;
    final active = _sortColumn == column;
    final direction = _ascending ? 'aufsteigend' : 'absteigend';
    return Semantics(
      selected: active,
      value: active ? direction : null,
      child: InkWell(
        key: ValueKey('sort-${column.id}'),
        onTap: () => setState(() {
          _ascending = !active || !_ascending;
          _sortId = column.id;
          _limit = widget.pageSize;
        }),
        child: Padding(
          padding: const EdgeInsets.symmetric(vertical: 10),
          child: Row(
            mainAxisSize: MainAxisSize.min,
            children: [
              Flexible(child: text),
              if (active) ...[
                const SizedBox(width: AppSpacing.xs),
                Icon(
                  _ascending ? Icons.arrow_upward : Icons.arrow_downward,
                  size: 14,
                ),
              ],
            ],
          ),
        ),
      ),
    );
  }

  bool _isLast(NahbarTableColumn<T> column) =>
      identical(column, widget.columns.last);

  /// One cell of a row. The gap to the next cell lies inside the cell, so a
  /// heading band over several columns spans exactly their cells.
  Widget _cell(NahbarTableColumn<T> column, Widget child) {
    final gap = _isLast(column) ? 0.0 : AppTable.columnGap;
    final content = Padding(
      padding: EdgeInsetsDirectional.only(end: gap),
      child: Align(alignment: column.cellAlignment, child: child),
    );
    final width = column.width;
    return width == null
        ? Expanded(flex: column.flex, child: content)
        : SizedBox(width: width + gap, child: content);
  }

  Widget _cellContent(
    NahbarTableColumn<T> column,
    BuildContext context,
    T row,
  ) => DefaultTextStyle.merge(
    style: column.textStyle(context),
    maxLines: 1,
    overflow: TextOverflow.ellipsis,
    textAlign: column.numeric ? TextAlign.end : null,
    child: column.cell(context, row),
  );

  /// With [last], the divider under the row is left to the summary row.
  Widget _row(
    BuildContext context,
    T row, {
    required bool compact,
    required bool last,
  }) {
    final onTap = widget.onRowTap;
    final tap = onTap == null ? null : () => onTap(context, row);
    if (compact) {
      return MobileCard(
        onTap: tap,
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          spacing: AppSpacing.sm,
          children: [
            for (final column in widget.columns)
              Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  if (column.label.isNotEmpty)
                    Text(column.fullLabel, style: context.labelText),
                  Align(
                    alignment: Alignment.centerLeft,
                    child: DefaultTextStyle.merge(
                      style: column.textStyle(context),
                      child: column.cell(context, row),
                    ),
                  ),
                ],
              ),
          ],
        ),
      );
    }
    return Material(
      type: MaterialType.transparency,
      child: InkWell(
        onTap: tap,
        child: Container(
          padding: const EdgeInsets.symmetric(
            horizontal: _rowInset,
            vertical: 11,
          ),
          decoration: BoxDecoration(
            border: Border(bottom: last ? BorderSide.none : _edge(context)),
          ),
          child: Row(
            children: [
              for (final column in widget.columns)
                _cell(column, _cellContent(column, context, row)),
            ],
          ),
        ),
      ),
    );
  }

  /// Whether two or more column filters likely need a second row of [width];
  /// counts every page filter as [filterFieldWidth] wide.
  bool _overflowsRow(double width, int columnFilters) {
    final controls = widget.pageFilters.length + columnFilters;
    return columnFilters > 1 &&
        controls * (filterFieldWidth + AppSpacing.sm) - AppSpacing.sm > width;
  }

  /// Fills [width] with as many equal columns as fit, at most four.
  double _foldedControlWidth(double width) {
    const gap = AppSpacing.sm;
    final columns = ((width + gap) / (_minControlWidth + gap)).floor().clamp(
      1,
      4,
    );
    return ((width - gap * (columns - 1)) / columns).floorToDouble();
  }

  /// The title, filters and export button in a card [width] wide.
  Widget _controls(
    Map<NahbarTableColumn<T>, Map<String, String>> options,
    ExportButton? export,
    double width, {
    required bool compact,
  }) {
    final folds = compact && _overflowsRow(width, options.length);
    final columnFilters = [
      if (compact)
        for (final entry in options.entries)
          _filterControl(
            entry.key,
            entry.value,
            folds ? _foldedControlWidth(width) : filterFieldWidth,
          ),
    ];
    final chips = [
      for (final entry in options.entries)
        if (_filters[entry.key.id] case final value?)
          InputChip(
            label: Text(
              '${entry.key.label}: ${entry.value[value] ?? value}',
              overflow: TextOverflow.ellipsis,
            ),
            deleteButtonTooltipMessage: '${entry.key.label} zurücksetzen',
            onDeleted: () => _setFilter(entry.key.id, null),
          ),
    ];
    final controls = [
      ...widget.pageFilters,
      if (folds)
        MergeSemantics(
          child: Semantics(
            expanded: _filtersOpen,
            child: AppButton.secondary(
              key: const Key('table-filters'),
              icon: _filtersOpen ? Icons.expand_less : Icons.filter_list,
              label: _filters.isEmpty
                  ? 'Filter'
                  : 'Filter (${_filters.length})',
              onPressed: () => setState(() => _filtersOpen = !_filtersOpen),
            ),
          ),
        )
      else
        ...columnFilters,
      if (export != null) export,
      // In one line with the page filters, so an open column filter stays put.
      if (!compact) ...chips,
    ];
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(widget.title, style: AppText.h3),
        if (widget.subtitle case final subtitle?)
          Text(subtitle, style: context.smallText),
        if (controls.isNotEmpty) ...[
          const SizedBox(height: AppSpacing.md),
          Wrap(
            spacing: AppSpacing.sm,
            runSpacing: AppSpacing.sm,
            crossAxisAlignment: WrapCrossAlignment.center,
            children: controls,
          ),
        ],
        if (folds && _filtersOpen) ...[
          const SizedBox(height: AppSpacing.md),
          Wrap(
            spacing: AppSpacing.sm,
            runSpacing: AppSpacing.md,
            children: columnFilters,
          ),
        ],
        if (compact && chips.isNotEmpty) ...[
          const SizedBox(height: AppSpacing.sm),
          Wrap(
            spacing: AppSpacing.sm,
            runSpacing: AppSpacing.sm,
            children: chips,
          ),
        ],
      ],
    );
  }

  /// The heading band over runs of neighbouring columns of one group.
  Widget _groupBand() {
    final runs = <List<NahbarTableColumn<T>>>[];
    for (final column in widget.columns) {
      if (runs.isNotEmpty && runs.last.last.group == column.group) {
        runs.last.add(column);
      } else {
        runs.add([column]);
      }
    }
    return Row(
      children: [
        for (final run in runs)
          if (run.first.group case final group?)
            _groupCell(run, group, last: _isLast(run.last))
          else
            for (final column in run) _cell(column, const SizedBox.shrink()),
      ],
    );
  }

  Widget _groupCell(
    List<NahbarTableColumn<T>> run,
    String group, {
    required bool last,
  }) {
    assert(
      run.every(
        (column) => (column.width == null) == (run.first.width == null),
      ),
      'Columns of group "$group" mix a fixed width with flex',
    );
    final gap = last ? 0.0 : AppTable.columnGap;
    final label = Padding(
      padding: EdgeInsetsDirectional.only(end: gap),
      child: Container(
        key: ValueKey('group-$group'),
        padding: const EdgeInsets.only(top: AppSpacing.sm),
        decoration: BoxDecoration(border: Border(bottom: _edge(context))),
        child: EllipsisText(group, style: context.labelText),
      ),
    );
    final width = run.first.width;
    return width == null
        ? Expanded(
            flex: run.fold<int>(0, (sum, column) => sum + column.flex),
            child: label,
          )
        : SizedBox(
            width:
                run.fold<double>(0, (sum, column) => sum + column.width!) +
                AppTable.columnGap * (run.length - 1) +
                gap,
            child: label,
          );
  }

  Widget _columnHeaders(
    Map<NahbarTableColumn<T>, Map<String, String>> options, {
    required bool compact,
  }) {
    if (compact) {
      return Wrap(
        spacing: AppSpacing.md,
        children: [
          for (final column in widget.columns)
            if (column.compare != null) _heading(column, compact: true),
        ],
      );
    }
    final headings = Row(
      children: [
        for (final column in widget.columns)
          _cell(column, _filterHeading(column, options[column])),
      ],
    );
    return widget.columns.any((column) => column.group != null)
        ? Column(children: [_groupBand(), headings])
        : headings;
  }

  Widget _summaryContent(List<T> rows, {required bool compact}) {
    if (!compact && widget.columns.any((column) => column.summary != null)) {
      return Row(
        children: [
          for (final column in widget.columns)
            _cell(
              column,
              EllipsisText(
                column.summary?.call(rows) ?? '',
                style: context.labelText.merge(
                  column.numeric ? AppText.numeric : null,
                ),
              ),
            ),
        ],
      );
    }
    return Wrap(
      spacing: AppSpacing.lg,
      runSpacing: AppSpacing.xs,
      children: [
        for (final text in widget.summary(rows))
          Text(text, style: context.labelText),
      ],
    );
  }

  @override
  Widget build(BuildContext context) {
    final ready = !widget.loading && widget.error == null;
    final rows = ready ? _displayRows(_sortColumn) : List<T>.empty();
    _resultCount = rows.length;
    final export = widget.export;
    final button = export == null
        ? null
        : ExportButton(
            file: rows.isEmpty ? null : () => export(rows),
            label: widget.exportLabel,
            save: widget.exportSave,
          );
    final options = {
      for (final column in widget.columns)
        if (column.filterable) column: _options(column),
    };
    final header = widget.headerBuilder?.call(context, rows, button);
    final empty = switch (widget) {
      NahbarTable(loading: true) => const LoadingState(),
      NahbarTable(error: final error?) => error,
      _ => widget.empty,
    };
    return LayoutBuilder(
      builder: (context, constraints) {
        final compact = constraints.maxWidth < widget.minTableWidth;
        final padding = context.pageGutter;
        final controls = _controls(
          options,
          header == null ? button : null,
          constraints.maxWidth - 2 * (padding + _cardInset),
          compact: compact,
        );
        final summary = ready
            ? _SummaryRow(child: _summaryContent(rows, compact: compact))
            : null;
        final pinned = summary != null && widget.footer == null;
        final inScroll = summary != null && widget.footer != null;
        return Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Flexible(
              fit: pinned ? FlexFit.loose : FlexFit.tight,
              child: CustomScrollView(
                controller: _scroll,
                shrinkWrap: pinned,
                slivers: [
                  SliverPadding(
                    padding: EdgeInsets.fromLTRB(
                      padding,
                      padding,
                      padding,
                      pinned ? 0 : padding,
                    ),
                    sliver: SliverMainAxisGroup(
                      slivers: [
                        if (header != null) SliverToBoxAdapter(child: header),
                        _dataTableShell(
                          context,
                          controls,
                          // The headings of a wide table hold its filters, so
                          // they stay when no row matches.
                          rows.isEmpty &&
                                  (compact || !ready || widget.rows.isEmpty)
                              ? null
                              : _columnHeaders(options, compact: compact),
                          rows.isEmpty
                              ? SliverToBoxAdapter(child: empty)
                              : SliverList.builder(
                                  itemCount: math.min(_limit, rows.length),
                                  itemBuilder: (context, index) => _row(
                                    context,
                                    rows[index],
                                    compact: compact,
                                    last:
                                        summary != null &&
                                        index == rows.length - 1,
                                  ),
                                ),
                          closed: summary != null,
                        ),
                        if (inScroll) SliverToBoxAdapter(child: summary),
                        if (widget.footer case final footer?)
                          SliverPadding(
                            padding: const EdgeInsets.only(top: AppSpacing.lg),
                            sliver: SliverToBoxAdapter(child: footer),
                          ),
                      ],
                    ),
                  ),
                ],
              ),
            ),
            if (pinned)
              SafeArea(
                top: false,
                child: Padding(
                  padding: EdgeInsets.fromLTRB(padding, 0, padding, padding),
                  child: summary,
                ),
              ),
          ],
        );
      },
    );
  }
}

const _rowInset = AppSpacing.lg;
const _cardInset = AppSpacing.lg;
BorderSide _edge(BuildContext context) =>
    BorderSide(color: context.colors.border);
final _topRadius = BorderRadius.vertical(top: AppRadius.xl.topLeft);
final _bottomRadius = BorderRadius.vertical(bottom: AppRadius.xl.bottomLeft);

/// The table card. With [closed] the summary row continues it below, so the
/// shell leaves out its bottom edge, corners and padding.
Widget _dataTableShell(
  BuildContext context,
  Widget controls,
  Widget? header,
  Widget rows, {
  required bool closed,
}) => DecoratedSliver(
  decoration: BoxDecoration(
    color: context.colors.surface,
    borderRadius: closed ? _topRadius : AppRadius.xl,
    border: Border(
      top: _edge(context),
      left: _edge(context),
      right: _edge(context),
      bottom: closed ? BorderSide.none : _edge(context),
    ),
  ),
  sliver: SliverPadding(
    padding: EdgeInsets.fromLTRB(
      _cardInset,
      _cardInset,
      _cardInset,
      closed ? 0 : _cardInset,
    ),
    sliver: SliverMainAxisGroup(
      slivers: [
        SliverToBoxAdapter(child: controls),
        const SliverToBoxAdapter(child: SizedBox(height: AppSpacing.md)),
        if (header != null)
          SliverToBoxAdapter(
            child: Material(
              color: context.colors.paper,
              borderRadius: AppRadius.md,
              child: Padding(
                padding: const EdgeInsets.symmetric(horizontal: _rowInset),
                child: header,
              ),
            ),
          ),
        rows,
      ],
    ),
  ),
);

/// The last line of the card: sums over the filtered rows on the paper colour
/// of the column headings, under a divider, with the card's bottom corners.
class _SummaryRow extends StatelessWidget {
  const _SummaryRow({required this.child});

  final Widget child;

  @override
  Widget build(BuildContext context) => DecoratedBox(
    decoration: BoxDecoration(
      color: context.colors.paper,
      borderRadius: _bottomRadius,
      border: Border.fromBorderSide(_edge(context)),
    ),
    child: Padding(
      padding: const EdgeInsets.symmetric(
        horizontal: _cardInset + _rowInset,
        vertical: AppSpacing.md,
      ),
      child: child,
    ),
  );
}
