import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../app_state.dart';
import '../models.dart';
import '../theme.dart';
import '../widgets.dart';

class InvoicesPage extends StatefulWidget {
  const InvoicesPage({super.key});

  @override
  State<InvoicesPage> createState() => _InvoicesPageState();
}

class _InvoicesPageState extends State<InvoicesPage> {
  String _filter = 'all';

  @override
  Widget build(BuildContext context) {
    final invoices = appState.invoices
        .where((i) => _filter == 'all' || i.status == _filter)
        .toList();
    final paid = appState.invoices
        .where((i) => i.status == 'paid')
        .fold<int>(0, (s, i) => s + i.totalCents);
    final drafts = appState.invoices.where((i) => i.status == 'draft').length;

    return SingleChildScrollView(
      padding: const EdgeInsets.all(24),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          PageHeader(
            title: 'Rechnungen',
            subtitle:
                '${appState.invoices.length} Belege · Abrechnung je Kostenträger',
            actions: [
              OutlinedButton.icon(
                onPressed: () {},
                icon: const Icon(Icons.file_download_outlined, size: 16),
                label: const Text('Export'),
              ),
              FilledButton.icon(
                onPressed: appState.connected
                    ? null
                    : () => _showCreateDialog(context),
                icon: const Icon(Icons.add, size: 18),
                label: const Text('Rechnung erstellen'),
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
                  label: 'Offen',
                  value: euro(appState.openInvoiceCents),
                  icon: Icons.pending_outlined,
                  color: NahbarColors.amber,
                  footnote: '${appState.openInvoices} Rechnungen',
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
                    appState.invoices.isEmpty
                        ? 0
                        : appState.invoices.fold<int>(
                                0,
                                (s, i) => s + i.totalCents,
                              ) ~/
                              appState.invoices.length,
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
                    color: const Color(0xFFFBFAF7),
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
                for (final inv in invoices) _InvoiceRow(invoice: inv),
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

  void _showCreateDialog(BuildContext context) {
    var client = appState.clients.first;
    showDialog(
      context: context,
      builder: (dialogContext) => StatefulBuilder(
        builder: (context, setDialogState) => AlertDialog(
          title: const Text('Rechnung erstellen'),
          content: ConstrainedBox(
            constraints: const BoxConstraints(maxWidth: 520),
            child: Column(
              mainAxisSize: MainAxisSize.min,
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                DropdownButtonFormField<Client>(
                  value: client,
                  decoration: const InputDecoration(labelText: 'Kunde'),
                  items: [
                    for (final c in appState.clients.where(
                      (c) => c.status == 'active',
                    ))
                      DropdownMenuItem(value: c, child: Text(c.name)),
                  ],
                  onChanged: (v) => setDialogState(() => client = v ?? client),
                ),
                const SizedBox(height: 12),
                Row(
                  children: [
                    Expanded(
                      child: TextFormField(
                        initialValue:
                            '01.${DateTime.now().month.toString().padLeft(2, '0')}.${DateTime.now().year}',
                        decoration: const InputDecoration(labelText: 'Von'),
                      ),
                    ),
                    const SizedBox(width: 10),
                    Expanded(
                      child: TextFormField(
                        initialValue:
                            '30.${DateTime.now().month.toString().padLeft(2, '0')}.${DateTime.now().year}',
                        decoration: const InputDecoration(labelText: 'Bis'),
                      ),
                    ),
                  ],
                ),
                const SizedBox(height: 16),
                Container(
                  padding: const EdgeInsets.all(12),
                  decoration: BoxDecoration(
                    color: const Color(0xFFFBFAF7),
                    borderRadius: BorderRadius.circular(10),
                  ),
                  child: Column(
                    children: [
                      _PreviewLine('Einzelbetreuung', '13,0 h', 3500),
                      _PreviewLine('Hauswirtschaft', '4,0 h', 3000),
                      const Divider(height: 18),
                      Row(
                        children: [
                          const Text(
                            'Gesamt',
                            style: TextStyle(
                              fontSize: 13,
                              fontWeight: FontWeight.w700,
                            ),
                          ),
                          const Spacer(),
                          Text(
                            euro(5750),
                            style: const TextStyle(
                              fontSize: 14,
                              fontWeight: FontWeight.w700,
                            ),
                          ),
                        ],
                      ),
                    ],
                  ),
                ),
                const SizedBox(height: 10),
                const Text(
                  'Aus 17 abgeschlossenen Einsätzen · noch nicht abgerechnet',
                  style: TextStyle(fontSize: 11, color: NahbarColors.muted),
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
                final now = DateTime.now();
                appState.invoices.add(
                  Invoice(
                    id: 'inv${appState.invoices.length + 1}',
                    number: '—',
                    clientName: client.name,
                    payerName: client.payer,
                    periodStart: DateTime(now.year, now.month - 1, 1),
                    periodEnd: DateTime(now.year, now.month, 0),
                    status: 'draft',
                    lines: [
                      InvoiceLine('Einzelbetreuung', 780, 3500),
                      InvoiceLine('Hauswirtschaft', 240, 3000),
                    ],
                  ),
                );
                Navigator.pop(dialogContext);
                setState(() {});
              },
              child: const Text('Entwurf anlegen'),
            ),
          ],
        ),
      ),
    );
  }
}

class _PreviewLine extends StatelessWidget {
  const _PreviewLine(this.name, this.qty, this.price);
  final String name;
  final String qty;
  final int price;

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.symmetric(vertical: 3),
      child: Row(
        children: [
          Expanded(child: Text(name, style: const TextStyle(fontSize: 12))),
          Text(
            qty,
            style: const TextStyle(fontSize: 11, color: NahbarColors.muted),
          ),
          const SizedBox(width: 20),
          Text(
            '${(price / 100).toStringAsFixed(2)} €/h',
            style: const TextStyle(fontSize: 11, color: NahbarColors.muted),
          ),
        ],
      ),
    );
  }
}

class _InvoiceRow extends StatelessWidget {
  const _InvoiceRow({required this.invoice});
  final Invoice invoice;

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
            Cell(InvoiceStatusChip(invoice.status)),
            SizedBox(
              width: 80,
              child: Row(
                mainAxisAlignment: MainAxisAlignment.end,
                children: [
                  IconButton(
                    tooltip: 'PDF',
                    onPressed: () => downloadInvoicePdf(context, invoice.id),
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

Future<bool> downloadInvoicePdf(BuildContext context, String invoiceId) =>
    runApiAction(context, () => appState.download('/invoices/$invoiceId/pdf'));

class InvoiceDetailPage extends StatefulWidget {
  const InvoiceDetailPage({super.key, required this.invoiceId});
  final String invoiceId;

  @override
  State<InvoiceDetailPage> createState() => _InvoiceDetailPageState();
}

class _InvoiceDetailPageState extends State<InvoiceDetailPage> {
  @override
  void initState() {
    super.initState();
    if (appState.connected) {
      WidgetsBinding.instance.addPostFrameCallback((_) {
        if (mounted) _loadDetails();
      });
    }
  }

  Future<void> _loadDetails() =>
      runApiAction(context, () => appState.loadInvoice(widget.invoiceId));

  @override
  Widget build(BuildContext context) => ListenableBuilder(
    listenable: appState,
    builder: (context, _) => _buildDetail(context),
  );

  Widget _buildDetail(BuildContext context) {
    final inv = appState.invoices.firstWhere((i) => i.id == widget.invoiceId);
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
                final canSave =
                    appState.canManageOffice && !appState.saving(inv.id);
                return SizedBox(
                  height: 70,
                  child: Row(
                    children: [
                      IconButton(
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
                              'Rechnung ${inv.number}',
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
                        InvoiceStatusChip(inv.status),
                        const SizedBox(width: 12),
                        OutlinedButton.icon(
                          onPressed: () => downloadInvoicePdf(context, inv.id),
                          icon: const Icon(
                            Icons.picture_as_pdf_outlined,
                            size: 16,
                          ),
                          label: const Text('PDF'),
                        ),
                        const SizedBox(width: 8),
                        if (inv.status == 'draft')
                          FilledButton(
                            onPressed: canSave
                                ? () => runApiAction(
                                    context,
                                    () => appState.issueInvoice(inv.id),
                                  )
                                : null,
                            child: const Text('Ausstellen'),
                          )
                        else if (inv.status == 'issued')
                          FilledButton(
                            onPressed: canSave
                                ? () => runApiAction(
                                    context,
                                    () => appState.payInvoice(inv.id),
                                  )
                                : null,
                            child: const Text('Zahlung erfassen'),
                          ),
                      ] else
                        PopupMenuButton<String>(
                          icon: const Icon(Icons.more_vert),
                          onSelected: (value) {
                            if (value == 'pdf') {
                              downloadInvoicePdf(context, inv.id);
                            } else if (value == 'issue' && canSave) {
                              runApiAction(
                                context,
                                () => appState.issueInvoice(inv.id),
                              );
                            } else if (value == 'pay' && canSave) {
                              runApiAction(
                                context,
                                () => appState.payInvoice(inv.id),
                              );
                            }
                          },
                          itemBuilder: (_) => [
                            const PopupMenuItem(
                              value: 'pdf',
                              child: Text('PDF'),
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
                          ],
                        ),
                    ],
                  ),
                );
              },
            ),
          ),
          if (appState.saving(inv.id)) const LinearProgressIndicator(),
          if (appState.connected &&
              inv.lines.isEmpty &&
              !appState.saving(inv.id))
            TextButton(
              onPressed: _loadDetails,
              child: const Text('Positionen laden'),
            ),
          Expanded(
            child: SingleChildScrollView(
              padding: const EdgeInsets.all(24),
              child: Center(
                child: ConstrainedBox(
                  constraints: const BoxConstraints(maxWidth: 900),
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.stretch,
                    children: [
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
                                          appState.tenant,
                                          style: TextStyle(
                                            fontSize: 14,
                                            fontWeight: FontWeight.w700,
                                          ),
                                        ),
                                        if (!appState.connected)
                                          const Text(
                                            'Aachener Straße 12 · 40223 Düsseldorf',
                                            style: AppText.small,
                                          ),
                                        if (!appState.connected)
                                          const Text(
                                            'Steuernummer 123/456/789 · IK 123456789',
                                            style: AppText.small,
                                          ),
                                      ],
                                    ),
                                  ),
                                  Column(
                                    crossAxisAlignment: CrossAxisAlignment.end,
                                    children: [
                                      Text(
                                        'Rechnung ${inv.number}',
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
                                  color: const Color(0xFFFBFAF7),
                                  borderRadius: BorderRadius.circular(10),
                                ),
                                child: Column(
                                  crossAxisAlignment: CrossAxisAlignment.start,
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
                                          style: const TextStyle(fontSize: 12),
                                        ),
                                      ),
                                      SizedBox(
                                        width: 100,
                                        child: Text(
                                          '${(l.unitPriceCents / 100).toStringAsFixed(2)} €',
                                          style: const TextStyle(fontSize: 12),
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
                    ],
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
          Text(
            label,
            style: TextStyle(
              fontSize: 12,
              fontWeight: active ? FontWeight.w700 : FontWeight.w500,
              color: done ? NahbarColors.ink : NahbarColors.muted,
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
                    Text(inv.number, style: const TextStyle(fontSize: 12.5, fontWeight: FontWeight.w700)),
                    const Spacer(),
                    InvoiceStatusChip(inv.status),
                  ],
                ),
                const SizedBox(height: 6),
                Text(inv.clientName, style: const TextStyle(fontSize: 13, fontWeight: FontWeight.w600)),
                Text(inv.payerName, style: AppText.small),
                const SizedBox(height: 8),
                Row(
                  children: [
                    Text('${dateShort(inv.periodStart)} – ${dateShort(inv.periodEnd)}', style: AppText.small),
                    const Spacer(),
                    Text(euro(inv.totalCents), style: const TextStyle(fontSize: 13, fontWeight: FontWeight.w700)),
                  ],
                ),
              ],
            ),
          ),
      ],
    );
  }
}
