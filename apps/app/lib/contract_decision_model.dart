/// The three answers to the question about a fixed term, as the API names them.
enum ContractAnswer {
  takeOn('uebernehmen', 'Übernehmen', 'übernommen'),
  extend('verlaengern', 'Verlängern', 'verlängert'),
  expire('auslaufen', 'Auslaufen lassen', 'ausgelaufen');

  const ContractAnswer(this.key, this.label, this.past);

  final String key;
  final String label;

  /// The decision as the history names it: "Befristung bis 31.01.2027: übernommen".
  final String past;

  static ContractAnswer? of(String key) =>
      values.where((a) => a.key == key).firstOrNull;
}

/// An employee whose fixed term is within four months of its end and awaits a
/// decision, as the overview lists it.
class ContractQuestion {
  const ContractQuestion({
    required this.employeeId,
    required this.firstName,
    required this.lastName,
    required this.team,
    required this.contractEnd,
    required this.dueSince,
  });

  final String employeeId;
  final String firstName;
  final String lastName;
  final String team;
  final DateTime contractEnd;

  /// The day the question fell due, four calendar months before the end.
  final DateTime dueSince;

  String get name => '$firstName $lastName'.trim();
}

/// An answer to the question about a fixed term, on the employee's page.
class ContractDecision {
  const ContractDecision({
    required this.answer,
    required this.contractEnd,
    required this.decidedBy,
    required this.decidedAt,
    this.newContractEnd,
    this.note = '',
  });

  final ContractAnswer answer;

  /// The contract end the decision was made about.
  final DateTime contractEnd;
  final DateTime? newContractEnd;
  final String note;
  final String decidedBy;
  final DateTime decidedAt;
}
