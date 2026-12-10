import 'dart:math' as math;

import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../access.dart';
import '../api_mapping.dart';
import '../app_state.dart';
import '../budget_account_view.dart';
import '../budget_adjustments.dart';
import '../care_demand_model.dart';
import '../csv_export.dart';
import '../download.dart';
import '../import_model.dart';
import '../models.dart';
import '../nahbar_table.dart';
import 'care_demand_dialog.dart';
import 'client_absences.dart';
import 'client_dialog.dart';
import 'client_intake_card.dart';
import 'client_documents.dart';
import 'client_photo_dialog.dart';
import 'personal_data.dart';
import '../theme.dart';
import '../widgets.dart';
import 'history.dart';
import 'import_wizard.dart';

class ClientsPage extends StatefulWidget {
  const ClientsPage({super.key});

  @override
  State<ClientsPage> createState() => _ClientsPageState();
}

class _ClientsPageState extends State<ClientsPage> {
  String _query = '';

  @override
  Widget build(BuildContext context) =>
      ListenableBuilder(listenable: appState, builder: _buildTable);

  Widget _buildTable(
    BuildContext context,
    Widget? child,
  ) => NahbarTable<Client>(
    columns: _clientColumns,
    rows: appState.clients,
    title: 'Kundenliste',
    subtitle: 'Nach Name, Ort oder Pflegegrad filtern',
    empty: const EmptyState(
      icon: Icons.people_outline,
      title: 'Keine Kunden gefunden.',
      message: 'Ändere die Suche oder setze einen Filter zurück.',
    ),
    pageFilters: [
      SizedBox(
        width: 240,
        child: TextField(
          onChanged: (value) =>
              setState(() => _query = value.trim().toLowerCase()),
          decoration: const InputDecoration(
            hintText: 'Suchen …',
            prefixIcon: Icon(Icons.search),
          ),
        ),
      ),
    ],
    pageFilter: (client) =>
        client.name.toLowerCase().contains(_query) ||
        client.city.toLowerCase().contains(_query),
    export: _clientsCsv,
    summary: _clientSummary,
    onRowTap: (context, client) => context.push('/clients/${client.id}'),
    headerBuilder: (context, rows, export) => Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        PageHeader(
          title: 'Kunden',
          subtitle:
              '${rows.length} von ${appState.clients.length} Kunden · Stammdaten und Budgets',
          actions: [
            if (appState.connected && appState.can('klienten.bearbeiten')) ...[
              OutlinedButton.icon(
                onPressed: () => showArchiveDialog(context, PersonKind.client),
                icon: const Icon(
                  Icons.inventory_2_outlined,
                  size: AppIconSize.sm,
                ),
                label: const Text('Archiv'),
              ),
              OutlinedButton.icon(
                onPressed: () => showImportWizard(context, ImportKind.clients),
                icon: const Icon(
                  Icons.upload_file_outlined,
                  size: AppIconSize.sm,
                ),
                label: const Text('Import'),
              ),
            ],
            if (export != null) export,
            FilledButton.icon(
              onPressed: appState.can('klienten.bearbeiten')
                  ? () => showClientDialog(context)
                  : null,
              icon: const Icon(Icons.add, size: AppIconSize.md),
              label: const Text('Neuer Kunde'),
            ),
          ],
        ),
        const SizedBox(height: 18),
        _clientStats(),
        const SizedBox(height: AppSpacing.lg),
      ],
    ),
  );
}

Widget _clientStats() {
  final clients = appState.clients;
  final average = clients.isEmpty
      ? 0.0
      : clients.fold<int>(0, (sum, c) => sum + c.careLevel) / clients.length;
  final active = clients.where((client) => client.status == 'active').length;
  final paused = clients.where((client) => client.status == 'paused').length;
  final stats = [
    ('Aktiv', '$active', Icons.people_outline, NahbarColors.teal),
    ('Pausiert', '$paused', Icons.pause, NahbarColors.amber),
    (
      'Budget-Warnungen',
      '${appState.budgetWarnings.length}',
      Icons.warning_amber,
      NahbarColors.rose,
    ),
    (
      'Ø Pflegegrad',
      average.toStringAsFixed(1),
      Icons.favorite_border,
      NahbarColors.violet,
    ),
  ];
  const gap = 12.0;
  return LayoutBuilder(
    builder: (context, constraints) => Wrap(
      spacing: gap,
      runSpacing: gap,
      children: [
        for (final (label, value, icon, color) in stats)
          SizedBox(
            width: math.min(180, (constraints.maxWidth - gap) / 2),
            child: KpiCard(
              label: label,
              value: value,
              icon: icon,
              color: color,
            ),
          ),
      ],
    ),
  );
}

