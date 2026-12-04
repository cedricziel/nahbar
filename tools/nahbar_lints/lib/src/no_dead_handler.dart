import 'package:analyzer/analysis_rule/analysis_rule.dart';
import 'package:analyzer/analysis_rule/rule_context.dart';
import 'package:analyzer/analysis_rule/rule_visitor_registry.dart';
import 'package:analyzer/dart/ast/ast.dart';
import 'package:analyzer/dart/ast/visitor.dart';
import 'package:analyzer/error/error.dart';

/// Reports a callback argument such as `onPressed: () {}` or
/// `onPressed: null` that leaves a control permanently without effect.
class NoDeadHandler extends AnalysisRule {
  static const LintCode code = LintCode(
    'no_dead_handler',
    "The handler '{0}' does nothing, so the control looks usable but is not.",
    correctionMessage:
        'Wire it to real behaviour, or pass null only behind a condition '
        'that can enable it.',
    severity: DiagnosticSeverity.WARNING,
  );

  NoDeadHandler()
    : super(
        name: 'no_dead_handler',
        description: 'Controls must not have empty or always-null handlers.',
      );

  @override
  LintCode get diagnosticCode => code;

  @override
  void registerNodeProcessors(
    RuleVisitorRegistry registry,
    RuleContext context,
  ) {
    if (!context.isInLibDir) return;
    registry.addNamedArgument(this, _Visitor(this));
  }
}

class _Visitor extends SimpleAstVisitor<void> {
  _Visitor(this.rule);

  final AnalysisRule rule;

  static final _handlerName = RegExp(r'^on[A-Z]');

  @override
  void visitNamedArgument(NamedArgument node) {
    final name = node.name.lexeme;
    if (!_handlerName.hasMatch(name)) return;
    if (_isDead(node.argumentExpression)) {
      rule.reportAtNode(node, arguments: [name]);
    }
  }

  static bool _isDead(Expression expression) => switch (expression) {
    NullLiteral() => true,
    FunctionExpression(body: BlockFunctionBody(:final block)) =>
      block.statements.isEmpty,
    FunctionExpression(body: ExpressionFunctionBody(:final expression)) =>
      expression is NullLiteral,
    _ => false,
  };
}
