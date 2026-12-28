import 'models.dart';

/// The budgets a client signs an own Abtretungserklärung for, as the API
/// names them.
const assignmentBudgets = {
  'entlastung': 'Entlastungsbetrag (§ 45b)',
  'verhinderung': 'Verhinderungspflege (§ 39)',
  'umwandlung': 'Umwandlungsanspruch (§ 45a)',
};

/// A client's Abtretungserklärung for one budget: signed on paper or, when
/// [digital], in Nahbar.
class AssignmentDeclaration {
  const AssignmentDeclaration({
    required this.id,
    required this.budget,
    this.digital = false,
    this.validFrom,
    this.validUntil,
    this.documentId,
    this.text = '',
    this.signedAt,
  });

  final String id;
  final String budget;
  final bool digital;

  /// Null only for a declaration taken over without a start.
  final DateTime? validFrom;
  final DateTime? validUntil;

  /// The signed declaration, null while its document is missing.
  final String? documentId;

  /// What the client signs digitally; empty on paper.
  final String text;
  final DateTime? signedAt;

  bool get awaitsSignature => digital && signedAt == null;

  String get budgetLabel => assignmentBudgets[budget] ?? budget;

  /// „ab 01.03.2027“ or „01.03.2027 bis 31.03.2027“.
  String get periodLabel => switch ((validFrom, validUntil)) {
    (null, null) => 'ohne Beginn',
    (null, final until?) => 'bis ${dateDe(until)}',
    (final from?, null) => 'ab ${dateDe(from)}',
    (final from?, final until?) => '${dateDe(from)} bis ${dateDe(until)}',
  };
}