List<String> _clientSummary(List<Client> clients) {
  var used = 0;
  var available = 0;
  for (final client in clients) {
    used += client.usedCents;
    available += client.account.availableCents;
  }
  return [
    'Gesamt: ${clients.length} Kunden',
    '${euro(used)} offen / ${euro(available)} verfügbar',
  ];
}

final _clientColumns = [
  NahbarTableColumn<Client>(
    id: 'name',
    label: 'Kunde',
    flex: 3,
    cell: (_, client) => _clientName(client),
    compare: (a, b) => a.name.toLowerCase().compareTo(b.name.toLowerCase()),
    filterValue: (client) => client.name,
  ),
  NahbarTableColumn<Client>(
    id: 'care',
    label: 'Pflegegrad',
    cell: (_, client) => CareLevelChip(client.careLevel),
    compare: (a, b) => a.careLevel.compareTo(b.careLevel),
    filterValue: (client) => '${client.careLevel}',
    filterOptions: {for (var i = 0; i <= 5; i++) '$i': 'Pflegegrad $i'},
  ),
  NahbarTableColumn<Client>(
    id: 'payer',
    label: 'Kostenträger',
    flex: 2,
    cell: (_, client) => Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(
          client.payer,
          style: AppText.label,
          overflow: TextOverflow.ellipsis,
        ),
        Text(client.billingMode, style: AppText.small),
      ],
    ),
    compare: (a, b) => a.payer.toLowerCase().compareTo(b.payer.toLowerCase()),
    filterValue: (client) => client.payer,
  ),
  NahbarTableColumn<Client>(
    id: 'budget',
    label: 'Budget',
    flex: 2,
    cell: (_, client) => _clientBudget(client),
    compare: (a, b) => a.budgetPercent.compareTo(b.budgetPercent),
    filterValue: _clientBudgetAmounts,
  ),
  NahbarTableColumn<Client>(
    id: 'relief',
    label: 'Entlastungsbetrag',
    flex: 2,
    cell: (_, client) => Text(client.reliefUseLabel),
    compare: (a, b) => a.reliefUseLabel.compareTo(b.reliefUseLabel),
    filterValue: (client) => client.reliefKey,
    filterOptions: {
      for (final entry in reliefUseLabels.entries)
        entry.key: entry.value[0].toUpperCase() + entry.value.substring(1),
    },
  ),
  NahbarTableColumn<Client>(
    id: 'status',
    label: 'Status',
    cell: (_, client) => StatusChip(client.statusLabel, switch (client.status) {
      'active' => NahbarColors.green,
      'paused' => NahbarColors.amber,
      _ => NahbarColors.muted,
    }),
    compare: (a, b) => a.statusLabel.compareTo(b.statusLabel),
    filterValue: (client) => client.status,
    filterOptions: const {
      'active': 'Aktiv',
      'paused': 'Pausiert',
      'ended': 'Beendet',
    },
  ),
  NahbarTableColumn<Client>(
    id: 'details',
    label: '',
    width: 32,
    alignment: Alignment.centerRight,
    cell: (_, _) => const Icon(
      Icons.chevron_right,
      size: AppIconSize.md,
      color: NahbarColors.muted,
    ),
  ),
];

Widget _clientName(Client client) => Row(
  children: [
    Avatar.client(
      clientId: client.id,
      initials: initials(client.firstName, client.lastName),
      hasPhoto: client.hasPhoto,
      photoVersion: client.photoVersion,
    ),
    const SizedBox(width: 10),
    Expanded(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(
            client.name,
            style: AppText.body.copyWith(fontWeight: FontWeight.w600),
          ),
          Text(
            '${client.city} · geb. ${dateDe(client.birthDate)} · ${client.age} Jahre',
            style: AppText.small,
          ),
        ],
      ),
    ),
  ],
);

String _clientBudgetAmounts(Client client) =>
    '${euro(client.usedCents)} / ${euro(client.account.availableCents)}';

