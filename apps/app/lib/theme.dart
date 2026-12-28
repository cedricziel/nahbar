import 'package:flutter/foundation.dart';

import 'dart:math' as math;

import 'package:material_ui/material_ui.dart';

/// Whether the dark theme is offered: every screen reads its colours from the
/// palette.
const darkThemeReleased = true;

/// Tells the tree whether the dark theme is offered, so the switch for it can
/// stay hidden. Tests release it ahead of [darkThemeReleased].
class DarkThemeScope extends InheritedWidget {
  const DarkThemeScope({
    super.key,
    required this.released,
    required super.child,
  });

  final bool released;

  static bool of(BuildContext context) =>
      context.dependOnInheritedWidgetOfExactType<DarkThemeScope>()?.released ??
      darkThemeReleased;

  @override
  bool updateShouldNotify(DarkThemeScope oldWidget) =>
      released != oldWidget.released;
}

/// Sidebar text on the dark teal surface, shared by both themes.
const _onSidebarStrong = Color(0xFFFFFFFF);
const _onSidebar = Color(0xB3FFFFFF);
const _onSidebarMuted = Color(0x99FFFFFF);
const _onSidebarFaint = Color(0x62FFFFFF);
const _sidebar = Color(0xFF0B3B36);
const _sidebarAccent = Color(0xFF9FE3D6);
const _brandWarm = Color(0xFFFBBF77);
const _fieldFrameEdge = Color(0xFF082B27);
const _brandGradient = [_sidebar, Color(0xFF14544D), Color(0xFF0F766E)];

/// Handwriting stays dark ink on light paper in both themes: the stored
/// signature is embedded in the light proof documents, and a light stroke
/// would vanish there.
abstract final class SignaturePalette {
  static const ink = Color(0xFF17211F);
  static const paper = Color(0xFFFBFAF7);
}

/// The colour roles of the app, one instance per theme. A role means the same
/// in both themes; read them with `context.colors`.
@immutable
class NahbarPalette extends ThemeExtension<NahbarPalette> {
  const NahbarPalette({
    required this.sand,
    required this.paper,
    required this.surface,
    required this.border,
    required this.ink,
    required this.muted,
    required this.teal,
    required this.tealSoft,
    required this.amber,
    required this.amberSoft,
    required this.rose,
    required this.roseSoft,
    required this.blue,
    required this.blueSoft,
    required this.green,
    required this.greenSoft,
    required this.violet,
    required this.violetSoft,
    required this.onAccent,
    required this.sidebar,
    required this.onSidebarStrong,
    required this.onSidebar,
    required this.onSidebarMuted,
    required this.onSidebarFaint,
    required this.sidebarAccent,
    required this.brandWarm,
    required this.fieldFrame,
    required this.fieldFrameEdge,
    required this.brandGradient,
    required this.chatBubble,
    required this.amberInk,
    required this.roseInk,
    required this.tealInk,
    required this.scrim,
    required this.shadow,
    required this.chartSeries,
    required this.tableStripe,
    required this.tableSummary,
    required this.tealMuted,
    required this.tooltip,
    required this.onTooltip,
    required this.onTooltipMuted,
  });

  /// Page background.
  final Color sand;

  /// Slightly off the surface: table stripes, quiet panels.
  final Color paper;

  /// Cards, tables and inputs.
  final Color surface;
  final Color border;
  final Color ink;
  final Color muted;

  /// Accent, with the soft variant for tinted backgrounds. The same pattern
  /// holds for the status roles: [green] success, [amber] warning, [rose]
  /// error, [blue] information, [violet] highlight.
  final Color teal;
  final Color tealSoft;
  final Color amber;
  final Color amberSoft;
  final Color rose;
  final Color roseSoft;
  final Color blue;
  final Color blueSoft;
  final Color green;
  final Color greenSoft;
  final Color violet;
  final Color violetSoft;

  /// Label on a [teal] fill.
  final Color onAccent;

  /// The admin sidebar stays dark in both themes.
  final Color sidebar;
  final Color onSidebarStrong;
  final Color onSidebar;
  final Color onSidebarMuted;
  final Color onSidebarFaint;
  final Color sidebarAccent;

  /// The warm half of the logo glyph, which reads on light and dark.
  final Color brandWarm;

