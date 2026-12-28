import 'dart:typed_data';

import 'package:material_ui/material_ui.dart';

import 'api_client.dart';
import 'app_state.dart';
import 'buttons.dart';
import 'care_proof_model.dart';
import 'download.dart';
import 'models.dart';
import 'theme.dart';

export 'date_time_fields.dart';
export 'kpi.dart';
export 'search_select.dart';

class NahbarMark extends StatelessWidget {
  const NahbarMark({super.key, this.color, this.size = 22});

  /// The mark's colour; light on the dark sidebar unless given.
  final Color? color;
  final double size;

  @override
  Widget build(BuildContext context) {
    final color = this.color ?? context.colors.onSidebarStrong;
    return Row(
      mainAxisSize: MainAxisSize.min,
      children: [
        Container(
          width: size + 8,
          height: size + 8,
          padding: const EdgeInsets.all(3),
          decoration: BoxDecoration(
            color: color.withValues(alpha: 0.12),
            borderRadius: AppRadius.md,
          ),
          child: NahbarGlyph(color: color),
        ),
        const SizedBox(width: 10),
        Flexible(
          child: Text(
            'nahbar',
            maxLines: 1,
            overflow: TextOverflow.clip,
            style: TextStyle(
              color: color,
              fontSize: size,
              fontWeight: FontWeight.w800,
              letterSpacing: -0.6,
            ),
          ),
        ),
      ],
    );
  }
}

/// The app icon's motif: two people whose bodies form a heart. The left one
/// takes [color], the right one a warm accent that reads on light and dark.
class NahbarGlyph extends StatelessWidget {
  const NahbarGlyph({super.key, this.color, this.size});
  final Color? color;
  final double? size;

  @override
  Widget build(BuildContext context) {
    final left = color ?? context.colors.onSidebarStrong;
    return SizedBox.square(
      dimension: size,
      child: CustomPaint(
        painter: _GlyphPainter(
          left,
          left.computeLuminance() > 0.5
              ? context.colors.brandWarm
              : context.colors.amber,
        ),
      ),
    );
  }
}

class _GlyphPainter extends CustomPainter {
  const _GlyphPainter(this.left, this.right);
  final Color left;
  final Color right;

  @override
  void paint(Canvas canvas, Size size) {
    // Drawn on the icon's 512 grid, cropped to the glyph's box 112..400 x 100..408.
    final s = size.shortestSide / 308;
    canvas
      ..translate((size.width - 288 * s) / 2, (size.height - 308 * s) / 2)
      ..scale(s)
      ..translate(-112, -100);
    Path half(double dir) => Path()
      ..moveTo(256, 408)
      ..cubicTo(256 - 60 * dir, 368, 256 - 144 * dir, 310, 256 - 144 * dir, 250)
      ..cubicTo(256 - 144 * dir, 210, 256 - 114 * dir, 188, 256 - 78 * dir, 188)
      ..cubicTo(256 - 42 * dir, 188, 256 - 16 * dir, 210, 256, 236)
      ..close();
    final l = Paint()..color = left;
    final r = Paint()..color = right;
    canvas
      ..drawCircle(const Offset(190, 146), 46, l)
      ..drawCircle(const Offset(322, 146), 46, r)
      ..drawPath(half(1), l)
      ..drawPath(half(-1), r);
  }

  @override
  bool shouldRepaint(_GlyphPainter old) =>
      old.left != left || old.right != right;
}

class PageHeader extends StatelessWidget {
  const PageHeader({
    super.key,
    required this.title,
    required this.subtitle,
    this.actions = const [],
  }) : back = null,
       avatar = null,
       meta = const [],
       chips = const [],
       compactActions = null,
       titleNote = '',
       compactMeta = const [],
       recordAvatar = null;

  /// The header of a detail page: a back button, an optional [avatar], the
  /// [title] with its [meta] lines and [chips], and the [actions]. The actions
  /// wrap below the title when they do not fit beside it; below
  /// [detailHeaderWideWidth] the [compactActions] (a menu) replace them.
  const PageHeader.detail({
    super.key,
    required this.title,
    required VoidCallback this.back,
    this.avatar,
    this.meta = const [],
    this.chips = const [],
    this.actions = const [],
    this.compactActions,
  }) : subtitle = '',
       titleNote = '',
       compactMeta = const [],
       recordAvatar = null;

  /// The header of a person's record: one tinted band with a large round
  /// [recordAvatar], the [title] with its [titleNote], the [meta] lines and, on
  /// the right, the status [chips] above the [actions]. Where [recordIsWide]
  /// is false it shrinks to the title, the [compactMeta] lines, the chips and
  /// the [compactActions].
  const PageHeader.record({
    super.key,
    required this.title,
    required VoidCallback this.back,
    required Widget Function(double size) this.recordAvatar,
    this.titleNote = '',
    this.meta = const [],
    this.compactMeta = const [],
    this.chips = const [],
    this.actions = const [],
    this.compactActions,
  }) : subtitle = '',
       avatar = null;

  /// Whether [PageHeader.record] shows all its lines at this page [width].
  static bool recordIsWide(BuildContext context, double width) =>
      width >= detailHeaderWideWidth &&
      MediaQuery.heightOf(context) >= recordHeaderMinHeight;

  final String title;
  final String subtitle;
  final List<Widget> actions;
  final VoidCallback? back;
  final Widget? avatar;
  final List<String> meta;
  final List<Widget> chips;
  final List<Widget>? compactActions;
  final String titleNote;
  final List<String> compactMeta;
  final Widget Function(double size)? recordAvatar;