Widget _clientBudget(Client client) {
  final percent = client.budgetPercent;
  return Column(
    crossAxisAlignment: CrossAxisAlignment.start,
    children: [
      Text(_clientBudgetAmounts(client), style: AppText.label),
      const SizedBox(height: 5),
      SizedBox(
        width: 120,
        child: SoftProgress(
          value: percent,
          color: percent >= 100
              ? NahbarColors.rose
              : percent >= 80
              ? NahbarColors.amber
              : NahbarColors.teal,
          height: 5,
        ),
      ),
    ],
  );
}

Download _clientsCsv(List<Client> clients) => csvDownload('kunden', [
  CsvTable(
    [
      'Name',
      'Ort',
      'Geburtsdatum',
      'Alter',
      'Pflegegrad',
      'Kostenträger',
      'Abrechnung',
      'Budget (€)',
      'Verbraucht (€)',
      'Entlastungsbetrag',
      'Status',
    ],
    [
      for (final c in clients)
        [
          c.name,
          c.city,
          c.birthDate,
          c.age,
          c.careLevel,
          c.payer,
          c.billingMode,
          CsvNumber.cents(c.account.monthlyRateCents),
          CsvNumber.cents(c.usedCents),
          c.reliefUseLabel,
          c.statusLabel,
        ],
    ],
  ),
]);

/// Asks for a month, by default the last one, and downloads the client's
/// Leistungsnachweis for it.
Future<void> downloadClientServiceProof(
  BuildContext context,
  String clientId,
) async {
  final now = DateTime.now();
  final months = [
    for (var i = 1; i <= 12; i++) DateTime(now.year, now.month - i),
  ];
  var selected = months.first;
  final month = await showDialog<DateTime>(
    context: context,
    builder: (dialogContext) => StatefulBuilder(
      builder: (dialogContext, setState) => AlertDialog(
        title: const Text('Leistungsnachweis'),
        content: DropdownButtonFormField<DateTime>(
          initialValue: selected,
          isExpanded: true,
          decoration: const InputDecoration(labelText: 'Monat'),
          items: [
            for (final m in months)
              DropdownMenuItem(value: m, child: Text(monthDe(m))),
          ],
          onChanged: (m) => setState(() => selected = m ?? selected),
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(dialogContext),
            child: const Text('Abbrechen'),
          ),
          FilledButton(
            onPressed: () => Navigator.pop(dialogContext, selected),
            child: const Text('Herunterladen'),
          ),
        ],
      ),
    ),
  );
  if (month == null || !context.mounted) return;
  await runApiAction(
    context,
    () => appState.download(
      '/clients/$clientId/proof.pdf',
      query: {'month': apiMonth(month)},
    ),
  );
}

/// Whoever plans or edits clients may change a client's care demand.
bool get _canEditCareDemand =>
    appState.can('dienstplan.bearbeiten') ||
    appState.can('klienten.bearbeiten');

class ClientDetailPage extends StatelessWidget {
  const ClientDetailPage({
    super.key,
    required this.clientId,
    this.pickPhoto = pickPhotoFile,
  });
  final String clientId;

  /// How the photo dialog asks for a file; tests replace it.
  final PhotoPicker pickPhoto;

