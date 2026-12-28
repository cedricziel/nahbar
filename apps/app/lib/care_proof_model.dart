import 'api_mapping.dart';

/// What the service proof of a client and month says: `offen` while neither
/// the month nor every visit is signed, `freigegeben` once it is, `gesperrt`
/// after the month was released for billing.
enum ProofStatus {
  open,
  signed,
  locked;

  static ProofStatus parse(String? key) => switch (key) {
    'gesperrt' => locked,
    'freigegeben' => signed,
    _ => open,
  };

  String get label => switch (this) {
    open => 'Offen',
    signed => 'Unterschrieben',
    locked => 'Freigegeben',
  };
}

/// The assignments (Abtretungen) a client gives with the signature under a
/// month, or the preselection for them.
typedef Assignments = ({bool entlastung, bool verhinderung});

Assignments? _assignmentsOf(dynamic data) => data is! Map
    ? null
    : (
        entlastung: data['entlastung'] == true,
        verhinderung: data['verhinderung'] == true,
      );

/// The proofs of a month the office has to look at: those that lack the
/// signature, and those whose client took the § 45b assignment out although
/// she is billed to the Pflegekasse.
typedef ProofsToCheck = ({
  List<CareProof> open,
  List<CareProof> assignmentWithdrawn,
});

/// The service proof (Leistungsnachweis) of one client for one month.
class CareProof {
  CareProof({
    required this.clientId,
    required this.clientName,
    required this.month,
    this.status = ProofStatus.open,
    this.visitCount = 0,
    this.unsignedVisitIds = const [],
    this.signedAt,
    this.paperAt,
    this.assignmentDefaults,
  });

  CareProof.fromJson(Json data)
    : clientId = data['clientId'] as String? ?? '',
      clientName = data['clientName'] as String? ?? '',
      month = monthOfApi(data['month'] as String? ?? ''),
      status = ProofStatus.parse(data['status'] as String?),
      visitCount = (data['visitCount'] as num?)?.toInt() ?? 0,
      unsignedVisitIds = [
        for (final v in jsonRows(data['unsignedVisits'])) v['id'] as String,
      ],
      signedAt = DateTime.tryParse(data['signedAt'] as String? ?? '')
          ?.toLocal(),
      paperAt = DateTime.tryParse(data['paperAt'] as String? ?? '')?.toLocal(),
      assignmentDefaults = _assignmentsOf(data['assignmentDefaults']);

  final String clientId;
  final String clientName;

  /// The first day of the month.
  final DateTime month;
  final ProofStatus status;

  /// The completed visits of the month.
  final int visitCount;
  final List<String> unsignedVisitIds;

  /// When the client signed the whole month, if she did.
  final DateTime? signedAt;

  /// When the office noted the signature as present on paper, if it did.
  final DateTime? paperAt;

  /// What is preselected when the client signs the month; null from a server
  /// that does not take a choice yet.
  final Assignments? assignmentDefaults;

  int get signedVisits => visitCount - unsignedVisitIds.length;

  /// Whether the client may still sign the month herself.
  bool get canSignMonth =>
      status != ProofStatus.locked && signedAt == null && visitCount > 0;
}