  @override
  Widget build(BuildContext context) {
    if (recordAvatar != null) return _buildRecord(context);
    if (back != null) return _buildDetail(context);
    return LayoutBuilder(
      builder: (context, constraints) {
        final heading = Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(title, style: AppText.h1),
            const SizedBox(height: 5),
            Text(subtitle, style: context.smallText),
          ],
        );
        final actionRow = Wrap(spacing: 10, runSpacing: 10, children: actions);
        if (constraints.maxWidth < 720) {
          return Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              heading,
              if (actions.isNotEmpty) ...[
                const SizedBox(height: AppSpacing.md),
                actionRow,
              ],
            ],
          );
        }
        return Row(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Expanded(child: heading),
            if (actions.isNotEmpty) ...[
              const SizedBox(width: AppSpacing.lg),
              ConstrainedBox(
                constraints: BoxConstraints(
                  maxWidth: constraints.maxWidth * 2 / 3,
                ),
                child: actionRow,
              ),
            ],
          ],
        );
      },
    );
  }

  Widget _buildRecord(BuildContext context) => LayoutBuilder(
    builder: (context, constraints) {
      final colors = context.colors;
      final wide = recordIsWide(context, constraints.maxWidth);
      final backButton = AppIconButton(
        tooltip: 'Zurück',
        onPressed: back,
        icon: Icons.arrow_back,
      );
      final chipWrap = Wrap(
        spacing: AppSpacing.sm,
        runSpacing: AppSpacing.xs,
        children: chips,
      );
      Widget line(String text, {int maxLines = 1}) => Tooltip(
        message: text,
        child: Text(
          text,
          maxLines: maxLines,
          overflow: TextOverflow.ellipsis,
          style: AppText.body.copyWith(color: colors.ink),
        ),
      );
      final Widget content;
      if (wide) {
        content = Row(
          children: [
            backButton,
            recordAvatar!(72),
            const SizedBox(width: AppSpacing.lg),
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                mainAxisSize: MainAxisSize.min,
                children: [
                  Text.rich(
                    TextSpan(
                      text: title,
                      style: AppText.h2,
                      children: [
                        if (titleNote.isNotEmpty)
                          TextSpan(
                            text: ' · $titleNote',
                            style: AppText.body.copyWith(
                              fontWeight: FontWeight.w400,
                            ),
                          ),
                      ],
                    ),
                    maxLines: 2,
                    overflow: TextOverflow.ellipsis,
                  ),
                  for (final text in meta) line(text, maxLines: 2),
                ],
              ),
            ),
            const SizedBox(width: AppSpacing.lg),
            ConstrainedBox(
              constraints: BoxConstraints(maxWidth: constraints.maxWidth / 2),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.end,
                mainAxisSize: MainAxisSize.min,
                children: [
                  chipWrap,
                  if (chips.isNotEmpty && actions.isNotEmpty)
                    const SizedBox(height: AppSpacing.sm),
                  Wrap(
                    alignment: WrapAlignment.end,
                    crossAxisAlignment: WrapCrossAlignment.center,
                    spacing: AppSpacing.sm,
                    runSpacing: AppSpacing.sm,
                    children: actions,
                  ),
                ],
              ),
            ),
          ],
        );
      } else {
        content = Row(
          children: [
            backButton,
            recordAvatar!(44),
            const SizedBox(width: AppSpacing.md),
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                mainAxisSize: MainAxisSize.min,
                children: [
                  Text(
                    title,
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                    style: AppText.detailTitle,
                  ),
                  for (final text in compactMeta) line(text),
                  if (chips.isNotEmpty) ...[
                    const SizedBox(height: AppSpacing.xs),
                    chipWrap,
                  ],
                ],
              ),
            ),
            ...compactActions ?? actions,
          ],
        );
      }
      return Container(
        width: double.infinity,
        padding: EdgeInsets.symmetric(
          horizontal: AppSpacing.md,
          vertical: wide ? AppSpacing.md : AppSpacing.sm,
        ),
        decoration: BoxDecoration(
          color: colors.tealSoft,
          border: Border(bottom: BorderSide(color: colors.teal)),
        ),
        child: content,
      );
    },
  );

  Widget _buildDetail(BuildContext context) {
    return Container(
      width: double.infinity,
      padding: const EdgeInsets.symmetric(
        horizontal: AppSpacing.md,
        vertical: AppSpacing.sm,
      ),
      color: context.colors.surface,
      child: LayoutBuilder(
        builder: (context, constraints) {
          final wide = constraints.maxWidth >= detailHeaderWideWidth;
          final shown = wide ? actions : (compactActions ?? actions);
          final chipWrap = chips.isEmpty
              ? null
              : Wrap(
                  spacing: AppSpacing.sm,
                  runSpacing: AppSpacing.xs,
                  children: chips,
                );
          final name = Text(
            title,
            maxLines: 1,
            overflow: TextOverflow.ellipsis,
            style: AppText.detailTitle,
          );
          final titleBlock = Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            mainAxisSize: MainAxisSize.min,
            children: [
              if (wide && chipWrap != null)
                Row(
                  mainAxisSize: MainAxisSize.min,
                  children: [
                    Flexible(child: name),
                    const SizedBox(width: AppSpacing.md),
                    chipWrap,
                  ],
                )
              else
                name,
              for (final line in meta)
                Tooltip(
                  message: line,
                  child: Text(
                    line,
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                    style: context.smallText,
                  ),
                ),
              if (!wide && chipWrap != null) ...[
                const SizedBox(height: AppSpacing.xs),
                chipWrap,
              ],
            ],
          );
          final leading = [
            IconButton(
              tooltip: 'Zurück',
              onPressed: back,
              icon: const Icon(Icons.arrow_back),
            ),
            if (avatar != null) ...[
              avatar!,
              const SizedBox(width: AppSpacing.md),
            ],
          ];
          if (!wide) {
            return Row(
              children: [
                ...leading,
                Expanded(child: titleBlock),
                ...shown,
              ],
            );
          }
          final leadingWidth = 48.0 + (avatar == null ? 0 : 44 + AppSpacing.md);
          final titleWidth = (constraints.maxWidth - leadingWidth)
              .clamp(0.0, detailHeaderTitleMaxWidth)
              .toDouble();
          return Wrap(
            alignment: WrapAlignment.spaceBetween,
            crossAxisAlignment: WrapCrossAlignment.center,
            spacing: AppSpacing.lg,
            runSpacing: AppSpacing.xs,
            children: [
              Row(
                mainAxisSize: MainAxisSize.min,
                children: [
                  ...leading,
                  ConstrainedBox(
                    constraints: BoxConstraints(maxWidth: titleWidth),
                    child: titleBlock,
                  ),
                ],
              ),
              if (shown.isNotEmpty)
                Wrap(
                  spacing: AppSpacing.sm,
                  runSpacing: AppSpacing.sm,
                  crossAxisAlignment: WrapCrossAlignment.center,
                  children: shown,
                ),
            ],
          );
        },
      ),
    );
  }
}

