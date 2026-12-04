import 'package:flutter/material.dart';

import 'models.dart';
import 'theme.dart';
import 'widgets.dart';

/// A client's yearly account: what is available today, how it came about,
/// and the carry-over that is about to lapse.
class BudgetAccountView extends StatelessWidget {
  const BudgetAccountView(this.client, {super.key});
  final Client client;

  @override
  Widget build(BuildContext context) {
    final account = client.account;
    final color = client.budgetPercent >= 80
        ? NahbarColors.amber
        : NahbarColors.teal;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Text(
          '${euro(account.availableCents < 0 ? 0 : account.availableCents, precise: true)} verfügbar',
          style: AppText.h2,
        ),
        const SizedBox(height: 10),
        SoftProgress(value: client.budgetPercent, color: color),
        const SizedBox(height: 6),
        Text(
          '${euro(client.usedCents, precise: true)} erbracht, noch nicht abgerechnet',
          style: AppText.small,
        ),
        if (account.carryOverNotice case final notice?) ...[
          const SizedBox(height: 10),
          WarningNotice(notice, icon: Icons.hourglass_bottom),
        ],
        const SizedBox(height: 12),
        _Line(
          'Anspruch ${account.year}',
          '${euro(account.accruedCents, precise: true)} '
              '(${euro(account.monthlyRateCents, precise: true)} je Monat)',
        ),
        _Line(
          'Übertrag aus ${account.year - 1}',
          euro(account.carryOverRemainingCents, precise: true),
        ),
        _Line(
          'Abgerechnet ${account.year}',
          euro(account.billedCents, precise: true),
        ),
        _Line(
          'Verhinderungspflege',
          account.verhinderungYearlyCents > 0
              ? 'noch ${euro(account.verhinderungAvailableCents, precise: true)} '
                    'von ${euro(account.verhinderungYearlyCents, precise: true)}'
              : 'kein Anspruch (ab Pflegegrad 2)',
        ),
      ],
    );
  }
}

class _Line extends StatelessWidget {
  const _Line(this.label, this.value);
  final String label;
  final String value;

  @override
  Widget build(BuildContext context) => Padding(
    padding: const EdgeInsets.symmetric(vertical: 4),
    child: Row(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Expanded(child: Text(label, style: AppText.small)),
        const SizedBox(width: 8),
        Flexible(
          flex: 2,
          child: Text(
            value,
            textAlign: TextAlign.end,
            style: const TextStyle(fontSize: 12.5, fontWeight: FontWeight.w600),
          ),
        ),
      ],
    ),
  );
}