  @override
  Widget build(BuildContext context) {
    final client = appState.clients.where((c) => c.id == clientId).firstOrNull;
    // Gone after an erasure; the erasure action returns to the list.
    if (client == null) {
      return const Scaffold(backgroundColor: NahbarColors.sand);
    }
    void personData(String action) => runPersonDataAction(
      context,
      action,
      kind: PersonKind.client,
      id: client.id,
      backToList: () => context.go('/clients'),
    );
    final clientVisits = appState.visits.where((v) => v.belongsTo(client));
    return Scaffold(
      backgroundColor: NahbarColors.sand,
      body: Column(
        children: [
          Container(
            padding: const EdgeInsets.symmetric(horizontal: AppSpacing.md),
            color: Colors.white,
            child: LayoutBuilder(
              builder: (context, constraints) {
                final wide = constraints.maxWidth >= 760;
                return SizedBox(
                  height: 70,
                  child: Row(
                    children: [
                      IconButton(
                        tooltip: 'Zurück',
                        onPressed: () => context.canPop()
                            ? context.pop()
                            : context.go('/clients'),
                        icon: const Icon(Icons.arrow_back),
                      ),
                      ClientPhotoAvatar(client: client, pick: pickPhoto),
                      const SizedBox(width: AppSpacing.md),
                      Expanded(
                        child: Column(
                          crossAxisAlignment: CrossAxisAlignment.start,
                          mainAxisAlignment: MainAxisAlignment.center,
                          children: [
                            Text(
                              client.name,
                              maxLines: 1,
                              overflow: TextOverflow.ellipsis,
                              style: const TextStyle(
                                fontSize: 17,
                                fontWeight: FontWeight.w700,
                              ),
                            ),
                            Text(
                              '${client.address} · ${client.phone}',
                              maxLines: 1,
                              overflow: TextOverflow.ellipsis,
                              style: AppText.small,
                            ),
                          ],
                        ),
                      ),
                      if (wide) ...[
                        CareLevelChip(client.careLevel),
                        const SizedBox(width: AppSpacing.sm),
                        StatusChip(
                          client.statusLabel,
                          client.status == 'active'
                              ? NahbarColors.green
                              : NahbarColors.amber,
                        ),
                        const SizedBox(width: AppSpacing.md),
                        OutlinedButton.icon(
                          onPressed: appState.can('klienten.bearbeiten')
                              ? () =>
                                    showClientDialog(context, existing: client)
                              : null,
                          icon: const Icon(
                            Icons.edit_outlined,
                            size: AppIconSize.sm,
                          ),
                          label: const Text('Bearbeiten'),
                        ),
                        const SizedBox(width: AppSpacing.sm),
                        OutlinedButton.icon(
                          onPressed: () =>
                              downloadClientServiceProof(context, client.id),
                          icon: const Icon(
                            Icons.draw_outlined,
                            size: AppIconSize.sm,
                          ),
                          label: const Text('Leistungsnachweis'),
                        ),
                        const SizedBox(width: AppSpacing.sm),
                        FilledButton.icon(
                          onPressed: appState.can('dienstplan.bearbeiten')
                              ? () => context.go(
                                  Uri(
                                    path: '/schedule',
                                    queryParameters: {'client': client.id},
                                  ).toString(),
                                )
                              : null,
                          icon: const Icon(Icons.add, size: AppIconSize.md),
                          label: const Text('Einsatz planen'),
                        ),
                        if (appState.can('datenschutz.verwalten'))
                          PopupMenuButton<String>(
                            icon: const Icon(Icons.more_vert),
                            tooltip: 'Datenschutz',
                            onSelected: personData,
                            itemBuilder: (_) => personDataMenuItems,
                          ),
                      ] else
                        PopupMenuButton<String>(
                          icon: const Icon(Icons.more_vert),
                          onSelected: (value) {
                            if (value == 'edit') {
                              showClientDialog(context, existing: client);
                            } else if (value == 'proof') {
                              downloadClientServiceProof(context, client.id);
                            } else if (value != 'plan') {
                              personData(value);
                            }
                          },
                          itemBuilder: (_) => [
                            PopupMenuItem(
                              value: 'edit',
                              enabled: appState.can('klienten.bearbeiten'),
                              child: const Text('Bearbeiten'),
                            ),
                            const PopupMenuItem(
                              value: 'proof',
                              child: Text('Leistungsnachweis'),
                            ),
                            const PopupMenuItem(
                              value: 'plan',
                              child: Text('Einsatz planen'),
                            ),
                            if (appState.can('datenschutz.verwalten'))
                              ...personDataMenuItems,
                          ],
                        ),
                    ],
                  ),
                );
              },
            ),
          ),
          Expanded(
            child: HistoryTabs(
              entity: 'client',
              entityId: client.id,
              overview: SingleChildScrollView(
                padding: const EdgeInsets.all(AppSpacing.xl),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    LayoutBuilder(
                      builder: (context, constraints) {
                        final wide = constraints.maxWidth > 1000;
                        final info = SectionCard(
                          title: 'Stammdaten',
                          child: Column(
                            children: [
                              InfoRow(
                                label: 'Betreuungsbedarf',
                                value:
                                    client.careDemand?.label ??
                                    const CareDemand().label,
                                icon: Icons.schedule_outlined,
                                trailing: _canEditCareDemand
                                    ? IconButton(
                                        tooltip: 'Betreuungsbedarf bearbeiten',
                                        visualDensity: VisualDensity.compact,
                                        onPressed: () => showCareDemandDialog(
                                          context,
                                          client,
                                        ),
                                        icon: const Icon(
                                          Icons.edit_outlined,
                                          size: AppIconSize.sm,
                                        ),
                                      )
                                    : null,
                              ),
                              InfoRow(
                                label: 'Geburtsdatum',
                                value: dateDe(client.birthDate),
                                icon: Icons.cake_outlined,
                              ),
                              if (client.insuranceNumber.isNotEmpty)
                                InfoRow(
                                  label: 'Versichertennummer',
                                  value: client.insuranceNumber,
                                  icon: Icons.badge_outlined,
                                ),
                              InfoRow(
                                label: 'Anschrift',
                                value: client.address,
                                icon: Icons.location_on_outlined,
                              ),
                              InfoRow(
                                label: 'Telefon',
                                value: client.phone,
                                icon: Icons.phone_outlined,
                              ),
                              InfoRow(
                                label: 'Kostenträger',
                                value: client.payer,
                                icon: Icons.account_balance_outlined,
                              ),
                              InfoRow(
                                label: 'Abrechnung',
                                value: client.billingMode,
                                icon: Icons.receipt_outlined,
                              ),
                              if (!appState.connected)
                                const InfoRow(
                                  label: 'Vertragsbeginn',
                                  value: '01.03.2025',
                                  icon: Icons.event_outlined,
                                ),
                              for (final contact in client.contacts)
                                InfoRow(
                                  label:
                                      '${contact.name} · ${contact.relation}',
                                  value: [contact.phone, contact.email]
                                      .where((text) => text.isNotEmpty)
                                      .join(' · '),
                                  icon: Icons.contact_phone_outlined,
                                ),
                              if (client.careHints.isNotEmpty)
                                InfoRow(
                                  label: 'Besonderheiten des Kunden',
                                  value: client.careHints,
                                  icon: Icons.priority_high_outlined,
                                ),
                              const Divider(height: 24),
                              Text(
                                client.notes.isEmpty
                                    ? 'Keine besonderen Hinweise hinterlegt.'
                                    : client.notes,
                                style: AppText.body,
                              ),
                            ],
                          ),
                        );
                        final budget = SectionCard(
                          title: 'Budget & Leistungen',
                          subtitle:
                              'Jahreskonto ${client.account.year} · Entlastungsbetrag',
                          action: StatusChip(
                            '${client.budgetPercent.toStringAsFixed(0)} %',
                            client.budgetPercent >= 80
                                ? NahbarColors.amber
                                : NahbarColors.teal,
                          ),
                          child: Column(
                            crossAxisAlignment: CrossAxisAlignment.start,
                            children: [
                              InfoRow(
                                label: 'Entlastungsbetrag',
                                value: client.reliefLabel,
                                icon: Icons.volunteer_activism_outlined,
                              ),
                              BudgetAccountView(client),
                              if (mayOpen(appState.access, '/budgets'))
                                Align(
                                  alignment: Alignment.centerLeft,
                                  child: TextButton.icon(
                                    onPressed: () => context.go(
                                      '/budgets?client=${client.id}',
                                    ),
                                    icon: const Icon(
                                      Icons.account_balance_wallet_outlined,
                                    ),
                                    label: const Text('Budgetsteuerung öffnen'),
                                  ),
                                ),
                              if (appState.connected)
                                BudgetAdjustmentsSection(
                                  state: appState,
                                  clientId: client.id,
                                  year: client.account.year,
                                ),
                              const SizedBox(height: 22),
                              const Text(
                                'Geplante Leistungen',
                                style: AppText.label,
                              ),
                              const SizedBox(height: AppSpacing.sm),
                              PlanActualLine(client),
                              if (!appState.connected) ...[
                                _ServiceLine(
                                  name: 'Einzelbetreuung',
                                  detail:
                                      '${hours(client.plannedHours)} geplant · ${hours(client.actualHours)} erbracht',
                                  amount: 7800,
                                ),
                                _ServiceLine(
                                  name: 'Hauswirtschaft',
                                  detail: '4,0 h geplant · 4,0 h erbracht',
                                  amount: 2600,
                                ),
                              ],
                            ],
                          ),
                        );
                        if (!wide)
                          return Column(
                            children: [
                              info,
                              const SizedBox(height: AppSpacing.lg),
                              budget,
                            ],
                          );
                        return Row(
                          crossAxisAlignment: CrossAxisAlignment.start,
                          children: [
                            Expanded(child: info),
                            const SizedBox(width: AppSpacing.lg),
                            Expanded(child: budget),
                          ],
                        );
                      },
                    ),
                    const SizedBox(height: AppSpacing.lg),
                    ClientIntakeCard(client: client),
                    const SizedBox(height: AppSpacing.lg),
                    SectionCard(
                      title: 'Letzte Einsätze',
                      subtitle: 'Aus dem aktuellen Monat',
                      action: TextButton(
                        onPressed: () => context.go(
                          Uri(
                            path: '/termine',
                            queryParameters: {'client': client.id},
                          ).toString(),
                        ),
                        child: const Text('Alle anzeigen'),
                      ),
                      child: Column(
                        children: [
                          for (final v in clientVisits.take(4))
                            _VisitHistory(v),
                          if (clientVisits.isEmpty)
                            const Padding(
                              padding: EdgeInsets.all(18),
                              child: Text(
                                'Noch keine Einsätze erfasst.',
                                style: AppText.small,
                              ),
                            ),
                        ],
                      ),
                    ),
                    if (appState.connected &&
                        appState.can('dienstplan.bearbeiten')) ...[
                      const SizedBox(height: AppSpacing.lg),
                      ClientAbsencesCard(client: client),
                    ],
                    if (appState.can('kundendokumente.lesen')) ...[
                      const SizedBox(height: AppSpacing.lg),
                      ClientDocumentsCard(clientId: client.id, state: appState),
                    ],
                  ],
                ),
              ),
            ),
          ),
        ],
      ),
    );
  }
}