/// One list row as a card on narrow screens, in place of a table row.
class MobileCard extends StatelessWidget {
  const MobileCard({super.key, required this.child, this.onTap});

  final Widget child;
  final VoidCallback? onTap;

  @override
  Widget build(BuildContext context) {
    return Container(
      margin: const EdgeInsets.only(bottom: 10),
      decoration: BoxDecoration(
        color: context.colors.paper,
        borderRadius: AppRadius.lg,
        border: Border.all(color: context.colors.border),
      ),
      child: Material(
        color: Colors.transparent,
        child: InkWell(
          onTap: onTap,
          borderRadius: AppRadius.lg,
          child: Padding(
            padding: const EdgeInsets.all(AppSpacing.md),
            child: child,
          ),
        ),
      ),
    );
  }
}

/// Keeps dense admin tables usable on narrow screens: below [minWidth] the
/// table scrolls horizontally instead of squeezing its columns.
class ResponsiveTable extends StatelessWidget {
  const ResponsiveTable({super.key, required this.child, this.minWidth = 900});

  final Widget child;
  final double minWidth;

  @override
  Widget build(BuildContext context) {
    return LayoutBuilder(
      builder: (context, constraints) {
        if (constraints.maxWidth >= minWidth) return child;
        return SingleChildScrollView(
          scrollDirection: Axis.horizontal,
          child: SizedBox(width: minWidth, child: child),
        );
      },
    );
  }
}

class SectionCard extends StatelessWidget {
  const SectionCard({
    super.key,
    required this.title,
    this.subtitle,
    this.action,
    this.inlineAction = false,
    required this.child,
    this.padding = const EdgeInsets.all(20),
    this.table = false,
    this.tableMinWidth = 900,
    this.mobileChild,
  });
  final String title;
  final String? subtitle;
  final Widget? action;

  /// Keeps a short [action] beside the title however narrow the card is.
  final bool inlineAction;
  final Widget child;
  final EdgeInsets padding;
  final bool table;
  final double tableMinWidth;
  final Widget? mobileChild;

  @override
  Widget build(BuildContext context) {
    return Container(
      decoration: BoxDecoration(
        color: context.colors.surface,
        borderRadius: AppRadius.xl,
        border: Border.all(color: context.colors.border),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Padding(
            padding: const EdgeInsets.fromLTRB(20, 18, AppSpacing.lg, 0),
            child: LayoutBuilder(
              builder: (context, constraints) {
                final heading = Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(title, style: AppText.h3),
                    if (subtitle != null) ...[
                      const SizedBox(height: 2),
                      Text(subtitle!, style: context.smallText),
                    ],
                  ],
                );
                if (action == null) return heading;
                if (constraints.maxWidth < 480 && !inlineAction) {
                  return Column(
                    crossAxisAlignment: CrossAxisAlignment.stretch,
                    children: [
                      heading,
                      const SizedBox(height: 10),
                      SingleChildScrollView(
                        scrollDirection: Axis.horizontal,
                        child: action!,
                      ),
                    ],
                  );
                }
                return Row(
                  children: [
                    Expanded(child: heading),
                    action!,
                  ],
                );
              },
            ),
          ),
          LayoutBuilder(
            builder: (context, constraints) {
              final useMobile =
                  table && mobileChild != null && constraints.maxWidth < 1000;
              return Padding(
                padding: padding,
                child: useMobile
                    ? mobileChild!
                    : table
                    ? ResponsiveTable(minWidth: tableMinWidth, child: child)
                    : child,
              );
            },
          ),
        ],
      ),
    );
  }
}

/// The chip label of a visit's [status].
String visitStatusLabel(String status) => switch (status) {
  'completed' => 'Abgeschlossen',
  'in_progress' => 'Läuft',
  'cancelled' => 'Abgesagt',
  'missed' => 'Nicht stattgefunden',
  _ => 'Geplant',
};

/// The chip label and colour of a visit's [status].
({String label, Color color}) visitStatusStyle(
  BuildContext context,
  String status,
) {
  final colors = context.colors;
  return (
    label: visitStatusLabel(status),
    color: switch (status) {
      'completed' => colors.green,
      'in_progress' => colors.amber,
      'cancelled' => colors.muted,
      'missed' => colors.rose,
      _ => colors.blue,
    },
  );
}

/// One suggestion of [QuickPickChips]: [label] is what the chip shows, [text]
/// what it adds to the field (the label when omitted).
class QuickPick {
  const QuickPick(this.label, [String? text]) : text = text ?? label;
  final String label;
  final String text;

  /// [current] with [text] added behind a comma; the text alone for an empty
  /// field.
  String appendTo(String current) {
    final base = current.trim().replaceFirst(RegExp(r',\s*$'), '');
    return base.isEmpty ? text : '$base, $text';
  }
}

