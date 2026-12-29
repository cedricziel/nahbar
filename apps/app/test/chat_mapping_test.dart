import 'package:nahbar/chat_mapping.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  Map<String, dynamic> message({
    required Map<String, dynamic> author,
    Map<String, dynamic>? deletion,
  }) => {
    'id': 'm1',
    'author': author,
    'at': '2026-12-01T10:00:00Z',
    'text': 'Hallo',
    'deletion': ?deletion,
  };

  test('an author keeps their role', () {
    final author = chatMessageFromJson(
      message(author: {'id': 'u1', 'name': 'Petra', 'role': 'Verwaltung'}),
    ).author;

    expect(author.role, 'Verwaltung');
    expect(author.pseudonymised, isFalse);
  });

  test('an erased author is marked as pseudonymised', () {
    final author = chatMessageFromJson(
      message(author: {'id': 'u1', 'name': 'Gelöscht', 'pseudonymised': true}),
    ).author;

    expect(author.pseudonymised, isTrue);
    expect(author.role, isNull);
  });

  test('a deletion names the role of who deleted', () {
    final deletion = chatMessageFromJson(
      message(
        author: {'id': 'u1', 'name': 'Petra'},
        deletion: {
          'by': {'id': 'u2', 'name': 'Demo Büro', 'role': 'Admin'},
          'at': '2026-12-01T11:00:00Z',
        },
      ),
    ).deletion!;

    expect(deletion.role, 'Admin');
  });
}