class _ServiceLine extends StatelessWidget {
  const _ServiceLine({
    required this.name,
    required this.detail,
    required this.amount,
  });
  final String name;
  final String detail;
  final int amount;

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.symmetric(vertical: 7),
      child: Row(
        children: [
          Container(
            width: 34,
            height: 34,
            decoration: BoxDecoration(
              color: NahbarColors.tealSoft,
              borderRadius: BorderRadius.circular(9),
            ),
            child: const Icon(
              Icons.volunteer_activism_outlined,
              size: 17,
              color: NahbarColors.teal,
            ),
          ),
          const SizedBox(width: 10),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  name,
                  style: const TextStyle(
                    fontSize: 12.5,
                    fontWeight: FontWeight.w600,
                  ),
                ),
                Text(detail, style: AppText.small),
              ],
            ),
          ),
          Text(
            euro(amount),
            style: const TextStyle(fontSize: 12.5, fontWeight: FontWeight.w700),
          ),
        ],
      ),
    );
  }
}

class _VisitHistory extends StatelessWidget {
  const _VisitHistory(this.visit);
  final Visit visit;

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.symmetric(vertical: AppSpacing.sm),
      child: Row(
        children: [
          SizedBox(
            width: 80,
            child: Text(
              dateDe(visit.start),
              style: const TextStyle(fontSize: 12, fontWeight: FontWeight.w600),
            ),
          ),
          Expanded(
            child: Text(
              '${visit.serviceName} · ${visit.employeeName}',
              style: const TextStyle(fontSize: 12.5),
            ),
          ),
          Flexible(
            child: Wrap(
              alignment: WrapAlignment.end,
              crossAxisAlignment: WrapCrossAlignment.center,
              spacing: 14,
              runSpacing: AppSpacing.xs,
              children: [
                Text(
                  '${timeDe(visit.start)}–${timeDe(visit.end)}',
                  style: AppText.small,
                ),
                StatusChip(
                  visit.status == 'completed'
                      ? 'Abgeschlossen'
                      : visit.status == 'in_progress'
                      ? 'Läuft'
                      : 'Geplant',
                  visit.status == 'completed'
                      ? NahbarColors.green
                      : visit.status == 'in_progress'
                      ? NahbarColors.amber
                      : NahbarColors.blue,
                ),
              ],
            ),
          ),
        ],
      ),
    );
  }
}

/// The month's planned (Soll) and completed (Ist) hours of a client with the
/// difference between them.
class PlanActualLine extends StatelessWidget {
  const PlanActualLine(this.client, {super.key});
  final Client client;

  @override
  Widget build(BuildContext context) => Text(
    '${hours(client.plannedHours)} Soll · ${hours(client.actualHours)} Ist · '
    'Abweichung ${signedHours(client.actualHours - client.plannedHours)}',
    key: const Key('plan-actual'),
  );
}
