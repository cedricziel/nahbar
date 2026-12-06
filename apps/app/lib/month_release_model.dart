import 'api_mapping.dart';
import 'care_proof_model.dart';

/// A visit that keeps the month from being released.
class OpenVisit {
  OpenVisit({
    required this.visitId,
    required this.clientName,
    required this.plannedStart,
    required this.notCompleted,
  });

  OpenVisit.fromJson(Json data)
    : visitId = data['visitId'] as String? ?? '',
      clientName = data['clientName'] as String? ?? '',
      plannedStart =
          DateTime.tryParse(data['plannedStart'] as String? ?? '')?.toLocal() ??
          DateTime(1970),
      notCompleted = data['reason'] == 'not_completed';

  final String visitId;
  final String clientName;
  final DateTime plannedStart;

  /// Still planned or running, as opposed to finished but not yet reviewed.
  final bool notCompleted;
}

/// The monthly release as the team lead sees it: how far the month's visits
/// are reviewed and signed, and what keeps the release.
class MonthOverview {
  MonthOverview({
    required this.month,
    required this.visitCount,
    required this.reviewedCount,
    this.locked = false,
    this.proofs = const [],
    this.openVisits = const [],
  });

  MonthOverview.fromJson(Json data)
    : month = monthOfApi(data['month'] as String? ?? ''),
      visitCount = (data['visitCount'] as num?)?.toInt() ?? 0,
      reviewedCount = (data['reviewedCount'] as num?)?.toInt() ?? 0,
      locked = data['locked'] == true,
      proofs = [
        for (final p in jsonRows(data['proofs'])) CareProof.fromJson(p),
      ],
      openVisits = [
        for (final v in jsonRows(data['openVisits'])) OpenVisit.fromJson(v),
      ];

  /// The first day of the month.
  final DateTime month;
  final int visitCount;
  final int reviewedCount;
  final bool locked;
  final List<CareProof> proofs;
  final List<OpenVisit> openVisits;

  int get unreviewedCount => visitCount - reviewedCount;

  /// The clients whose proof has visits and still lacks the signature.
  List<CareProof> get missingSignatures => [
    for (final p in proofs)
      if (p.status == ProofStatus.open && p.visitCount > 0) p,
  ];

  /// Whether the month can be released now: it has visits, nothing is open
  /// and every signature is in.
  bool get releasable =>
      !locked &&
      visitCount > 0 &&
      openVisits.isEmpty &&
      missingSignatures.isEmpty;
}

/// What releasing the month did: the clients it locked and those it left to
/// another team that still has open visits.
class MonthRelease {
  MonthRelease({required this.locked, this.waiting = 0});

  MonthRelease.fromJson(Json data)
    : locked = (data['lockedCount'] as num?)?.toInt() ?? 0,
      waiting = (data['waitingCount'] as num?)?.toInt() ?? 0;

  final int locked;
  final int waiting;
}
