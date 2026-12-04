import 'package:analyzer_testing/analysis_rule/analysis_rule.dart';
import 'package:nahbar_lints/src/icon_button_tooltip.dart';
import 'package:test_reflective_loader/test_reflective_loader.dart';

void main() {
  defineReflectiveSuite(() {
    defineReflectiveTests(IconButtonTooltipTest);
  });
}

const _import = "import 'package:flutter/material.dart';\n";

@reflectiveTest
class IconButtonTooltipTest extends AnalysisRuleTest {
  @override
  void setUp() {
    newPackage('flutter').addFile('lib/material.dart', '''
class IconButton {
  IconButton({String? tooltip, Object? icon});
  IconButton.filled({String? tooltip, Object? icon});
}
''');
    rule = IconButtonTooltip();
    super.setUp();
  }

  void test_missing_tooltip() async {
    await assertDiagnostics(
      "$_import"
      "var b = IconButton(icon: 1);",
      [lint(_import.length + 8, 10)],
    );
  }

  void test_named_constructor_missing_tooltip() async {
    await assertDiagnostics(
      '$_import'
      'var b = IconButton.filled(icon: 1);',
      [lint(_import.length + 8, 17)],
    );
  }

  void test_with_tooltip_is_fine() async {
    await assertNoDiagnostics(
      '$_import'
      "var b = IconButton(tooltip: 'Zurück', icon: 1);",
    );
  }

  void test_other_icon_button_is_fine() async {
    await assertNoDiagnostics(
      'class IconButton { IconButton({Object? icon}); }\n'
      'var b = IconButton(icon: 1);',
    );
  }
}
