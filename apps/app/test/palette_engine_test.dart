import 'package:flutter_test/flutter_test.dart';
import 'package:nahbar/palette/folding.dart';
import 'package:nahbar/palette/search_index.dart';

SearchIndex<String> indexOf(List<(String, String)> rows) => SearchIndex([
  for (final (title, detail) in rows)
    SearchEntry(value: title, title: title, detail: detail),
]);

List<String> titles(SearchIndex<String> index, String query) =>
    index.search(query).map((r) => r.entry.title).toList();

String highlighted(String text, List<Span> spans) =>
    spans.map((s) => text.substring(s.start, s.end)).join('|');

void main() {
  group('folding', () {
    test('lowercases and keeps plain letters', () {
      expect(foldGerman('Anna Berger', expand: true).text, 'anna berger');
    });

    test(
      'expands umlauts and ß in one variant, drops the mark in the other',
      () {
        expect(
          foldGerman('Köln Müller Äpfel', expand: true).text,
          'koeln mueller aepfel',
        );
        expect(
          foldGerman('Köln Müller Äpfel', expand: false).text,
          'koln muller apfel',
        );
        expect(foldGerman('Straße', expand: true).text, 'strasse');
        expect(foldGerman('Straße', expand: false).text, 'strasse');
      },
    );

    test('removes other diacritics', () {
      expect(
        foldGerman('José Žižek Çelik', expand: false).text,
        'jose zizek celik',
      );
    });

    test('maps folded positions back to the original text', () {
      final folded = foldGerman('Müller', expand: true);
      expect(folded.text, 'mueller');
      expect(folded.originalRange(0, 3), const Span(0, 2));
      expect(folded.originalRange(3, 7), const Span(2, 6));
    });
  });

  group('ranking', () {
    final index = indexOf([
      ('Hohenberger', ''),
      ('Anna Berger', ''),
      ('Berger', ''),
      ('Bergerac', ''),
      ('Zeitberg', ''),
    ]);

    // Story: befehlspalette: Rangfolge
    test('orders exact before prefix before word start before substring', () {
      expect(titles(index, 'berger'), [
        'Berger',
        'Bergerac',
        'Anna Berger',
        'Hohenberger',
      ]);
    });

    test('ranks a subsequence last and only for three letters or more', () {
      final rows = indexOf([('Bergisch Gladbach', ''), ('Bgl Handel', '')]);
      expect(titles(rows, 'bgl'), ['Bgl Handel', 'Bergisch Gladbach']);
      expect(titles(rows, 'bg'), ['Bgl Handel']);
    });

    test('breaks ties alphabetically and keeps the order of equal titles', () {
      final rows = SearchIndex([
        const SearchEntry(value: 'second', title: 'Meier'),
        const SearchEntry(value: 'a', title: 'Maier'),
        const SearchEntry(value: 'first', title: 'Meier'),
      ]);
      final result = rows.search('m').map((r) => r.entry.value).toList();
      expect(result, ['a', 'second', 'first']);
    });

    test('limits the number of results after ranking', () {
      expect(index.search('berg', limit: 2), hasLength(2));
    });

    test('finds nothing for an empty query', () {
      expect(index.search('   '), isEmpty);
    });
  });

  group('german folding in queries', () {
    final index = indexOf([('Köln', ''), ('Müller', ''), ('Straße', '')]);

    // Story: befehlspalette: Umlaute
    test('matches umlauts typed with or without the mark', () {
      for (final query in ['köln', 'KÖLN', 'koeln', 'koln']) {
        expect(titles(index, query), ['Köln'], reason: query);
      }
      for (final query in ['müller', 'mueller', 'muller']) {
        expect(titles(index, query), ['Müller'], reason: query);
      }
      expect(titles(index, 'strasse'), ['Straße']);
      expect(titles(index, 'straße'), ['Straße']);
    });

    test('matches a title written with ue against a query with ü', () {
      expect(titles(indexOf([('Mueller', '')]), 'müller'), ['Mueller']);
    });
  });

  group('several tokens', () {
    final index = indexOf([
      ('Anna Berger', 'Kunde · Köln'),
      ('Berta Berger', 'Kunde · Bonn'),
      ('Köln Hauptbahnhof', 'Ort'),
    ]);

    // Story: befehlspalette: Mehrere Suchbegriffe
    test('requires every token in title or detail, in any order', () {
      expect(titles(index, 'berger köln'), ['Anna Berger']);
      expect(titles(index, 'köln berger'), ['Anna Berger']);
    });

    test('searches keywords that are not shown', () {
      final rows = SearchIndex([
        const SearchEntry(
          value: 'inv',
          title: 'RE-2026-0001',
          detail: 'Rechnung',
          keywords: ['Anna Berger'],
        ),
      ]);
      expect(rows.search('berger re-2026'), hasLength(1));
    });

    test('finds nothing when one token matches nowhere', () {
      expect(titles(index, 'berger hamburg'), isEmpty);
    });
  });

  group('matched ranges', () {
    // Story: befehlspalette: Trefferpositionen
    test('marks a substring in the title', () {
      final result = indexOf([('Hohenberger', '')]).search('berg').single;
      expect(highlighted('Hohenberger', result.titleSpans), 'berg');
    });

    test('marks the original characters of an umlaut', () {
      final result = indexOf([('Müller', '')]).search('mueller').single;
      expect(highlighted('Müller', result.titleSpans), 'Müller');
      final plain = indexOf([('Köln am Rhein', '')]).search('koln').single;
      expect(highlighted('Köln am Rhein', plain.titleSpans), 'Köln');
    });

    test('marks each token in the field it matched', () {
      final result = indexOf([('Anna Berger', 'Kunde · Köln')])
          .search('berger köln')
          .single;
      expect(highlighted('Anna Berger', result.titleSpans), 'Berger');
      expect(highlighted('Kunde · Köln', result.detailSpans), 'Köln');
    });

    test('marks the runs of a subsequence and merges touching ranges', () {
      final result = indexOf([('Bergisch Gladbach', '')]).search('bgl').single;
      expect(highlighted('Bergisch Gladbach', result.titleSpans), 'B|g|l');
      final merged = indexOf([('Anna Anni', '')]).search('an na').single;
      expect(merged.titleSpans, const [Span(0, 4)]);
    });

    test('marks nothing when only a keyword matched', () {
      final result = SearchIndex([
        const SearchEntry(value: 1, title: 'RE-1', keywords: ['Berger']),
      ]).search('berger').single;
      expect(result.titleSpans, isEmpty);
    });
  });

  test('searches thousands of entries without noticeable delay', () {
    final names = ['Anna', 'Berta', 'Cem', 'Dora', 'Emil', 'Fatma', 'Gustav'];
    final cities = ['Köln', 'Bonn', 'Düsseldorf', 'Aachen', 'Essen'];
    final index = SearchIndex([
      for (var i = 0; i < 5000; i++)
        SearchEntry(
          value: i,
          title: '${names[i % names.length]} Nachname$i',
          detail: 'Kunde · ${cities[i % cities.length]}',
        ),
    ]);

    final stopwatch = Stopwatch()..start();
    for (final query in ['berta', 'nachname42 köln', 'dsd', 'xyz']) {
      index.search(query, limit: 50);
    }
    stopwatch.stop();

    expect(stopwatch.elapsedMilliseconds, lessThan(2000));
  });
}
