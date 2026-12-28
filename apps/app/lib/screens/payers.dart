import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';

import '../app_state.dart';
import '../buttons.dart';
import '../csv_export.dart';
import '../download.dart';
import '../import_model.dart';
import '../models.dart';
import '../nahbar_table.dart';
import '../theme.dart';
import '../widgets.dart';
import 'import_wizard.dart';
import 'payer_detail.dart';

/// "Kassen & Kostenträger": every payer with the number of its clients.
class PayersPage extends StatefulWidget {
  const PayersPage({super.key});

  static const path = '/payers';

  @override
  State<PayersPage> createState() => _PayersPageState();
}

/// A payer with the number of clients it pays for.
typedef _PayerRow = ({Payer payer, int clients});

class _PayersPageState extends State<PayersPage> {
  String _query = '';

  @override
  Widget build(BuildContext context) =>
      ListenableBuilder(listenable: appState, builder: _buildTable);

  Widget _buildTable(BuildContext context, Widget? child) {
    final clients = <String?, int>{};
    for (final client in appState.clients) {
      clients.update(client.payerId, (n) => n + 1, ifAbsent: () => 1);
    }
    final rows = [
      for (final payer in appState.payers)
        (payer: payer, clients: clients[payer.id] ?? 0),
    ];
    final error = appState.refreshError;
    return NahbarTable<_PayerRow>(
      columns: _columns,
      rows: rows,
      title: 'Kostenträger',
      loading: appState.loading && rows.isEmpty,
      error: rows.isEmpty && error != null
          ? LoadError(
              title: 'Kostenträger konnten nicht geladen werden.',
              error: error,
              onRetry: () => runApiAction(context, appState.refresh),
            )
          : null,
      empty: const EmptyState(
        icon: Icons.account_balance_outlined,
        title: 'Keine Kostenträger gefunden.',
        message: 'Ändere die Suche oder setze einen Filter zurück.',
      ),
      pageFilters: [
        SizedBox(
          width: 240,
          child: TextField(
            onChanged: (value) =>
                setState(() => _query = value.trim().toLowerCase()),
            decoration: const InputDecoration(
              hintText: 'Name, IK-Nummer oder Ort suchen …',
              prefixIcon: Icon(Icons.search),
            ),
          ),
        ),
      ],
      pageFilter: (row) => [
        row.payer.name,
        row.payer.ik,
        row.payer.city,
      ].any((text) => text.toLowerCase().contains(_query)),
      export: _payersCsv,
      summary: (rows) => ['${rows.length} Kostenträger', _clientSum(rows)],
      onRowTap: (context, row) => context.push(payerPath(row.payer.id)),
      headerBuilder: (context, rows, export) => Padding(
        padding: const EdgeInsets.only(bottom: AppSpacing.lg),
        child: PageHeader(
          title: 'Kassen & Kostenträger',
          subtitle: 'Wer welches Budget zahlt und wer dort zuständig ist',
          actions: [
            if (appState.connected && appState.can('kataloge.bearbeiten'))
              AppButton.secondary(
                label: 'Importieren',
                onPressed: () => showImportWizard(context, ImportKind.payers),
                icon: Icons.upload_file_outlined,
              ),
            ?export,
            AppButton.primary(
              label: 'Neuer Kostenträger',
              onPressed: appState.can('kataloge.bearbeiten')
                  ? () => context.push(PayerDetailPage.newPath)
                  : null,
              icon: Icons.add,
            ),
          ],
        ),
      ),
    );
  }
}

String _clientSum(List<_PayerRow> rows) =>
    '${rows.fold<int>(0, (sum, row) => sum + row.clients)} Kunden';

int _compareText(String a, String b) =>
    a.toLowerCase().compareTo(b.toLowerCase());

final _columns = [
  NahbarTableColumn<_PayerRow>(
    id: 'name',
    label: 'Name',
    flex: 4,
    emphasis: true,
    summary: (rows) => '${rows.length} Kostenträger',
    cell: (context, row) => Row(
      children: [
        Flexible(child: EllipsisText(row.payer.name)),
        if (!row.payer.active) ...[
          const SizedBox(width: AppSpacing.sm),
          StatusChip('Inaktiv', context.colors.muted),
        ],
      ],
    ),
    compare: (a, b) => _compareText(a.payer.name, b.payer.name),
  ),
  NahbarTableColumn<_PayerRow>(
    id: 'type',
    label: 'Art',
    flex: 3,
    cell: (context, row) => EllipsisText(row.payer.typeLabel),
    compare: (a, b) => a.payer.typeLabel.compareTo(b.payer.typeLabel),
    filterValue: (row) => row.payer.typeLabel,
  ),
  NahbarTableColumn<_PayerRow>(
    id: 'ik',
    label: 'IK-Nummer',
    flex: 2,
    cell: (context, row) =>
        EllipsisText(row.payer.ik.isEmpty ? '–' : row.payer.ik),
    compare: (a, b) => a.payer.ik.compareTo(b.payer.ik),
  ),
  NahbarTableColumn<_PayerRow>(
    id: 'city',
    label: 'Ort',
    flex: 2,
    cell: (context, row) =>
        EllipsisText(row.payer.city.isEmpty ? '–' : row.payer.city),
    compare: (a, b) => _compareText(a.payer.city, b.payer.city),
  ),
  NahbarTableColumn<_PayerRow>(
    id: 'clients',
    label: 'Kunden',
    flex: 1,
    numeric: true,
    summary: _clientSum,
    cell: (context, row) => EllipsisText('${row.clients}'),
    compare: (a, b) => a.clients.compareTo(b.clients),
  ),
];

Download _payersCsv(List<_PayerRow> rows) => csvDownload('kostentraeger', [
  CsvTable(
    const [
      'Name',
      'Art',
      'IK-Nummer',
      'Straße',
      'PLZ',
      'Ort',
      'Telefon',
      'E-Mail',
      'Aktiv',
      'Kunden',
    ],
    [
      for (final (:payer, :clients) in rows)
        [
          payer.name,
          payer.typeLabel,
          payer.ik,
          payer.street,
          payer.zip,
          payer.city,
          payer.phone,
          payer.email,
          payer.active ? 'Ja' : 'Nein',
          clients,
        ],
    ],
  ),
]);
