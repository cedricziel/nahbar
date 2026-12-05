import 'folding.dart';

/// A searchable thing. [title] and [detail] are shown and highlighted;
/// [keywords] only widen what matches.
class SearchEntry<T> {
  const SearchEntry({
    required this.value,
    required this.title,
    this.detail = '',
    this.keywords = const [],
  });

  final T value;
  final String title;
  final String detail;
  final List<String> keywords;
}

class SearchResult<T> {
  const SearchResult(this.entry, this.score, this.titleSpans, this.detailSpans);

  final SearchEntry<T> entry;
  final int score;

  /// Where the query matched, in characters of the original title and detail.
  final List<Span> titleSpans;
  final List<Span> detailSpans;
}

final _whitespace = RegExp(r'\s+');

const _exact = 1000;
const _prefix = 800;
const _wordStart = 600;
const _substring = 400;
const _subsequence = 200;
const _minSubsequenceLength = 3;

const _titleWeight = 1.0;
const _detailWeight = 0.7;
const _keywordWeight = 0.5;

class _Match {
  const _Match(this.score, this.spans);

  final int score;
  final List<Span> spans;
}

bool _isWordChar(int unit) =>
    (unit >= 0x30 && unit <= 0x39) ||
    (unit >= 0x61 && unit <= 0x7a) ||
    unit > 0x7f;

/// Scores [token] against [field], both already folded; null if it does not
/// occur. Spans are in folded characters.
_Match? _matchToken(String field, String token) {
  if (field.isEmpty) return null;
  if (field == token) return _Match(_exact, [Span(0, token.length)]);
  if (field.startsWith(token)) return _Match(_prefix, [Span(0, token.length)]);

  var wordIndex = 0;
  for (var i = 0; i < field.length; i++) {
    final starts = i == 0 || !_isWordChar(field.codeUnitAt(i - 1));
    if (!starts || !_isWordChar(field.codeUnitAt(i))) continue;
    if (field.startsWith(token, i)) {
      return _Match(_wordStart - 10 * wordIndex.clamp(0, 9), [
        Span(i, i + token.length),
      ]);
    }
    wordIndex++;
  }

  final at = field.indexOf(token);
  if (at >= 0) {
    return _Match(_substring - at.clamp(0, 99), [Span(at, at + token.length)]);
  }
  return token.length < _minSubsequenceLength
      ? null
      : _subsequenceMatch(field, token);
}

/// The tightest in-order spread of [token] over [field].
_Match? _subsequenceMatch(String field, String token) {
  List<int>? best;
  var from = field.indexOf(token[0]);
  while (from >= 0) {
    final positions = [from];
    var cursor = from + 1;
    for (var t = 1; t < token.length; t++) {
      final next = field.indexOf(token[t], cursor);
      if (next < 0) break;
      positions.add(next);
      cursor = next + 1;
    }
    if (positions.length < token.length) break;
    if (best == null || positions.last - from < best.last - best.first) {
      best = positions;
    }
    from = field.indexOf(token[0], from + 1);
  }
  if (best == null) return null;
  final gaps = best.last - best.first + 1 - token.length;
  final spans = <Span>[];
  for (final position in best) {
    if (spans.isNotEmpty && spans.last.end == position) {
      spans[spans.length - 1] = Span(spans.last.start, position + 1);
    } else {
      spans.add(Span(position, position + 1));
    }
  }
  return _Match(_subsequence - gaps.clamp(0, 150), spans);
}

List<Span> _merge(List<Span> spans) {
  if (spans.length < 2) return spans;
  final sorted = [...spans]..sort((a, b) => a.start.compareTo(b.start));
  final merged = [sorted.first];
  for (final span in sorted.skip(1)) {
    final last = merged.last;
    if (span.start <= last.end) {
      merged[merged.length - 1] = Span(
        last.start,
        span.end > last.end ? span.end : last.end,
      );
    } else {
      merged.add(span);
    }
  }
  return merged;
}

/// One entry folded one way: its fields as the matcher reads them.
class _Fields {
  _Fields(this.title, this.detail, this.keywords);

  final Folded title;
  final Folded detail;
  final String keywords;
}

class _Hit<T> {
  const _Hit(this.result, this.position);

  final SearchResult<T> result;
  final int position;
}

class _Indexed<T> {
  _Indexed(this.entry, {required bool expand})
    : fields = _Fields(
        foldGerman(entry.title, expand: expand),
        foldGerman(entry.detail, expand: expand),
        foldGerman(entry.keywords.join(' '), expand: expand).text,
      );

  final SearchEntry<T> entry;
  final _Fields fields;
}

/// Fuzzy, German-aware search over a fixed set of entries. Build it once per
/// data change; [search] then does no folding of the entries.
class SearchIndex<T> {
  SearchIndex(Iterable<SearchEntry<T>> entries) {
    for (final entry in entries) {
      _expanded.add(_Indexed(entry, expand: true));
      _plain.add(_Indexed(entry, expand: false));
    }
  }

  final _expanded = <_Indexed<T>>[];
  final _plain = <_Indexed<T>>[];

  /// The entries matching every word of [query], best first. A blank query
  /// matches nothing.
  List<SearchResult<T>> search(String query, {int? limit}) {
    final words = query.trim().split(_whitespace);
    if (words.first.isEmpty) return const [];
    final expandedTokens = [
      for (final w in words) foldGerman(w, expand: true).text,
    ];
    final plainTokens = [
      for (final w in words) foldGerman(w, expand: false).text,
    ];
    final hits = <_Hit<T>>[];
    for (var i = 0; i < _expanded.length; i++) {
      final a = _score(_expanded[i], expandedTokens);
      final b = _score(_plain[i], plainTokens);
      final best = a == null ? b : (b == null || a.score >= b.score ? a : b);
      if (best != null) hits.add(_Hit(best, i));
    }
    hits.sort((a, b) {
      final byScore = b.result.score.compareTo(a.result.score);
      if (byScore != 0) return byScore;
      final byTitle = _plain[a.position].fields.title.text.compareTo(
        _plain[b.position].fields.title.text,
      );
      return byTitle != 0 ? byTitle : a.position.compareTo(b.position);
    });
    final ranked = [for (final hit in hits) hit.result];
    return limit == null || ranked.length <= limit
        ? ranked
        : ranked.sublist(0, limit);
  }

  SearchResult<T>? _score(_Indexed<T> indexed, List<String> tokens) {
    final fields = indexed.fields;
    var total = 0;
    final titleSpans = <Span>[];
    final detailSpans = <Span>[];
    for (final token in tokens) {
      final title = _matchToken(fields.title.text, token);
      final detail = _matchToken(fields.detail.text, token);
      final keyword = _matchToken(fields.keywords, token);
      final scores = [
        (title?.score ?? 0) * _titleWeight,
        (detail?.score ?? 0) * _detailWeight,
        (keyword?.score ?? 0) * _keywordWeight,
      ];
      final best = scores.reduce((a, b) => a > b ? a : b);
      if (best == 0) return null;
      total += best.round();
      if (title != null && (scores[0] == best || title.score >= _substring)) {
        titleSpans.addAll(_original(fields.title, title.spans));
      }
      if (detail != null && (scores[1] == best || detail.score >= _substring)) {
        detailSpans.addAll(_original(fields.detail, detail.spans));
      }
    }
    return SearchResult(
      indexed.entry,
      total,
      _merge(titleSpans),
      _merge(detailSpans),
    );
  }

  List<Span> _original(Folded folded, List<Span> spans) => [
    for (final s in spans) folded.originalRange(s.start, s.end),
  ];
}
