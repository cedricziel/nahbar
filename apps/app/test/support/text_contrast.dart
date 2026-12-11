import 'dart:math' as math;

import 'package:flutter/material.dart';
import 'package:flutter/rendering.dart';
import 'package:flutter_test/flutter_test.dart';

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
  return (math.max(first, second) + 0.05) / (math.min(first, second) + 0.05);
}

/// A visible text that is hard to read on the surface under it.
class LowContrastText {
  const LowContrastText(this.text, this.ratio, this.foreground, this.surface);

  final String text;
  final double ratio;
  final Color foreground;
  final Color surface;

  static String _hex(Color color) =>
      '#${(color.toARGB32() & 0xFFFFFF).toRadixString(16).padLeft(6, '0')}';

  @override
  String toString() =>
      '„$text“ reaches ${ratio.toStringAsFixed(2)} : 1 '
      '(${_hex(foreground)} on ${_hex(surface)})';
}

/// The colour a surface layer paints, or null for a layer that paints none.
Color? _layerColor(RenderObject object) {
  if (object is RenderDecoratedBox) {
    final decoration = object.decoration;
    if (decoration is BoxDecoration) return decoration.color;
  }
  if (object is RenderPhysicalModel) return object.color;
  if (object is RenderPhysicalShape) return object.color;
  // ColoredBox's render object is private to the framework.
  if (object.runtimeType.toString() == '_RenderColoredBox') {
    return (object as dynamic).color as Color;
  }
  return null;
}

/// The colour a user sees behind [paragraph]: the layers of its ancestors,
/// blended down to the first opaque one, or to [page] when none is.
Color surfaceBehind(RenderObject paragraph, Color page) {
  final layers = <Color>[];
  for (
    RenderObject? node = paragraph.parent;
    node != null;
    node = node.parent
  ) {
    final color = _layerColor(node);
    if (color == null || color.a == 0) continue;
    layers.add(color);
    if (color.a == 1) break;
  }
  var surface = layers.isNotEmpty && layers.last.a == 1
      ? layers.removeLast()
      : page;
  for (final layer in layers.reversed) {
    surface = Color.alphaBlend(layer, surface);
  }
  return surface;
}

/// The fill of the chip [element] sits in. A chip paints its own background
/// in a private render object the layer walk cannot see.
Color? _chipFill(Element element) {
  Color? fill;
  element.visitAncestorElements((ancestor) {
    final widget = ancestor.widget;
    if (widget is! RawChip) return true;
    fill = (widget.selected ?? false)
        ? widget.selectedColor
        : widget.backgroundColor;
    return false;
  });
  return fill;
}

/// Icon fonts draw their glyphs from the private use area.
bool _isIcon(String text) =>
    text.runes.every((rune) => rune >= 0xE000 && rune <= 0xF8FF);

void _collect(
  InlineSpan span,
  TextStyle inherited,
  void Function(String text, Color? color) visit,
) {
  if (span is! TextSpan) return;
  final style = span.style == null ? inherited : inherited.merge(span.style);
  final text = span.text;
  if (text != null && text.trim().isNotEmpty && !_isIcon(text)) {
    visit(text, style.color);
  }
  for (final child in span.children ?? const <InlineSpan>[]) {
    _collect(child, style, visit);
  }
}

/// Every visible text on screen whose colour reaches less than [minimum] : 1
/// against the surface under it.
List<LowContrastText> lowContrastTexts(
  WidgetTester tester, {
  required Color page,
  double minimum = 3,
}) {
  final found = <LowContrastText>[];
  for (final element in find.byType(RichText).evaluate()) {
    final paragraph = element.renderObject;
    if (paragraph is! RenderParagraph || !paragraph.hasSize) continue;
    final chipFill = _chipFill(element);
    final surface = chipFill != null && chipFill.a == 1
        ? chipFill
        : surfaceBehind(paragraph, page);
    _collect(paragraph.text, const TextStyle(), (text, color) {
      if (color == null) return;
      final shown = Color.alphaBlend(color, surface);
      final ratio = contrastRatio(shown, surface);
      if (ratio < minimum) {
        found.add(LowContrastText(text, ratio, shown, surface));
      }
    });
  }
  return found;
}
