import 'dart:io';
import 'dart:typed_data';

import 'package:flutter_test/flutter_test.dart';
import 'package:nahbar/chat_models.dart';
import 'package:nahbar/theme.dart';

/// The web build ships only the fonts in pubspec.yaml (no CDN fallback), so a
/// character none of them contains renders as an empty box.
void main() {
  test('every character in the app code is in a bundled font', () {
    final fonts = RegExp(r'asset:\s*(assets/fonts/\S+\.ttf)')
        .allMatches(File('pubspec.yaml').readAsStringSync())
        .map((m) => m.group(1)!)
        .toList();
    expect(fonts, isNotEmpty);
    final covered = <int>{
      for (final path in fonts) ...cmapCodepoints(File(path).readAsBytesSync()),
    };

    final missing = <String>{};
    for (final file in Directory('lib').listSync(recursive: true)) {
      if (file is! File || !file.path.endsWith('.dart')) continue;
      final lines = file.readAsLinesSync();
      for (var i = 0; i < lines.length; i++) {
        if (lines[i].trimLeft().startsWith('//')) continue;
        for (final rune in lines[i].runes) {
          if (rune > 0x7f && !covered.contains(rune)) {
            missing.add(
              '${String.fromCharCode(rune)} U+${rune.toRadixString(16).toUpperCase()} '
              '(${file.path}:${i + 1})',
            );
          }
        }
      }
    }
    expect(missing, isEmpty);
  });

  test('every reaction emoji is in the bundled emoji font', () {
    final covered = cmapCodepoints(
      File('assets/fonts/NotoColorEmoji-Reactions.ttf').readAsBytesSync(),
    );
    // U+FE0F only asks for the emoji look and needs no glyph.
    final needed = chatReactions.join().runes.where((rune) => rune != 0xFE0F);
    expect(covered, containsAll(needed));
  });

  test('the theme falls back to the bundled symbol fonts', () {
    final pubspec = File('pubspec.yaml').readAsStringSync();
    for (final family in symbolFallbackFonts) {
      expect(pubspec, contains('family: $family'));
    }
    final body = buildNahbarTheme().textTheme.bodyMedium!;
    expect(body.fontFamilyFallback, symbolFallbackFonts);
  });
}

/// The code points a TrueType font maps, from its cmap formats 4 and 12.
Set<int> cmapCodepoints(Uint8List bytes) {
  final data = ByteData.sublistView(bytes);
  final tables = data.getUint16(4);
  var cmap = -1;
  for (var i = 0; i < tables; i++) {
    final record = 12 + i * 16;
    if (String.fromCharCodes(bytes.sublist(record, record + 4)) == 'cmap') {
      cmap = data.getUint32(record + 8);
    }
  }
  if (cmap < 0) throw StateError('font has no cmap table');

  final points = <int>{};
  final subtables = data.getUint16(cmap + 2);
  for (var i = 0; i < subtables; i++) {
    final sub = cmap + data.getUint32(cmap + 4 + i * 8 + 4);
    switch (data.getUint16(sub)) {
      case 4:
        final segments = data.getUint16(sub + 6) ~/ 2;
        final ends = sub + 14;
        final starts = ends + segments * 2 + 2;
        final deltas = starts + segments * 2;
        final offsets = deltas + segments * 2;
        for (var s = 0; s < segments; s++) {
          final end = data.getUint16(ends + s * 2);
          final start = data.getUint16(starts + s * 2);
          final delta = data.getInt16(deltas + s * 2);
          final offsetAt = offsets + s * 2;
          final offset = data.getUint16(offsetAt);
          for (var c = start; c <= end && c != 0xffff; c++) {
            final glyph = offset == 0
                ? (c + delta) & 0xffff
                : data.getUint16(offsetAt + offset + (c - start) * 2);
            if (glyph != 0) points.add(c);
          }
        }
      case 12:
        final groups = data.getUint32(sub + 12);
        for (var g = 0; g < groups; g++) {
          final group = sub + 16 + g * 12;
          final start = data.getUint32(group);
          final end = data.getUint32(group + 4);
          for (var c = start; c <= end; c++) {
            points.add(c);
          }
        }
    }
  }
  return points;
}
