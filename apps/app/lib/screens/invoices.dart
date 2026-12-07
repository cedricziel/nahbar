import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../api_client.dart';
import '../app_state.dart';
import '../budget_overrun.dart';
import '../invoice_payments.dart';
import '../filter_bar.dart';
import '../models.dart';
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
    _loadScope();
  }

  Future<void> _loadScope() async {
    final generation = ++_generation;
    _scopedSignature = _signature;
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

  Widget _scopeFilters() {
    final locations = _options((e) => e.location, _location);
    return Wrap(
      spacing: 12,
      runSpacing: 12,
      crossAxisAlignment: WrapCrossAlignment.center,
      children: [
        FilterSearchSelect(
          key: const Key('team-filter'),
          label: 'Team',
          value: _team,
          options: _options((e) => e.team, _team),
          onChanged: (v) => _setScope(team: v),
        ),
        if (locations.isNotEmpty || _location.isNotEmpty)
          FilterSearchSelect(
            key: const Key('location-filter'),
            label: 'Standort',
            value: _location,
            options: locations,
            onChanged: (v) => _setScope(location: v),
          ),
      ],
    );
  }

  @override
  Widget build(BuildContext context) => ListenableBuilder(
    listenable: _state,
    builder: (context, _) => _buildList(context),
  );

  Widget _buildList(BuildContext context) {
    if ((_team.isNotEmpty || _location.isNotEmpty) &&
        _signature != _scopedSignature) {
      _scopedSignature = _signature;
      WidgetsBinding.instance.addPostFrameCallback((_) {
        if (mounted) _loadScope();
      });
    }
    final scope = _scope;
    final filtered = _team.isNotEmpty || _location.isNotEmpty;
    final List<Invoice> inScope = _scoping && filtered
        ? const []
        : scope == null
        ? _state.invoices
        : _state.invoices.where((i) => scope.contains(i.id)).toList();
    final scoped = _client.isEmpty
        ? inScope
        : inScope.where((i) => i.clientId == _client).toList();
    final invoices = scoped
        .where(
          (i) =>
              _filter == 'all' ||
              (_filter == 'overdue' ? i.daysOverdue > 0 : i.status == _filter),
        )
        .toList();
    final open = scoped.where((i) => i.status == 'issued');
    final paid = scoped
        .where((i) => i.status == 'paid')
        .fold<int>(0, (s, i) => s + i.totalCents);
    final drafts = scoped.where((i) => i.status == 'draft').length;

    return SingleChildScrollView(
      padding: const EdgeInsets.all(24),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          PageHeader(
            title: 'Rechnungen',
            subtitle: '${scoped.length} Belege · Abrechnung je Kostenträger',
            actions: [
              OutlinedButton.icon(
                onPressed:
                    _state.connected && _state.can('buchhaltung.exportieren')
                    ? () => showInvoiceExportDialog(context, _state)
                    : null,
                icon: const Icon(Icons.file_download_outlined, size: 16),
                label: const Text('Export'),
              ),
              FilledButton.icon(
                onPressed: _state.can('rechnungen.erstellen')
                    ? () => showInvoiceCreateDialog(context, state: _state)
                    : null,
                icon: const Icon(Icons.add, size: 18),
                label: const Text('Rechnung erstellen'),
              ),
            ],
          ),
          if (_client.isNotEmpty) ...[
            const SizedBox(height: 14),
            Align(
              alignment: Alignment.centerLeft,
              child: InputChip(
                label: Text(
                  'Kunde: ${_state.clients.where((c) => c.id == _client).firstOrNull?.name ?? _client}',
                ),
                deleteButtonTooltipMessage: 'Kundenfilter entfernen',
                onDeleted: () => setState(() => _client = ''),
              ),
            ),
          ],
          if (_scopable) ...[const SizedBox(height: 14), _scopeFilters()],
          if (_scoping) ...[
            const SizedBox(height: 10),
            const LinearProgressIndicator(minHeight: 2),
          ],
          if (_scopeError case final message?) ...[
            const SizedBox(height: 10),
            Text(message, style: const TextStyle(color: NahbarColors.rose)),
          ],
          const SizedBox(height: 18),
          Wrap(
            spacing: 14,
            runSpacing: 14,
            children: [
              SizedBox(
                width: 250,
                child: KpiCard(
                  label: 'Offen',
                  value: euro(open.fold<int>(0, (s, i) => s + i.totalCents)),
                  icon: Icons.pending_outlined,
                  color: NahbarColors.amber,
                  footnote: '${open.length} Rechnungen',
                ),
              ),
              SizedBox(
                width: 250,
                child: KpiCard(
                  label: 'Bezahlt',
                  value: euro(paid),
                  icon: Icons.check_circle_outline,
                  color: NahbarColors.green,
                  footnote: 'Im laufenden Monat',
                ),
              ),
              SizedBox(
                width: 250,
                child: KpiCard(
                  label: 'Entwürfe',
                  value: '$drafts',
                  icon: Icons.edit_note_outlined,
                  color: NahbarColors.blue,
                  footnote: 'Noch nicht ausgestellt',
                ),
              ),
              SizedBox(
                width: 250,
                child: KpiCard(
                  label: 'Ø Rechnung',
                  value: euro(
                    scoped.isEmpty
                        ? 0
                        : scoped.fold<int>(0, (s, i) => s + i.totalCents) ~/
                              scoped.length,
                  ),
                  icon: Icons.calculate_outlined,
                  color: NahbarColors.violet,
                ),
              ),
            ],
          ),
          const SizedBox(height: 16),
          SectionCard(
            title: 'Rechnungsliste',
            table: true,
            tableMinWidth: 1040,
            mobileChild: _MobileInvoiceList(invoices: invoices),
            subtitle: 'Nach Status filtern',
            action: Row(
              children: [
                for (final f in [
                  ('all', 'Alle'),
                  ('draft', 'Entwürfe'),
                  ('issued', 'Offen'),
                  ('overdue', 'Überfällig'),
                  ('paid', 'Bezahlt'),
                ])
                  Padding(
                    padding: const EdgeInsets.only(left: 6),
                    child: ChoiceChip(
                      label: Text(f.$2),
                      selected: _filter == f.$1,
                      onSelected: (_) => setState(() => _filter = f.$1),
                      labelStyle: TextStyle(
                        fontSize: 11,
                        fontWeight: FontWeight.w600,
                        color: _filter == f.$1
                            ? Colors.white
                            : NahbarColors.ink,
                      ),
                      selectedColor: NahbarColors.teal,
                      backgroundColor: Colors.white,
                      side: const BorderSide(color: NahbarColors.border),
                      shape: RoundedRectangleBorder(
                        borderRadius: BorderRadius.circular(9),
                      ),
                    ),
                  ),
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
                    color: NahbarColors.paper,
                    borderRadius: BorderRadius.circular(10),
                  ),
                  child: const Row(
                    children: [
                      Cell(Text('NUMMER', style: AppText.label)),
                      Cell(Text('KUNDE', style: AppText.label), flex: 2),
                      Cell(Text('KOSTENTRÄGER', style: AppText.label), flex: 2),
                      Cell(Text('ZEITRAUM', style: AppText.label), flex: 2),
                      Cell(Text('BETRAG', style: AppText.label)),
                      Cell(Text('STATUS', style: AppText.label)),
                      SizedBox(width: 80),
                    ],
                  ),
                ),
                for (final inv in invoices)
                  _InvoiceRow(invoice: inv, state: _state),
                if (invoices.isEmpty)
                  const Padding(
                    padding: EdgeInsets.all(30),
                    child: Text(
                      'Keine Rechnungen in dieser Auswahl.',
                      style: AppText.small,
                    ),
                  ),
              ],
            ),
          ),
        ],
      ),
    );
  }
}

