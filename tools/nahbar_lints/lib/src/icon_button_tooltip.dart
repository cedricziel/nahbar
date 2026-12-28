import 'package:analyzer/analysis_rule/analysis_rule.dart';
import 'package:analyzer/analysis_rule/rule_context.dart';
import 'package:analyzer/analysis_rule/rule_visitor_registry.dart';
import 'package:analyzer/dart/ast/ast.dart';
import 'package:analyzer/dart/ast/visitor.dart';
import 'package:analyzer/error/error.dart';

/// Reports a Flutter `IconButton` without a `tooltip`, which screen readers
/// announce only as "Schaltfläche".
class IconButtonTooltip extends AnalysisRule {
  static const LintCode code = LintCode(
    'icon_button_tooltip',
    'This IconButton has no tooltip, so screen readers cannot name it.',
    correctionMessage: "Add a German 'tooltip:' that says what it does.",
    severity: DiagnosticSeverity.WARNING,
  );

  IconButtonTooltip()
    : super(
        name: 'icon_button_tooltip',
        description: 'Every IconButton needs a tooltip.',
      );

  @override
  LintCode get diagnosticCode => code;

  @override
  void registerNodeProcessors(
    RuleVisitorRegistry registry,
    RuleContext context,
  ) {
    if (!context.isInLibDir) return;
    registry.addInstanceCreationExpression(this, _Visitor(this));
  }
}

class _Visitor extends SimpleAstVisitor<void> {
  _Visitor(this.rule);

  final AnalysisRule rule;

  @override
  void visitInstanceCreationExpression(InstanceCreationExpression node) {
    final element = node.constructorName.type.element;
    if (element?.name != 'IconButton') return;
    final library = element?.library?.uri.toString() ?? '';
    if (!library.startsWith('package:material_ui/') &&
        !library.startsWith('package:flutter/')) {
      return;
    }
    final hasTooltip = node.argumentList.arguments.any(
      (argument) =>
          argument is NamedArgument && argument.name.lexeme == 'tooltip',
    );
    if (!hasTooltip) rule.reportAtNode(node.constructorName);
  }
}
