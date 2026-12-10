import 'package:flutter/material.dart';

class NahbarColors {
  static const teal = Color(0xFF0F766E);
  static const tealDark = Color(0xFF0B3B36);
  static const tealSoft = Color(0xFFE3F1EE);
  static const amber = Color(0xFFB45309);
  static const amberSoft = Color(0xFFFBEBD7);
  static const rose = Color(0xFFBE123C);
  static const roseSoft = Color(0xFFFCE7EC);
  static const blue = Color(0xFF1D4ED8);
  static const blueSoft = Color(0xFFE6EDFC);
  static const green = Color(0xFF15803D);
  static const greenSoft = Color(0xFFE5F4EA);
  static const sand = Color(0xFFF7F5F0);
  static const paper = Color(0xFFFBFAF7);
  static const surface = Colors.white;
  static const ink = Color(0xFF17211F);
  static const muted = Color(0xFF68766F);
  static const border = Color(0xFFE4E0D7);
  static const violet = Color(0xFF6D28D9);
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

/// Viewport width below which a layout folds away its secondary sections.
const compactWidth = 600.0;

/// Uniform corner radii for shapes, surfaces and their ink responses.
abstract final class AppRadius {
  static const sm = BorderRadius.all(Radius.circular(8));
  static const md = BorderRadius.all(Radius.circular(10));
  static const lg = BorderRadius.all(Radius.circular(12));
  static const xl = BorderRadius.all(Radius.circular(18));
}

/// Explicit glyph sizes in logical pixels. Omit the size to inherit the theme.
abstract final class AppIconSize {
  static const sm = 16.0;
  static const md = 18.0;
  static const lg = 20.0;
  static const xl = 24.0;
}

/// Bundled subsets for the arrows and key symbols Roboto lacks; the web build
/// loads no fonts from a CDN, so without them these characters render as boxes.
const symbolFallbackFonts = ['NotoSansMath', 'NotoSansSymbols2'];

ThemeData buildNahbarTheme() {
  final scheme =
      ColorScheme.fromSeed(
        seedColor: NahbarColors.teal,
        brightness: Brightness.light,
      ).copyWith(
        primary: NahbarColors.teal,
        secondary: NahbarColors.amber,
        surface: NahbarColors.surface,
        error: NahbarColors.rose,
      );

  return ThemeData(
    useMaterial3: true,
    fontFamily: 'Roboto',
    fontFamilyFallback: symbolFallbackFonts,
    colorScheme: scheme,
    scaffoldBackgroundColor: NahbarColors.sand,
    visualDensity: VisualDensity.standard,
    textTheme: Typography.material2021().black.apply(
      fontFamily: 'Roboto',
      fontFamilyFallback: symbolFallbackFonts,
      bodyColor: NahbarColors.ink,
      displayColor: NahbarColors.ink,
    ),
    dividerColor: NahbarColors.border,
    inputDecorationTheme: InputDecorationTheme(
      filled: true,
      fillColor: Colors.white,
      contentPadding: const EdgeInsets.symmetric(
        horizontal: 14,
        vertical: AppSpacing.md,
      ),
      hintStyle: const TextStyle(color: NahbarColors.muted, fontSize: 14),
      border: OutlineInputBorder(
        borderRadius: AppRadius.lg,
        borderSide: const BorderSide(color: NahbarColors.border),
      ),
      enabledBorder: OutlineInputBorder(
        borderRadius: AppRadius.lg,
        borderSide: const BorderSide(color: NahbarColors.border),
      ),
      focusedBorder: OutlineInputBorder(
        borderRadius: AppRadius.lg,
        borderSide: const BorderSide(color: NahbarColors.teal, width: 1.4),
      ),
    ),
    filledButtonTheme: FilledButtonThemeData(
      style: FilledButton.styleFrom(
        backgroundColor: NahbarColors.teal,
        foregroundColor: Colors.white,
        padding: const EdgeInsets.symmetric(horizontal: 18, vertical: 14),
        shape: RoundedRectangleBorder(borderRadius: AppRadius.lg),
        textStyle: const TextStyle(fontWeight: FontWeight.w600, fontSize: 14),
      ),
    ),
    outlinedButtonTheme: OutlinedButtonThemeData(
      style: OutlinedButton.styleFrom(
        foregroundColor: NahbarColors.ink,
        padding: const EdgeInsets.symmetric(
          horizontal: AppSpacing.lg,
          vertical: 13,
        ),
        side: const BorderSide(color: NahbarColors.border),
        shape: RoundedRectangleBorder(borderRadius: AppRadius.lg),
        textStyle: const TextStyle(fontWeight: FontWeight.w600, fontSize: 14),
      ),
    ),
    textButtonTheme: TextButtonThemeData(
      style: TextButton.styleFrom(
        foregroundColor: NahbarColors.teal,
        textStyle: const TextStyle(fontWeight: FontWeight.w600, fontSize: 14),
      ),
    ),
    snackBarTheme: SnackBarThemeData(
      behavior: SnackBarBehavior.floating,
      backgroundColor: NahbarColors.tealDark,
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
    color: Colors.white38,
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
  static const small = TextStyle(
    fontSize: 12.5,
    color: NahbarColors.muted,
    height: 1.4,
  );
  static const label = TextStyle(
    fontSize: 12.5,
    fontWeight: FontWeight.w600,
    color: NahbarColors.muted,
  );

  /// Value labels on the axes of a chart.
  static const chartAxis = TextStyle(fontSize: 10, color: NahbarColors.muted);

  /// Category labels under the bars of a chart.
  static const chartAxisLabel = TextStyle(
    fontSize: 10,
    fontWeight: FontWeight.w600,
    color: NahbarColors.muted,
  );

  /// First line of a chart tooltip, on the dark teal tooltip colour.
  static const tooltipTitle = TextStyle(
    fontSize: 12,
    fontWeight: FontWeight.w700,
    color: Colors.white,
  );

  /// Detail lines of a chart tooltip.
  static const tooltipDetail = TextStyle(fontSize: 11, color: Colors.white70);

  static const mono = TextStyle(
    fontSize: 13,
    fontFeatures: [FontFeature.tabularFigures()],
  );
}
