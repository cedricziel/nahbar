import 'dart:convert';

import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/csv_export.dart';

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  test('joins cells with semicolons and rows with CRLF', () {
    final csv = csvText([
      const CsvTable(
        ['Name', 'Ort'],
        [
          ['Anna', 'Köln'],
        ],
      ),
    ]);

    expect(csv, 'Name;Ort\r\nAnna;Köln\r\n');
  });

  test('quotes cells holding separators, quotes or line breaks', () {
    final csv = csvText([
      const CsvTable(
        ['A'],
        [
          ['eins; zwei'],
          ['sagt "hallo"'],
          ['zeile\neins'],
        ],
      ),
    ]);

    expect(csv, 'A\r\n"eins; zwei"\r\n"sagt ""hallo"""\r\n"zeile\neins"\r\n');
  });

  test('prints numbers, dates and flags the German way', () {
    final csv = csvText([
      CsvTable(
        const ['Betrag', 'Anteil', 'Anzahl', 'Datum', 'Ja', 'Leer'],
        [
          [
            CsvNumber.cents(123456),
            const CsvNumber(7.5, 1),
            3,
            DateTime(2026, 12, 4),
            true,
            null,
          ],
        ],
      ),
    ]);

    expect(
      csv,
      'Betrag;Anteil;Anzahl;Datum;Ja;Leer\r\n1234,56;7,5;3;04.12.2026;Ja;\r\n',
    );
  });

  test('keeps negative numbers but defuses text that starts a formula', () {
    final csv = csvText([
      const CsvTable(
        ['A'],
        [
          [CsvNumber(-1.5)],
          ['=SUMME(A1)'],
          ['+49 221 1234'],
          ['@home'],
        ],
      ),
    ]);

    expect(csv, "A\r\n-1,50\r\n'=SUMME(A1)\r\n'+49 221 1234\r\n'@home\r\n");
  });

  test('separates titled tables by a blank line', () {
    final csv = csvText([
      const CsvTable(
        ['K', 'W'],
        [
          ['a', 1],
        ],
        title: 'Kennzahlen',
      ),
      const CsvTable(
        ['N'],
        [
          ['x'],
        ],
        title: 'Namen',
      ),
    ]);

    expect(csv, 'Kennzahlen\r\nK;W\r\na;1\r\n\r\nNamen\r\nN\r\nx\r\n');
  });

  test('the download is UTF-8 with a byte order mark and a dated name', () {
    final file = csvDownload('kunden', [
      const CsvTable(
        ['Name'],
        [
          ['Müller'],
        ],
      ),
    ], now: DateTime(2026, 12, 4, 9, 30));

    expect(file.name, 'kunden-2026-12-04.csv');
    expect(file.mimeType, 'text/csv');
    expect(file.bytes.take(3), [0xEF, 0xBB, 0xBF]);
    expect(utf8.decode(file.bytes.skip(3).toList()), 'Name\r\nMüller\r\n');
  });
}
