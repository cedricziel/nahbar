import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../app_state.dart';
import '../budget_overrun.dart';
import '../csv_export.dart';
import '../download.dart';
import '../models.dart';
import '../nahbar_table.dart';
import '../theme.dart';
import '../widgets.dart';

class BudgetsPage extends StatefulWidget {
  const BudgetsPage({super.key, this.state, this.clientId});
  final AppState? state;

  /// The `client` query parameter: shows only this client when it is known.
  final String? clientId;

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

  List<NahbarTableColumn<Client>> get _columns => [
    NahbarTableColumn(
      id: 'client',
      label: 'Kunde',
      flex: 3,
      compare: (a, b) => a.name.toLowerCase().compareTo(b.name.toLowerCase()),
      cell: (context, c) => Row(
        children: [
          Avatar(initials: initials(c.firstName, c.lastName), size: 30),
          const SizedBox(width: AppSpacing.sm),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  c.name,
                  overflow: TextOverflow.ellipsis,
                  style: AppText.label.copyWith(color: NahbarColors.ink),
                ),
                Text(
                  'geb. ${dateDe(c.birthDate)} · ${c.age} Jahre',
                  overflow: TextOverflow.ellipsis,
                  style: AppText.small,
                ),
              ],
            ),
          ),
        ],
      ),
    ),
    NahbarTableColumn(
      id: 'careLevel',
      label: 'Pflegegrad',
      compare: (a, b) => a.careLevel.compareTo(b.careLevel),
      cell: (context, c) => CareLevelChip(c.careLevel),
    ),
    NahbarTableColumn(
      id: 'accrued',
      label: 'Anspruch',
      compare: (a, b) =>
          a.account.accruedCents.compareTo(b.account.accruedCents),
      cell: (context, c) => Text(euro(c.account.accruedCents)),
    ),
    NahbarTableColumn(
      id: 'billed',
      label: 'Abgerechnet',
      compare: (a, b) => a.account.billedCents.compareTo(b.account.billedCents),
      cell: (context, c) => Text(euro(c.account.billedCents)),
    ),
    NahbarTableColumn(
      id: 'carryOver',
      label: 'Übertrag',
      compare: (a, b) => a.account.carryOverRemainingCents.compareTo(
        b.account.carryOverRemainingCents,
      ),
      cell: (context, c) => Tooltip(
        message: c.account.carryOverNotice ?? 'Kein Übertrag',
        child: Text(euro(c.account.carryOverRemainingCents)),
      ),
    ),
    NahbarTableColumn(
      id: 'available',
      label: 'Verfügbar',
      compare: (a, b) =>
          a.account.availableCents.compareTo(b.account.availableCents),
      cell: (context, c) => Text(
        euro(c.account.availableCents),
        style: AppText.label.copyWith(color: _budgetColor(c)),
      ),
    ),
    NahbarTableColumn(
      id: 'used',
      label: 'Offen',
      flex: 2,
      compare: (a, b) => a.budgetPercent.compareTo(b.budgetPercent),
      cell: (context, c) => Row(
        children: [
          SizedBox(
            width: 70,
            child: SoftProgress(
              value: c.budgetPercent,
              color: _budgetColor(c),
              height: 6,
            ),
          ),
          const SizedBox(width: AppSpacing.sm),
          Flexible(
            child: Text(
              '${euro(c.usedCents)} · ${c.budgetPercent.toStringAsFixed(0)} %',
              overflow: TextOverflow.ellipsis,
              style: AppText.label.copyWith(color: _budgetColor(c)),
            ),
          ),
        ],
      ),
    ),
    NahbarTableColumn(
      id: 'forecast',
      label: 'Prognose Jahresende',
      compare: (a, b) => _restOf(a).compareTo(_restOf(b)),
      filterValue: (c) => switch (c.account.forecast) {
        null => 'none',
        final f when f.falls => 'short',
        _ => 'ok',
      },
      filterOptions: const {
        'short': 'reicht nicht bis Jahresende',
        'ok': 'reicht bis Jahresende',
        'none': 'ohne Prognose',
      },
      cell: (context, c) => switch (c.account.forecast) {
        null => const Text('–'),
        final f => Text(
          euroSigned(f.restCents),
          style: AppText.label.copyWith(
            color: f.falls ? NahbarColors.rose : NahbarColors.ink,
          ),
        ),
      },
    ),
    NahbarTableColumn(
      id: 'exhaustedOn',
      label: 'ausgeschöpft am',
      compare: (a, b) => _exhaustedOf(a).compareTo(_exhaustedOf(b)),
      cell: (context, c) => Text(switch (c.account.forecast?.exhaustedOn) {
        final day? => dateDe(day),
        null => '–',
      }),
    ),
    NahbarTableColumn(
      id: 'status',
      label: 'Status',
      cell: (context, c) => StatusChip(c.budgetLabel, _budgetColor(c)),
    ),
    NahbarTableColumn(
      id: 'release',
      label: '',
      width: 90,
      cell: (context, c) => _ReleaseButton(client: c, state: _state),
    ),
  ];

  Widget _build(BuildContext context) {
    final allActive = _state.clients
        .where((c) => c.status == 'active')
        .toList();
    final focus = widget.clientId == null
        ? null
        : allActive.where((c) => c.id == widget.clientId).firstOrNull;
    final unknownClient = widget.clientId != null && focus == null;
    final active = focus == null ? allActive : [focus];
    final year = DateTime.now().year;
    final totalAvailable = active.fold<int>(
      0,
      (s, c) => s + c.account.availableCents,
    );
    final totalBilled = active.fold<int>(
      0,
      (s, c) => s + c.account.billedCents,
    );
    final totalCarryOver = active.fold<int>(
      0,
      (s, c) => s + c.account.carryOverRemainingCents,
    );
    final totalUsed = active.fold<int>(0, (s, c) => s + c.usedCents);
    final warnings = active.where((c) => c.budgetPercent >= 80).toList();
    final rates = _rates(active);

    return NahbarTable<Client>(
      columns: _columns,
      rows: active,
      title: 'Kundenbudgets',
      subtitle:
          'Anspruch ab Leistungsbeginn · Übertrag bis 30.06. des Folgejahres',
      minTableWidth: 1180,
      empty: EmptyState(
        icon: Icons.account_balance_wallet_outlined,
        title: _onlyWarnings ? 'Keine Warnungen.' : 'Keine Kunden gefunden.',
        message: _onlyWarnings
            ? 'Alle Budgets sind im grünen Bereich.'
            : 'Ändere die Filter oder setze sie zurück.',
      ),
      pageFilters: [
        StatusChip.filter(
          'Nur Warnungen',
          NahbarColors.rose,
          selected: _onlyWarnings,
          onSelected: (v) => setState(() => _onlyWarnings = v),
        ),
      ],
      pageFilter: (c) => !_onlyWarnings || c.budgetPercent >= 80,
      export: _budgetsCsv,
      summary: _summary,
      onRowTap: (context, c) => context.push('/clients/${c.id}'),
      headerBuilder: (context, rows, export) => Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          PageHeader(
            title: 'Budgetsteuerung',
            subtitle:
                'Jahreskonto $year · Entlastungsbetrag und Verhinderungspflege im Blick',
            actions: [
              ?export,
              FilledButton.icon(
                onPressed: _state.connected || active.isEmpty
                    ? null
                    : () => _showRelease(context),
                icon: const Icon(Icons.verified_outlined, size: 18),
                label: const Text('Freigabe erteilen'),
              ),
            ],
          ),
          if (focus != null) ...[
            const SizedBox(height: AppSpacing.md),
            Wrap(
              spacing: AppSpacing.sm,
              crossAxisAlignment: WrapCrossAlignment.center,
              children: [
                StatusChip.filter(
                  focus.name,
                  NahbarColors.teal,
                  selected: true,
                  onSelected: (_) => context.go('/budgets'),
                ),
                TextButton(
                  onPressed: () => context.go('/budgets'),
                  child: const Text('Alle Kunden'),
                ),
              ],
            ),
          ],
          if (unknownClient) ...[
            const SizedBox(height: AppSpacing.md),
            const WarningNotice('Kunde nicht gefunden'),
          ],
          const SizedBox(height: 18),
          Wrap(
            spacing: 14,
            runSpacing: 14,
            children: [
              SizedBox(
                width: 250,
                child: KpiCard(
                  label: 'Verfügbar',
                  value: euro(totalAvailable),
                  icon: Icons.account_balance_wallet_outlined,
                  color: NahbarColors.teal,
                  footnote: totalCarryOver > 0
                      ? 'davon ${euro(totalCarryOver)} Übertrag bis 30.06.'
                      : '${active.length} aktive Kunden',
                ),
              ),
              SizedBox(
                width: 250,
                child: KpiCard(
                  label: 'Abgerechnet',
                  value: euro(totalBilled),
                  icon: Icons.trending_up,
                  color: NahbarColors.amber,
                  footnote: 'an Pflegekassen im Jahr $year',
                ),
              ),
              SizedBox(
                width: 250,
                child: KpiCard(
                  label: 'Offen',
                  value: euro(totalUsed),
                  icon: Icons.savings_outlined,
                  color: NahbarColors.green,
                  footnote: 'erbracht, noch nicht abgerechnet',
                ),
              ),
              SizedBox(
                width: 250,
                child: KpiCard(
                  label: 'Warnungen',
                  value: '${warnings.length}',
                  icon: Icons.warning_amber_rounded,
                  color: NahbarColors.rose,
                  footnote: 'Offenes ab 80 % des Verfügbaren',
                ),
              ),
            ],
          ),
          const SizedBox(height: AppSpacing.lg),
        ],
      ),
      footer: _footer(rates),
    );
  }

  Widget _footer(({int monthly, int respite}) rates) => LayoutBuilder(
    builder: (context, constraints) {
      final wide = constraints.maxWidth > 1000;
      final rules = SectionCard(
        title: 'Budgetregeln',
        subtitle: 'Beträge mit Gültigkeitsdatum, pro Kunde überschreibbar',
        child: Column(
          children: [
            _RuleTile(
              icon: Icons.euro_outlined,
              title: 'Entlastungsbetrag',
              value: '${euro(rates.monthly, precise: true)} / Monat',
              detail: '§ 45b SGB XI · Übertrag bis 30.06. des Folgejahres',
              color: NahbarColors.teal,
            ),
            _RuleTile(
              icon: Icons.shield_outlined,
              title: 'Verhinderungspflege',
              value: rates.respite > 0
                  ? '${euro(rates.respite, precise: true)} / Jahr'
                  : 'ab Pflegegrad 2',
              detail: '§ 42a SGB XI · Gemeinsamer Jahresbetrag',
              color: NahbarColors.violet,
            ),
            _RuleTile(
              icon: Icons.warning_amber_outlined,
              title: 'Warnschwellen',
              value: '80 % / 100 %',
              detail: 'Offenes gegen Verfügbares; darüber nur mit Freigabe durch PDL oder Büro',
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
      if (!wide) {
        return Column(children: [rules, const SizedBox(height: 16), releases]);
      }
      return Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Expanded(child: rules),
          const SizedBox(width: 16),
          Expanded(child: releases),
        ],
      );
    },
  );

  List<String> _summary(List<Client> rows) {
    final forecasts = [
      for (final c in rows)
        if (c.account.forecast case final f?) f,
    ];
    final short = forecasts.where((f) => f.falls).length;
    return [
      kunden(rows.length),
      'Verfügbar: ${euro(rows.fold<int>(0, (s, c) => s + c.account.availableCents))}',
      'Prognose Jahresende: ${euroSigned(forecasts.fold<int>(0, (s, f) => s + f.restCents))}',
      '$short reichen nicht bis Jahresende',
    ];
  }

  void _showRelease(BuildContext context) {
    final clients = _state.clients.where((c) => c.status == 'active').toList();
    var client = clients.first;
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
                SearchSelect<Client>(
                  label: 'Kunde',
                  value: client,
                  options: {
                    for (final c in clients)
                      c: '${c.name} · ${euro(c.usedCents)} offen / ${euro(c.account.availableCents)} verfügbar',
                  },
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
                final messenger = ScaffoldMessenger.maybeOf(context);
                Navigator.pop(dialogContext);
                showNotice(
                  context,
                  'Überschreitung für ${client.name} freigegeben.',
                  kind: NoticeKind.success,
                  messenger: messenger,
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
      'Prognose Jahresende (€)',
      'Ausgeschöpft am',
      'Status',
    ],
    [
      for (final c in clients)
        [
          c.name,
          c.careLevel,
          CsvNumber.cents(c.account.availableCents),
          CsvNumber.cents(c.usedCents),
          CsvNumber.cents(c.remainingCents),
          CsvNumber(c.budgetPercent, 0),
          if (c.account.forecast case final f?)
            CsvNumber.cents(f.restCents)
          else
            '',
          if (c.account.forecast?.exhaustedOn case final day?)
            dateDe(day)
          else
            '',
          c.budgetLabel,
        ],
    ],
  ),
]);

Color _budgetColor(Client c) => c.budgetPercent >= 100
    ? NahbarColors.rose
    : c.budgetPercent >= 80
    ? NahbarColors.amber
    : NahbarColors.teal;

/// Sorts clients without a forecast after those with one.
int _restOf(Client c) => c.account.forecast?.restCents ?? 1 << 40;

/// Sorts clients that are not exhausted after the earliest day.
int _exhaustedOf(Client c) =>
    c.account.forecast?.exhaustedOn?.millisecondsSinceEpoch ?? 1 << 60;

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
              i.totalCents > client.account.availableCents,
        )
        .firstOrNull;
    if (draft == null) return const SizedBox.shrink();
    return TextButton(
      onPressed: () => issueInvoiceConfirming(context, state, draft.id),
      child: const Text('Freigeben', style: TextStyle(fontSize: 11)),
    );
  }
}

/// The monthly Entlastungsbetrag and the yearly Verhinderungspflege amount
/// that apply to clients without own amounts; 0 when no client shows one.
({int monthly, int respite}) _rates(List<Client> clients) {
  var monthly = 0, respite = 0;
  for (final c in clients) {
    if (c.budgetCents == null && monthly == 0) {
      monthly = c.account.monthlyRateCents;
    }
    respite = respite > c.account.verhinderungYearlyCents
        ? respite
        : c.account.verhinderungYearlyCents;
  }
  return (monthly: monthly == 0 ? demoMonthlyCents : monthly, respite: respite);
}
