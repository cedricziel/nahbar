import 'dart:math' as math;

import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../api_client.dart';
import '../app_state.dart';
import '../budget_overrun.dart';
import '../csv_export.dart';
import '../download.dart';
import '../invoice_due_date.dart';
import '../invoice_dunning_block.dart';
import '../invoice_payments.dart';
import '../filter_bar.dart';
import '../models.dart';
import '../nahbar_table.dart';
import '../theme.dart';
import '../widgets.dart';
import 'invoice_create.dart';
import 'invoice_export.dart';
import 'history.dart';

class InvoicesPage extends StatefulWidget {
  const InvoicesPage({
    super.key,
    this.state,
    this.initialFilter = 'all',
    this.initialClient = '',
    this.initialTeam = '',
    this.initialLocation = '',
  });
  final AppState? state;

  /// Status chip selected on arrival, e.g. `issued` when opened from a dashboard tile.
  final String initialFilter;

  /// Id of the client whose invoices to show, e.g. from the palette; empty
  /// means all.
  final String initialClient;

  /// Team and location carried over from the dashboard; empty means all.
  final String initialTeam;
  final String initialLocation;

  @override
  State<InvoicesPage> createState() => _InvoicesPageState();
}

class _InvoicesPageState extends State<InvoicesPage> {
  late String _filter = widget.initialFilter;
  late String _client = widget.initialClient;
  late String _team = widget.initialTeam;
  late String _location = widget.initialLocation;

  /// Ids of the invoices in the selected team and location; null shows all.
  Set<String>? _scope;
  String? _scopeError;
  bool _scoping = false;
  int _generation = 0;

  /// Ids and statuses the current scope was loaded for; a change (new draft,
  /// cancellation, credit note) reloads it, since the server decides
  /// membership.
  String _scopedSignature = '';

  String get _signature =>
      _state.invoices.map((i) => '${i.id}:${i.status}').join(',');

  AppState get _state => widget.state ?? appState;

  bool get _scopable => _state.connected && !_state.access.isClient;

  @override
  void initState() {
    super.initState();
    // Client logins only ever see their own invoices; a team or location
    // carried in the URL would not apply, so it is dropped.
    if (!_scopable) {
      _team = '';
      _location = '';
    }
    if (_team.isNotEmpty || _location.isNotEmpty) _loadScope();
  }

  Future<void> _loadScope() async {
    final generation = ++_generation;
    _scopedSignature = _signature;
    if (_team.isEmpty && _location.isEmpty) {
      setState(() {
        _scope = null;
        _scoping = false;
        _scopeError = null;
      });
      return;
    }
    setState(() {
      _scoping = true;
      _scopeError = null;
    });
    try {
      final scope = await _state.invoiceIdsFor(
        team: _team,
        location: _location,
      );
      if (!mounted || generation != _generation) return;
      setState(() {
        _scope = scope;
        _scoping = false;
      });
    } catch (failure) {
      if (!mounted || generation != _generation) return;
      setState(() {
        _scope = const {};
        _scopeError = failure is ApiError
            ? failure.message
            : 'Die Rechnungen konnten nicht gefiltert werden.';
        _scoping = false;
      });
    }
  }

  void _setScope({String? team, String? location}) {
    _team = team ?? _team;
    _location = location ?? _location;
    _loadScope();
  }

  /// Distinct non-empty values of [field] over the employees, plus [selected]
  /// so a value carried over from the dashboard stays visible.
  Map<String, String> _options(
    String Function(Employee) field,
    String selected,
  ) {
    final values = {
      for (final e in _state.employees)
        if (field(e).isNotEmpty) field(e),
      if (selected.isNotEmpty) selected,
    }.toList()..sort();
    return {for (final v in values) v: v};
  }

  @override
  Widget build(BuildContext context) => ListenableBuilder(
    listenable: _state,
    builder: (context, _) => _buildList(context),
  );