/// Tappable suggestions under a text field. A tap only hands the pick to
/// [onPick]; nothing is saved by the chip itself.
class QuickPickChips extends StatelessWidget {
  const QuickPickChips({
    super.key,
    required this.picks,
    required this.onPick,
    this.enabled = true,
  });
  final List<QuickPick> picks;
  final ValueChanged<QuickPick> onPick;
  final bool enabled;

  @override
  Widget build(BuildContext context) => Wrap(
    spacing: AppSpacing.sm,
    runSpacing: AppSpacing.xs,
    children: [
      for (final pick in picks)
        ActionChip(
          label: Text(pick.label),
          labelStyle: AppText.filterChip.copyWith(color: context.colors.ink),
          onPressed: enabled ? () => onPick(pick) : null,
          backgroundColor: context.colors.surface,
          side: BorderSide(color: context.colors.border),
          shape: const RoundedRectangleBorder(borderRadius: AppRadius.sm),
        ),
    ],
  );
}

/// One line of text that ends in an ellipsis where it does not fit and then
/// shows the full text in a tooltip. Table cells use it. Where the
/// text does not fit, [shortText] takes its place when there is one.
class EllipsisText extends StatelessWidget {
  const EllipsisText(
    this.text, {
    super.key,
    this.style,
    this.shortText,
    this.tooltip,
  });

  final String text;

  /// Merged into the ambient text style.
  final TextStyle? style;
  final String? shortText;

  /// What the tooltip says when the text is cut; defaults to [text].
  final String? tooltip;

  @override
  Widget build(BuildContext context) => LayoutBuilder(
    builder: (context, constraints) {
      final base = DefaultTextStyle.of(context).style.merge(style);
      final direction = Directionality.of(context);
      final scaler = MediaQuery.textScalerOf(context);
      bool cuts(String value) {
        final painter = TextPainter(
          text: TextSpan(text: value, style: base),
          maxLines: 1,
          textDirection: direction,
          textScaler: scaler,
        )..layout(maxWidth: constraints.maxWidth);
        final exceeded = painter.didExceedMaxLines;
        painter.dispose();
        return exceeded;
      }

      final cut = cuts(text);
      final shown = cut ? shortText ?? text : text;
      final label = Text(
        shown,
        style: style,
        maxLines: 1,
        softWrap: false,
        overflow: TextOverflow.ellipsis,
      );
      return cut ? Tooltip(message: tooltip ?? text, child: label) : label;
    },
  );
}

class StatusChip extends StatelessWidget {
  const StatusChip(this.label, Color this.color, {super.key, this.soft})
    : _role = null,
      _softRole = null,
      selected = false,
      onSelected = null;

  /// The short text of a series' pattern, e.g. „wöchentlich Mo, Do“ or
  /// „alle 14 Tage“.
  const StatusChip.rhythm(this.label, {super.key})
    : color = null,
      _role = _blue,
      soft = null,
      _softRole = null,
      selected = false,
      onSelected = null;

  /// Marks a series or visit two carers serve together, with the other carer.
  StatusChip.doubleStaffed(String partnerName, {super.key})
    : label = '2 Kräfte · $partnerName',
      color = null,
      _role = _blue,
      soft = null,
      _softRole = null,
      selected = false,
      onSelected = null;

  /// Marks a double staffing whose second seat is open.
  const StatusChip.partnerMissing({super.key})
    : label = partnerMissingLabel,
      color = null,
      _role = _amber,
      soft = null,
      _softRole = null,
      selected = false,
      onSelected = null;

  /// Marks a visit on a holiday its series skips: unplanned until the office
  /// decides.
  const StatusChip.unplanned({super.key})
    : label = unplannedLabel,
      color = null,
      _role = _amber,
      soft = null,
      _softRole = _amberSoft,
      selected = false,
      onSelected = null;

  /// The state of a service proof: open, signed or released.
  StatusChip.proof(ProofStatus status, {super.key})
    : label = status.label,
      color = null,
      _role = switch (status) {
        ProofStatus.open => _amber,
        ProofStatus.signed => _green,
        ProofStatus.locked => _blue,
      },
      soft = null,
      _softRole = switch (status) {
        ProofStatus.open => _amberSoft,
        ProofStatus.signed => _greenSoft,
        ProofStatus.locked => _blueSoft,
      },
      selected = false,
      onSelected = null;

  static const unplannedLabel = 'Ungeplant – Feiertag';

  static const partnerMissingLabel = '2. Kraft fehlt';

  const StatusChip.filter(
    this.label,
    Color this.color, {
    super.key,
    required this.selected,
    required ValueChanged<bool> this.onSelected,
  }) : soft = null,
       _role = null,
       _softRole = null;

  static Color _blue(NahbarPalette colors) => colors.blue;
  static Color _amber(NahbarPalette colors) => colors.amber;
  static Color _green(NahbarPalette colors) => colors.green;
  static Color _amberSoft(NahbarPalette colors) => colors.amberSoft;
  static Color _greenSoft(NahbarPalette colors) => colors.greenSoft;
  static Color _blueSoft(NahbarPalette colors) => colors.blueSoft;

  final String label;

  /// The chip's colour; null for the named variants, which take theirs from
  /// the palette of the theme they appear in.
  final Color? color;
  final Color? soft;
  final Color Function(NahbarPalette)? _role;
  final Color Function(NahbarPalette)? _softRole;
  final bool selected;
  final ValueChanged<bool>? onSelected;

