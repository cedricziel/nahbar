import 'dart:io';

import 'package:flutter_test/flutter_test.dart';

/// Runs `tool/check_build.sh` on a fake build holding [content].
Future<ProcessResult> _check(String content) async {
  final dir = Directory.systemTemp.createTempSync('catalog_build');
  addTearDown(() => dir.deleteSync(recursive: true));
  File('${dir.path}/main.dart.js').writeAsStringSync(content);
  return Process.run('bash', ['tool/check_build.sh', dir.path]);
}

void main() {
  test('a build with only the placeholder API base passes', () async {
    final result = await _check(
      'var a="https://api.invalid/api/v1";var b="https://cedricziel.github.io";',
    );

    expect(result.exitCode, 0, reason: '${result.stderr}');
  });

  test('the default API base in the build fails and names it', () async {
    final result = await _check('var a="/api/v1";');

    expect(result.exitCode, 1);
    expect('${result.stderr}', contains('/api/v1'));
  });

  test('the demo login in the build fails', () async {
    final result = await _check('var pw="demo1234";');

    expect(result.exitCode, 1);
    expect('${result.stderr}', contains('demo1234'));
  });

  for (final needle in [
    '58lab.org',
    'localhost',
    '127.0.0.1',
    'demo@matthias.de',
  ]) {
    test('$needle in the build fails and names it', () async {
      final result = await _check('var u="http://$needle:8080";');

      expect(result.exitCode, 1);
      expect('${result.stderr}', contains(needle));
    });
  }
}