  Widget _buildList(BuildContext context) {
    final hasScope = _team.isNotEmpty || _location.isNotEmpty;
    final needsScope = hasScope && _signature != _scopedSignature;
    if (needsScope) {
      _scopedSignature = _signature;
      WidgetsBinding.instance.addPostFrameCallback((_) {
        if (mounted) _loadScope();
      });
    }
    final scope = _scope;
    final scoping = _scoping || needsScope;
    final scoped = _state.invoices
        .where(
          (i) =>
              (!hasScope || (!scoping && (scope?.contains(i.id) ?? false))) &&
              (_client.isEmpty || i.clientId == _client),
        )
        .toList();
    final locations = _options((e) => e.location, _location);
    final canExport = _state.connected && _state.can('buchhaltung.exportieren');
    final scopeError = _scopeError;

    return NahbarTable<Invoice>(
      columns: _invoiceColumns,
      rows: scoped,
      title: 'Rechnungsliste',
      initialSort: 'period',
      initialAscending: false,
      minTableWidth: 1040,
      loading: scoping || (_state.loading && scoped.isEmpty),
      error: scopeError == null
          ? null
          : LoadError(title: scopeError, onRetry: _loadScope),
      empty: const EmptyState(
        icon: Icons.receipt_long_outlined,
        title: 'Keine Rechnungen in dieser Auswahl.',
        message: 'Setze einen Filter zurück, um mehr Belege zu sehen.',
      ),
      pageFilters: [
        if (_client.isNotEmpty)
          InputChip(
            label: Text(
              'Kunde: ${_state.clients.where((c) => c.id == _client).firstOrNull?.name ?? _client}',
              overflow: TextOverflow.ellipsis,
            ),
            deleteButtonTooltipMessage: 'Kundenfilter entfernen',
            onDeleted: () => setState(() => _client = ''),
          ),
        if (_scopable) ...[
          FilterSearchSelect(
            key: const Key('team-filter'),
            label: 'Team',
            value: _team,
            options: _options((e) => e.team, _team),
            onChanged: (v) => _setScope(team: v),
          ),
          if (locations.isNotEmpty)
            FilterSearchSelect(
              key: const Key('location-filter'),
              label: 'Standort',
              value: _location,
              options: locations,
              onChanged: (v) => _setScope(location: v),
            ),
        ],
        Wrap(
          spacing: 6,
          runSpacing: AppSpacing.xs,
          children: [
            for (final (value, label) in const [
              ('all', 'Alle'),
              ('draft', 'Entwürfe'),
              ('issued', 'Offen'),
              ('overdue', 'Überfällig'),
              ('paid', 'Bezahlt'),
            ])
              StatusChip.filter(
                label,
                NahbarColors.teal,
                selected: _filter == value,
                onSelected: (_) => setState(() => _filter = value),
              ),
          ],
        ),
      ],
      pageFilter: (invoice) => switch (_filter) {
        'all' => true,
        'overdue' => invoice.daysOverdue > 0,
        _ => invoice.status == _filter,
      },
      summary: (rows) => [
        'Gesamt: ${rows.length} Belege',
        'Summe: ${euro(_invoiceTotal(rows))}',
      ],
      export: canExport ? _invoicesCsv : null,
      exportLabel: 'Listen-CSV',
      exportSave: _state.saveFile,
      onRowTap: _openInvoice,
      headerBuilder: (context, _, export) => Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          PageHeader(
            title: 'Rechnungen',
            subtitle: '${scoped.length} Belege · Abrechnung je Kostenträger',
            actions: [
              OutlinedButton.icon(
                onPressed: canExport
                    ? () => showInvoiceExportDialog(context, _state)
                    : null,
                icon: const Icon(
                  Icons.file_download_outlined,
                  size: AppIconSize.sm,
                ),
                label: const Text('Export'),
              ),
              if (export != null) export,
              FilledButton.icon(
                onPressed: _state.can('rechnungen.erstellen')
                    ? () => showInvoiceCreateDialog(context, state: _state)
                    : null,
                icon: const Icon(Icons.add, size: AppIconSize.md),
                label: const Text('Rechnung erstellen'),
              ),
            ],
          ),
          const SizedBox(height: 18),
          _invoiceStats(scoped),
          const SizedBox(height: AppSpacing.lg),
        ],
      ),
    );
  }

  late final _invoiceColumns = [
    NahbarTableColumn<Invoice>(
      id: 'number',
      label: 'Nummer',
      cell: (_, i) => Text(i.number, style: AppText.label),
      compare: (a, b) => a.number.compareTo(b.number),
    ),
    NahbarTableColumn<Invoice>(
      id: 'client',
      label: 'Kunde',
      flex: 2,
      cell: (_, i) => Text(i.clientName, style: AppText.label),
      compare: (a, b) =>
          a.clientName.toLowerCase().compareTo(b.clientName.toLowerCase()),
      filterValue: (i) => i.clientName,
    ),
    NahbarTableColumn<Invoice>(
      id: 'payer',
      label: 'Kostenträger',
      flex: 2,
      cell: (_, i) => Text(i.payerName),
      compare: (a, b) =>
          a.payerName.toLowerCase().compareTo(b.payerName.toLowerCase()),
      filterValue: (i) => i.payerName,
    ),
    NahbarTableColumn<Invoice>(
      id: 'period',
      label: 'Zeitraum',
      flex: 2,
      cell: (_, i) =>
          Text('${dateShort(i.periodStart)} – ${dateShort(i.periodEnd)}'),
      compare: (a, b) => a.periodStart.compareTo(b.periodStart),
    ),
    NahbarTableColumn<Invoice>(
      id: 'due',
      label: 'Fällig am',
      flex: 2,
      cell: (_, i) => i.dueDate == null
          ? const Text('—', style: AppText.small)
          : Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(dateDe(i.dueDate!)),
                if (i.dueDateMoved)
                  Text(
                    'ursprünglich ${dateDe(i.originalDueDate!)}',
                    style: AppText.small,
                  ),
              ],
            ),
      // Drafts have no due date and stay at the end.
      compare: (a, b) => _dueOrder(a).compareTo(_dueOrder(b)),
    ),
    NahbarTableColumn<Invoice>(
      id: 'amount',
      label: 'Betrag',
      cell: (_, i) => Text(euro(i.totalCents), style: AppText.label),
      compare: (a, b) => a.totalCents.compareTo(b.totalCents),
    ),
    NahbarTableColumn<Invoice>(
      id: 'status',
      label: 'Status',
      flex: 2,
      cell: (_, i) => InvoiceStatusChip.of(i),
      compare: (a, b) => a.statusLabel.compareTo(b.statusLabel),
    ),
    NahbarTableColumn<Invoice>(
      id: 'actions',
      label: '',
      width: 80,
      alignment: Alignment.centerRight,
      cell: (context, invoice) => Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          IconButton(
            tooltip: 'PDF',
            onPressed: () =>
                downloadInvoicePdf(context, invoice.id, state: _state),
            icon: const Icon(
              Icons.picture_as_pdf_outlined,
              size: 17,
              color: NahbarColors.muted,
            ),
            visualDensity: VisualDensity.compact,
          ),
          IconButton(
            tooltip: 'Öffnen',
            onPressed: () => _openInvoice(context, invoice),
            icon: const Icon(
              Icons.chevron_right,
              size: AppIconSize.md,
              color: NahbarColors.muted,
            ),
            visualDensity: VisualDensity.compact,
          ),
        ],
      ),
    ),
  ];
}

