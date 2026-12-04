import 'dart:io';

import 'package:flutter_test/flutter_test.dart';

/// Source files under lib/, read once.
final _sources = {
  for (final file in Directory('lib').listSync(recursive: true))
    if (file is File && file.path.endsWith('.dart'))
      file.path: file.readAsStringSync(),
};

/// The argument list of each [constructor] call in [source], from the opening
/// parenthesis to its match, keyed by line number.
Map<int, String> _calls(String source, String constructor) {
  final calls = <int, String>{};
  for (final match in RegExp(
    '\\b$constructor(\\.[a-z]+)?\\(',
  ).allMatches(source)) {
    var depth = 0;
    for (var i = match.end - 1; i < source.length; i++) {
      if (source[i] == '(') depth++;
      if (source[i] == ')' && --depth == 0) {
        final line =
            '\n'.allMatches(source.substring(0, match.start)).length + 1;
        calls[line] = source.substring(match.end, i);
        break;
      }
    }
  }
  return calls;
}

void main() {
  test('no control has an empty handler', () {
    final empty = RegExp(r'on(Pressed|Tap|Selected|Changed): \(\w*\) \{\}');
    final found = [
      for (final MapEntry(key: path, value: source) in _sources.entries)
        for (final (index, line) in source.split('\n').indexed)
          if (empty.hasMatch(line)) '$path:${index + 1}',
    ];
    expect(found, isEmpty, reason: 'Buttons that do nothing');
  });

  test('every icon button has a tooltip', () {
    final found = [
      for (final MapEntry(key: path, value: source) in _sources.entries)
        for (final MapEntry(key: line, value: args) in _calls(
          source,
          'IconButton',
        ).entries)
          if (!args.contains('tooltip:')) '$path:$line',
    ];
    expect(found, isEmpty, reason: 'Screen readers only say "Schaltfläche"');
  });
}
