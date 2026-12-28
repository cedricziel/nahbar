import 'models.dart';

/// Days before a date from which it counts as due soon.
const deadlineNoticeDays = 30;

/// How urgent a [ClientDeadline] is.
enum DeadlineUrgency { later, soon, passed }

/// Something about a client the office must not miss: an open point without a
/// [date], or a day on which something ends.
class ClientDeadline {
  const ClientDeadline({
    required this.label,
    this.date,
    required this.urgency,
    required this.status,
  });

  final String label;
  final DateTime? date;
  final DeadlineUrgency urgency;

  /// „in 12 Tagen“, „heute“, „abgelaufen“ or „fehlt“.
  final String status;
}

/// The deadlines [client]'s record holds on [today]: open points first, then
/// by date.
List<ClientDeadline> clientDeadlines(Client client, DateTime today) {
  final from = DateTime.utc(today.year, today.month, today.day);
  ClientDeadline on(String label, DateTime date) {
    final days = DateTime.utc(
      date.year,
      date.month,
      date.day,
    ).difference(from).inDays;
    return ClientDeadline(
      label: label,
      date: date,
      urgency: days < 0
          ? DeadlineUrgency.passed
          : days <= deadlineNoticeDays
          ? DeadlineUrgency.soon
          : DeadlineUrgency.later,
      status: switch (days) {
        < 0 => 'abgelaufen',
        0 => 'heute',
        1 => 'morgen',
        _ => 'in $days Tagen',
      },
    );
  }

  final account = client.account;
  final byAssignment = client.billingMode == 'Abtretung';
  final dated = [
    if (client.assignmentValidUntil case final until? when byAssignment)
      on('Abtretungserklärung gültig bis', until),
    if (client.endDate case final end?) on('Vertragsende', end),
    if (account.carryOverExpiresOn case final expires?
        when account.carryOverRemainingCents > 0)
      on(
        'Übertrag aus ${account.year - 1} verfällt, '
        '${euro(account.carryOverRemainingCents, precise: true)} frei',
        expires,
      ),
    if (account.quarter case final quarter? when quarter.availableCents > 0)
      on(
        'Entlastungsbetrag verfällt, bisher '
        '${euro(quarter.availableCents, precise: true)} frei',
        quarter.expiresOn,
      ),
  ]..sort((a, b) => a.date!.compareTo(b.date!));
  return [
    if (byAssignment && !client.assignmentSigned)
      const ClientDeadline(
        label: 'Abtretungserklärung',
        urgency: DeadlineUrgency.passed,
        status: 'fehlt',
      ),
    ...dated,
  ];
}