/// Sort key of the due date: drafts, which have none, come after every date.
int _dueOrder(Invoice i) => i.status == 'draft' || i.dueDate == null
    ? 1 << 62
    : i.dueDate!.millisecondsSinceEpoch;

void _openInvoice(BuildContext context, Invoice invoice) =>
    context.push('/invoices/${invoice.id}');

int _invoiceTotal(Iterable<Invoice> invoices) =>
    invoices.fold(0, (total, invoice) => total + invoice.totalCents);

Widget _invoiceStats(List<Invoice> scoped) {
  final open = scoped.where((i) => i.status == 'issued');
  final paid = scoped.where((i) => i.status == 'paid');
  final drafts = scoped.where((i) => i.status == 'draft').length;
  final cards = [
    KpiCard(
      label: 'Offen',
      value: euro(_invoiceTotal(open)),
      icon: Icons.pending_outlined,
      color: NahbarColors.amber,
      footnote: '${open.length} Rechnungen',
    ),
    KpiCard(
      label: 'Bezahlt',
      value: euro(_invoiceTotal(paid)),
      icon: Icons.check_circle_outline,
      color: NahbarColors.green,
      footnote: 'Im laufenden Monat',
    ),
    KpiCard(
      label: 'Entwürfe',
      value: '$drafts',
      icon: Icons.edit_note_outlined,
      color: NahbarColors.blue,
      footnote: 'Noch nicht ausgestellt',
    ),
    KpiCard(
      label: 'Ø Rechnung',
      value: euro(scoped.isEmpty ? 0 : _invoiceTotal(scoped) ~/ scoped.length),
      icon: Icons.calculate_outlined,
      color: NahbarColors.violet,
    ),
  ];
  const gap = 14.0;
  return LayoutBuilder(
    builder: (_, constraints) => Wrap(
      spacing: gap,
      runSpacing: gap,
      children: [
        for (final card in cards)
          SizedBox(
            width: math.min(250, (constraints.maxWidth - gap) / 2),
            child: card,
          ),
      ],
    ),
  );
}

Download _invoicesCsv(List<Invoice> invoices) => csvDownload('rechnungsliste', [
  CsvTable(
    [
      'Nummer',
      'Kunde',
      'Kostenträger',
      'Zeitraum von',
      'Zeitraum bis',
      'Fällig am',
      'Betrag (€)',
      'Status',
    ],
    [
      for (final i in invoices)
        [
          i.number,
          i.clientName,
          i.payerName,
          i.periodStart,
          i.periodEnd,
          i.dueDate,
          CsvNumber.cents(i.totalCents),
          i.statusLabel,
        ],
    ],
  ),
]);

