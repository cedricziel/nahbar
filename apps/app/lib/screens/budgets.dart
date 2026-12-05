import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../app_state.dart';
import '../budget_overrun.dart';
import '../csv_export.dart';
import '../download.dart';
import '../models.dart';
import '../theme.dart';
import '../widgets.dart';

class BudgetsPage extends StatefulWidget {
  const BudgetsPage({super.key, this.state});
  final AppState? state;

  @override
  State<BudgetsPage> createState() => _BudgetsPageState();
}

class _BudgetsPageState extends State<BudgetsPage> {
  bool _onlyWarnings = false;

  AppState get _state => widget.state ?? appState;

  @override
  Widget build(BuildContext context) => ListenableBuilder(
    listenable: _state,
    builder: (context, _) => _build(context),
  );

  Widget _build(BuildContext context) {
    final active = _state.clients.where((c) => c.status == 'active').toList();
    final visible = _onlyWarnings
        ? active.where((c) => c.budgetPercent >= 80).toList()
        : active;
    final totalBudget = active.fold<int>(0, (s, c) => s + c.budgetCents);
    final totalUsed = active.fold<int>(0, (s, c) => s + c.usedCents);
    final warnings = active.where((c) => c.budgetPercent >= 80).toList();

    return SingleChildScrollView(
      padding: const EdgeInsets.all(24),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          PageHeader(
            title: 'Budgetsteuerung',
            subtitle:
                '${monthDe(DateTime.now())} · Entlastungsbetrag und Verhinderungspflege im Blick',
            actions: [
              ExportButton(
                state: _state,
                file: visible.isEmpty ? null : () => _budgetsCsv(visible),
              ),
              FilledButton.icon(
                onPressed: _state.connected
                    ? null
                    : () => _showRelease(context),
                icon: const Icon(Icons.verified_outlined, size: 18),
                label: const Text('Freigabe erteilen'),
              ),
            ],
          ),
          const SizedBox(height: 18),
          Wrap(
            spacing: 14,
            runSpacing: 14,
            children: [
              SizedBox(
                width: 250,
                child: KpiCard(
                  label: 'Budget gesamt',
                  value: euro(totalBudget),
                  icon: Icons.account_balance_wallet_outlined,
                  color: NahbarColors.teal,
                  footnote: '${active.length} aktive Kunden',
                ),
              ),
              SizedBox(
                width: 250,
                child: KpiCard(
                  label: 'Verbraucht',
                  value: euro(totalUsed),
                  icon: Icons.trending_up,
                  color: NahbarColors.amber,
                  footnote:
                      '${(totalUsed / totalBudget * 100).toStringAsFixed(0)} % des Monatsbudgets',
                ),
              ),
              SizedBox(
                width: 250,
                child: KpiCard(
                  label: 'Noch verfügbar',
                  value: euro(totalBudget - totalUsed),
                  icon: Icons.savings_outlined,
                  color: NahbarColors.green,
                  footnote: 'Rest bis Monatsende',
                ),
              ),
              SizedBox(
                width: 250,
                child: KpiCard(
                  label: 'Warnungen',
                  value: '${warnings.length}',
                  icon: Icons.warning_amber_rounded,
                  color: NahbarColors.rose,
                  footnote: 'ab 80 % Verbrauch',
                ),
              ),
            ],
          ),
          const SizedBox(height: 16),
          SectionCard(
            title: 'Kundenbudgets',
            table: true,
            tableMinWidth: 1040,
            mobileChild: _MobileBudgetList(clients: visible, state: _state),
            subtitle: 'Verbrauch aus abgeschlossenen Einsätzen · Limit 131,00 € je Monat',
            action: Row(
              children: [
                FilterChip(
                  label: const Text('Nur Warnungen'),
                  selected: _onlyWarnings,
                  onSelected: (v) => setState(() => _onlyWarnings = v),
                  labelStyle: TextStyle(
                    fontSize: 11,
                    fontWeight: FontWeight.w600,
                    color: _onlyWarnings ? Colors.white : NahbarColors.ink,
                  ),
                  selectedColor: NahbarColors.rose,
                  backgroundColor: Colors.white,
                  side: const BorderSide(color: NahbarColors.border),
                  shape: RoundedRectangleBorder(
                    borderRadius: BorderRadius.circular(9),
                  ),
                ),
                const SizedBox(width: 8),
                const StatusChip('80 %', NahbarColors.amber),
                const SizedBox(width: 6),
                const StatusChip('100 %', NahbarColors.rose),
              ],
            ),
            child: Column(
              children: [
                Container(
                  padding: const EdgeInsets.symmetric(
                    horizontal: 12,
                    vertical: 9,
                  ),
                  decoration: BoxDecoration(
                    color: const Color(0xFFFBFAF7),
                    borderRadius: BorderRadius.circular(10),
                  ),
                  child: const Row(
                    children: [
                      Cell(Text('KUNDE', style: AppText.label), flex: 3),
                      Cell(Text('PFLEGEGRAD', style: AppText.label)),
                      Cell(Text('BUDGET', style: AppText.label)),
                      Cell(Text('VERBRAUCHT', style: AppText.label)),
                      Cell(Text('REST', style: AppText.label)),
                      Cell(Text('AUSLASTUNG', style: AppText.label), flex: 2),
                      Cell(Text('STATUS', style: AppText.label)),
                      SizedBox(width: 90),
                    ],
                  ),
                ),
                for (final c in visible) _BudgetRow(client: c, state: _state),
                if (visible.isEmpty)
                  const Padding(
                    padding: EdgeInsets.all(30),
                    child: Text(
                      'Keine Warnungen – alle Budgets im grünen Bereich.',
                      style: AppText.small,
                    ),
                  ),
              ],
            ),
          ),
          const SizedBox(height: 16),
          LayoutBuilder(
            builder: (context, constraints) {
              final wide = constraints.maxWidth > 1000;
              final rules = SectionCard(
                title: 'Budgetregeln',
                subtitle: 'Konfigurierbar je Mandant und Kunde',
                child: Column(
                  children: [
                    _RuleTile(
                      icon: Icons.euro_outlined,
                      title: 'Entlastungsbetrag',
                      value: '131,00 € / Monat',
                      detail: '§ 45b SGB XI, pro Kunde überschreibbar',
                      color: NahbarColors.teal,
                    ),
                    _RuleTile(
                      icon: Icons.shield_outlined,
                      title: 'Verhinderungspflege',
                      value: '1.612,00 € / Jahr',
                      detail: 'Getrenntes Jahresbudget, eigene Rechnung',
                      color: NahbarColors.violet,
                    ),
                    _RuleTile(
                      icon: Icons.warning_amber_outlined,
                      title: 'Warnschwellen',
                      value: '80 % / 100 %',
                      detail: 'Ab 100 % nur mit Freigabe durch PDL oder Büro',
                      color: NahbarColors.amber,
                    ),
                  ],
                ),
              );
              final releases = SectionCard(
                title: 'Letzte Freigaben',
                subtitle: 'Überschreitungen mit Begründung',
                child: Column(
                  children: [
                    _ReleaseRow(
                      client: 'Elisabeth Hoffmann',
                      amount: 15100,
                      reason: 'Zusätzliche Begleitung',
                      state: 'Freigegeben',
                    ),
                    _ReleaseRow(
                      client: 'Hannelore Braun',
                      amount: 12000,
                      reason: 'Vertretung nach Krankheit',
                      state: 'Freigegeben',
                    ),
                    _ReleaseRow(
                      client: 'Peter Neumann',
                      amount: 17400,
                      reason: 'Verhinderungspflege',
                      state: 'Prüfung offen',
                    ),
                  ],
                ),
              );
              if (!wide)
                return Column(
                  children: [rules, const SizedBox(height: 16), releases],
                );
              return Row(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Expanded(child: rules),
                  const SizedBox(width: 16),
                  Expanded(child: releases),
                ],
              );
            },
          ),
        ],
      ),
    );
  }

  void _showRelease(BuildContext context) {
    var client = _state.clients.first;
    final reason = TextEditingController();
    showDialog(
      context: context,
      builder: (dialogContext) => StatefulBuilder(
        builder: (context, setDialogState) => AlertDialog(
          title: const Text('Budgetüberschreitung freigeben'),
          content: ConstrainedBox(
            constraints: const BoxConstraints(maxWidth: 440),
            child: Column(
              mainAxisSize: MainAxisSize.min,
              children: [
                DropdownButtonFormField<Client>(
                  value: client,
                  decoration: const InputDecoration(labelText: 'Kunde'),
                  items: [
                    for (final c in _state.clients.where(
                      (c) => c.status == 'active',
                    ))
                      DropdownMenuItem(
                        value: c,
                        child: Text(
                          '${c.name} · ${euro(c.usedCents)} / ${euro(c.budgetCents)}',
                        ),
                      ),
                  ],
                  onChanged: (v) => setDialogState(() => client = v ?? client),
                ),
                const SizedBox(height: 10),
                TextField(
                  controller: reason,
                  maxLines: 2,
                  decoration: const InputDecoration(
                    labelText: 'Begründung',
                    hintText: 'z. B. medizinisch notwendige Begleitung',
                  ),
                ),
                const SizedBox(height: 10),
                const Text(
                  'Die Freigabe wird im Audit-Trail mit Benutzer und Zeitpunkt protokolliert.',
                  style: AppText.small,
                ),
              ],
            ),
          ),
          actions: [
            TextButton(
              onPressed: () => Navigator.pop(dialogContext),
              child: const Text('Abbrechen'),
            ),
            FilledButton(
              onPressed: () {
                Navigator.pop(dialogContext);
                ScaffoldMessenger.of(context).showSnackBar(
                  SnackBar(
                    content: Text(
                      'Überschreitung für ${client.name} freigegeben.',
                    ),
                  ),
                );
              },
              child: const Text('Freigeben'),
            ),
          ],
        ),
      ),
    );
  }
}

