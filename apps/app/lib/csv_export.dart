import 'dart:convert';
import 'dart:typed_data';

import 'api_mapping.dart' show apiDate;
import 'download.dart';
import 'models.dart';

/// A number printed with a decimal comma, as German spreadsheets expect.
class CsvNumber {
  const CsvNumber(this.value, [this.digits = 2]);

  factory CsvNumber.cents(int cents) => CsvNumber(cents / 100);

  final num value;
  final int digits;

  @override
  String toString() => value.toStringAsFixed(digits).replaceAll('.', ',');
}

/// One table of an export. Cells are strings, ints, [CsvNumber]s,
/// [DateTime]s, bools or null.
class CsvTable {
  const CsvTable(this.headers, this.rows, {this.title});

  final List<String> headers;
  final List<List<Object?>> rows;

  /// Printed on a line of its own above the headers.
  final String? title;
}

String _cell(Object? value) {
  final text = switch (value) {
    null => '',
    DateTime d => dateDe(d),
    bool b => b ? 'Ja' : 'Nein',
    String s => _defuse(s),
    _ => '$value',
  };
  return text.contains(RegExp('[;"\r\n]'))
      ? '"${text.replaceAll('"', '""')}"'
      : text;
}

/// Spreadsheets run text that starts like a formula; a leading apostrophe
/// keeps names and notes typed into the app inert.
String _defuse(String text) =>
    text.startsWith(RegExp('[=+\\-@\t\r]')) ? "'$text" : text;

String _line(Iterable<Object?> cells) => '${cells.map(_cell).join(';')}\r\n';

/// The tables as semicolon-separated text, one blank line between them.
String csvText(List<CsvTable> tables) => tables
    .map(
      (table) => [
        if (table.title != null) _line([table.title]),
        _line(table.headers),
        for (final row in table.rows) _line(row),
      ].join(),
    )
    .join('\r\n');

/// A UTF-8 file with a byte order mark, so Excel reads the umlauts, named
/// `<baseName>-<yyyy-MM-dd>.csv`.
Download csvDownload(String baseName, List<CsvTable> tables, {DateTime? now}) =>
    Download(
      name: '$baseName-${apiDate(now ?? DateTime.now())}.csv',
      bytes: Uint8List.fromList([
        0xEF,
        0xBB,
        0xBF,
        ...utf8.encode(csvText(tables)),
      ]),
      mimeType: 'text/csv',
    );