  @override
  Widget build(BuildContext context) {
    final color = this.color ?? _role!(context.colors);
    final soft = this.soft ?? _softRole?.call(context.colors);
    if (onSelected != null) {
      return SizedBox(
        height: AppControlHeight.filter,
        child: FilterChip(
          label: Text(label),
          selected: selected,
          onSelected: onSelected,
          labelStyle: AppText.filterControl.copyWith(
            color: selected ? context.colors.onAccent : context.colors.ink,
          ),
          checkmarkColor: context.colors.onAccent,
          selectedColor: color,
          backgroundColor: context.colors.surface,
          side: BorderSide(color: context.colors.border),
          materialTapTargetSize: MaterialTapTargetSize.shrinkWrap,
          shape: RoundedRectangleBorder(borderRadius: AppRadius.md),
        ),
      );
    }

    return Container(
      padding: const EdgeInsets.symmetric(
        horizontal: 9,
        vertical: AppSpacing.xs,
      ),
      decoration: BoxDecoration(
        color: soft ?? color.withValues(alpha: 0.1),
        borderRadius: BorderRadius.circular(20),
      ),
      child: Tooltip(
        message: label,
        child: Text(
          label,
          maxLines: 1,
          softWrap: false,
          overflow: TextOverflow.ellipsis,
          style: TextStyle(
            fontSize: 11.5,
            fontWeight: FontWeight.w700,
            color: color,
          ),
        ),
      ),
    );
  }
}

/// A person's initials in a tinted tile. With a [photo] the tile shows the
/// picture instead; the initials stay while it loads, when it fails and when
/// there is none, so a name never goes without its avatar.
class Avatar extends StatelessWidget {
  const Avatar({
    super.key,
    required this.initials,
    this.color,
    this.size = 38,
    this.photo,
    this.round = false,
  });

  /// The avatar of a client: the photo when [hasPhoto], fetched once per
  /// [photoVersion], otherwise the initials.
  factory Avatar.client({
    Key? key,
    required String clientId,
    required String initials,
    required bool hasPhoto,
    required String photoVersion,
    double size = 38,
    bool round = false,
    AppState? state,
  }) => Avatar(
    key: key,
    initials: initials,
    size: size,
    round: round,
    photo: (state ?? appState).clientPhoto(
      clientId,
      hasPhoto: hasPhoto,
      version: photoVersion,
    ),
  );

  final String initials;

  /// The tile's tint; the accent of the theme when omitted.
  final Color? color;
  final double size;

  /// The picture's bytes; [AppState.clientPhoto] hands out one cached future
  /// per photo version, so a rebuild does not fetch it again.
  final Future<Uint8List>? photo;

  /// A circle on an opaque tile, for the tinted band of [PageHeader.record].
  final bool round;

  @override
  Widget build(BuildContext context) {
    final color = this.color ?? context.colors.teal;
    final radius = BorderRadius.circular(size / (round ? 2 : 2.6));
    final letters = Container(
      width: size,
      height: size,
      alignment: Alignment.center,
      decoration: BoxDecoration(
        color: round ? context.colors.surface : color.withValues(alpha: 0.12),
        border: round ? Border.all(color: color) : null,
        borderRadius: radius,
      ),
      child: Text(
        initials,
        style: TextStyle(
          color: color,
          fontWeight: FontWeight.w700,
          fontSize: size * 0.34,
        ),
      ),
    );
    final loading = photo;
    if (loading == null) return letters;
    return FutureBuilder<Uint8List>(
      future: loading,
      builder: (context, snapshot) => switch (snapshot.data) {
        final bytes? => ClipRRect(
          borderRadius: radius,
          child: Image.memory(
            bytes,
            width: size,
            height: size,
            fit: BoxFit.cover,
            gaplessPlayback: true,
            excludeFromSemantics: true,
            errorBuilder: (_, _, _) => letters,
          ),
        ),
        null => letters,
      },
    );
  }
}

class SoftProgress extends StatelessWidget {
  const SoftProgress({
    super.key,
    required double this.value,
    this.color,
    double this.height = 8,
  });

  const SoftProgress.loading({super.key, this.height})
    : value = null,
      color = null;

  final double? value;

  /// The bar's colour; the accent of the theme when omitted. A loading bar
  /// takes the theme's progress colours.
  final Color? color;
  final double? height;

  @override
  Widget build(BuildContext context) {
    final percent = value;
    final color = percent == null ? null : this.color ?? context.colors.teal;
    final indicator = LinearProgressIndicator(
      value: percent == null ? null : (percent / 100).clamp(0, 1),
      minHeight: height,
      backgroundColor: color?.withValues(alpha: 0.12),
      color: color,
    );
    return percent == null
        ? indicator
        : ClipRRect(
            borderRadius: BorderRadius.circular(height!),
            child: indicator,
          );
  }
}

enum NoticeKind { success, error, info }

/// Shows transient feedback with an optional action, labelled „Rückgängig“
/// by default. Pass a [messenger] captured before an operation when its
/// originating widget may disappear before the result arrives.
void showNotice(
  BuildContext context,
  String message, {
  NoticeKind kind = NoticeKind.info,
  String actionLabel = 'Rückgängig',
  VoidCallback? onAction,
  List<String> warnings = const [],
  ScaffoldMessengerState? messenger,
}) {
  final target =
      messenger ??
      (context.mounted ? ScaffoldMessenger.maybeOf(context) : null);
  if (target == null || !target.mounted) return;
  target.showSnackBar(
    SnackBar(
      backgroundColor: switch (kind) {
        NoticeKind.success => context.colors.sidebar,
        NoticeKind.error => context.colors.rose,
        NoticeKind.info => null,
      },
      duration: Duration(seconds: warnings.isEmpty ? 4 : 12),
      showCloseIcon: warnings.isNotEmpty,
      content: DefaultTextStyle.merge(
        // The error fill is a status colour, so its text takes the role made
        // for labels on a fill; the other kinds sit on the dark sidebar tone.
        style: kind == NoticeKind.error
            ? TextStyle(color: context.colors.onAccent)
            : null,
        child: warnings.isEmpty
            ? Text(message)
            : Column(
                mainAxisSize: MainAxisSize.min,
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(message),
                  for (final warning in warnings) Text('⚠ $warning'),
                ],
              ),
      ),
      action: onAction == null
          ? null
          : SnackBarAction(
              label: actionLabel,
              onPressed: onAction,
              textColor: kind == NoticeKind.error
                  ? context.colors.onAccent
                  : null,
            ),
    ),
  );
}

