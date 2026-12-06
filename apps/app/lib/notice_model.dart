/// A hint for the signed-in person, e.g. that a visit was cancelled. The text
/// names no reason: the API leaves health data out of it.
class Notice {
  Notice({
    required this.id,
    required this.kind,
    required this.text,
    required this.createdAt,
    this.visitId,
    this.read = false,
  });

  final String id;

  /// `visit_cancelled`, `visits_suspended` or `visits_resumed`.
  final String kind;
  final String text;
  final DateTime createdAt;

  /// The visit the notice is about; for several visits, the first.
  final String? visitId;

  /// The visit to open on a tap: none for a visit handed to another carer,
  /// which its previous carer can no longer see.
  String? get openableVisitId => kind == 'visit_removed' ? null : visitId;
  final bool read;

  Notice asRead() => Notice(
    id: id,
    kind: kind,
    text: text,
    createdAt: createdAt,
    visitId: visitId,
    read: true,
  );
}