/// Downloads the invoice PDF, or with [file] `proof.pdf` its
/// Leistungsnachweis.
Future<bool> downloadInvoicePdf(
  BuildContext context,
  String invoiceId, {
  String file = 'pdf',
  AppState? state,
}) => runApiAction(
  context,
  () => (state ?? appState).download('/invoices/$invoiceId/$file'),
);

class InvoiceDetailPage extends StatefulWidget {
  const InvoiceDetailPage({super.key, required this.invoiceId, this.state});
  final String invoiceId;
  final AppState? state;

  @override
  State<InvoiceDetailPage> createState() => _InvoiceDetailPageState();
}

class _InvoiceDetailPageState extends State<InvoiceDetailPage> {
  AppState get _state => widget.state ?? appState;

  @override
  void initState() {
    super.initState();
    if (_state.connected) {
      WidgetsBinding.instance.addPostFrameCallback((_) {
        if (mounted) _loadDetails();
      });
    }
  }

  Future<void> _cancel(Invoice inv) async {
    final reason = await showDialog<String>(
      context: context,
      builder: (_) => _CancelInvoiceDialog(number: inv.number),
    );
    if (reason == null || !mounted) return;
    await runApiAction(context, () => _state.cancelInvoice(inv.id, reason));
  }

  /// The less frequent actions of the invoice, offered in a menu of their own.
  List<({String value, String label, VoidCallback run})> _moreActions(
    Invoice inv,
  ) => [
    if (canMoveDueDate(inv) && _state.can('zahlungen.erfassen'))
      (
        value: 'due',
        label: 'Zahltermin verschieben',
        run: () => moveDueDate(context, _state, inv),
      ),
    if (canCarryOver(inv) && _state.can('zahlungen.erfassen'))
      (
        value: 'carryover',
        label: 'Rest auf Folgerechnung übertragen',
        run: () => carryOverRest(context, _state, inv),
      ),
    if (inv.dunningBlocked && _state.can('mahnungen.erstellen'))
      (
        value: 'unblock',
        label: 'Mahnsperre aufheben',
        run: () =>
            runApiAction(context, () => _state.clearDunningBlock(inv.id)),
      )
    else if (canBlockDunning(inv) && _state.can('mahnungen.erstellen'))
      (
        value: 'block',
        label: 'Mahnsperre setzen',
        run: () => blockDunning(context, _state, inv),
      ),
  ];

  /// The client's contacts marked as authorized, who may receive the invoice.
  Iterable<ClientContact> _authorizedContacts(Invoice inv) => _state.clients
      .where(
        (c) => inv.clientId.isNotEmpty
            ? c.id == inv.clientId
            : c.name == inv.clientName,
      )
      .expand((c) => c.contacts)
      .where((contact) => contact.authorized);

  Future<void> _loadDetails() =>
      runApiAction(context, () => _state.loadInvoice(widget.invoiceId));

  @override
  Widget build(BuildContext context) => ListenableBuilder(
    listenable: _state,
    builder: (context, _) => _buildDetail(context),
  );

