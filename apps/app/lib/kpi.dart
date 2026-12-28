import 'package:material_ui/material_ui.dart';

import 'theme.dart';

/// How a [KpiCard] arranges its parts.
enum KpiLayout {
  /// Icon tile (and delta) on top, then the value, the label and the footnote.
  stacked,

  /// Icon tile left of the value and the label, the footnote below. Smaller
  /// number, for everything below the wide width and dense spots.
  compact,
}

/// Where a [KpiDelta] points.
enum KpiDirection { up, down, flat }

/// The change of a statistic against an earlier value.
///
/// Only show one when the data carries a real comparison; [comparison] names
/// it („ggü. Vormonat“) and appears as a tooltip.
class KpiDelta {
  const KpiDelta({
    required this.text,
    required this.direction,
    this.goodWhenUp = true,
    this.comparison,
  });

  /// The change as shown, e.g. „+4,5 h“.
  final String text;
  final KpiDirection direction;

  /// Whether an increase is good news. Set `false` for statistics such as
  /// open invoices, where a falling number is the good direction.
  final bool goodWhenUp;

  /// What the change is measured against, e.g. „ggü. Vormonat“.
  final String? comparison;

  /// Whether the change is good (`true`), bad (`false`) or neutral (`null`).
  bool? get isGood => switch (direction) {
    KpiDirection.flat => null,
    KpiDirection.up => goodWhenUp,
    KpiDirection.down => !goodWhenUp,
  };
}

/// Passes the layout of the enclosing [KpiGrid] to its cards.
class _KpiLayoutScope extends InheritedWidget {
  const _KpiLayoutScope({required this.layout, required super.child});
  final KpiLayout layout;

  static KpiLayout? maybeOf(BuildContext context) =>
      context.dependOnInheritedWidgetOfExactType<_KpiLayoutScope>()?.layout;

  @override
  bool updateShouldNotify(_KpiLayoutScope old) => layout != old.layout;
}

/// One statistic. Lay several out with [KpiGrid], never in a `Wrap`.
class KpiCard extends StatelessWidget {
  const KpiCard({
    super.key,
    required this.label,
    required this.value,
    this.icon,
    this.color,
    this.delta,
    this.footnote,
    this.info,
    this.layout,
    this.warning = false,
    this.onTap,
  });
  final String label;
  final String value;

  /// Shown in a tile; without it the card has no icon tile.
  final IconData? icon;

  /// Tints the icon tile, the primary colour when omitted.
  final Color? color;
  final KpiDelta? delta;
  final String? footnote;

  /// Definition of the statistic, shown as a tooltip on an info icon behind
  /// the label. For what a number means, not for what is essential to read it.
  final String? info;

  /// The layout. When omitted the enclosing [KpiGrid] decides, else
  /// [KpiLayout.stacked].
  final KpiLayout? layout;

  /// Tints the card as a warning, e.g. a forecast that does not reach year end.
  final bool warning;

  /// Makes the card a link.
  final VoidCallback? onTap;

  @override
  Widget build(BuildContext context) {
    final compact =
        (layout ?? _KpiLayoutScope.maybeOf(context) ?? KpiLayout.stacked) ==
        KpiLayout.compact;
    final tile = icon == null
        ? null
        : _IconTile(icon!, color ?? Theme.of(context).colorScheme.primary);
    final chip = delta == null ? null : _DeltaBadge(delta!);
    final inlineChip = chip != null && (compact || tile == null);
    final number = _number(
      compact ? AppText.kpiValueCompact : AppText.kpiValue,
    );
    final text = Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        if (inlineChip)
          Wrap(
            spacing: AppSpacing.sm,
            runSpacing: AppSpacing.xs,
            crossAxisAlignment: WrapCrossAlignment.center,
            children: [number, chip],
          )
        else
          number,
        const SizedBox(height: AppSpacing.xs),
        _labelRow(context),
      ],
    );
    final colors = context.colors;
    return Material(
      color: warning ? colors.roseSoft : colors.surface,
      shape: RoundedRectangleBorder(
        borderRadius: AppRadius.xl,
        side: BorderSide(color: warning ? colors.rose : colors.border),
      ),
      child: InkWell(
        onTap: onTap,
        borderRadius: AppRadius.xl,
        child: Padding(
          padding: EdgeInsets.all(compact ? AppSpacing.md : AppSpacing.lg),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              if (compact)
                Row(
                  children: [
                    if (tile != null) ...[
                      tile,
                      const SizedBox(width: AppSpacing.md),
                    ],
                    Expanded(child: text),
                  ],
                )
              else ...[
                if (tile != null) ...[
                  Row(
                    children: [
                      tile,
                      const Spacer(),
                      if (!inlineChip && chip != null) chip,
                    ],
                  ),
                  const SizedBox(height: AppSpacing.lg),
                ],
                text,
              ],
              if (footnote != null) ...[
                const SizedBox(height: AppSpacing.sm),
                Text(footnote!, style: context.smallText),
              ],
            ],
          ),
        ),
      ),
    );
  }

  /// The value, scaled down rather than clipped when a column is very narrow.
  Widget _number(TextStyle style) => FittedBox(
    fit: BoxFit.scaleDown,
    alignment: AlignmentDirectional.centerStart,
    child: Text(value, style: style),
  );

  Widget _labelRow(BuildContext context) => Row(
    children: [
      Flexible(child: Text(label, style: context.smallText)),
      if (info != null) ...[
        const SizedBox(width: AppSpacing.xs),
        Tooltip(
          message: info,
          triggerMode: TooltipTriggerMode.tap,
          child: Semantics(
            label: 'Erläuterung zu $label',
            child: Icon(
              Icons.info_outline,
              size: AppIconSize.sm,
              color: context.colors.muted,
            ),
          ),
        ),
      ],
    ],
  );
}