  /// Frame of the field app on wide screens; dark in both themes.
  final Color fieldFrame;
  final Color fieldFrameEdge;

  /// Gradient of the login page and the branded headers.
  final List<Color> brandGradient;
  final Color chatBubble;

  /// Text on the soft surface of its status role.
  final Color amberInk;
  final Color roseInk;
  final Color tealInk;

  /// Barrier behind dialogs and sheets.
  final Color scrim;

  /// Drop shadows.
  final Color shadow;

  /// Series of a bar or line chart, in order of use.
  final List<Color> chartSeries;
  final Color tableStripe;
  final Color tableSummary;

  /// A reference mark beside a full [teal] one, such as the Soll bar next to
  /// the Ist bar; at least 3:1 against [surface].
  final Color tealMuted;

  /// Background of a chart tooltip, with [onTooltip] and [onTooltipMuted] for
  /// its title and detail lines.
  final Color tooltip;
  final Color onTooltip;
  final Color onTooltipMuted;

  static const light = NahbarPalette(
    sand: Color(0xFFF7F5F0),
    paper: Color(0xFFFBFAF7),
    surface: Color(0xFFFFFFFF),
    border: Color(0xFFE4E0D7),
    ink: Color(0xFF17211F),
    muted: Color(0xFF5F6C66),
    teal: Color(0xFF0F766E),
    tealSoft: Color(0xFFE3F1EE),
    amber: Color(0xFFA14A06),
    amberSoft: Color(0xFFFBEBD7),
    rose: Color(0xFFBE123C),
    roseSoft: Color(0xFFFCE7EC),
    blue: Color(0xFF1D4ED8),
    blueSoft: Color(0xFFE6EDFC),
    green: Color(0xFF137238),
    greenSoft: Color(0xFFE5F4EA),
    violet: Color(0xFF6D28D9),
    violetSoft: Color(0xFFEEE8FB),
    onAccent: Colors.white,
    sidebar: _sidebar,
    onSidebarStrong: _onSidebarStrong,
    onSidebar: _onSidebar,
    onSidebarMuted: _onSidebarMuted,
    onSidebarFaint: _onSidebarFaint,
    sidebarAccent: _sidebarAccent,
    brandWarm: _brandWarm,
    fieldFrame: _sidebar,
    fieldFrameEdge: _fieldFrameEdge,
    brandGradient: _brandGradient,
    chatBubble: Color(0xFFF4F2EC),
    amberInk: Color(0xFF6B3A08),
    roseInk: Color(0xFF7A1230),
    tealInk: Color(0xFF0B4F49),
    scrim: Color(0x61000000),
    shadow: Color(0x42000000),
    chartSeries: [
      Color(0xFF0F766E),
      Color(0xFF1D4ED8),
      Color(0xFF6D28D9),
      Color(0xFFA14A06),
    ],
    tableStripe: Color(0xFFFBFAF7),
    tableSummary: Color(0xFFFFFFFF),
    tealMuted: Color(0xFF509C94),
    tooltip: Color(0xFF0B3B36),
    onTooltip: Color(0xFFFFFFFF),
    onTooltipMuted: Color(0xFFB6C4C3),
  );

  static const dark = NahbarPalette(
    sand: Color(0xFF111816),
    paper: Color(0xFF151D1B),
    surface: Color(0xFF1A2321),
    border: Color(0xFF2E3B37),
    ink: Color(0xFFE6ECE9),
    muted: Color(0xFF9AA8A1),
    teal: Color(0xFF5EC4B6),
    tealSoft: Color(0xFF153A35),
    amber: Color(0xFFF5A35B),
    amberSoft: Color(0xFF3F2A12),
    rose: Color(0xFFFB7190),
    roseSoft: Color(0xFF45182A),
    blue: Color(0xFF82A8F8),
    blueSoft: Color(0xFF1B2A4F),
    green: Color(0xFF5CCB86),
    greenSoft: Color(0xFF163A24),
    violet: Color(0xFFB79CF7),
    violetSoft: Color(0xFF2A2145),
    onAccent: Color(0xFF0B1F1C),
    sidebar: _sidebar,
    onSidebarStrong: _onSidebarStrong,
    onSidebar: _onSidebar,
    onSidebarMuted: _onSidebarMuted,
    onSidebarFaint: _onSidebarFaint,
    sidebarAccent: _sidebarAccent,
    brandWarm: _brandWarm,
    fieldFrame: _sidebar,
    fieldFrameEdge: _fieldFrameEdge,
    brandGradient: _brandGradient,
    chatBubble: Color(0xFF1F2A27),
    amberInk: Color(0xFFF8C089),
    roseInk: Color(0xFFFDA4B8),
    tealInk: Color(0xFF9FE3D6),
    scrim: Color(0x80000000),
    shadow: Color(0x99000000),
    chartSeries: [
      Color(0xFF5EC4B6),
      Color(0xFF82A8F8),
      Color(0xFFB79CF7),
      Color(0xFFF5A35B),
    ],
    tableStripe: Color(0xFF1D2725),
    tableSummary: Color(0xFF232E2B),
    tealMuted: Color(0xFF358379),
    tooltip: Color(0xFF2B4A44),
    onTooltip: Color(0xFFFFFFFF),
    onTooltipMuted: Color(0xFFC9D6D3),
  );

