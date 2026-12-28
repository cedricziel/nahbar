import 'package:material_ui/material_ui.dart';
import 'package:go_router/go_router.dart';

import '../api_mapping.dart';
import '../app_state.dart';
import '../buttons.dart';
import '../csv_export.dart';
import '../download.dart';
import '../filter_bar.dart';
import '../import_model.dart';
import '../models.dart';
import '../nahbar_table.dart';
import '../text_match.dart';
import 'client_dialog.dart';
import 'client_photo_dialog.dart';
import 'client_record.dart';
import 'personal_data.dart';
import '../theme.dart';
import '../widgets.dart';
import 'import_wizard.dart';

export 'client_overview.dart' show PlanActualLine;

class ClientsPage extends StatefulWidget {
  const ClientsPage({super.key});

  @override
  State<ClientsPage> createState() => _ClientsPageState();
}

class _ClientsPageState extends State<ClientsPage> {
  String _query = '';
  String _relief = '';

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
      FilterSearchField(
        hint: 'Name, Ort oder Kd.-Nr.',
        onChanged: (value) =>
            setState(() => _query = value.trim().toLowerCase()),
      ),
      FilterDropdown(
        label: 'Entlastungsbetrag',
        value: _relief,
        options: {
          for (final entry in reliefUseLabels.entries)
            entry.key: entry.value[0].toUpperCase() + entry.value.substring(1),
        },
        onChanged: (value) => setState(() => _relief = value),
      ),
    ],
    pageFilter: (client) =>
        (_relief.isEmpty || client.reliefKey == _relief) &&
        (client.name.toLowerCase().contains(_query) ||
            client.city.toLowerCase().contains(_query) ||
            client.clientNumber.toLowerCase().contains(_query)),
    export: _clientsCsv,
    summary: _clientSummary,
    onRowTap: (context, client) => context.push('/clients/${client.id}'),
    headerBuilder: (context, rows, export) => Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        PageHeader(
          title: 'Kunden',
          subtitle:
              '${rows.length} von ${appState.clients.length} Kunden · Stammdaten',
          actions: [
            if (appState.connected && appState.can('klienten.bearbeiten')) ...[
              AppButton.secondary(
                onPressed: () => showArchiveDialog(context, PersonKind.client),
                icon: Icons.inventory_2_outlined,
                label: 'Archiv',
              ),
              AppButton.secondary(
                onPressed: () => showImportWizard(context, ImportKind.clients),
                icon: Icons.upload_file_outlined,
                label: 'Import',
              ),
            ],
            if (export != null) export,
            AppButton.primary(
              onPressed: appState.can('klienten.bearbeiten')
                  ? () => showClientDialog(context)
                  : null,
              icon: Icons.add,
              label: 'Neuer Kunde',
            ),
          ],
        ),
        const SizedBox(height: 18),
        _clientStats(context),
        const SizedBox(height: AppSpacing.lg),
      ],
    ),
  );
}

Widget _clientStats(BuildContext context) {
  final clients = appState.clients;
  final average = clients.isEmpty
      ? 0.0
      : clients.fold<int>(0, (sum, c) => sum + c.careLevel) / clients.length;
  final active = clients.where((client) => client.status == 'active').length;
  final paused = clients.where((client) => client.status == 'paused').length;
  final stats = [
    ('Aktiv', '$active', Icons.people_outline, context.colors.teal),
    ('Pausiert', '$paused', Icons.pause, context.colors.amber),
    (
      'Budget-Warnungen',
      '${appState.budgetWarnings.length}',
      Icons.warning_amber,
      context.colors.rose,
    ),
    (
      'Ø Pflegegrad',
      average.toStringAsFixed(1),
      Icons.favorite_border,
      context.colors.violet,
    ),
  ];
  return KpiGrid(
    cards: [
      for (final (label, value, icon, color) in stats)
        KpiCard(label: label, value: value, icon: icon, color: color),
    ],
  );
}

List<String> _clientSummary(List<Client> clients) => [
  'Gesamt: ${clients.length} Kunden',
];

NahbarTableColumn<Client> _textColumn(
  String id,
  String label,
  String Function(Client) value, {
  int flex = 1,
  String? shortLabel,
  bool Function(String value, String query) match = containsText,
}) => NahbarTableColumn(
  id: id,
  label: label,
  shortLabel: shortLabel,
  flex: flex,
  cell: (context, client) =>
      EllipsisText(value(client).isEmpty ? '–' : value(client)),
  compare: (a, b) => value(a).toLowerCase().compareTo(value(b).toLowerCase()),
  filterMatch: (client, query) => match(value(client), query),
);

