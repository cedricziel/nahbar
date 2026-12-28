import 'package:material_ui/material_ui.dart';

import '../models.dart';
import 'folding.dart';

/// What a query such as “morgen” or “überfällig” means besides a search.
class SmartQuery {
  const SmartQuery({
    required this.title,
    required this.detail,
    required this.icon,
    required this.path,
  });

  final String title;
  final String detail;
  final IconData icon;

  /// The page to open, with its filter in the query.
  final String path;
}

const _dateWords = {
  'heute': (0, 'Heute'),
  'morgen': (1, 'Morgen'),
  'uebermorgen': (2, 'Übermorgen'),
  'gestern': (-1, 'Gestern'),
};

const _statusWords = {
  'offen': ('issued', 'Offen'),
  'ueberfaellig': ('overdue', 'Überfällig'),
  'bezahlt': ('paid', 'Bezahlt'),
  'entwurf': ('draft', 'Entwürfe'),
  'entwuerfe': ('draft', 'Entwürfe'),
};

const _minDateWord = 4;
const _minStatusWord = 3;

/// A date typed without a year that lies further back than this means the
/// same day next year: in December, “5.1.” is the coming January.
const _pastWithoutYear = Duration(days: 60);

final _numericDate = RegExp(r'^(\d{1,2})\.(\d{1,2})\.?(?:(\d{4}|\d{2})\.?)?$');

String _iso(DateTime d) =>
    '${d.year.toString().padLeft(4, '0')}-${d.month.toString().padLeft(2, '0')}-${d.day.toString().padLeft(2, '0')}';

/// The German date word or date, and the invoice status word, in [text],
/// read relative to [now].
List<SmartQuery> smartQueries(String text, {DateTime? now}) {
  final today = DateUtils.dateOnly(now ?? DateTime.now());
  final word = foldGerman(text.trim(), expand: true).text;
  if (word.isEmpty) return const [];
  final found = <SmartQuery>[];

  SmartQuery schedule(DateTime day, String detail) => SmartQuery(
    title: 'Dienstplan für ${weekdayShort(day)}, ${dateDe(day)}',
    detail: detail,
    icon: Icons.calendar_month_outlined,
    path: '/schedule?date=${_iso(day)}',
  );

  if (word.length >= _minDateWord) {
    for (final MapEntry(key: name, value: (offset, label))
        in _dateWords.entries) {
      if (name.startsWith(word)) {
        found.add(
          schedule(
            DateTime(today.year, today.month, today.day + offset),
            label,
          ),
        );
      }
    }
  }
  if (_numericDate.firstMatch(word) case final match?) {
    final day = int.parse(match[1]!);
    final month = int.parse(match[2]!);
    final given = match[3];
    final year = given == null
        ? today.year
        : given.length == 2
        ? 2000 + int.parse(given)
        : int.parse(given);
    var date = DateTime(year, month, day);
    if (given == null && today.difference(date) > _pastWithoutYear) {
      date = DateTime(year + 1, month, day);
    }
    if (date.day == day && date.month == month) {
      found.add(schedule(date, ''));
    }
  }
  if (word.length >= _minStatusWord) {
    final seen = <String>{};
    for (final MapEntry(key: name, value: (status, label))
        in _statusWords.entries) {
      if (name.startsWith(word) && seen.add(status)) {
        found.add(
          SmartQuery(
            title: 'Rechnungen: $label',
            detail: 'Liste filtern',
            icon: Icons.receipt_long_outlined,
            path: '/invoices?status=$status',
          ),
        );
      }
    }
  }
  return found;
}