  Widget _buildDetail(BuildContext context) {
    final inv = _state.invoices.firstWhere((i) => i.id == widget.invoiceId);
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
                final idle = !_state.saving(inv.id);
                final canIssue = idle && _state.can('rechnungen.ausstellen');
                final canPay = idle && _state.can('zahlungen.erfassen');
                final canCancel = idle && _state.can('rechnungen.stornieren');
                final more = idle ? _moreActions(inv) : const [];
                return SizedBox(
                  height: 70,
                  child: Row(
                    children: [
                      IconButton(
                        tooltip: 'Zurück',
                        onPressed: () => context.canPop()
                            ? context.pop()
                            : context.go('/invoices'),
                        icon: const Icon(Icons.arrow_back),
                      ),
                      Expanded(
                        child: Column(
                          crossAxisAlignment: CrossAxisAlignment.start,
                          mainAxisAlignment: MainAxisAlignment.center,
                          children: [
                            Text(
                              inv.title,
                              maxLines: 1,
                              overflow: TextOverflow.ellipsis,
                              style: const TextStyle(
                                fontSize: 17,
                                fontWeight: FontWeight.w700,
                              ),
                            ),
                            Text(
                              '${inv.clientName} · ${inv.payerName}',
                              maxLines: 1,
                              overflow: TextOverflow.ellipsis,
                              style: AppText.small,
                            ),
                          ],
                        ),
                      ),
                      if (wide) ...[
                        const SizedBox(width: AppSpacing.md),
                        InvoiceStatusChip.of(inv),
                        const SizedBox(width: AppSpacing.md),
                        OutlinedButton.icon(
                          onPressed: () => downloadInvoicePdf(
                            context,
                            inv.id,
                            state: _state,
                          ),
                          icon: const Icon(
                            Icons.picture_as_pdf_outlined,
                            size: AppIconSize.sm,
                          ),
                          label: const Text('PDF'),
                        ),
                        const SizedBox(width: AppSpacing.sm),
                        OutlinedButton.icon(
                          onPressed: () => downloadInvoicePdf(
                            context,
                            inv.id,
                            file: 'proof.pdf',
                            state: _state,
                          ),
                          icon: const Icon(
                            Icons.draw_outlined,
                            size: AppIconSize.sm,
                          ),
                          label: const Text('Leistungsnachweis'),
                        ),
                        const SizedBox(width: AppSpacing.sm),
                        if (inv.status == 'draft')
                          FilledButton(
                            onPressed: canIssue
                                ? () => issueInvoiceConfirming(
                                    context,
                                    _state,
                                    inv.id,
                                  )
                                : null,
                            child: const Text('Ausstellen'),
                          )
                        else if (inv.status == 'issued')
                          FilledButton(
                            onPressed: canPay
                                ? () => recordPayment(context, _state, inv)
                                : null,
                            child: const Text('Zahlung erfassen'),
                          ),
                        if (inv.canCancel) ...[
                          const SizedBox(width: AppSpacing.sm),
                          OutlinedButton(
                            onPressed: canCancel ? () => _cancel(inv) : null,
                            child: const Text('Stornieren'),
                          ),
                        ],
                        if (more.isNotEmpty)
                          PopupMenuButton<String>(
                            tooltip: 'Weitere Aktionen',
                            icon: const Icon(Icons.more_horiz),
                            onSelected: (value) =>
                                more.firstWhere((a) => a.value == value).run(),
                            itemBuilder: (_) => [
                              for (final a in more)
                                PopupMenuItem(
                                  value: a.value,
                                  child: Text(a.label),
                                ),
                            ],
                          ),
                      ] else
                        PopupMenuButton<String>(
                          icon: const Icon(Icons.more_vert),
                          onSelected: (value) {
                            if (value == 'pdf') {
                              downloadInvoicePdf(
                                context,
                                inv.id,
                                state: _state,
                              );
                            } else if (value == 'proof') {
                              downloadInvoicePdf(
                                context,
                                inv.id,
                                file: 'proof.pdf',
                                state: _state,
                              );
                            } else if (value == 'issue' && canIssue) {
                              issueInvoiceConfirming(context, _state, inv.id);
                            } else if (value == 'cancel' && canCancel) {
                              _cancel(inv);
                            } else if (value == 'pay' && canPay) {
                              recordPayment(context, _state, inv);
                            } else {
                              for (final a in more) {
                                if (a.value == value) a.run();
                              }
                            }
                          },
                          itemBuilder: (_) => [
                            const PopupMenuItem(
                              value: 'pdf',
                              child: Text('PDF'),
                            ),
                            const PopupMenuItem(
                              value: 'proof',
                              child: Text('Leistungsnachweis'),
                            ),
                            if (inv.status == 'draft')
                              const PopupMenuItem(
                                value: 'issue',
                                child: Text('Ausstellen'),
                              ),
                            if (inv.status == 'issued')
                              const PopupMenuItem(
                                value: 'pay',
                                child: Text('Zahlung erfassen'),
                              ),
                            if (inv.canCancel)
                              const PopupMenuItem(
                                value: 'cancel',
                                child: Text('Stornieren'),
                              ),
                            for (final a in more)
                              PopupMenuItem(
                                value: a.value,
                                child: Text(a.label),
                              ),
                          ],
                        ),
                    ],
                  ),
                );
              },
            ),
          ),
          if (_state.saving(inv.id)) const SoftProgress.loading(),
          if (_state.connected && inv.lines.isEmpty && !_state.saving(inv.id))
            TextButton(
              onPressed: _loadDetails,
              child: const Text('Positionen laden'),
            ),
          Expanded(
            child: HistoryTabs(
              entity: 'invoice',
              entityId: inv.id,
              state: _state,
              overview: SingleChildScrollView(
                padding: const EdgeInsets.all(AppSpacing.xl),
                child: Center(
                  child: ConstrainedBox(
                    constraints: const BoxConstraints(maxWidth: 900),
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.stretch,
                      children: [
                        if (inv.dunningBlocked)
                          Padding(
                            padding: const EdgeInsets.only(bottom: 14),
                            child: WarningNotice(
                              '${inv.dunningBlock!.label}'
                              '${inv.dunningBlock!.reason.isEmpty ? '' : ': ${inv.dunningBlock!.reason}'}',
                              icon: Icons.block_outlined,
                            ),
                          ),
                        if (inv.status == 'draft' && inv.unsignedVisitCount > 0)
                          Padding(
                            padding: const EdgeInsets.only(bottom: 14),
                            child: WarningNotice(
                              '${einsaetze(inv.unsignedVisitCount)} ohne Unterschrift – '
                              'vor dem Ausstellen bestätigen.',
                              icon: Icons.draw_outlined,
                            ),
                          ),
                        ResponsiveTable(
                          minWidth: 720,
                          child: Container(
                            padding: const EdgeInsets.all(28),
                            decoration: BoxDecoration(
                              color: Colors.white,
                              borderRadius: AppRadius.xl,
                              border: Border.all(color: NahbarColors.border),
                            ),
                            child: Column(
                              crossAxisAlignment: CrossAxisAlignment.start,
                              children: [
                                Row(
                                  crossAxisAlignment: CrossAxisAlignment.start,
                                  children: [
                                    Expanded(
                                      child: Column(
                                        crossAxisAlignment:
                                            CrossAxisAlignment.start,
                                        children: [
                                          const NahbarMark(
                                            color: NahbarColors.teal,
                                          ),
                                          const SizedBox(height: AppSpacing.md),
                                          Text(
                                            _state.tenant,
                                            style: TextStyle(
                                              fontSize: 14,
                                              fontWeight: FontWeight.w700,
                                            ),
                                          ),
                                          if (!_state.connected)
                                            const Text(
                                              'Aachener Straße 12 · 40223 Düsseldorf',
                                              style: AppText.small,
                                            ),
                                          if (!_state.connected)
                                            const Text(
                                              'Steuernummer 123/456/789 · IK 123456789',
                                              style: AppText.small,
                                            ),
                                        ],
                                      ),
                                    ),
                                    Column(
                                      crossAxisAlignment:
                                          CrossAxisAlignment.end,
                                      children: [
                                        Text(
                                          inv.title,
                                          style: const TextStyle(
                                            fontSize: 18,
                                            fontWeight: FontWeight.w700,
                                          ),
                                        ),
                                        Text(
                                          'Datum: ${dateDe(inv.issuedAt ?? DateTime.now())}',
                                          style: AppText.small,
                                        ),
                                        Text(
                                          'Leistungszeitraum: ${dateDe(inv.periodStart)} – ${dateDe(inv.periodEnd)}',
                                          style: AppText.small,
                                        ),
                                        if (inv.dueDate != null)
                                          Text(
                                            'Fällig am ${inv.dueLabel}',
                                            key: const Key('invoice-due'),
                                            style: AppText.small,
                                          ),
                                        if (inv.contractBasis.isNotEmpty)
                                          Column(
                                            key: const Key(
                                              'invoice-contract-basis',
                                            ),
                                            crossAxisAlignment:
                                                CrossAxisAlignment.end,
                                            children: [
                                              const Text(
                                                'Vertragsgrundlage',
                                                style: AppText.small,
                                              ),
                                              Text(
                                                inv.contractBasis.join(', '),
                                                textAlign: TextAlign.end,
                                                style: AppText.small.copyWith(
                                                  fontWeight: FontWeight.w700,
                                                ),
                                              ),
                                            ],
                                          ),
                                      ],
                                    ),
                                  ],
                                ),
                                const SizedBox(height: 28),
                                Container(
                                  padding: const EdgeInsets.all(14),
                                  decoration: BoxDecoration(
                                    color: NahbarColors.paper,
                                    borderRadius: AppRadius.md,
                                  ),
                                  child: Column(
                                    crossAxisAlignment:
                                        CrossAxisAlignment.start,
                                    children: [
                                      const Text(
                                        'Rechnungsempfänger',
                                        style: AppText.label,
                                      ),
                                      const SizedBox(height: AppSpacing.xs),
                                      Text(
                                        inv.payerName,
                                        style: const TextStyle(
                                          fontSize: 13,
                                          fontWeight: FontWeight.w700,
                                        ),
                                      ),
                                      Text(
                                        '${inv.clientName} · Abtretungserklärung liegt vor',
                                        style: AppText.small,
                                      ),
                                      for (final contact in _authorizedContacts(
                                        inv,
                                      ))
                                        Text(
                                          'Empfangsberechtigt: ${contact.name}'
                                          '${contact.relation.isEmpty ? '' : ' (${contact.relation})'}',
                                          key: Key('recipient-${contact.name}'),
                                          style: AppText.small,
                                        ),
                                    ],
                                  ),
                                ),
                                const SizedBox(height: 22),
                                Container(
                                  padding: const EdgeInsets.symmetric(
                                    horizontal: AppSpacing.md,
                                    vertical: AppSpacing.sm,
                                  ),
                                  decoration: BoxDecoration(
                                    color: NahbarColors.tealDark,
                                    borderRadius: AppRadius.sm,
                                  ),
                                  child: const Row(
                                    children: [
                                      Expanded(
                                        flex: 4,
                                        child: Text(
                                          'LEISTUNG',
                                          style: TextStyle(
                                            color: Colors.white70,
                                            fontSize: 10,
                                            fontWeight: FontWeight.w700,
                                          ),
                                        ),
                                      ),
                                      SizedBox(
                                        width: 80,
                                        child: Text(
                                          'MENGE',
                                          style: TextStyle(
                                            color: Colors.white70,
                                            fontSize: 10,
                                            fontWeight: FontWeight.w700,
                                          ),
                                        ),
                                      ),
                                      SizedBox(
                                        width: 100,
                                        child: Text(
                                          'EINZELPREIS',
                                          style: TextStyle(
                                            color: Colors.white70,
                                            fontSize: 10,
                                            fontWeight: FontWeight.w700,
                                          ),
                                        ),
                                      ),
                                      SizedBox(
                                        width: 90,
                                        child: Text(
                                          'BETRAG',
                                          textAlign: TextAlign.right,
                                          style: TextStyle(
                                            color: Colors.white70,
                                            fontSize: 10,
                                            fontWeight: FontWeight.w700,
                                          ),
                                        ),
                                      ),
                                    ],
                                  ),
                                ),
                                for (final l in inv.lines)
                                  Container(
                                    padding: const EdgeInsets.symmetric(
                                      horizontal: AppSpacing.md,
                                      vertical: 11,
                                    ),
                                    decoration: const BoxDecoration(
                                      border: Border(
                                        bottom: BorderSide(
                                          color: NahbarColors.border,
                                        ),
                                      ),
                                    ),
                                    child: Row(
                                      children: [
                                        Expanded(
                                          flex: 4,
                                          child: Text(
                                            l.description,
                                            style: const TextStyle(
                                              fontSize: 12.5,
                                            ),
                                          ),
                                        ),
                                        SizedBox(
                                          width: 80,
                                          child: Text(
                                            l.carryover ? '' : l.quantityLabel,
                                            style: const TextStyle(
                                              fontSize: 12,
                                            ),
                                          ),
                                        ),
                                        SizedBox(
                                          width: 100,
                                          child: Text(
                                            l.carryover
                                                ? ''
                                                : '${(l.unitPriceCents / 100).toStringAsFixed(2)} €',
                                            style: const TextStyle(
                                              fontSize: 12,
                                            ),
                                          ),
                                        ),
                                        SizedBox(
                                          width: 90,
                                          child: Text(
                                            euro(l.amountCents),
                                            textAlign: TextAlign.right,
                                            style: const TextStyle(
                                              fontSize: 12.5,
                                              fontWeight: FontWeight.w600,
                                            ),
                                          ),
                                        ),
                                      ],
                                    ),
                                  ),
                                const SizedBox(height: 18),
                                Row(
                                  children: [
                                    const Spacer(),
                                    SizedBox(
                                      width: 260,
                                      child: Column(
                                        children: [
                                          Row(
                                            children: [
                                              const Text(
                                                'Nettobetrag',
                                                style: AppText.small,
                                              ),
                                              const Spacer(),
                                              Text(
                                                euro(inv.totalCents),
                                                style: const TextStyle(
                                                  fontSize: 12.5,
                                                  fontWeight: FontWeight.w600,
                                                ),
                                              ),
                                            ],
                                          ),
                                          const SizedBox(height: 6),
                                          Row(
                                            children: [
                                              const Text(
                                                'Umsatzsteuer',
                                                style: AppText.small,
                                              ),
                                              const Spacer(),
                                              Text(
                                                '0,00 €',
                                                style: const TextStyle(
                                                  fontSize: 12.5,
                                                  fontWeight: FontWeight.w600,
                                                ),
                                              ),
                                            ],
                                          ),
                                          const Divider(height: 18),
                                          Row(
                                            children: [
                                              const Text(
                                                'Gesamtbetrag',
                                                style: TextStyle(
                                                  fontSize: 14,
                                                  fontWeight: FontWeight.w700,
                                                ),
                                              ),
                                              const Spacer(),
                                              Text(
                                                euro(inv.totalCents),
                                                style: const TextStyle(
                                                  fontSize: 17,
                                                  fontWeight: FontWeight.w800,
                                                  color: NahbarColors.teal,
                                                ),
                                              ),
                                            ],
                                          ),
                                        ],
                                      ),
                                    ),
                                  ],
                                ),
                                const SizedBox(height: 20),
                                Text(
                                  'Die Leistungen sind nach § 4 Nr. 16g UStG von der Umsatzsteuer befreit.'
                                  '${(inv.originalDueDate ?? inv.dueDate) == null ? '' : ' Zahlungsziel: ${dateDe((inv.originalDueDate ?? inv.dueDate)!)}.'}',
                                  style: TextStyle(
                                    fontSize: 10.5,
                                    color: NahbarColors.muted,
                                    height: 1.45,
                                  ),
                                ),
                              ],
                            ),
                          ),
                        ),
                        const SizedBox(height: AppSpacing.lg),
                        SectionCard(
                          title: 'Status',
                          child: Row(
                            children: [
                              _TimelineStep(
                                label: 'Entwurf',
                                done: true,
                                active: inv.status == 'draft',
                              ),
                              _TimelineStep(
                                label: 'Ausgestellt',
                                done: inv.status != 'draft',
                                active: inv.status == 'issued',
                              ),
                              _TimelineStep(
                                label: inv.carried ? 'Übertragen' : 'Bezahlt',
                                done: inv.status == 'paid',
                                active: inv.status == 'paid',
                              ),
                            ],
                          ),
                        ),
                        if (inv.status != 'draft' && inv.totalCents > 0) ...[
                          const SizedBox(height: AppSpacing.lg),
                          InvoicePaymentsCard(
                            state: _state,
                            invoice: inv,
                            canEdit: _state.can('zahlungen.erfassen'),
                          ),
                        ],
                      ],
                    ),
                  ),
                ),
              ),
            ),
          ),
        ],
      ),
    );
  }
}

