import 'package:analyzer_testing/analysis_rule/analysis_rule.dart';
import 'package:nahbar_lints/src/no_dead_handler.dart';
import 'package:test_reflective_loader/test_reflective_loader.dart';

void main() {
  defineReflectiveSuite(() {
    defineReflectiveTests(NoDeadHandlerTest);
  });
}

const _button = '''
class Button {
  Button({void Function()? onPressed, String? label});
}
''';

@reflectiveTest
class NoDeadHandlerTest extends AnalysisRuleTest {
  @override
  void setUp() {
    rule = NoDeadHandler();
    super.setUp();
  }

  void test_empty_block() async {
    await assertDiagnostics('${_button}var b = Button(onPressed: () {});', [
      lint(_button.length + 15, 16),
    ]);
  }

  void test_null_literal() async {
    await assertDiagnostics('${_button}var b = Button(onPressed: null);', [
      lint(_button.length + 15, 15),
    ]);
  }

  void test_arrow_null() async {
    await assertDiagnostics(
      '${_button}var b = Button(onPressed: () => null);',
      [lint(_button.length + 15, 21)],
    );
  }

  void test_conditional_null_is_fine() async {
    await assertNoDiagnostics(
      '${_button}var enabled = false;\n'
      'var b = Button(onPressed: enabled ? () => print(1) : null);',
    );
  }

  void test_working_handler_is_fine() async {
    await assertNoDiagnostics(
      '${_button}var b = Button(onPressed: () { print(1); });',
    );
  }

  void test_non_handler_null_is_fine() async {
    await assertNoDiagnostics('${_button}var b = Button(label: null);');
  }
}