  List<Object> get _values => [
    sand, paper, surface, border, ink, muted, teal, tealSoft, amber, //
    amberSoft, rose, roseSoft, blue, blueSoft, green, greenSoft, violet,
    violetSoft, onAccent, sidebar, onSidebarStrong, onSidebar,
    onSidebarMuted,
    onSidebarFaint,
    sidebarAccent,
    brandWarm,
    fieldFrame,
    fieldFrameEdge,
    ...brandGradient, chatBubble, amberInk, roseInk, tealInk, scrim, shadow,
    ...chartSeries, tableStripe, tableSummary, tealMuted, tooltip, onTooltip,
    onTooltipMuted,
  ];

  @override
  bool operator ==(Object other) =>
      other is NahbarPalette && listEquals(other._values, _values);

  @override
  int get hashCode => Object.hashAll(_values);

  @override
  NahbarPalette copyWith({
    Color? sand,
    Color? paper,
    Color? surface,
    Color? border,
    Color? ink,
    Color? muted,
    Color? teal,
    Color? tealSoft,
    Color? amber,
    Color? amberSoft,
    Color? rose,
    Color? roseSoft,
    Color? blue,
    Color? blueSoft,
    Color? green,
    Color? greenSoft,
    Color? violet,
    Color? violetSoft,
    Color? onAccent,
    Color? sidebar,
    Color? onSidebarStrong,
    Color? onSidebar,
    Color? onSidebarMuted,
    Color? onSidebarFaint,
    Color? sidebarAccent,
    Color? brandWarm,
    Color? fieldFrame,
    Color? fieldFrameEdge,
    List<Color>? brandGradient,
    Color? chatBubble,
    Color? amberInk,
    Color? roseInk,
    Color? tealInk,
    Color? scrim,
    Color? shadow,
    List<Color>? chartSeries,
    Color? tableStripe,
    Color? tableSummary,
    Color? tealMuted,
    Color? tooltip,
    Color? onTooltip,
    Color? onTooltipMuted,
  }) => NahbarPalette(
    sand: sand ?? this.sand,
    paper: paper ?? this.paper,
    surface: surface ?? this.surface,
    border: border ?? this.border,
    ink: ink ?? this.ink,
    muted: muted ?? this.muted,
    teal: teal ?? this.teal,
    tealSoft: tealSoft ?? this.tealSoft,
    amber: amber ?? this.amber,
    amberSoft: amberSoft ?? this.amberSoft,
    rose: rose ?? this.rose,
    roseSoft: roseSoft ?? this.roseSoft,
    blue: blue ?? this.blue,
    blueSoft: blueSoft ?? this.blueSoft,
    green: green ?? this.green,
    greenSoft: greenSoft ?? this.greenSoft,
    violet: violet ?? this.violet,
    violetSoft: violetSoft ?? this.violetSoft,
    onAccent: onAccent ?? this.onAccent,
    sidebar: sidebar ?? this.sidebar,
    onSidebarStrong: onSidebarStrong ?? this.onSidebarStrong,
    onSidebar: onSidebar ?? this.onSidebar,
    onSidebarMuted: onSidebarMuted ?? this.onSidebarMuted,
    onSidebarFaint: onSidebarFaint ?? this.onSidebarFaint,
    sidebarAccent: sidebarAccent ?? this.sidebarAccent,
    brandWarm: brandWarm ?? this.brandWarm,
    fieldFrame: fieldFrame ?? this.fieldFrame,
    fieldFrameEdge: fieldFrameEdge ?? this.fieldFrameEdge,
    brandGradient: brandGradient ?? this.brandGradient,
    chatBubble: chatBubble ?? this.chatBubble,
    amberInk: amberInk ?? this.amberInk,
    roseInk: roseInk ?? this.roseInk,
    tealInk: tealInk ?? this.tealInk,
    scrim: scrim ?? this.scrim,
    shadow: shadow ?? this.shadow,
    chartSeries: chartSeries ?? this.chartSeries,
    tableStripe: tableStripe ?? this.tableStripe,
    tableSummary: tableSummary ?? this.tableSummary,
    tealMuted: tealMuted ?? this.tealMuted,
    tooltip: tooltip ?? this.tooltip,
    onTooltip: onTooltip ?? this.onTooltip,
    onTooltipMuted: onTooltipMuted ?? this.onTooltipMuted,
  );

