import 'package:material_ui/material_ui.dart';
import 'package:go_router/go_router.dart';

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
    final quarter = account.quarter;
    final color = client.budgetPercent >= 80
        ? context.colors.amber
        : context.colors.teal;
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
          style: context.smallText,
        ),
        if (account.forecast case final forecast?) ...[
          const SizedBox(height: 10),
          _ForecastCard(client: client, forecast: forecast),
        ],
        if (account.carryOverNotice case final notice?) ...[
          const SizedBox(height: 10),
          WarningNotice(notice, icon: Icons.hourglass_bottom),
        ],
        const SizedBox(height: 12),
        _Line(
          'Anspruch ${account.year}',
          '${euro(account.accruedCents, precise: true)} '
              '${quarter == null ? '(${euro(account.monthlyRateCents, precise: true)} je Monat)' : 'bis Quartalsende'}',
        ),
        if (quarter != null)
          _Line(
            'Laufendes Quartal',
            'noch ${euro(quarter.availableCents, precise: true)} '
                'von ${euro(quarter.cents, precise: true)}, ${quarter.lapseLabel}',
          ),
        if (quarter != null && quarter.lapsedCents > 0)
          _Line(
            'Verfallen ${account.year}',
            euro(quarter.lapsedCents, precise: true),
          ),
        if (quarter == null || account.carryOverRemainingCents > 0)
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

/// The outlook to year end; a warning card when the plan overdraws the year.
/// It leads to the client's row in the budget control.
class _ForecastCard extends StatelessWidget {
  const _ForecastCard({required this.client, required this.forecast});
  final Client client;
  final BudgetForecast forecast;

  @override
  Widget build(BuildContext context) {
    final exhaustedOn = forecast.exhaustedOn;
    return KpiCard(
      label: forecast.falls && exhaustedOn != null
          ? 'Achtung: Budget voraussichtlich am ${dateDe(exhaustedOn)} ausgeschöpft'
          : 'Prognose Jahresende: ${euro(forecast.restCents, precise: true)} übrig',
      value: euroSigned(forecast.restCents, precise: true),
      icon: forecast.falls ? Icons.warning_amber_rounded : Icons.trending_up,
      color: forecast.falls ? context.colors.rose : context.colors.green,
      warning: forecast.falls,
      footnote:
          'Geplant bis 31.12.: ${euro(forecast.plannedCents, precise: true)}',
      onTap: () => context.go('/budgets?client=${client.id}'),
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
        Expanded(child: Text(label, style: context.smallText)),
        const SizedBox(width: 8),
        Flexible(
          flex: 2,
          child: Text(
            value,
            textAlign: TextAlign.end,
            style: context.labelText.copyWith(color: context.colors.ink),
          ),
        ),
      ],
    ),
  );
}

/// One line on a client's budget, a warning from 80 % on; for places where the
/// client is chosen or glanced at.
class ClientBudgetHint extends StatelessWidget {
  const ClientBudgetHint(this.client, {super.key});
  final Client client;

  @override
  Widget build(BuildContext context) {
    final available = client.account.availableCents;
    final text =
        'Budget ${client.account.year}: '
        '${euro(available < 0 ? 0 : available, precise: true)} verfügbar, '
        '${client.budgetPercent.toStringAsFixed(0)} % verbraucht';
    return client.budgetPercent >= 80
        ? WarningNotice(text, icon: Icons.account_balance_wallet_outlined)
        : Text(text, style: context.smallText);
  }
}