class _BudgetRow extends StatelessWidget {
  const _BudgetRow({required this.client, required this.state});
  final Client client;
  final AppState state;

  @override
  Widget build(BuildContext context) {
    final color = client.budgetPercent >= 100
        ? NahbarColors.rose
        : client.budgetPercent >= 80
        ? NahbarColors.amber
        : NahbarColors.teal;
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 10),
      decoration: const BoxDecoration(
        border: Border(bottom: BorderSide(color: NahbarColors.border)),
      ),
      child: Row(
        children: [
          Expanded(
            flex: 3,
            child: Row(
              children: [
                Avatar(
                  initials: initials(client.firstName, client.lastName),
                  size: 30,
                ),
                const SizedBox(width: 8),
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(
                        client.name,
                        overflow: TextOverflow.ellipsis,
                        style: const TextStyle(
                          fontSize: 12.5,
                          fontWeight: FontWeight.w600,
                        ),
                      ),
                      Text(
                        'geb. ${dateDe(client.birthDate)} · ${client.age} Jahre',
                        overflow: TextOverflow.ellipsis,
                        style: const TextStyle(
                          fontSize: 10.5,
                          color: NahbarColors.muted,
                        ),
                      ),
                    ],
                  ),
                ),
              ],
            ),
          ),
          Cell(CareLevelChip(client.careLevel)),
          Cell(
            Text(
              euro(client.budgetCents),
              style: const TextStyle(fontSize: 12),
            ),
          ),
          Cell(
            Text(
              euro(client.usedCents),
              style: const TextStyle(fontSize: 12, fontWeight: FontWeight.w600),
            ),
          ),
          Cell(
            Text(
              euro(client.remainingCents),
              style: TextStyle(
                fontSize: 12,
                fontWeight: FontWeight.w600,
                color: color,
              ),
            ),
          ),
          Expanded(
            flex: 2,
            child: Row(
              children: [
                SizedBox(
                  width: 100,
                  child: SoftProgress(
                    value: client.budgetPercent,
                    color: color,
                    height: 6,
                  ),
                ),
                const SizedBox(width: 7),
                Text(
                  '${client.budgetPercent.toStringAsFixed(0)} %',
                  style: TextStyle(
                    fontSize: 11.5,
                    fontWeight: FontWeight.w700,
                    color: color,
                  ),
                ),
              ],
            ),
          ),
          Cell(StatusChip(client.budgetLabel, color)),
          SizedBox(
            width: 90,
            child: _ReleaseButton(client: client, state: state),
          ),
        ],
      ),
    );
  }
}