  @override
  NahbarPalette lerp(NahbarPalette? other, double t) {
    if (other == null) return this;
    Color mix(Color a, Color b) => Color.lerp(a, b, t)!;
    List<Color> mixAll(List<Color> a, List<Color> b) => [
      for (var i = 0; i < a.length; i++) mix(a[i], b[i]),
    ];
    return NahbarPalette(
      sand: mix(sand, other.sand),
      paper: mix(paper, other.paper),
      surface: mix(surface, other.surface),
      border: mix(border, other.border),
      ink: mix(ink, other.ink),
      muted: mix(muted, other.muted),
      teal: mix(teal, other.teal),
      tealSoft: mix(tealSoft, other.tealSoft),
      amber: mix(amber, other.amber),
      amberSoft: mix(amberSoft, other.amberSoft),
      rose: mix(rose, other.rose),
      roseSoft: mix(roseSoft, other.roseSoft),
      blue: mix(blue, other.blue),
      blueSoft: mix(blueSoft, other.blueSoft),
      green: mix(green, other.green),
      greenSoft: mix(greenSoft, other.greenSoft),
      violet: mix(violet, other.violet),
      violetSoft: mix(violetSoft, other.violetSoft),
      onAccent: mix(onAccent, other.onAccent),
      sidebar: mix(sidebar, other.sidebar),
      onSidebarStrong: mix(onSidebarStrong, other.onSidebarStrong),
      onSidebar: mix(onSidebar, other.onSidebar),
      onSidebarMuted: mix(onSidebarMuted, other.onSidebarMuted),
      onSidebarFaint: mix(onSidebarFaint, other.onSidebarFaint),
      sidebarAccent: mix(sidebarAccent, other.sidebarAccent),
      brandWarm: mix(brandWarm, other.brandWarm),
      fieldFrame: mix(fieldFrame, other.fieldFrame),
      fieldFrameEdge: mix(fieldFrameEdge, other.fieldFrameEdge),
      brandGradient: mixAll(brandGradient, other.brandGradient),
      chatBubble: mix(chatBubble, other.chatBubble),
      amberInk: mix(amberInk, other.amberInk),
      roseInk: mix(roseInk, other.roseInk),
      tealInk: mix(tealInk, other.tealInk),
      scrim: mix(scrim, other.scrim),
      shadow: mix(shadow, other.shadow),
      chartSeries: mixAll(chartSeries, other.chartSeries),
      tableStripe: mix(tableStripe, other.tableStripe),
      tableSummary: mix(tableSummary, other.tableSummary),
      tealMuted: mix(tealMuted, other.tealMuted),
      tooltip: mix(tooltip, other.tooltip),
      onTooltip: mix(onTooltip, other.onTooltip),
      onTooltipMuted: mix(onTooltipMuted, other.onTooltipMuted),
    );
  }
}

extension NahbarPaletteContext on BuildContext {
  /// The colour roles of the active theme. A plain `ThemeData` without the
  /// extension, as a test or a preview may build, gets the palette of its
  /// brightness.
  NahbarPalette get colors {
    final theme = Theme.of(this);
    return theme.extension<NahbarPalette>() ??
        (theme.brightness == Brightness.dark
            ? NahbarPalette.dark
            : NahbarPalette.light);
  }

