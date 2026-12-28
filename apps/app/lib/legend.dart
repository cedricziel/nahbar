import 'package:material_ui/material_ui.dart';

import 'theme.dart';

/// One mark with its muted label. The constructor names the mark's shape:
/// [dot] for a category, [bar] and [outline] for the thin bars of a calendar
/// day, [swatch] for a shaded background and [badge] for a lettered cell.
class LegendEntry {
  const LegendEntry.dot(Color color, this.label)
    : _mark = _Mark.dot,
      _color = color,
      _letter = null;

  const LegendEntry.bar(Color color, this.label)
    : _mark = _Mark.bar,
      _color = color,
      _letter = null;

  const LegendEntry.outline(Color color, this.label)
    : _mark = _Mark.outline,
      _color = color,
      _letter = null;

  /// A filled square; [large] matches the size of a planner cell.
  const LegendEntry.swatch(Color color, this.label, {bool large = false})
    : _mark = large ? _Mark.largeSwatch : _Mark.swatch,
      _color = color,
      _letter = null;

  /// A planner cell with [letter]; [outlined] marks a request that is not
  /// approved yet.
  const LegendEntry.badge(
    String this._letter,
    Color color,
    this.label, {
    bool outlined = false,
  }) : _mark = outlined ? _Mark.outlinedBadge : _Mark.badge,
       _color = color;

  final String label;
  final _Mark _mark;
  final Color _color;
  final String? _letter;
}

enum _Mark { dot, bar, outline, swatch, largeSwatch, badge, outlinedBadge }

const _smallMark = 7.0;
const _barHeight = 5.0;
const _cellMark = 18.0;
const _outlineWidth = 1.2;
const _badgeOutlineWidth = 1.5;

/// A wrapping row of [LegendEntry]s under or beside a chart or calendar.
class Legend extends StatelessWidget {
  const Legend({super.key, required this.entries});
  final List<LegendEntry> entries;

  @override
  Widget build(BuildContext context) {
    return Wrap(
      spacing: AppSpacing.md,
      runSpacing: AppSpacing.xs,
      children: [for (final e in entries) _Entry(e)],
    );
  }
}

class _Entry extends StatelessWidget {
  const _Entry(this.entry);
  final LegendEntry entry;

  @override
  Widget build(BuildContext context) {
    return Row(
      mainAxisSize: MainAxisSize.min,
      children: [
        _mark(context),
        const SizedBox(width: AppSpacing.xs),
        Text(entry.label, style: context.smallText),
      ],
    );
  }

  Widget _mark(BuildContext context) {
    final color = entry._color;
    switch (entry._mark) {
      case _Mark.dot:
        return Container(
          width: _smallMark,
          height: _smallMark,
          decoration: BoxDecoration(color: color, shape: BoxShape.circle),
        );
      case _Mark.bar:
        return Container(width: _smallMark, height: _barHeight, color: color);
      case _Mark.outline:
        return Container(
          width: _smallMark,
          height: _barHeight,
          decoration: BoxDecoration(
            border: Border.all(color: color, width: _outlineWidth),
          ),
        );
      case _Mark.swatch:
        return Container(width: _smallMark, height: _smallMark, color: color);
      case _Mark.largeSwatch:
        return Container(width: _cellMark, height: _cellMark, color: color);
      case _Mark.badge:
        return Container(
          width: _cellMark,
          height: _cellMark,
          alignment: Alignment.center,
          decoration: BoxDecoration(color: color, borderRadius: AppRadius.sm),
          child: Text(
            entry._letter!,
            style: context.labelText.copyWith(color: context.colors.onAccent),
          ),
        );
      case _Mark.outlinedBadge:
        return Container(
          width: _cellMark,
          height: _cellMark,
          alignment: Alignment.center,
          decoration: BoxDecoration(
            borderRadius: AppRadius.sm,
            border: Border.all(color: color, width: _badgeOutlineWidth),
          ),
          child: Text(
            entry._letter!,
            style: context.labelText.copyWith(color: color),
          ),
        );
    }
  }
}
