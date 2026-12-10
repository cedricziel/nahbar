/// A hint for the signed-in person, e.g. that a visit was cancelled. The text
/// names no reason: the API leaves health data out of it.
class Notice {
  Notice({
    required this.id,
    required this.kind,
    required this.text,
    required this.createdAt,
    this.visitId,
    this.employeeId,
    this.read = false,
  });

  final String id;

  /// `visit_cancelled`, `visits_suspended` or `visits_resumed`.
  final String kind;
  final String text;
  final DateTime createdAt;

  /// The visit the notice is about; for several visits, the first.
  final String? visitId;

  /// The employee a notice asks about, such as the decision on a fixed term.
  final String? employeeId;

  /// The visit to open on a tap: none for a visit handed to another carer,
  /// which its previous carer can no longer see.
  String? get openableVisitId => kind == 'visit_removed' ? null : visitId;

  /// Where a tap leads: the visit or the employee the notice is about.
  String? get openableRoute => switch ((openableVisitId, employeeId)) {
    (final visit?, _) => '/visits/$visit',
    (_, final employee?) => '/employees/$employee',
    _ => null,
  };
  final bool read;

  Notice asRead() => Notice(
    id: id,
    kind: kind,
    text: text,
    createdAt: createdAt,
    visitId: visitId,
    employeeId: employeeId,
    read: true,
  );
}