  /// Secondary text in the muted colour of the active theme.
  TextStyle get smallText => AppText.small.copyWith(color: colors.muted);

  /// Field and column labels in the muted colour of the active theme.
  TextStyle get labelText => AppText.label.copyWith(color: colors.muted);

  /// A colour a person picked, such as an employee's colour, as text on the
  /// surface of the active theme: unchanged when it reads there, otherwise
  /// moved towards the ink until it reaches [minContrast].
  Color legible(Color picked, {double minContrast = 4.5}) {
    final palette = colors;
    final surface = palette.surface.computeLuminance();
    for (var step = 0; step <= 10; step++) {
      final candidate = Color.lerp(picked, palette.ink, step / 10)!;
      final text = candidate.computeLuminance();
      final ratio =
          (math.max(text, surface) + 0.05) / (math.min(text, surface) + 0.05);
      if (ratio >= minContrast) return candidate;
    }
    return palette.ink;
  }
}

extension PageInsets on BuildContext {
  /// The gutter every office page shares: [AppSpacing.xl] from [compactWidth]
  /// up, [AppSpacing.lg] below it, so the left edge never jumps between pages.
  double get pageGutter =>
      MediaQuery.widthOf(this) < compactWidth ? AppSpacing.lg : AppSpacing.xl;

  /// [pageGutter] on all four sides, the padding of a page's scroll view.
  EdgeInsets get pagePadding => EdgeInsets.all(pageGutter);
}

extension FilterControlStyle on BuildContext {
  /// The theme's body text in the one label style of a filter row's controls.
  TextStyle get filterControlStyle =>
      Theme.of(this).textTheme.bodyMedium!.merge(AppText.filterControl);
}

/// Padding and gaps in logical pixels.
abstract final class AppSpacing {
  static const xs = 4.0;
  static const sm = 8.0;
  static const md = 12.0;
  static const lg = 16.0;
  static const xl = 24.0;
  static const xxl = 32.0;
}

/// Layout of the cells of a table.
abstract final class AppTable {
  /// Space between neighbouring cells in the headings, the rows and the summary.
  static const columnGap = AppSpacing.md;
}

/// Viewport width below which a layout folds away its secondary sections.
const compactWidth = 600.0;

/// Width of the available area from which a layout shows its wide variant,
/// e.g. roomy instead of compact statistics.
const wideWidth = 900.0;

/// Width of an `InfoRow` label on a wide layout.
const infoLabelWidth = 150.0;

/// Row width below which an `InfoRow` stacks its label above the value.
const infoStackWidth = 440.0;

/// Page width from which a detail header keeps its chips beside the name and
/// shows every action instead of the compact menu.
const detailHeaderWideWidth = 760.0;

/// Widest the name and meta lines of a detail header grow before the actions
/// move below them.
const detailHeaderTitleMaxWidth = 520.0;

/// A window lower than this gets the compact record header, so the header and
/// the tabs that stay in place leave room for the content.
const recordHeaderMinHeight = 600.0;

/// The narrowest a record tab gets; with less room the tab bar scrolls.
const recordTabMinWidth = 116.0;

/// Uniform corner radii for shapes, surfaces and their ink responses.
abstract final class AppRadius {
  static const sm = BorderRadius.all(Radius.circular(8));
  static const md = BorderRadius.all(Radius.circular(10));
  static const lg = BorderRadius.all(Radius.circular(12));
  static const xl = BorderRadius.all(Radius.circular(18));

  /// Fully rounded ends for badges and pills.
  static const pill = BorderRadius.all(Radius.circular(999));
}

/// Explicit glyph sizes in logical pixels. Omit the size to inherit the theme.
abstract final class AppIconSize {
  static const sm = 16.0;
  static const md = 18.0;
  static const lg = 20.0;
  static const xl = 24.0;

  /// Side of the square tile that frames a glyph.
  static const tile = 38.0;
}

/// Heights of controls that sit in a row beside each other.
abstract final class AppControlHeight {
  /// A segmented switch between views of one page.
  static const viewSwitch = 40.0;

  /// Filter selects, filter chips and the export button of a filter row.
  static const filter = 40.0;
}

/// Inner padding of the labelled controls in a filter row.
const filterControlPadding = EdgeInsets.symmetric(
  horizontal: AppSpacing.md,
  vertical: AppSpacing.sm,
);