/// Chooses how the app looks: the system's mode, light or dark. The choice
/// applies at once; hidden until the dark theme is released.
class AppearanceSwitch extends StatelessWidget {
  const AppearanceSwitch({super.key, this.state});

  /// The state to change; the app's own unless a test passes another.
  final AppState? state;

  @override
  Widget build(BuildContext context) {
    if (!DarkThemeScope.of(context)) return const SizedBox.shrink();
    final app = state ?? appState;
    return ListenableBuilder(
      listenable: app,
      builder: (context, _) => Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        mainAxisSize: MainAxisSize.min,
        children: [
          Text('Darstellung', style: context.labelText),
          const SizedBox(height: AppSpacing.sm),
          SegmentedButton<ThemeMode>(
            showSelectedIcon: false,
            segments: const [
              ButtonSegment(value: ThemeMode.system, label: Text('System')),
              ButtonSegment(value: ThemeMode.light, label: Text('Hell')),
              ButtonSegment(value: ThemeMode.dark, label: Text('Dunkel')),
            ],
            selected: {app.appearance},
            onSelectionChanged: (choice) => app.setAppearance(choice.first),
          ),
        ],
      ),
    );
  }
}

class InfoRow extends StatelessWidget {
  const InfoRow({
    super.key,
    required this.label,
    required this.value,
    this.icon,
    this.trailing,
    this.stacked,
  });
  final String label;
  final String value;
  final IconData? icon;

  /// An action for this row, such as an edit button.
  final Widget? trailing;

  /// Puts the label above the value. Left unset, the row stacks when it is
  /// narrower than [infoStackWidth].
  final bool? stacked;

  @override
  Widget build(BuildContext context) {
    return LayoutBuilder(
      builder: (context, constraints) {
        final stack = stacked ?? constraints.maxWidth < infoStackWidth;
        final texts = stack
            ? Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(label, style: context.smallText),
                  const SizedBox(height: AppSpacing.xs),
                  Text(value, style: AppText.infoValue),
                ],
              )
            : Row(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  SizedBox(
                    width: infoLabelWidth,
                    child: Text(label, style: context.smallText),
                  ),
                  Expanded(child: Text(value, style: AppText.infoValue)),
                ],
              );
        final content = Row(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            if (icon != null) ...[
              Icon(icon, size: AppIconSize.sm, color: context.colors.muted),
              const SizedBox(width: AppSpacing.sm),
            ],
            Expanded(child: texts),
          ],
        );
        return Padding(
          padding: const EdgeInsets.symmetric(vertical: 7),
          child: trailing == null
              ? content
              : Row(
                  children: [
                    Expanded(child: content),
                    trailing!,
                  ],
                ),
        );
      },
    );
  }
}

/// A bordered surface for one entry of a list, such as a log line.
class EntryCard extends StatelessWidget {
  const EntryCard({super.key, required this.children});
  final List<Widget> children;

  @override
  Widget build(BuildContext context) => Container(
    padding: const EdgeInsets.all(14),
    decoration: BoxDecoration(
      color: context.colors.surface,
      borderRadius: BorderRadius.circular(14),
      border: Border.all(color: context.colors.border),
    ),
    child: Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: children,
    ),
  );
}

class EmptyState extends StatelessWidget {
  const EmptyState({
    super.key,
    required this.icon,
    required this.title,
    required this.message,
  });
  final IconData icon;
  final String title;
  final String message;

  @override
  Widget build(BuildContext context) {
    return Center(
      child: Padding(
        padding: const EdgeInsets.all(40),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            Icon(icon, size: 42, color: context.colors.muted),
            const SizedBox(height: AppSpacing.md),
            Text(title, style: AppText.h2),
            const SizedBox(height: 6),
            Text(
              message,
              style: context.smallText,
              textAlign: TextAlign.center,
            ),
          ],
        ),
      ),
    );
  }
}

/// A load in progress: a centred spinner with an optional short [label], for a
/// page or a section that has nothing to show yet. [LoadingState.inline] is
/// the small spinner for a thumbnail or a row. Both announce [semanticsLabel]
/// to screen readers.
class LoadingState extends StatelessWidget {
  const LoadingState({super.key, this.label, this.semanticsLabel = 'Lädt …'})
    : inline = false;

  const LoadingState.inline({super.key, this.semanticsLabel = 'Lädt …'})
    : label = null,
      inline = true;

  final String? label;
  final String semanticsLabel;
  final bool inline;

  @override
  Widget build(BuildContext context) {
    final text = label;
    final spinner = inline
        ? const SizedBox.square(
            dimension: AppSpacing.xl,
            child: CircularProgressIndicator(strokeWidth: 2),
          )
        : const CircularProgressIndicator();
    return Semantics(
      container: true,
      label: semanticsLabel,
      child: ExcludeSemantics(
        child: inline
            ? spinner
            : Center(
                child: Padding(
                  padding: const EdgeInsets.all(AppSpacing.xl),
                  child: Column(
                    mainAxisSize: MainAxisSize.min,
                    children: [
                      spinner,
                      if (text != null) ...[
                        const SizedBox(height: AppSpacing.md),
                        Text(text, style: context.smallText),
                      ],
                    ],
                  ),
                ),
              ),
      ),
    );
  }
}

/// A failed load: what went wrong, the API's message if there is one, and a
/// button to try again.
class LoadError extends StatelessWidget {
  const LoadError({
    super.key,
    required this.title,
    required this.onRetry,
    this.error,
  });
  final String title;
  final VoidCallback onRetry;
  final Object? error;

