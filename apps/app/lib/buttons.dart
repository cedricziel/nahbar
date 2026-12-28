import 'package:material_ui/material_ui.dart';

import 'theme.dart';

/// How big a button is: [small] for dense toolbars and table rows, [medium]
/// for pages and dialogs, [large] for touch-first flows such as the field app.
enum ButtonSize {
  small(AppButtonSize.small),
  medium(AppButtonSize.medium),
  large(AppButtonSize.large);

  const ButtonSize(this.metrics);

  /// The measurements of this size, defined in `theme.dart`.
  final AppButtonMetrics metrics;
}

/// What a button means beyond its kind: [normal], [destructive] for deleting,
/// rejecting or withdrawing, [warning] for an action that ends something
/// running, [onDark] on a dark teal surface such as the sidebar and the field
/// app's header, [onAccent] on a teal fill such as a banner.
enum ButtonTone { normal, destructive, warning, onDark, onAccent }

enum _Kind { primary, secondary, tertiary }

/// The colour of a label or glyph in [tone]; [normal] is the colour of the
/// normal tone, which differs by kind.
Color _toneColor(NahbarPalette colors, ButtonTone tone, Color normal) =>
    switch (tone) {
      ButtonTone.normal => normal,
      ButtonTone.destructive => colors.rose,
      ButtonTone.warning => colors.amber,
      ButtonTone.onDark => colors.onSidebarStrong,
      ButtonTone.onAccent => colors.onAccent,
    };

/// A text button in one of three kinds: [AppButton.primary] (filled) for the
/// one main action of a view or dialog, [AppButton.secondary] (outlined) for
/// alternatives, [AppButton.tertiary] (text) for low emphasis and a dialog's
/// cancel. They render a Material [FilledButton], [OutlinedButton] or
/// [TextButton], so finders by type keep working.
///
/// [busy] shows a spinner in place of the icon and disables the button until
/// the work is done. [expand] stretches the button over the available width.
/// A [key] goes to the Material button, not to this wrapper.
class AppButton extends StatelessWidget {
  const AppButton.primary({
    Key? key,
    required this.label,
    required this.onPressed,
    this.icon,
    this.size = ButtonSize.medium,
    this.tone = ButtonTone.normal,
    this.busy = false,
    this.expand = false,
  }) : _kind = _Kind.primary,
       _buttonKey = key,
       super(key: null);

  const AppButton.secondary({
    Key? key,
    required this.label,
    required this.onPressed,
    this.icon,
    this.size = ButtonSize.medium,
    this.tone = ButtonTone.normal,
    this.busy = false,
    this.expand = false,
  }) : _kind = _Kind.secondary,
       _buttonKey = key,
       super(key: null);

  const AppButton.tertiary({
    Key? key,
    required this.label,
    required this.onPressed,
    this.icon,
    this.size = ButtonSize.medium,
    this.tone = ButtonTone.normal,
    this.busy = false,
    this.expand = false,
  }) : _kind = _Kind.tertiary,
       _buttonKey = key,
       super(key: null);

  final String label;

  /// Null disables the button.
  final VoidCallback? onPressed;
  final IconData? icon;
  final ButtonSize size;
  final ButtonTone tone;
  final bool busy;
  final bool expand;
  final _Kind _kind;
  final Key? _buttonKey;

  @override
  Widget build(BuildContext context) {
    final metrics = size.metrics;
    final colors = context.colors;
    final callback = busy ? null : onPressed;
    final content = _content(metrics);
    final button = switch (_kind) {
      _Kind.primary => FilledButton(
        key: _buttonKey,
        onPressed: callback,
        style: switch (tone) {
          ButtonTone.normal => AppButtonStyles.filled(metrics, colors),
          ButtonTone.destructive => AppButtonStyles.filled(
            metrics,
            colors,
            background: colors.rose,
          ),
          ButtonTone.warning => AppButtonStyles.filled(
            metrics,
            colors,
            background: colors.amber,
          ),
          ButtonTone.onDark => AppButtonStyles.filled(
            metrics,
            colors,
            background: colors.onSidebarStrong,
            foreground: colors.sidebar,
          ),
          ButtonTone.onAccent => AppButtonStyles.filled(
            metrics,
            colors,
            background: colors.onAccent,
            foreground: colors.teal,
          ),
        },
        child: content,
      ),
      _Kind.secondary => OutlinedButton(
        key: _buttonKey,
        onPressed: callback,
        style: AppButtonStyles.outlined(
          metrics,
          colors,
          foreground: _toneColor(colors, tone, colors.ink),
          line: tone == ButtonTone.onDark ? colors.onSidebarFaint : null,
        ),
        child: content,
      ),
      _Kind.tertiary => TextButton(
        key: _buttonKey,
        onPressed: callback,
        style: AppButtonStyles.text(
          metrics,
          colors,
          foreground: _toneColor(colors, tone, colors.teal),
        ),
        child: content,
      ),
    };
    return expand ? SizedBox(width: double.infinity, child: button) : button;
  }