class _RuleTile extends StatelessWidget {
  const _RuleTile({
    required this.icon,
    required this.title,
    required this.value,
    required this.detail,
    required this.color,
  });
  final IconData icon;
  final String title;
  final String value;
  final String detail;
  final Color color;

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.symmetric(vertical: 8),
      child: Row(
        children: [
          Container(
            width: 38,
            height: 38,
            decoration: BoxDecoration(
              color: color.withValues(alpha: 0.12),
              borderRadius: BorderRadius.circular(10),
            ),
            child: Icon(icon, size: 18, color: color),
          ),
          const SizedBox(width: 10),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  title,
                  style: const TextStyle(
                    fontSize: 12.5,
                    fontWeight: FontWeight.w600,
                  ),
                ),
                Text(
                  detail,
                  style: const TextStyle(
                    fontSize: 10.5,
                    color: NahbarColors.muted,
                  ),
                ),
              ],
            ),
          ),
          const SizedBox(width: 8),
          Flexible(
            child: Text(
              value,
              textAlign: TextAlign.end,
              style: TextStyle(
                fontSize: 12.5,
                fontWeight: FontWeight.w700,
                color: color,
              ),
            ),
          ),
        ],
      ),
    );
  }
}

class _ReleaseRow extends StatelessWidget {
  const _ReleaseRow({
    required this.client,
    required this.amount,
    required this.reason,
    required this.state,
  });
  final String client;
  final int amount;
  final String reason;
  final String state;

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.symmetric(vertical: 8),
      child: Row(
        children: [
          const Icon(
            Icons.check_circle_outline,
            size: 17,
            color: NahbarColors.green,
          ),
          const SizedBox(width: 9),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  client,
                  style: const TextStyle(
                    fontSize: 12.5,
                    fontWeight: FontWeight.w600,
                  ),
                ),
                Text(
                  reason,
                  style: const TextStyle(
                    fontSize: 10.5,
                    color: NahbarColors.muted,
                  ),
                ),
              ],
            ),
          ),
          const SizedBox(width: 8),
          Flexible(
            child: Wrap(
              alignment: WrapAlignment.end,
              crossAxisAlignment: WrapCrossAlignment.center,
              spacing: 8,
              runSpacing: 4,
              children: [
                Text(
                  euro(amount),
                  style: const TextStyle(
                    fontSize: 12,
                    fontWeight: FontWeight.w700,
                  ),
                ),
                StatusChip(
                  state,
                  state == 'Freigegeben'
                      ? NahbarColors.green
                      : NahbarColors.amber,
                ),
              ],
            ),
          ),
        ],
      ),
    );
  }
}