  @override
  Widget build(BuildContext context) => Column(
    children: [
      Text(
        title,
        textAlign: TextAlign.center,
        style: TextStyle(color: context.colors.rose),
      ),
      if (error case ApiError(:final message)) ...[
        const SizedBox(height: AppSpacing.xs),
        Text(message, textAlign: TextAlign.center, style: context.smallText),
      ],
      const SizedBox(height: 10),
      AppButton.secondary(label: 'Erneut versuchen', onPressed: onRetry),
    ],
  );
}

class CareLevelChip extends StatelessWidget {
  const CareLevelChip(this.level, {super.key});
  final int level;

  @override
  Widget build(BuildContext context) {
    final color = level >= 4
        ? context.colors.rose
        : level >= 3
        ? context.colors.amber
        : level >= 1
        ? context.colors.teal
        : context.colors.muted;
    return StatusChip('PG $level', color);
  }
}

class InvoiceStatusChip extends StatelessWidget {
  const InvoiceStatusChip(
    this.status, {
    super.key,
    this.partiallyPaid = false,
    this.carried = false,
  });

  InvoiceStatusChip.of(Invoice invoice, {Key? key})
    : this(
        invoice.status,
        key: key,
        partiallyPaid: invoice.partiallyPaid,
        carried: invoice.carried,
      );
  final String status;

  /// Something but not all of an issued invoice is paid or cut.
  final bool partiallyPaid;

  /// The open rest of a paid invoice went onto the next invoice.
  final bool carried;

  @override
  Widget build(BuildContext context) {
    return switch (status) {
      'paid' when carried => StatusChip('Übertragen', context.colors.teal),
      'paid' => StatusChip('Bezahlt', context.colors.green),
      'issued' when partiallyPaid => StatusChip(
        'Teilweise bezahlt',
        context.colors.amber,
      ),
      'issued' => StatusChip('Offen', context.colors.amber),
      'cancelled' => StatusChip('Storniert', context.colors.muted),
      _ => StatusChip('Entwurf', context.colors.blue),
    };
  }
}

class Cell extends StatelessWidget {
  const Cell(
    this.child, {
    super.key,
    this.flex = 1,
    this.align = Alignment.centerLeft,
  });
  final Widget child;
  final int flex;
  final Alignment align;

  @override
  Widget build(BuildContext context) {
    return Expanded(
      flex: flex,
      child: Align(alignment: align, child: child),
    );
  }
}

Future<bool> runApiAction(
  BuildContext context,
  Future<void> Function() action,
) async {
  try {
    await action();
    return true;
  } on ApiError catch (error) {
    if (context.mounted) {
      showNotice(context, error.message, kind: NoticeKind.error);
    }
    return false;
  }
}

/// Saves an export with [save], or through [state] when [save] is omitted.
/// A null [file] disables the button. [ExportButton.fetch] is for a file the
/// server builds: the button waits for it and shows a refusal.
class ExportButton extends StatelessWidget {
  const ExportButton({
    super.key,
    required this.file,
    this.label = 'Export',
    this.state,
    this.save,
  }) : fetch = null,
       assert(state == null || save == null);

  const ExportButton.fetch({
    super.key,
    required this.fetch,
    this.label = 'Export',
    this.state,
    this.save,
  }) : file = null,
       assert(state == null || save == null);

  final Download Function()? file;
  final Future<Download> Function()? fetch;
  final String label;

  /// Defaults to the global app state.
  final AppState? state;
  final Future<void> Function(Download)? save;

  @override
  Widget build(BuildContext context) {
    final make = file;
    final load = fetch;
    final saver = save ?? (state ?? appState).saveFile;
    return AppButton.secondary(
      onPressed: make == null && load == null
          ? null
          : () => runApiAction(
              context,
              () async => saver(load == null ? make!() : await load()),
            ),
      icon: Icons.file_download_outlined,
      label: label,
    );
  }
}

/// Fetches a file the server builds and saves it through [state] (default: the
/// global app state), showing a refusal the way [runApiAction] does.
Future<void> saveExport(
  BuildContext context,
  Future<Download> Function() fetch, {
  AppState? state,
}) => runApiAction(
  context,
  () async => (state ?? appState).saveFile(await fetch()),
);

/// Asks a yes/no question; true only when [confirmLabel] is pressed.
/// Pass [content] instead of [message] for more than a line of text.
Future<bool> confirmAction(
  BuildContext context, {
  required String title,
  String? message,
  Widget? content,
  required String confirmLabel,
  String cancelLabel = 'Abbrechen',
  bool scrollable = false,
}) async =>
    await showDialog<bool>(
      context: context,
      builder: (dialogContext) => AlertDialog(
        title: Text(title),
        scrollable: scrollable,
        insetPadding: scrollable
            ? const EdgeInsets.symmetric(
                horizontal: AppSpacing.md,
                vertical: AppSpacing.xl,
              )
            : null,
        content: ConstrainedBox(
          constraints: const BoxConstraints(maxWidth: 460),
          child: content ?? Text(message ?? ''),
        ),
        actions: [
          AppButton.tertiary(
            label: cancelLabel,
            onPressed: () => Navigator.pop(dialogContext, false),
          ),
          AppButton.primary(
            label: confirmLabel,
            onPressed: () => Navigator.pop(dialogContext, true),
          ),
        ],
      ),
    ) ??
    false;

/// How serious a [WarningNotice] is; it picks the colours.
enum NoticeTone {
  warning,
  danger,
  info,
  success;

  /// Icon and text colour in [palette].
  Color color(NahbarPalette palette) => switch (this) {
    warning => palette.amber,
    danger => palette.rose,
    info => palette.blue,
    success => palette.green,
  };

  /// Background in [palette].
  Color soft(NahbarPalette palette) => switch (this) {
    warning => palette.amberSoft,
    danger => palette.roseSoft,
    info => palette.blueSoft,
    success => palette.greenSoft,
  };
}

