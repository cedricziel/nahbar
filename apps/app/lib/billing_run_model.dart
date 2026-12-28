import 'api_mapping.dart';

/// Why issuing a client's invoice would be refused today.
class BillingBlocker {
  BillingBlocker.fromJson(Json data)
    : message = data['message'] as String? ?? '';

  final String message;
}

/// A client with billable visits in the month of a billing run.
class BillingRunClient {
  BillingRunClient.fromJson(Json data)
    : clientId = data['clientId'] as String,
      clientName = data['clientName'] as String? ?? '',
      visitCount = data['visitCount'] as int? ?? 0,
      totalCents = data['totalCents'] as int? ?? 0,
      blockers = [
        for (final b in jsonRows(data['blockers'])) BillingBlocker.fromJson(b),
      ];

  final String clientId;
  final String clientName;
  final int visitCount;
  final int totalCents;
  final List<BillingBlocker> blockers;
}

/// The clients of one payer, or of the self-payers, in a billing run preview.
class BillingRunGroup {
  BillingRunGroup.fromJson(Json data)
    : payerKey = data['payerKey'] as String,
      payerName = data['payerName'] as String? ?? '',
      totalCents = data['totalCents'] as int? ?? 0,
      clients = [
        for (final c in jsonRows(data['clients'])) BillingRunClient.fromJson(c),
      ];

  final String payerKey;
  final String payerName;
  final int totalCents;
  final List<BillingRunClient> clients;
}

/// The open billing of a month by payer, and how many of its clients signed
/// their service proof digitally.
class BillingRunPreview {
  BillingRunPreview.fromJson(Json data)
    : groups = [
        for (final g in jsonRows(data['groups'])) BillingRunGroup.fromJson(g),
      ],
      signedProofs = (data['proofs'] as Map?)?['signed'] as int? ?? 0,
      unsignedProofs = (data['proofs'] as Map?)?['unsigned'] as int? ?? 0;

  final List<BillingRunGroup> groups;
  final int signedProofs;
  final int unsignedProofs;
}

/// What a billing run did for one client: `issued`, `draft` or `failed`.
class BillingRunItem {
  BillingRunItem.fromJson(Json data)
    : clientId = data['clientId'] as String,
      clientName = data['clientName'] as String? ?? '',
      outcome = data['outcome'] as String,
      number = data['number'] as String? ?? '',
      totalCents = data['totalCents'] as int? ?? 0,
      message = data['message'] as String? ?? '';

  final String clientId;
  final String clientName;
  final String outcome;
  final String number;
  final int totalCents;
  final String message;
}

class BillingRunResult {
  BillingRunResult.fromJson(Json data)
    : items = [
        for (final i in jsonRows(data['items'])) BillingRunItem.fromJson(i),
      ],
      issued = data['issued'] as int? ?? 0,
      drafts = data['drafts'] as int? ?? 0,
      failed = data['failed'] as int? ?? 0;

  final List<BillingRunItem> items;
  final int issued;
  final int drafts;
  final int failed;
}