Download _budgetsCsv(List<Client> clients) => csvDownload('budgets', [
  CsvTable(
    [
      'Kunde',
      'Pflegegrad',
      'Budget (€)',
      'Verbraucht (€)',
      'Rest (€)',
      'Auslastung (%)',
      'Status',
    ],
    [
      for (final c in clients)
        [
          c.name,
          c.careLevel,
          CsvNumber.cents(c.budgetCents),
          CsvNumber.cents(c.usedCents),
          CsvNumber.cents(c.remainingCents),
          CsvNumber(c.budgetPercent, 0),
          c.budgetLabel,
        ],
    ],
  ),
]);

class _MobileBudgetList extends StatelessWidget {
  const _MobileBudgetList({required this.clients, required this.state});
  final List<Client> clients;
  final AppState state;

  @override
  Widget build(BuildContext context) {
    return Column(
      children: [
        for (final c in clients)
          MobileCard(
            onTap: () => context.push('/clients/${c.id}'),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                Row(
                  children: [
                    Expanded(
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          Text(
                            c.name,
                            style: const TextStyle(
                              fontSize: 13,
                              fontWeight: FontWeight.w700,
                            ),
                          ),
                          Text(
                            'geb. ${dateDe(c.birthDate)} · ${c.age} Jahre',
                            style: AppText.small,
                          ),
                        ],
                      ),
                    ),
                    CareLevelChip(c.careLevel),
                  ],
                ),
                const SizedBox(height: 8),
                Row(
                  children: [
                    Text(
                      '${euro(c.usedCents)} von ${euro(c.budgetCents)}',
                      style: const TextStyle(fontSize: 11.5),
                    ),
                    const Spacer(),
                    Text(
                      '${c.budgetPercent.toStringAsFixed(0)} %',
                      style: TextStyle(
                        fontSize: 11.5,
                        fontWeight: FontWeight.w700,
                        color: c.budgetPercent >= 80
                            ? NahbarColors.amber
                            : NahbarColors.teal,
                      ),
                    ),
                  ],
                ),
                const SizedBox(height: 5),
                SoftProgress(
                  value: c.budgetPercent,
                  color: c.budgetPercent >= 80
                      ? NahbarColors.amber
                      : NahbarColors.teal,
                  height: 5,
                ),
                Align(
                  alignment: Alignment.centerRight,
                  child: _ReleaseButton(client: c, state: state),
                ),
              ],
            ),
          ),
      ],
    );
  }
}

/// Issues the client's draft invoice that exceeds the budget, after the
/// overrun is confirmed; hidden when there is no such draft.
class _ReleaseButton extends StatelessWidget {
  const _ReleaseButton({required this.client, required this.state});
  final Client client;
  final AppState state;

  @override
  Widget build(BuildContext context) {
    final draft = state.invoices
        .where(
          (i) =>
              i.clientId == client.id &&
              i.status == 'draft' &&
              client.budgetCents > 0 &&
              i.totalCents > client.budgetCents,
        )
        .firstOrNull;
    if (draft == null) return const SizedBox.shrink();
    return TextButton(
      onPressed: () => issueInvoiceConfirming(context, state, draft.id),
      child: const Text('Freigeben', style: TextStyle(fontSize: 11)),
    );
  }
}
