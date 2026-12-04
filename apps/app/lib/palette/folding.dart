/// A half-open range of characters, `[start, end)`.
class Span {
  const Span(this.start, this.end);

  final int start;
  final int end;

  @override
  bool operator ==(Object other) =>
      other is Span && other.start == start && other.end == end;

  @override
  int get hashCode => Object.hash(start, end);

  @override
  String toString() => 'Span($start, $end)';
}

/// Text reduced to lower-case letters without marks, remembering where each
/// character came from so a match can be shown on the original.
class Folded {
  const Folded(this.text, this._origin);

  final String text;
  final List<int> _origin;

  /// The range of the original text that produced the folded range
  /// `[start, end)`.
  Span originalRange(int start, int end) =>
      Span(_origin[start], _origin[end - 1] + 1);
}

const _german = {'ä': 'ae', 'ö': 'oe', 'ü': 'ue'};

const _plain = {
  'ä': 'a', 'ö': 'o', 'ü': 'u', 'ß': 'ss', 'æ': 'ae', 'œ': 'oe', //
  'à': 'a', 'á': 'a', 'â': 'a', 'ã': 'a', 'å': 'a', 'ā': 'a', 'ą': 'a',
  'ç': 'c', 'ć': 'c', 'č': 'c',
  'ď': 'd', 'đ': 'd',
  'è': 'e', 'é': 'e', 'ê': 'e', 'ë': 'e', 'ē': 'e', 'ę': 'e', 'ě': 'e',
  'ì': 'i', 'í': 'i', 'î': 'i', 'ï': 'i', 'ī': 'i',
  'ł': 'l',
  'ñ': 'n', 'ń': 'n', 'ň': 'n',
  'ò': 'o', 'ó': 'o', 'ô': 'o', 'õ': 'o', 'ø': 'o', 'ō': 'o', 'ő': 'o',
  'ř': 'r',
  'š': 's', 'ś': 's', 'ş': 's',
  'ť': 't',
  'ù': 'u', 'ú': 'u', 'û': 'u', 'ū': 'u', 'ů': 'u', 'ű': 'u',
  'ý': 'y', 'ÿ': 'y',
  'ž': 'z', 'ź': 'z', 'ż': 'z',
};

/// Lower-cases [input] and replaces umlauts, ß and other accented letters.
///
/// With [expand] an umlaut becomes its two-letter spelling (ä → ae), without
/// it the mark is dropped (ä → a). Matching tries both, so “mueller” and
/// “muller” each find “Müller”.
Folded foldGerman(String input, {required bool expand}) {
  final out = StringBuffer();
  final origin = <int>[];
  var index = 0;
  for (final rune in input.runes) {
    final char = String.fromCharCode(rune);
    for (final lower in char.toLowerCase().split('')) {
      final folded = (expand ? _german[lower] : null) ?? _plain[lower] ?? lower;
      out.write(folded);
      origin.addAll(List.filled(folded.length, index));
    }
    index += char.length;
  }
  return Folded(out.toString(), origin);
}
