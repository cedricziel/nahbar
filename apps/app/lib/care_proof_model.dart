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
  });

  CareProof.fromJson(Json data)
    : clientId = data['clientId'] as String? ?? '',
      clientName = data['clientName'] as String? ?? '',
      month = _month(data['month'] as String? ?? ''),
      status = ProofStatus.parse(data['status'] as String?),
      visitCount = (data['visitCount'] as num?)?.toInt() ?? 0,
      unsignedVisitIds = [
        for (final v in jsonRows(data['unsignedVisits'])) v['id'] as String,
      ],
      signedAt = DateTime.tryParse(data['signedAt'] as String? ?? '')
          ?.toLocal(),
      paperAt = DateTime.tryParse(data['paperAt'] as String? ?? '')?.toLocal();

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

  int get signedVisits => visitCount - unsignedVisitIds.length;

  /// Whether the client may still sign the month herself.
  bool get canSignMonth =>
      status != ProofStatus.locked && signedAt == null && visitCount > 0;

  static DateTime _month(String key) {
    final parts = key.split('-');
    return parts.length == 2
        ? DateTime(int.parse(parts[0]), int.parse(parts[1]))
        : DateTime(1970);
  }
}