/// Measurements of one button size: the height floor, the side padding of a
/// filled or outlined button and of a text button, the label size, the icon
/// beside a label and the glyph of an icon-only button. [AppButton] and
/// [AppIconButton] pick one by `ButtonSize`.
class AppButtonMetrics {
  const AppButtonMetrics({
    required this.minHeight,
    required this.padding,
    required this.textPadding,
    required this.fontSize,
    required this.iconSize,
    required this.glyphSize,
  });

  final double minHeight;
  final double padding;
  final double textPadding;
  final double fontSize;
  final double iconSize;
  final double glyphSize;

  /// Floor of a compact text button, which fits a fixed-height dialog row.
  static const compactMinWidth = 48.0;

  /// A button never gets narrower than this, whatever its label.
  static const minWidth = 64.0;

  /// Gap between the glyph and the label.
  static const gap = AppSpacing.sm;
}

/// The button scale. Small is for dense toolbars and table rows, medium for
/// pages and dialogs, large for touch-first flows such as the field app.
abstract final class AppButtonSize {
  static const small = AppButtonMetrics(
    minHeight: 32,
    padding: AppSpacing.md,
    textPadding: AppSpacing.sm,
    fontSize: 13,
    iconSize: AppIconSize.sm,
    glyphSize: AppIconSize.lg,
  );
  static const medium = AppButtonMetrics(
    minHeight: 40,
    padding: AppSpacing.lg,
    textPadding: AppSpacing.md,
    fontSize: 14,
    iconSize: AppIconSize.md,
    glyphSize: AppIconSize.xl,
  );
  static const large = AppButtonMetrics(
    minHeight: 48,
    padding: AppSpacing.xl,
    textPadding: AppSpacing.lg,
    fontSize: 15,
    iconSize: AppIconSize.lg,
    glyphSize: AppIconSize.xl,
  );
}

/// The three button looks for one [AppButtonMetrics] in the colours of one
/// palette, shared by the theme and by `AppButton`, so a raw Material button
/// looks like `AppButton.medium`. The colours default to the normal tone.
abstract final class AppButtonStyles {
  /// A button's textStyle replaces the default instead of merging into it,
  /// so the label names the app's family, or it renders in the platform font.
  static TextStyle _label(AppButtonMetrics m) => TextStyle(
    fontFamily: 'Roboto',
    fontFamilyFallback: symbolFallbackFonts,
    fontWeight: FontWeight.w600,
    fontSize: m.fontSize,
  );

  static EdgeInsets _padding(double horizontal) =>
      EdgeInsets.symmetric(horizontal: horizontal, vertical: AppSpacing.xs);

  static Size _minimum(AppButtonMetrics m) =>
      Size(AppButtonMetrics.minWidth, m.minHeight);

  static ButtonStyle filled(
    AppButtonMetrics m,
    NahbarPalette colors, {
    Color? background,
    Color? foreground,
  }) => FilledButton.styleFrom(
    backgroundColor: background ?? colors.teal,
    foregroundColor: foreground ?? colors.onAccent,
    padding: _padding(m.padding),
    minimumSize: _minimum(m),
    shape: RoundedRectangleBorder(borderRadius: AppRadius.lg),
    textStyle: _label(m),
  );

  static ButtonStyle outlined(
    AppButtonMetrics m,
    NahbarPalette colors, {
    Color? foreground,
    Color? line,
  }) => OutlinedButton.styleFrom(
    foregroundColor: foreground ?? colors.ink,
    padding: _padding(m.padding),
    minimumSize: _minimum(m),
    side: BorderSide(color: line ?? colors.border),
    shape: RoundedRectangleBorder(borderRadius: AppRadius.lg),
    textStyle: _label(m),
  );

  /// [compact] narrows the padding and the width floor, for the actions of a
  /// dialog that has a fixed height such as the time picker.
  static ButtonStyle text(
    AppButtonMetrics m,
    NahbarPalette colors, {
    Color? foreground,
    bool compact = false,
  }) => TextButton.styleFrom(
    foregroundColor: foreground ?? colors.teal,
    padding: _padding(compact ? AppSpacing.sm : m.textPadding),
    minimumSize: compact
        ? Size(AppButtonMetrics.compactMinWidth, m.minHeight)
        : _minimum(m),
    textStyle: _label(m),
  );
}