final _clientColumns = [
  NahbarTableColumn<Client>(
    id: 'name',
    label: 'Kunde',
    flex: 6,
    emphasis: true,
    summary: (clients) => kunden(clients.length),
    cell: (context, client) => _clientName(context, client),
    compare: (a, b) => a.name.toLowerCase().compareTo(b.name.toLowerCase()),
    filterValue: (client) => client.name,
  ),
  _textColumn('identifier', 'Kennung', (client) => client.identifier, flex: 3),
  NahbarTableColumn<Client>(
    id: 'care',
    label: 'Pflegegrad',
    shortLabel: 'PG',
    flex: 2,
    cell: (context, client) => CareLevelChip(client.careLevel),
    compare: (a, b) => a.careLevel.compareTo(b.careLevel),
    filterValue: (client) => '${client.careLevel}',
    filterOptions: {for (var i = 0; i <= 5; i++) '$i': 'Pflegegrad $i'},
  ),
  _textColumn(
    'phone',
    'Telefon',
    (client) => client.phone,
    flex: 4,
    match: containsPhone,
  ),
  _textColumn(
    'insuranceNumber',
    'Versichertennummer',
    (client) => client.insuranceNumber,
    flex: 4,
    shortLabel: 'Vers.-Nr.',
  ),
  NahbarTableColumn<Client>(
    id: 'payer',
    label: 'Kostenträger',
    flex: 4,
    cell: (context, client) => Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        EllipsisText(client.payer),
        EllipsisText(client.billingMode, style: context.smallText),
      ],
    ),
    compare: (a, b) => a.payer.toLowerCase().compareTo(b.payer.toLowerCase()),
    filterValue: (client) => client.payer,
  ),
  NahbarTableColumn<Client>(
    id: 'status',
    label: 'Status',
    flex: 3,
    cell: (context, client) =>
        StatusChip(client.statusLabel, switch (client.status) {
          'active' => context.colors.green,
          'paused' => context.colors.amber,
          _ => context.colors.muted,
        }),
    compare: (a, b) => a.statusLabel.compareTo(b.statusLabel),
    filterValue: (client) => client.status,
    filterOptions: const {
      'active': 'Aktiv',
      'paused': 'Pausiert',
      'ended': 'Beendet',
    },
  ),
  NahbarTableColumn<Client>.actions(
    id: 'details',
    width: 32,
    cell: (context, _) => Icon(
      Icons.chevron_right,
      size: AppIconSize.md,
      color: context.colors.muted,
      semanticLabel: 'Kunde öffnen',
    ),
  ),
];

/// The customer number, kept on one line.
String _numberLabel(Client client) => 'Kd.-Nr.\u00a0${client.clientNumber}';

Widget _clientName(BuildContext context, Client client) => Row(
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
          EllipsisText(client.name),
          EllipsisText(
            [
              if (client.clientNumber.isNotEmpty) _numberLabel(client),
              client.city,
              'geb. ${dateDe(client.birthDate)}',
              '${client.age} Jahre',
            ].join(' · '),
            style: context.smallText,
          ),
        ],
      ),
    ),
  ],
);

