import 'dart:math' as math;

import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nahbar/theme.dart';

/// WCAG 2.1 relative luminance of an opaque colour.
double _luminance(Color color) {
  double channel(double value) => value <= 0.03928
      ? value / 12.92
      : math.pow((value + 0.055) / 1.055, 2.4).toDouble();
  return 0.2126 * channel(color.r) +
      0.7152 * channel(color.g) +
      0.0722 * channel(color.b);
}

/// WCAG 2.1 contrast ratio between two opaque colours.
double contrastRatio(Color a, Color b) {
  final first = _luminance(a);
  final second = _luminance(b);
  final lighter = math.max(first, second);
  final darker = math.min(first, second);
  return (lighter + 0.05) / (darker + 0.05);
}

const _textMinimum = 4.5;
const _graphicMinimum = 3.0;

/// Every contrast pair the spec demands of [palette], as messages naming the
/// role, the theme, the background and the measured ratio.
List<String> contrastFailures(String theme, NahbarPalette palette) {
  final failures = <String>[];
  void check(
    String role,
    Color foreground,
    String backgroundName,
    Color background,
    double minimum,
  ) {
    final ratio = contrastRatio(foreground, background);
    if (ratio < minimum) {
      failures.add(
        '$role in the $theme theme on $backgroundName reaches '
        '${ratio.toStringAsFixed(2)} : 1, needs $minimum : 1',
      );
    }
  }

  final grounds = {
    'sand': palette.sand,
    'surface': palette.surface,
    'paper': palette.paper,
  };
  for (final ground in grounds.entries) {
    check('ink', palette.ink, ground.key, ground.value, _textMinimum);
    check('muted', palette.muted, ground.key, ground.value, _textMinimum);
  }
  check('muted', palette.muted, 'tealSoft', palette.tealSoft, _textMinimum);

  final statuses = {
    'teal': (palette.teal, palette.tealSoft),
    'amber': (palette.amber, palette.amberSoft),
    'rose': (palette.rose, palette.roseSoft),
    'blue': (palette.blue, palette.blueSoft),
    'green': (palette.green, palette.greenSoft),
    'violet': (palette.violet, palette.violetSoft),
  };
  for (final status in statuses.entries) {
    final (color, soft) = status.value;
    for (final ground in grounds.entries) {
      check(status.key, color, ground.key, ground.value, _textMinimum);
    }
    check(status.key, color, '${status.key}Soft', soft, _textMinimum);
  }

  final inks = {
    'amberInk': (palette.amberInk, 'amberSoft', palette.amberSoft),
    'roseInk': (palette.roseInk, 'roseSoft', palette.roseSoft),
    'tealInk': (palette.tealInk, 'tealSoft', palette.tealSoft),
  };
  for (final ink in inks.entries) {
    final (color, softName, soft) = ink.value;
    check(ink.key, color, softName, soft, _textMinimum);
  }

  for (var index = 0; index < palette.chartSeries.length; index++) {
    check(
      'chartSeries[$index]',
      palette.chartSeries[index],
      'surface',
      palette.surface,
      _graphicMinimum,
    );
  }
  check(
    'tealMuted',
    palette.tealMuted,
    'surface',
    palette.surface,
    _graphicMinimum,
  );
  check(
    'onTooltip',
    palette.onTooltip,
    'tooltip',
    palette.tooltip,
    _textMinimum,
  );
  check(
    'onTooltipMuted',
    palette.onTooltipMuted,
    'tooltip',
    palette.tooltip,
    _textMinimum,
  );
  return failures;
}

void main() {
  const palettes = {'light': NahbarPalette.light, 'dark': NahbarPalette.dark};

  for (final entry in palettes.entries) {
    test('every contrast pair of the ${entry.key} theme holds', () {
      expect(contrastFailures(entry.key, entry.value), isEmpty);
    });
  }

  group('weak pairs of the light theme', () {
    test('warning on its soft surface reaches 4.5 : 1', () {
      expect(
        contrastRatio(NahbarPalette.light.amber, NahbarPalette.light.amberSoft),
        greaterThanOrEqualTo(4.5),
      );
    });

    test('success on its soft surface reaches 4.5 : 1', () {
      expect(
        contrastRatio(NahbarPalette.light.green, NahbarPalette.light.greenSoft),
        greaterThanOrEqualTo(4.5),
      );
    });

    test('muted text on sand reaches 4.5 : 1', () {
      expect(
        contrastRatio(NahbarPalette.light.muted, NahbarPalette.light.sand),
        greaterThanOrEqualTo(4.5),
      );
    });
  });

  test('muted text on the dark surface reaches 4.5 : 1', () {
    expect(
      contrastRatio(NahbarPalette.dark.muted, NahbarPalette.dark.surface),
      greaterThanOrEqualTo(4.5),
    );
  });

  group('buttons', () {
    test('onAccent on teal reaches 7 : 1 in the dark theme', () {
      expect(
        contrastRatio(NahbarPalette.dark.onAccent, NahbarPalette.dark.teal),
        greaterThanOrEqualTo(7),
      );
    });

    test('onAccent on teal reaches AA in the light theme', () {
      expect(
        contrastRatio(NahbarPalette.light.onAccent, NahbarPalette.light.teal),
        greaterThanOrEqualTo(4.5),
      );
    });
  });

  test(
    'a success colour of 3.7 : 1 on the dark surface fails and is named',
    () {
      final weak = NahbarPalette.dark.copyWith(green: const Color(0xFF2F8A55));
      final failures = contrastFailures('dark', weak);
      expect(failures, isNotEmpty);
      expect(
        failures,
        contains(startsWith('green in the dark theme on surface reaches 3.7')),
      );
    },
  );

  test('the contrast ratio matches the WCAG reference values', () {
    expect(contrastRatio(Colors.black, Colors.white), closeTo(21, 0.001));
    expect(contrastRatio(Colors.white, Colors.white), closeTo(1, 0.001));
  });
}