/// Bundled subsets for the arrows, key symbols and reaction emoji Roboto lacks;
/// the web build loads no fonts from a CDN, so without them these characters
/// render as boxes.
const symbolFallbackFonts = [
  'NotoSansMath',
  'NotoSansSymbols2',
  'NotoColorEmoji',
];

/// Dims the page behind dialogs and the drawer; the Material default is lighter.
const _scrim = Colors.black54;

/// Shows pages at once: go_router animates them through the theme.
final _instantPages = PageTransitionsTheme(
  builders: {
    for (final platform in TargetPlatform.values)
      platform: const _InstantPageTransitionsBuilder(),
  },
);

class _InstantPageTransitionsBuilder extends PageTransitionsBuilder {
  const _InstantPageTransitionsBuilder();

  @override
  Duration get transitionDuration => Duration.zero;

  @override
  Widget buildTransitions<T>(
    PageRoute<T> route,
    BuildContext context,
    Animation<double> animation,
    Animation<double> secondaryAnimation,
    Widget child,
  ) => child;
}

ThemeData buildNahbarTheme([Brightness brightness = Brightness.light]) {
  final dark = brightness == Brightness.dark;
  final palette = dark ? NahbarPalette.dark : NahbarPalette.light;
  var scheme =
      ColorScheme.fromSeed(
        seedColor: Color(0xFF0F766E),
        brightness: brightness,
      ).copyWith(
        primary: palette.teal,
        onPrimary: palette.onAccent,
        secondary: palette.amber,
        surface: palette.surface,
        error: palette.rose,
      );
  if (dark) {
    scheme = scheme.copyWith(
      onSurface: palette.ink,
      onSurfaceVariant: palette.muted,
      outline: palette.muted,
      outlineVariant: palette.border,
      surfaceContainerLowest: palette.sand,
      surfaceContainerLow: palette.paper,
      surfaceContainer: palette.surface,
      surfaceContainerHigh: palette.tableStripe,
      surfaceContainerHighest: palette.tableSummary,
    );
  }
  final typography = Typography.material2021();
  final textTheme = (dark ? typography.white : typography.black).apply(
    fontFamily: 'Roboto',
    fontFamilyFallback: symbolFallbackFonts,
    bodyColor: palette.ink,
    displayColor: palette.ink,
  );

  return ThemeData(
    useMaterial3: true,
    brightness: brightness,
    fontFamily: 'Roboto',
    fontFamilyFallback: symbolFallbackFonts,
    colorScheme: scheme,
    scaffoldBackgroundColor: palette.sand,
    visualDensity: VisualDensity.standard,
    extensions: [palette],
    textTheme: textTheme,
    dividerColor: palette.border,
    inputDecorationTheme: InputDecorationTheme(
      filled: true,
      fillColor: palette.surface,
      contentPadding: const EdgeInsets.symmetric(
        horizontal: 14,
        vertical: AppSpacing.md,
      ),
      hintStyle: TextStyle(color: palette.muted, fontSize: 14),
      border: OutlineInputBorder(
        borderRadius: AppRadius.lg,
        borderSide: BorderSide(color: palette.border),
      ),
      enabledBorder: OutlineInputBorder(
        borderRadius: AppRadius.lg,
        borderSide: BorderSide(color: palette.border),
      ),
      focusedBorder: OutlineInputBorder(
        borderRadius: AppRadius.lg,
        borderSide: BorderSide(color: palette.teal, width: 1.4),
      ),
    ),
    filledButtonTheme: FilledButtonThemeData(
      style: AppButtonStyles.filled(AppButtonSize.medium, palette),
    ),
    outlinedButtonTheme: OutlinedButtonThemeData(
      style: AppButtonStyles.outlined(AppButtonSize.medium, palette),
    ),
    textButtonTheme: TextButtonThemeData(
      style: AppButtonStyles.text(AppButtonSize.medium, palette),
    ),
    pageTransitionsTheme: _instantPages,
    dialogTheme: const DialogThemeData(barrierColor: _scrim),
    drawerTheme: const DrawerThemeData(scrimColor: _scrim),
    snackBarTheme: SnackBarThemeData(
      behavior: SnackBarBehavior.floating,
      backgroundColor: palette.sidebar,
      contentTextStyle: TextStyle(color: palette.onSidebarStrong),
      shape: RoundedRectangleBorder(borderRadius: AppRadius.lg),
    ),
  );
}

