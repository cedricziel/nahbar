import 'package:flutter_test/flutter_test.dart';
import 'package:nahbar/text_match.dart';

void main() {
  test('finds text regardless of case', () {
    expect(containsText('Anna Berger', 'berg'), isTrue);
    expect(containsText('Anna Berger', 'Meier'), isFalse);
  });

  for (final (stored, query, found) in [
    ('0170/123 45 67', '+49 170 1234567', true),
    ('0170/123 45 67', '0049 170 1234567', true),
    ('+49 (0)170 1234567', '0170 1234567', true),
    ('+49 170 1234567', '0170-1234567', true),
    ('0170/123 45 67', '(+49) 170 1234567', true),
    ('(+49) 170 1234567', '0170 1234567', true),
    ('0170 1234567', '34567', true),
    ('0170 1234567', '+49 171 1234567', false),
    ('0043 1 234567', '+43 1 234567', true),
    ('+49 170 1234567', '+', true),
    ('0170 1234567', 'abc', false),
    ('', '0170', false),
  ]) {
    test(
      'phone "$stored" ${found ? 'matches' : 'does not match'} "$query"',
      () {
        expect(containsPhone(stored, query), found);
      },
    );
  }
}