  Widget _content(AppButtonMetrics metrics) {
    final text = Text(label, overflow: TextOverflow.ellipsis);
    final leading = busy
        ? _Spinner(metrics.iconSize)
        : icon == null
        ? null
        : Icon(icon, size: metrics.iconSize);
    if (leading == null) return text;
    return Row(
      mainAxisSize: MainAxisSize.min,
      children: [
        leading,
        const SizedBox(width: AppButtonMetrics.gap),
        Flexible(child: text),
      ],
    );
  }
}

class _Spinner extends StatelessWidget {
  const _Spinner(this.size);

  final double size;

  @override
  Widget build(BuildContext context) => SizedBox.square(
    dimension: size,
    child: CircularProgressIndicator(
      strokeWidth: 2,
      color: IconTheme.of(context).color,
    ),
  );
}

/// A button that shows only an icon, in the same sizes and tones as
/// [AppButton]. [tooltip] is required: it is the label for screen readers.
/// [AppIconButton.filled] fills the button for the one main action beside a
/// field, such as sending a message. A [key] goes to the Material
/// [IconButton], not to this wrapper.
class AppIconButton extends StatelessWidget {
  const AppIconButton({
    Key? key,
    required this.icon,
    required this.tooltip,
    required this.onPressed,
    this.size = ButtonSize.medium,
    this.tone = ButtonTone.normal,
  }) : filled = false,
       selected = null,
       _buttonKey = key,
       super(key: null);

  /// A small on/off control beside a heading: teal while [selected], else muted.
  const AppIconButton.toggle({
    Key? key,
    required this.icon,
    required this.tooltip,
    required this.onPressed,
    required bool this.selected,
  }) : filled = false,
       size = ButtonSize.small,
       tone = ButtonTone.normal,
       _buttonKey = key,
       super(key: null);

  const AppIconButton.filled({
    Key? key,
    required this.icon,
    required this.tooltip,
    required this.onPressed,
    this.size = ButtonSize.medium,
    this.tone = ButtonTone.normal,
  }) : filled = true,
       selected = null,
       _buttonKey = key,
       super(key: null);

  final IconData icon;
  final String tooltip;

  /// Null disables the button.
  final VoidCallback? onPressed;
  final ButtonSize size;
  final ButtonTone tone;
  final bool filled;

  /// Null for a button that is no toggle.
  final bool? selected;
  final Key? _buttonKey;

  static const _toggleBox = Size.square(AppIconSize.xl);

  @override
  Widget build(BuildContext context) {
    final metrics = size.metrics;
    final colors = context.colors;
    final toggle = selected != null;
    final glyph = Icon(
      icon,
      size: toggle ? metrics.iconSize : metrics.glyphSize,
    );
    final box = toggle ? _toggleBox : Size.square(metrics.minHeight);
    if (!filled) {
      return IconButton(
        key: _buttonKey,
        tooltip: tooltip,
        onPressed: onPressed,
        isSelected: selected,
        icon: glyph,
        style: IconButton.styleFrom(
          foregroundColor: switch (selected) {
            true => colors.teal,
            false => colors.muted,
            null when tone == ButtonTone.normal => null,
            null => _toneColor(colors, tone, colors.ink),
          },
          minimumSize: box,
          fixedSize: box,
          padding: EdgeInsets.zero,
          tapTargetSize: toggle ? MaterialTapTargetSize.shrinkWrap : null,
          visualDensity: toggle ? VisualDensity.standard : null,
        ),
      );
    }
    final (background, foreground) = switch (tone) {
      ButtonTone.normal => (colors.teal, colors.onAccent),
      ButtonTone.destructive => (colors.rose, colors.onAccent),
      ButtonTone.warning => (colors.amber, colors.onAccent),
      ButtonTone.onDark => (colors.onSidebarStrong, colors.sidebar),
      ButtonTone.onAccent => (colors.onAccent, colors.teal),
    };
    return IconButton.filled(
      key: _buttonKey,
      tooltip: tooltip,
      onPressed: onPressed,
      icon: glyph,
      style: IconButton.styleFrom(
        backgroundColor: background,
        foregroundColor: foreground,
        minimumSize: box,
        fixedSize: box,
        padding: EdgeInsets.zero,
      ),
    );
  }
}