class AppText {
  static const filterChip = TextStyle(
    fontSize: 11,
    fontWeight: FontWeight.w600,
  );

  /// Heading of a group in the dark sidebar.
  static const navGroup = TextStyle(
    fontSize: 11,
    fontWeight: FontWeight.w600,
    letterSpacing: 0.6,
    color: _onSidebarFaint,
  );

  static const h1 = TextStyle(
    fontSize: 26,
    fontWeight: FontWeight.w700,
    letterSpacing: -0.4,
  );
  static const h2 = TextStyle(
    fontSize: 19,
    fontWeight: FontWeight.w700,
    letterSpacing: -0.2,
  );
  static const h3 = TextStyle(fontSize: 15, fontWeight: FontWeight.w700);
  static const body = TextStyle(fontSize: 14, height: 1.45);

  /// Name in the header of a detail page.
  static const detailTitle = TextStyle(
    fontSize: 17,
    fontWeight: FontWeight.w700,
  );

  /// Value of an `InfoRow`.
  static const infoValue = TextStyle(
    fontSize: 13.5,
    fontWeight: FontWeight.w600,
  );

  /// The one label style of the controls in a filter row.
  static const filterControl = TextStyle(
    fontSize: 13,
    fontWeight: FontWeight.w500,
  );

  /// Default text of a table cell; the column's [emphasis] makes it semibold.
  static const cell = body;
  static const cellEmphasis = TextStyle(
    fontSize: 14,
    fontWeight: FontWeight.w600,
    height: 1.45,
  );

  /// A room of the chat list, semibold while something in it is new.
  static const chatRoom = TextStyle(fontSize: 14, fontWeight: FontWeight.w500);
  static const chatRoomNew = TextStyle(
    fontSize: 14,
    fontWeight: FontWeight.w700,
  );

  /// The number in a chat's mention badge.
  static const chatCount = TextStyle(
    fontSize: 11,
    fontWeight: FontWeight.w700,
    height: 1.6,
  );

  /// Name of a chat message's author.
  static const chatAuthor = TextStyle(
    fontSize: 14,
    fontWeight: FontWeight.w700,
  );

  /// Text of a chat message.
  static const chatText = TextStyle(fontSize: 14.5, height: 1.45);

  /// An emoji to react with, and the count of a reaction.
  static const chatEmoji = TextStyle(fontSize: 20);
  static const chatReaction = TextStyle(
    fontSize: 13,
    fontWeight: FontWeight.w600,
  );

  /// Digits of equal width, so figures in a column line up. Merge it into the
  /// style of numbers.
  static const numeric = TextStyle(
    fontFeatures: [FontFeature.tabularFigures()],
  );

  /// Size and weight of secondary text. The colour comes from
  /// `context.smallText` and `context.labelText`.
  static const small = TextStyle(fontSize: 12.5, height: 1.4);
  static const label = TextStyle(fontSize: 12.5, fontWeight: FontWeight.w600);

  /// Value labels on the axes of a chart.
  static const chartAxis = TextStyle(fontSize: 10);

  /// Category labels under the bars of a chart; the caller sets the colour
  /// from the palette (`muted`).
  static const chartAxisLabel = TextStyle(
    fontSize: 10,
    fontWeight: FontWeight.w600,
  );

  /// First line of a chart tooltip; colour it with `colors.onTooltip`.
  static const tooltipTitle = TextStyle(
    fontSize: 12,
    fontWeight: FontWeight.w700,
  );

  /// Detail lines of a chart tooltip; colour them with `colors.onTooltipMuted`.
  static const tooltipDetail = TextStyle(fontSize: 11);

  /// The number of a [KpiCard].
  static const kpiValue = TextStyle(
    fontSize: 27,
    fontWeight: FontWeight.w700,
    letterSpacing: -0.8,
  );

  /// The number of a compact [KpiCard].
  static const kpiValueCompact = TextStyle(
    fontSize: 20,
    fontWeight: FontWeight.w700,
    letterSpacing: -0.4,
  );
  static const mono = TextStyle(
    fontSize: 13,
    fontFeatures: [FontFeature.tabularFigures()],
  );
}
