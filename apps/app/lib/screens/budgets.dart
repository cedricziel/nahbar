import 'package:material_ui/material_ui.dart';
import 'package:go_router/go_router.dart';

import '../app_state.dart';
import '../budget_overrun.dart';
import '../buttons.dart';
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
      emphasis: true,
      summary: (rows) => kunden(rows.length),
      compare: (a, b) => a.name.toLowerCase().compareTo(b.name.toLowerCase()),
      cell: (context, c) => Row(
        children: [
          Avatar(initials: initials(c.firstName, c.lastName), size: 30),
          const SizedBox(width: AppSpacing.sm),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                EllipsisText(c.name),
                EllipsisText(
                  'geb. ${dateDe(c.birthDate)} · ${c.age} Jahre',
                  style: context.smallText,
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
      numeric: true,
      compare: (a, b) =>
          a.account.accruedCents.compareTo(b.account.accruedCents),
      cell: (context, c) => EllipsisText(euro(c.account.accruedCents)),
    ),
    NahbarTableColumn(
      id: 'billed',
      label: 'Abgerechnet',
      numeric: true,
      compare: (a, b) => a.account.billedCents.compareTo(b.account.billedCents),
      cell: (context, c) => EllipsisText(euro(c.account.billedCents)),
    ),
    NahbarTableColumn(
      id: 'carryOver',
      label: 'Übertrag',
      numeric: true,
      compare: (a, b) => a.account.carryOverRemainingCents.compareTo(
        b.account.carryOverRemainingCents,
      ),
      cell: (context, c) => Tooltip(
        message: c.account.carryOverNotice ?? 'Kein Übertrag',
        child: EllipsisText(euro(c.account.carryOverRemainingCents)),
      ),
    ),
    NahbarTableColumn(
      id: 'available',
      label: 'Verfügbar',
      numeric: true,
      summary: (rows) =>
          euro(rows.fold(0, (sum, c) => sum + c.account.availableCents)),
      compare: (a, b) =>
          a.account.availableCents.compareTo(b.account.availableCents),
      cell: (context, c) => EllipsisText(
        euro(c.account.availableCents),
        style: TextStyle(color: _budgetColor(context, c)),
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
              color: _budgetColor(context, c),
              height: 6,
            ),
          ),
          const SizedBox(width: AppSpacing.sm),
          Flexible(
            child: EllipsisText(
              '${euro(c.usedCents)} · ${c.budgetPercent.toStringAsFixed(0)} %',
              style: TextStyle(color: _budgetColor(context, c)),
            ),
          ),
        ],
      ),
    ),
    NahbarTableColumn(
      id: 'forecast',
      label: 'Prognose Jahresende',
      shortLabel: 'Prognose',
      numeric: true,
      summary: (rows) => euroSigned(_forecastRest(rows)),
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
        null => const EllipsisText('–'),
        final f => EllipsisText(
          euroSigned(f.restCents),
          style: f.falls ? TextStyle(color: context.colors.rose) : null,
        ),
      },
    ),
    NahbarTableColumn(
      id: 'exhaustedOn',
      label: 'ausgeschöpft am',
      summary: (rows) => '${_shortForecasts(rows)} reichen nicht',
      compare: (a, b) => _exhaustedOf(a).compareTo(_exhaustedOf(b)),
      cell: (context, c) =>
          EllipsisText(switch (c.account.forecast?.exhaustedOn) {
            final day? => dateDe(day),
            null => '–',
          }),
    ),
    NahbarTableColumn(
      id: 'status',
      label: 'Status',
      cell: (context, c) => StatusChip(c.budgetLabel, _budgetColor(context, c)),
    ),
    NahbarTableColumn.actions(
      id: 'release',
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
    final carryOverLabel = active
        .where((c) => c.account.carryOverRemainingCents > 0)
        .firstOrNull
        ?.account
        .carryOverLabel;
    final totalUsed = active.fold<int>(0, (s, c) => s + c.usedCents);
    final warnings = active.where((c) => c.budgetPercent >= 80).toList();
    final rates = _rates(active);
    final quarter = active.map((c) => c.account.quarter).nonNulls.firstOrNull;

    return NahbarTable<Client>(
      columns: _columns,
      rows: active,
      title: 'Kundenbudgets',
      subtitle: quarter == null
          ? 'Anspruch ab Leistungsbeginn · Übertrag bis 30.06. des Folgejahres'
          : 'Anspruch je Monat ab Leistungsbeginn · Rest des Quartals ${quarter.lapseLabel}',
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
          context.colors.rose,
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
              AppButton.primary(
                onPressed: _state.connected || active.isEmpty
                    ? null
                    : () => _showRelease(context),
                icon: Icons.verified_outlined,
                label: 'Freigabe erteilen',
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
                  context.colors.teal,
                  selected: true,
                  onSelected: (_) => context.go('/budgets'),
                ),
                AppButton.tertiary(
                  onPressed: () => context.go('/budgets'),
                  label: 'Alle Kunden',
                  size: ButtonSize.small,
                ),
              ],
            ),
          ],
          if (unknownClient) ...[
            const SizedBox(height: AppSpacing.md),
            const WarningNotice('Kunde nicht gefunden'),
          ],
          const SizedBox(height: 18),
          KpiGrid(
            cards: [
              KpiCard(
                label: 'Verfügbar',
                value: euro(totalAvailable),
                icon: Icons.account_balance_wallet_outlined,
                color: context.colors.teal,
                footnote: totalCarryOver > 0
                    ? 'davon ${euro(totalCarryOver)} $carryOverLabel bis 30.06.'
                    : '${active.length} aktive Kunden',
              ),
              KpiCard(
                label: 'Abgerechnet',
                value: euro(totalBilled),
                icon: Icons.trending_up,
                color: context.colors.amber,
                footnote: 'an Pflegekassen im Jahr $year',
              ),
              KpiCard(
                label: 'Offen',
                value: euro(totalUsed),
                icon: Icons.savings_outlined,
                color: context.colors.green,
                footnote: 'erbracht, noch nicht abgerechnet',
              ),
              KpiCard(
                label: 'Warnungen',
                value: '${warnings.length}',
                icon: Icons.warning_amber_rounded,
                color: context.colors.rose,
                footnote: 'Offenes ab 80 % des Verfügbaren',
              ),
            ],
          ),
          const SizedBox(height: AppSpacing.lg),
        ],
      ),
      footer: _footer(rates, quarter, _respiteByLevel(active)),
    );
  }

  Widget _footer(
    ({int monthly, int respite}) rates,
    BudgetQuarter? quarter,
    String respiteByLevel,
  ) => LayoutBuilder(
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
              value: quarter == null
                  ? '${euro(rates.monthly, precise: true)} / Monat'
                  : BudgetQuarter.releaseLabel(
                      rates.monthly,
                      rates.monthly * 3,
                    ),
              detail: quarter == null
                  ? '§ 45b SGB XI · Übertrag bis 30.06. des Folgejahres'
                  : '§ 45b SGB XI · Rest des Quartals ${quarter.lapseLabel}',
              color: context.colors.teal,
            ),
            _RuleTile(
              icon: Icons.shield_outlined,
              title: 'Verhinderungspflege',
              value: quarter != null
                  ? 'nach Pflegegrad'
                  : rates.respite > 0
                  ? '${euro(rates.respite, precise: true)} / Jahr'
                  : 'ab Pflegegrad 2',
              detail: quarter == null
                  ? '§ 42a SGB XI · Gemeinsamer Jahresbetrag'
                  : 'Höchstbetrag je Kalenderjahr · $respiteByLevel',
              color: context.colors.violet,
            ),
            _RuleTile(
              icon: Icons.warning_amber_outlined,
              title: 'Warnschwellen',
              value: '80 % / 100 %',
              detail: 'Offenes gegen Verfügbares; darüber nur mit Freigabe durch PDL oder Büro',
              color: context.colors.amber,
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

  static Iterable<BudgetForecast> _forecasts(List<Client> rows) => [
    for (final c in rows)
      if (c.account.forecast case final f?) f,
  ];

  static int _forecastRest(List<Client> rows) =>
      _forecasts(rows).fold(0, (sum, f) => sum + f.restCents);

  static int _shortForecasts(List<Client> rows) =>
      _forecasts(rows).where((f) => f.falls).length;

  List<String> _summary(List<Client> rows) => [
    kunden(rows.length),
    'Verfügbar: ${euro(rows.fold<int>(0, (s, c) => s + c.account.availableCents))}',
    'Prognose Jahresende: ${euroSigned(_forecastRest(rows))}',
    '${_shortForecasts(rows)} reichen nicht bis Jahresende',
  ];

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
                Text(
                  'Die Freigabe wird im Audit-Trail mit Benutzer und Zeitpunkt protokolliert.',
                  style: context.smallText,
                ),
              ],
            ),
          ),
          actions: [
            AppButton.tertiary(
              onPressed: () => Navigator.pop(dialogContext),
              label: 'Abbrechen',
            ),
            AppButton.primary(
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
              label: 'Freigeben',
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
                  style: TextStyle(fontSize: 10.5, color: context.colors.muted),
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
          Icon(
            Icons.check_circle_outline,
            size: 17,
            color: context.colors.green,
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
                  style: TextStyle(fontSize: 10.5, color: context.colors.muted),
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
                      ? context.colors.green
                      : context.colors.amber,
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

Color _budgetColor(BuildContext context, Client c) => c.budgetPercent >= 100
    ? context.colors.rose
    : c.budgetPercent >= 80
    ? context.colors.amber
    : context.colors.teal;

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
    return AppButton.tertiary(
      onPressed: () => issueInvoiceConfirming(context, state, draft.id),
      label: 'Freigeben',
      size: ButtonSize.small,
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

/// The yearly Verhinderungspflege amounts of the clients' care levels, for
/// years with a cap per care level: „PG 2: 1.100 € · PG 3: 1.650 €“.
String _respiteByLevel(List<Client> clients) {
  final cents = <int, int>{};
  for (final c in clients) {
    final yearly = c.account.verhinderungYearlyCents;
    if (yearly > (cents[c.careLevel] ?? 0)) cents[c.careLevel] = yearly;
  }
  final levels = cents.keys.toList()..sort();
  return levels.isEmpty
      ? 'ab Pflegegrad 2'
      : [for (final l in levels) 'PG $l: ${euro(cents[l]!)}'].join(' · ');
}
