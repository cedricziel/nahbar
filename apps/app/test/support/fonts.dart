import 'dart:io';

import 'package:flutter/services.dart';

/// Loads the bundled fonts the way the app ships them. Without this a widget
/// test draws every glyph in the Ahem test font, which hides how text really
/// wraps and which family a style resolves to.
Future<void> loadAppFonts() async {
  for (final (family, files) in [
    ('Roboto', ['Roboto-Regular', 'Roboto-Medium', 'Roboto-Bold']),
    ('NotoSansMath', ['NotoSansMath-Arrows']),
    ('NotoSansSymbols2', ['NotoSansSymbols2-Keys']),
    ('NotoColorEmoji', ['NotoColorEmoji-Reactions']),
  ]) {
    final loader = FontLoader(family);
    for (final file in files) {
      loader.addFont(
        Future.value(
          ByteData.sublistView(
            File('assets/fonts/$file.ttf').readAsBytesSync(),
          ),
        ),
      );
    }
    await loader.load();
  }
}