class _InvoiceRow extends StatelessWidget {
  const _InvoiceRow({required this.invoice, required this.state});
  final Invoice invoice;
  final AppState state;

  @override
  Widget build(BuildContext context) {
    return InkWell(
      onTap: () => context.push('/invoices/${invoice.id}'),
      child: Container(
        padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 11),
        decoration: const BoxDecoration(
          border: Border(bottom: BorderSide(color: NahbarColors.border)),
        ),
        child: Row(
          children: [
            Cell(
              Text(
                invoice.number,
                style: const TextStyle(
                  fontSize: 12,
                  fontWeight: FontWeight.w700,
                ),
              ),
            ),
            Expanded(
              flex: 2,
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(
                    invoice.clientName,
                    style: const TextStyle(
                      fontSize: 12.5,
                      fontWeight: FontWeight.w600,
                    ),
                  ),
                  Text(
                    'fällig 14 Tage nach Ausstellung',
                    style: const TextStyle(
                      fontSize: 10.5,
                      color: NahbarColors.muted,
                    ),
                  ),
                ],
              ),
            ),
            Expanded(
              flex: 2,
              child: Text(
                invoice.payerName,
                maxLines: 1,
                overflow: TextOverflow.ellipsis,
                style: const TextStyle(fontSize: 12),
              ),
            ),
            Expanded(
              flex: 2,
              child: Text(
                '${dateShort(invoice.periodStart)} – ${dateShort(invoice.periodEnd)}',
                style: const TextStyle(fontSize: 12),
              ),
            ),
            Cell(
              Text(
                euro(invoice.totalCents),
                style: const TextStyle(
                  fontSize: 12.5,
                  fontWeight: FontWeight.w700,
                ),
              ),
            ),
            Cell(InvoiceStatusChip.of(invoice)),
            SizedBox(
              width: 80,
              child: Row(
                mainAxisAlignment: MainAxisAlignment.end,
                children: [
                  IconButton(
                    tooltip: 'PDF',
                    onPressed: () =>
                        downloadInvoicePdf(context, invoice.id, state: state),
                    icon: const Icon(
                      Icons.picture_as_pdf_outlined,
                      size: 17,
                      color: NahbarColors.muted,
                    ),
                    visualDensity: VisualDensity.compact,
                  ),
                  IconButton(
                    tooltip: 'Öffnen',
                    onPressed: () => Navigator.of(context).push(
                      MaterialPageRoute(
                        builder: (_) =>
                            InvoiceDetailPage(invoiceId: invoice.id),
                      ),
                    ),
                    icon: const Icon(
                      Icons.chevron_right,
                      size: 18,
                      color: NahbarColors.muted,
                    ),
                    visualDensity: VisualDensity.compact,
                  ),
                ],
              ),
            ),
          ],
        ),
      ),
    );
  }
}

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
            padding: const EdgeInsets.symmetric(horizontal: 12),
            color: Colors.white,
            child: LayoutBuilder(
              builder: (context, constraints) {
                final wide = constraints.maxWidth >= 760;
                final idle = !_state.saving(inv.id);
                final canIssue = idle && _state.can('rechnungen.ausstellen');
                final canPay = idle && _state.can('zahlungen.erfassen');
                final canCancel = idle && _state.can('rechnungen.stornieren');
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
                        const SizedBox(width: 12),
                        InvoiceStatusChip.of(inv),
                        const SizedBox(width: 12),
                        OutlinedButton.icon(
                          onPressed: () => downloadInvoicePdf(
                            context,
                            inv.id,
                            state: _state,
                          ),
                          icon: const Icon(
                            Icons.picture_as_pdf_outlined,
                            size: 16,
                          ),
                          label: const Text('PDF'),
                        ),
                        const SizedBox(width: 8),
                        OutlinedButton.icon(
                          onPressed: () => downloadInvoicePdf(
                            context,
                            inv.id,
                            file: 'proof.pdf',
                            state: _state,
                          ),
                          icon: const Icon(Icons.draw_outlined, size: 16),
                          label: const Text('Leistungsnachweis'),
                        ),
                        const SizedBox(width: 8),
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
                          const SizedBox(width: 8),
                          OutlinedButton(
                            onPressed: canCancel ? () => _cancel(inv) : null,
                            child: const Text('Stornieren'),
                          ),
                        ],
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
                          ],
                        ),
                    ],
                  ),
                );
              },
            ),
          ),
          if (_state.saving(inv.id)) const LinearProgressIndicator(),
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
                padding: const EdgeInsets.all(24),
                child: Center(
                  child: ConstrainedBox(
                    constraints: const BoxConstraints(maxWidth: 900),
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.stretch,
                      children: [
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
                              borderRadius: BorderRadius.circular(18),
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
                                          const SizedBox(height: 12),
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
                                      ],
                                    ),
                                  ],
                                ),
                                const SizedBox(height: 28),
                                Container(
                                  padding: const EdgeInsets.all(14),
                                  decoration: BoxDecoration(
                                    color: NahbarColors.paper,
                                    borderRadius: BorderRadius.circular(10),
                                  ),
                                  child: Column(
                                    crossAxisAlignment:
                                        CrossAxisAlignment.start,
                                    children: [
                                      const Text(
                                        'Rechnungsempfänger',
                                        style: AppText.label,
                                      ),
                                      const SizedBox(height: 4),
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
                                    ],
                                  ),
                                ),
                                const SizedBox(height: 22),
                                Container(
                                  padding: const EdgeInsets.symmetric(
                                    horizontal: 12,
                                    vertical: 8,
                                  ),
                                  decoration: BoxDecoration(
                                    color: NahbarColors.tealDark,
                                    borderRadius: BorderRadius.circular(8),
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
                                      horizontal: 12,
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
                                            '${l.quantity.toStringAsFixed(1).replaceAll('.', ',')} h',
                                            style: const TextStyle(
                                              fontSize: 12,
                                            ),
                                          ),
                                        ),
                                        SizedBox(
                                          width: 100,
                                          child: Text(
                                            '${(l.unitPriceCents / 100).toStringAsFixed(2)} €',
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
                                const Text(
                                  'Die Leistungen sind nach § 4 Nr. 16g UStG von der Umsatzsteuer befreit. Zahlungsziel: 14 Tage nach Rechnungsdatum.',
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
                        const SizedBox(height: 16),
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
                                label: 'Bezahlt',
                                done: inv.status == 'paid',
                                active: inv.status == 'paid',
                              ),
                            ],
                          ),
                        ),
                        if (inv.status != 'draft' && inv.totalCents > 0) ...[
                          const SizedBox(height: 16),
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
        const SizedBox(height: 12),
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
          const SizedBox(width: 8),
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

class _MobileInvoiceList extends StatelessWidget {
  const _MobileInvoiceList({required this.invoices});
  final List<Invoice> invoices;

  @override
  Widget build(BuildContext context) {
    return Column(
      children: [
        for (final inv in invoices)
          MobileCard(
            onTap: () => context.push('/invoices/${inv.id}'),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                Row(
                  children: [
                    Expanded(
                      child: Text(
                        inv.number,
                        overflow: TextOverflow.ellipsis,
                        style: const TextStyle(
                          fontSize: 12.5,
                          fontWeight: FontWeight.w700,
                        ),
                      ),
                    ),
                    const SizedBox(width: 8),
                    InvoiceStatusChip.of(inv),
                  ],
                ),
                const SizedBox(height: 6),
                Text(
                  inv.clientName,
                  style: const TextStyle(
                    fontSize: 13,
                    fontWeight: FontWeight.w600,
                  ),
                ),
                Text(inv.payerName, style: AppText.small),
                const SizedBox(height: 8),
                // Wraps the amount below the period on very narrow screens.
                Wrap(
                  alignment: WrapAlignment.spaceBetween,
                  spacing: 8,
                  children: [
                    Text(
                      '${dateShort(inv.periodStart)} – ${dateShort(inv.periodEnd)}',
                      style: AppText.small,
                    ),
                    Text(
                      euro(inv.totalCents),
                      style: const TextStyle(
                        fontSize: 13,
                        fontWeight: FontWeight.w700,
                      ),
                    ),
                  ],
                ),
              ],
            ),
          ),
      ],
    );
  }
}