/// A tinted hint with an icon. [tone] sets the colours (amber by default),
/// [title] a bold line above [text], [child] extra content below it. [action]
/// and [actions] sit under the text so that they fit on a narrow screen.
class WarningNotice extends StatelessWidget {
  const WarningNotice(
    this.text, {
    super.key,
    this.icon = Icons.warning_amber_outlined,
    this.tone = NoticeTone.warning,
    this.title,
    this.child,
    this.action,
    this.actions = const [],
  });
  final String text;
  final IconData icon;
  final NoticeTone tone;
  final String? title;
  final Widget? child;
  final Widget? action;
  final List<Widget> actions;

  @override
  Widget build(BuildContext context) {
    final palette = context.colors;
    final color = tone.color(palette);
    final style = TextStyle(
      fontSize: 12.5,
      fontWeight: FontWeight.w600,
      color: color,
    );
    final buttons = [?action, ...actions];
    return Container(
      padding: const EdgeInsets.symmetric(
        horizontal: AppSpacing.md,
        vertical: 10,
      ),
      decoration: BoxDecoration(
        color: tone.soft(palette),
        borderRadius: AppRadius.md,
      ),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Icon(icon, size: AppIconSize.md, color: color),
          const SizedBox(width: 10),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                if (title case final title?)
                  Text(
                    title,
                    style: style.copyWith(fontWeight: FontWeight.w700),
                  ),
                Text(text, style: style),
                ?child,
                if (buttons.isNotEmpty)
                  Wrap(
                    spacing: AppSpacing.sm,
                    crossAxisAlignment: WrapCrossAlignment.center,
                    children: buttons,
                  ),
              ],
            ),
          ),
        ],
      ),
    );
  }
}

/// Reloads through [onRefresh] when a vertical scroll view in [child] is
/// pulled down past its top. Scroll views inside scroll even when their
/// content fits, so short pages can be pulled too.
class PullToRefresh extends StatelessWidget {
  const PullToRefresh({
    super.key,
    required this.onRefresh,
    required this.child,
    this.enabled = true,
  });

  final Future<void> Function() onRefresh;
  final Widget child;

  /// Kept in the tree when false, so toggling it keeps [child]'s state.
  final bool enabled;

  @override
  Widget build(BuildContext context) {
    final inherited = ScrollConfiguration.of(context);
    return RefreshIndicator(
      color: context.colors.teal,
      notificationPredicate: (notification) =>
          enabled && notification.metrics.axis == Axis.vertical,
      onRefresh: () => runApiAction(context, onRefresh),
      child: enabled
          ? ScrollConfiguration(
              behavior: inherited.copyWith(
                physics: AlwaysScrollableScrollPhysics(
                  parent: inherited.getScrollPhysics(context),
                ),
              ),
              child: child,
            )
          : child,
    );
  }
}

/// Calls [onNext] on a swipe to the left and [onPrevious] on a swipe to the
/// right. A null callback ignores that direction, for the first or last page.
/// Horizontal scroll views inside [child] keep their own swipes.
class SwipeSwitcher extends StatelessWidget {
  const SwipeSwitcher({
    super.key,
    required this.child,
    this.onPrevious,
    this.onNext,
  });

  final Widget child;
  final VoidCallback? onPrevious;
  final VoidCallback? onNext;

  static const _minVelocity = 300.0;

  @override
  Widget build(BuildContext context) {
    return GestureDetector(
      behavior: HitTestBehavior.translucent,
      onHorizontalDragEnd: (details) {
        final velocity = details.primaryVelocity ?? 0;
        if (velocity <= -_minVelocity) {
          onNext?.call();
        } else if (velocity >= _minVelocity) {
          onPrevious?.call();
        }
      },
      child: child,
    );
  }
}

/// One suggested employee: the name, the reasons the ranking put them there and
/// the soft warnings the office should know about.
class SuggestionDetails extends StatelessWidget {
  const SuggestionDetails({super.key, required this.suggestion});

  final SubstituteSuggestion suggestion;

  @override
  Widget build(BuildContext context) => Column(
    mainAxisSize: MainAxisSize.min,
    crossAxisAlignment: CrossAxisAlignment.start,
    children: [
      Text(
        suggestion.employeeName,
        style: const TextStyle(fontWeight: FontWeight.w600),
      ),
      if (suggestion.reasons.isNotEmpty)
        Text(suggestion.reasons.join(' · '), style: context.smallText),
      for (final warning in suggestion.warnings)
        Text(
          '⚠ $warning',
          style: context.smallText.copyWith(color: context.colors.amber),
        ),
    ],
  );
}

/// Draws a dashed outline around [child] while [dashed]; it marks a visit that is
/// not binding yet. Without [dashed] it adds nothing.
class DashedBox extends StatelessWidget {
  const DashedBox({
    super.key,
    required this.child,
    required this.color,
    this.dashed = true,
  });

  final Widget child;
  final Color color;
  final bool dashed;

  @override
  Widget build(BuildContext context) => dashed
      ? CustomPaint(
          foregroundPainter: _DashedBorderPainter(color),
          child: child,
        )
      : child;
}

class _DashedBorderPainter extends CustomPainter {
  _DashedBorderPainter(this.color);

  final Color color;

  @override
  void paint(Canvas canvas, Size size) {
    final paint = Paint()
      ..color = color
      ..style = PaintingStyle.stroke
      ..strokeWidth = 1.2;
    final outline = Path()
      ..addRRect(
        RRect.fromRectAndRadius(Offset.zero & size, const Radius.circular(6)),
      );
    for (final metric in outline.computeMetrics()) {
      for (var at = 0.0; at < metric.length; at += 6) {
        canvas.drawPath(metric.extractPath(at, at + 3), paint);
      }
    }
  }

  @override
  bool shouldRepaint(_DashedBorderPainter old) => old.color != color;
}