class _CancelInvoiceDialog extends StatefulWidget {
  const _CancelInvoiceDialog({required this.number});
  final String number;

  @override
  State<_CancelInvoiceDialog> createState() => _CancelInvoiceDialogState();
}

class _CancelInvoiceDialogState extends State<_CancelInvoiceDialog> {
  final _reason = TextEditingController();

  @override
  void dispose() {
    _reason.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) => AlertDialog(
    title: Text('Rechnung ${widget.number} stornieren'),
    content: Column(
      mainAxisSize: MainAxisSize.min,
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        const Text(
          'Die Rechnung bleibt erhalten; es entsteht eine Stornorechnung '
          'mit negativem Betrag. Die Einsätze werden wieder abrechenbar.',
          style: AppText.small,
        ),
        const SizedBox(height: AppSpacing.md),
        TextField(
          controller: _reason,
          decoration: const InputDecoration(labelText: 'Grund'),
        ),
      ],
    ),
    actions: [
      TextButton(
        onPressed: () => Navigator.pop(context),
        child: const Text('Abbrechen'),
      ),
      FilledButton(
        onPressed: () => Navigator.pop(context, _reason.text.trim()),
        child: const Text('Stornieren'),
      ),
    ],
  );
}

class _TimelineStep extends StatelessWidget {
  const _TimelineStep({
    required this.label,
    required this.done,
    required this.active,
  });
  final String label;
  final bool done;
  final bool active;

  @override
  Widget build(BuildContext context) {
    final color = done ? NahbarColors.teal : NahbarColors.border;
    return Expanded(
      child: Row(
        children: [
          Container(
            width: 24,
            height: 24,
            decoration: BoxDecoration(
              color: done ? color : Colors.white,
              shape: BoxShape.circle,
              border: Border.all(color: color, width: 2),
            ),
            child: done
                ? const Icon(Icons.check, size: 14, color: Colors.white)
                : null,
          ),
          const SizedBox(width: AppSpacing.sm),
          Flexible(
            child: Text(
              label,
              maxLines: 1,
              overflow: TextOverflow.ellipsis,
              style: TextStyle(
                fontSize: 12,
                fontWeight: active ? FontWeight.w700 : FontWeight.w500,
                color: done ? NahbarColors.ink : NahbarColors.muted,
              ),
            ),
          ),
          const SizedBox(width: 14),
          Expanded(
            child: Container(
              height: 2,
              color: done
                  ? NahbarColors.teal.withValues(alpha: 0.25)
                  : NahbarColors.border,
            ),
          ),
        ],
      ),
    );
  }
}