class _IconTile extends StatelessWidget {
  const _IconTile(this.icon, this.color);
  final IconData icon;
  final Color color;

  @override
  Widget build(BuildContext context) => Container(
    width: AppIconSize.tile,
    height: AppIconSize.tile,
    decoration: BoxDecoration(
      color: color.withValues(alpha: 0.12),
      borderRadius: AppRadius.md,
    ),
    child: Icon(icon, size: AppIconSize.lg, color: color),
  );
}

class _DeltaBadge extends StatelessWidget {
  const _DeltaBadge(this.delta);
  final KpiDelta delta;

  @override
  Widget build(BuildContext context) {
    final colors = context.colors;
    final (color, background) = switch (delta.isGood) {
      true => (colors.green, colors.greenSoft),
      false => (colors.rose, colors.roseSoft),
      null => (colors.muted, colors.border),
    };
    final chip = Container(
      padding: const EdgeInsets.symmetric(
        horizontal: AppSpacing.sm,
        vertical: AppSpacing.xs,
      ),
      decoration: BoxDecoration(
        color: background,
        borderRadius: AppRadius.pill,
      ),
      child: Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          Icon(
            switch (delta.direction) {
              KpiDirection.up => Icons.arrow_upward,
              KpiDirection.down => Icons.arrow_downward,
              KpiDirection.flat => Icons.remove,
            },
            size: AppIconSize.sm,
            color: color,
          ),
          const SizedBox(width: AppSpacing.xs),
          Text(delta.text, style: context.labelText.copyWith(color: color)),
        ],
      ),
    );
    final comparison = delta.comparison;
    if (comparison == null) return chip;
    return Tooltip(
      message: comparison,
      triggerMode: TooltipTriggerMode.tap,
      child: chip,
    );
  }
}

/// Statistics in rows of equal height.
///
/// The column count follows the width the grid gets: four when each card keeps
/// [fourColumnCardWidth], three from [compactWidth], else two, and fewer when a
/// card would drop below [minCardWidth]. Below [wideWidth] the cards turn
/// [KpiLayout.compact]. A short last row keeps the column width.
class KpiGrid extends StatelessWidget {
  const KpiGrid({super.key, required this.cards});
  final List<KpiCard> cards;

  /// Narrowest a card may get before the grid drops a column.
  static const minCardWidth = 150.0;

  /// Narrowest a card may get in a row of four.
  static const fourColumnCardWidth = 190.0;

  /// The number of columns for a grid [width] pixels wide.
  static int columnsFor(double width) {
    final gap = _gapFor(width);
    var columns = width >= fourColumnCardWidth * 4 + gap * 3
        ? 4
        : width >= compactWidth
        ? 3
        : 2;
    while (columns > 1 &&
        (width - gap * (columns - 1)) / columns < minCardWidth) {
      columns--;
    }
    return columns;
  }

  static double _gapFor(double width) =>
      width < wideWidth ? AppSpacing.md : AppSpacing.lg;

  @override
  Widget build(BuildContext context) {
    if (cards.isEmpty) return const SizedBox.shrink();
    return LayoutBuilder(
      builder: (context, constraints) {
        final width = constraints.maxWidth;
        final gap = _gapFor(width);
        final columns = columnsFor(width);
        return _KpiLayoutScope(
          layout: width < wideWidth ? KpiLayout.compact : KpiLayout.stacked,
          child: Column(
            mainAxisSize: MainAxisSize.min,
            spacing: gap,
            children: [
              for (var start = 0; start < cards.length; start += columns)
                IntrinsicHeight(
                  child: Row(
                    crossAxisAlignment: CrossAxisAlignment.stretch,
                    spacing: gap,
                    children: [
                      for (var i = start; i < start + columns; i++)
                        Expanded(
                          child: i < cards.length
                              ? cards[i]
                              : const SizedBox.shrink(),
                        ),
                    ],
                  ),
                ),
            ],
          ),
        );
      },
    );
  }
}