Download _clientsCsv(List<Client> clients) => csvDownload('kunden', [
  CsvTable(
    [
      'Name',
      'Kundennummer',
      'Kennung',
      'Ort',
      'Geburtsdatum',
      'Alter',
      'Pflegegrad',
      'Telefon',
      'Versichertennummer',
      'Kostenträger',
      'Abrechnung',
      'Status',
    ],
    [
      for (final c in clients)
        [
          c.name,
          c.clientNumber,
          c.identifier,
          c.city,
          c.birthDate,
          c.age,
          c.careLevel,
          c.phone,
          c.insuranceNumber,
          c.payer,
          c.billingMode,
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
        content: SearchSelect<DateTime>(
          label: 'Monat',
          value: selected,
          options: {for (final m in months) m: monthDe(m)},
          onChanged: (m) => setState(() => selected = m ?? selected),
        ),
        actions: [
          AppButton.tertiary(
            onPressed: () => Navigator.pop(dialogContext),
            label: 'Abbrechen',
          ),
          AppButton.primary(
            onPressed: () => Navigator.pop(dialogContext, selected),
            label: 'Herunterladen',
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
    this.tab,
    this.pickPhoto = pickPhotoFile,
  });
  final String clientId;

  /// The open tab of the record, from the route's `tab` query.
  final String? tab;

  /// How the photo dialog asks for a file; tests replace it.
  final PhotoPicker pickPhoto;

  @override
  Widget build(BuildContext context) {
    final client = appState.clients.where((c) => c.id == clientId).firstOrNull;
    // Gone after an erasure; the erasure action returns to the list.
    if (client == null) {
      return Scaffold(backgroundColor: context.colors.sand);
    }
    void personData(String action) => runPersonDataAction(
      context,
      action,
      kind: PersonKind.client,
      id: client.id,
      backToList: () => context.go('/clients'),
    );
    void plan() => context.go(
      Uri(path: '/schedule', queryParameters: {'client': client.id}).toString(),
    );
    final careLevel = client.careLevel > 0
        ? 'Pflegegrad ${client.careLevel}'
        : 'kein Pflegegrad';
    final active = client.status == 'active';
    return Scaffold(
      backgroundColor: context.colors.sand,
      body: Column(
        children: [
          PageHeader.record(
            back: () =>
                context.canPop() ? context.pop() : context.go('/clients'),
            recordAvatar: (size) =>
                ClientPhotoAvatar(client: client, pick: pickPhoto, size: size),
            title: client.name,
            titleNote: 'geb. ${dateDe(client.birthDate)} (${client.age} J.)',
            meta: [
              [
                client.address,
                if (client.phone.isNotEmpty)
                  // Kept on one line.
                  'Tel. ${client.phone}'.replaceAll(' ', '\u00a0'),
              ].join(' · '),
              [
                if (client.clientNumber.isNotEmpty) _numberLabel(client),
                careLevel,
                if (client.payer.isNotEmpty) client.payer,
              ].join(' · '),
            ],
            compactMeta: [
              '${client.age} Jahre · $careLevel',
              if (client.clientNumber.isNotEmpty) _numberLabel(client),
            ],
            chips: [
              if (client.lacksCareLevelSince)
                StatusChip('Pflegegrad seit fehlt', context.colors.amber),
              StatusChip(
                '$clientArea: ${client.statusLabel}',
                active ? context.colors.green : context.colors.amber,
                soft: context.colors.surface,
              ),
            ],
            actions: [
              AppButton.secondary(
                onPressed: appState.can('klienten.bearbeiten')
                    ? () => showClientDialog(context, existing: client)
                    : null,
                icon: Icons.edit_outlined,
                label: 'Bearbeiten',
                size: ButtonSize.small,
              ),
              AppButton.secondary(
                onPressed: () => downloadClientServiceProof(context, client.id),
                icon: Icons.draw_outlined,
                label: 'Leistungsnachweis',
                size: ButtonSize.small,
              ),
              AppButton.primary(
                onPressed: appState.can('dienstplan.bearbeiten') ? plan : null,
                icon: Icons.add,
                label: 'Einsatz planen',
                size: ButtonSize.small,
              ),
              if (appState.can('datenschutz.verwalten'))
                PopupMenuButton<String>(
                  icon: const Icon(Icons.more_vert),
                  tooltip: 'Datenschutz',
                  onSelected: personData,
                  itemBuilder: (_) => personDataMenuItems,
                ),
            ],
            compactActions: [
              PopupMenuButton<String>(
                icon: const Icon(Icons.more_vert),
                onSelected: (value) {
                  if (value == 'edit') {
                    showClientDialog(context, existing: client);
                  } else if (value == 'proof') {
                    downloadClientServiceProof(context, client.id);
                  } else if (value == 'plan') {
                    plan();
                  } else {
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
                  PopupMenuItem(
                    value: 'plan',
                    enabled: appState.can('dienstplan.bearbeiten'),
                    child: const Text('Einsatz planen'),
                  ),
                  if (appState.can('datenschutz.verwalten'))
                    ...personDataMenuItems,
                ],
              ),
            ],
          ),
          Expanded(
            child: ClientRecord(
              client: client,
              tab: tab,
              canEditCareDemand: _canEditCareDemand,
            ),
          ),
        ],
      ),
    );
  }
}
