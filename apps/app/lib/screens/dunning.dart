import 'package:flutter/material.dart';

import '../app_state.dart';
import '../models.dart';
import '../theme.dart';
import '../widgets.dart';

class DunningPage extends StatelessWidget {
  const DunningPage({super.key});

  @override
  Widget build(BuildContext context) {
    final overdue =
        appState.invoices
            .where((i) => i.status == 'issued' && i.daysOverdue > 0)
            .toList()
          ..sort((a, b) => b.daysOverdue.compareTo(a.daysOverdue));
    final total = overdue.fold<int>(0, (s, i) => s + i.totalCents);
    final fees = overdue.fold<int>(0, (s, i) => s + i.dunningFeeCents);
    final level1 = overdue.where((i) => i.dunningLevel == 1).length;
    final level2 = overdue.where((i) => i.dunningLevel == 2).length;
    final level3 = overdue.where((i) => i.dunningLevel == 3).length;

    return SingleChildScrollView(
      padding: const EdgeInsets.all(24),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          PageHeader(
            title: 'Mahnwesen',
            subtitle:
                '${overdue.length} überfällige Rechnungen · Zahlungserinnerung und Mahnstufen',
            actions: [
              OutlinedButton.icon(
                onPressed: () {},
                icon: const Icon(Icons.file_download_outlined, size: 16),
                label: const Text('Mahnliste'),
              ),
              FilledButton.icon(
                onPressed: appState.connected
                    ? null
                    : () {
                        for (final inv in overdue) {
                          if (inv.dunningLevel == 0) {
                            inv.dunningLevel = inv.suggestedDunningLevel;
                            inv.lastReminderAt = DateTime.now();
                          }
                        }
                        appState.refresh();
                        ScaffoldMessenger.of(context).showSnackBar(
                          const SnackBar(
                            content: Text(
                              'Mahnlauf gestartet: Mahnstufen aktualisiert.',
                            ),
                          ),
                        );
                      },
                icon: const Icon(Icons.play_arrow, size: 18),
                label: const Text('Mahnlauf starten'),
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
                  label: 'Überfällig',
                  value: euro(total),
                  icon: Icons.gavel_outlined,
                  color: NahbarColors.rose,
                  footnote: '${overdue.length} Rechnungen',
                ),
              ),
              SizedBox(
                width: 250,
                child: KpiCard(
                  label: 'Mahngebühren',
                  value: euro(fees),
                  icon: Icons.receipt_outlined,
                  color: NahbarColors.amber,
                  footnote: '5 / 10 / 15 € je Stufe',
                ),
              ),
              SizedBox(
                width: 250,
                child: KpiCard(
                  label: 'Stufe 1 + 2',
                  value: '${level1 + level2}',
                  icon: Icons.mark_email_unread_outlined,
                  color: NahbarColors.blue,
                  footnote: 'Erinnerung und 1. Mahnung',
                ),
              ),
              SizedBox(
                width: 250,
                child: KpiCard(
                  label: 'Stufe 3',
                  value: '$level3',
                  icon: Icons.report_gmailerrorred_outlined,
                  color: NahbarColors.violet,
                  footnote: 'Letzte Mahnung vor Übergabe',
                ),
              ),
            ],
          ),
          const SizedBox(height: 14),
          Container(
            padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 12),
            decoration: BoxDecoration(
              color: NahbarColors.roseSoft,
              borderRadius: BorderRadius.circular(12),
              border: Border.all(
                color: NahbarColors.rose.withValues(alpha: 0.2),
              ),
            ),
            child: const Row(
              children: [
                Icon(Icons.info_outline, size: 18, color: NahbarColors.rose),
                SizedBox(width: 10),
                Expanded(
                  child: Text(
                    'Zahlungsziel 14 Tage. Stufe 1 nach 15 Tagen (5 €), Stufe 2 nach 30 Tagen (10 €), Stufe 3 nach 45 Tagen (15 €). Mahnungen werden im Audit-Trail protokolliert.',
                    style: TextStyle(
                      fontSize: 12,
                      color: Color(0xFF7A1230),
                      height: 1.4,
                    ),
                  ),
                ),
              ],
            ),
          ),
          const SizedBox(height: 16),
          SectionCard(
            title: 'Überfällige Rechnungen',
            table: true,
            tableMinWidth: 1040,
            mobileChild: _MobileDunningList(invoices: overdue),
            subtitle: 'Nach Tagen überfällig sortiert',
            action: Row(
              children: [
                const StatusChip('Erinnerung', NahbarColors.amber),
                const SizedBox(width: 6),
                const StatusChip('1. Mahnung', NahbarColors.rose),
                const SizedBox(width: 6),
                const StatusChip('2. Mahnung', NahbarColors.violet),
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
                      Cell(Text('RECHNUNG', style: AppText.label)),
                      Cell(Text('KUNDE', style: AppText.label), flex: 2),
                      Cell(Text('KOSTENTRÄGER', style: AppText.label), flex: 2),
                      Cell(Text('FÄLLIG', style: AppText.label)),
                      Cell(Text('TAGE', style: AppText.label)),
                      Cell(Text('BETRAG', style: AppText.label)),
                      Cell(Text('MAHNSTUFE', style: AppText.label)),
                      SizedBox(width: 100),
                    ],
                  ),
                ),
                for (final inv in overdue) _DunningRow(invoice: inv),
                if (overdue.isEmpty)
                  const Padding(
                    padding: EdgeInsets.all(30),
                    child: Text(
                      'Keine überfälligen Rechnungen.',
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
              final timeline = SectionCard(
                title: 'Mahnverlauf',
                subtitle: 'Letzte Aktionen',
                child: Column(
                  children: [
                    _DunningEvent(
                      date: 'vor 2 Tagen',
                      title: 'Mahnlauf gestartet',
                      detail: '3 Rechnungen auf Stufe 1 gesetzt',
                      color: NahbarColors.blue,
                    ),
                    _DunningEvent(
                      date: 'vor 6 Tagen',
                      title: '1. Mahnung versendet',
                      detail: 'Elisabeth Hoffmann · 138,15 €',
                      color: NahbarColors.rose,
                    ),
                    _DunningEvent(
                      date: 'vor 12 Tagen',
                      title: 'Zahlung eingegangen',
                      detail: 'Maria Schulte · 575,00 €',
                      color: NahbarColors.green,
                    ),
                  ],
                ),
              );
              final rules = SectionCard(
                title: 'Einstellungen',
                subtitle: 'Mahnwesen je Mandant',
                child: Column(
                  children: [
                    const InfoRow(
                      label: 'Zahlungsziel',
                      value: '14 Tage nach Rechnungsdatum',
                      icon: Icons.schedule_outlined,
                    ),
                    const InfoRow(
                      label: 'Stufe 1',
                      value: '15 Tage · 5,00 €',
                      icon: Icons.mark_email_read_outlined,
                    ),
                    const InfoRow(
                      label: 'Stufe 2',
                      value: '30 Tage · 10,00 €',
                      icon: Icons.mark_email_unread_outlined,
                    ),
                    const InfoRow(
                      label: 'Stufe 3',
                      value: '45 Tage · 15,00 €',
                      icon: Icons.report_gmailerrorred_outlined,
                    ),
                    const Divider(height: 24),
                    const Text(
                      'Mahnungen werden als PDF erzeugt und können per E-Mail an den Kostenträger oder Kunden versendet werden.',
                      style: AppText.small,
                    ),
                  ],
                ),
              );
              if (!wide)
                return Column(
                  children: [timeline, const SizedBox(height: 16), rules],
                );
              return Row(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Expanded(child: timeline),
                  const SizedBox(width: 16),
                  Expanded(child: rules),
                ],
              );
            },
          ),
        ],
      ),
    );
  }
}

class _DunningRow extends StatelessWidget {
  const _DunningRow({required this.invoice});
  final Invoice invoice;

  @override
  Widget build(BuildContext context) {
    final color = invoice.dunningLevel >= 3
        ? NahbarColors.violet
        : invoice.dunningLevel >= 2
        ? NahbarColors.rose
        : NahbarColors.amber;
    final label = switch (invoice.dunningLevel) {
      1 => 'Erinnerung',
      2 => '1. Mahnung',
      3 => '2. Mahnung',
      _ => 'Überfällig',
    };
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 10),
      decoration: const BoxDecoration(
        border: Border(bottom: BorderSide(color: NahbarColors.border)),
      ),
      child: Row(
        children: [
          Cell(
            Text(
              invoice.number,
              style: const TextStyle(fontSize: 12, fontWeight: FontWeight.w700),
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
                  'Rechnung ${dateDe(invoice.issuedAt ?? DateTime.now())}',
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
          Cell(
            Text(
              dateDe(invoice.dueDate ?? DateTime.now()),
              style: const TextStyle(fontSize: 12),
            ),
          ),
          Cell(
            Text(
              '${invoice.daysOverdue}',
              style: TextStyle(
                fontSize: 13,
                fontWeight: FontWeight.w800,
                color: color,
              ),
            ),
          ),
          Cell(
            Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  euro(invoice.totalCents),
                  style: const TextStyle(
                    fontSize: 12.5,
                    fontWeight: FontWeight.w700,
                  ),
                ),
                if (invoice.dunningFeeCents > 0)
                  Text(
                    '+ ${euro(invoice.dunningFeeCents)} Gebühr',
                    style: const TextStyle(
                      fontSize: 9.5,
                      color: NahbarColors.muted,
                    ),
                  ),
              ],
            ),
          ),
          Cell(StatusChip(label, color)),
          SizedBox(
            width: 100,
            child: TextButton(
              onPressed: appState.connected
                  ? null
                  : () => _DunningRow._showReminder(context, invoice),
              child: const Text('Mahnung', style: TextStyle(fontSize: 11)),
            ),
          ),
        ],
      ),
    );
  }

  static void _showReminder(BuildContext context, Invoice invoice) {
    var level = invoice.dunningLevel == 0
        ? invoice.suggestedDunningLevel
        : invoice.dunningLevel;
    showDialog(
      context: context,
      builder: (dialogContext) => StatefulBuilder(
        builder: (context, setDialogState) => AlertDialog(
          title: Text('Mahnung zu ${invoice.number}'),
          content: ConstrainedBox(
            constraints: const BoxConstraints(maxWidth: 440),
            child: Column(
              mainAxisSize: MainAxisSize.min,
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  '${invoice.clientName} · ${invoice.payerName}',
                  style: const TextStyle(
                    fontSize: 12.5,
                    fontWeight: FontWeight.w600,
                  ),
                ),
                const SizedBox(height: 4),
                Text(
                  'Offen: ${euro(invoice.totalCents)} · ${invoice.daysOverdue} Tage überfällig',
                  style: AppText.small,
                ),
                const SizedBox(height: 14),
                DropdownButtonFormField<int>(
                  value: level,
                  decoration: const InputDecoration(labelText: 'Mahnstufe'),
                  items: const [
                    DropdownMenuItem(
                      value: 1,
                      child: Text('Zahlungserinnerung · 5,00 €'),
                    ),
                    DropdownMenuItem(
                      value: 2,
                      child: Text('1. Mahnung · 10,00 €'),
                    ),
                    DropdownMenuItem(
                      value: 3,
                      child: Text('2. Mahnung · 15,00 €'),
                    ),
                  ],
                  onChanged: (v) => setDialogState(() => level = v ?? level),
                ),
                const SizedBox(height: 12),
                Container(
                  padding: const EdgeInsets.all(10),
                  decoration: BoxDecoration(
                    color: NahbarColors.sand,
                    borderRadius: BorderRadius.circular(9),
                  ),
                  child: Text(
                    'Neuer Gesamtbetrag: ${euro(invoice.totalCents + (level == 1
                            ? 500
                            : level == 2
                            ? 1000
                            : 1500))}',
                    style: const TextStyle(
                      fontSize: 12.5,
                      fontWeight: FontWeight.w700,
                    ),
                  ),
                ),
                const SizedBox(height: 10),
                const Text(
                  'Die Mahnung wird als PDF erzeugt und im Audit-Trail gespeichert.',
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
                invoice.dunningLevel = level;
                invoice.lastReminderAt = DateTime.now();
                appState.refresh();
                Navigator.pop(dialogContext);
                ScaffoldMessenger.of(context).showSnackBar(
                  SnackBar(
                    content: Text('Mahnung für ${invoice.number} erstellt.'),
                  ),
                );
              },
              child: const Text('Mahnung erstellen'),
            ),
          ],
        ),
      ),
    );
  }
}

class _DunningEvent extends StatelessWidget {
  const _DunningEvent({
    required this.date,
    required this.title,
    required this.detail,
    required this.color,
  });
  final String date;
  final String title;
  final String detail;
  final Color color;

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.symmetric(vertical: 8),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Container(
            width: 9,
            height: 9,
            margin: const EdgeInsets.only(top: 4),
            decoration: BoxDecoration(color: color, shape: BoxShape.circle),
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
          Text(
            date,
            style: const TextStyle(fontSize: 10, color: NahbarColors.muted),
          ),
        ],
      ),
    );
  }
}

class _MobileDunningList extends StatelessWidget {
  const _MobileDunningList({required this.invoices});
  final List<Invoice> invoices;

  @override
  Widget build(BuildContext context) {
    return Column(
      children: [
        for (final inv in invoices)
          MobileCard(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                Row(
                  children: [
                    Text(inv.number, style: const TextStyle(fontSize: 12.5, fontWeight: FontWeight.w700)),
                    const Spacer(),
                    Text('${inv.daysOverdue} Tage', style: const TextStyle(fontSize: 12, fontWeight: FontWeight.w800, color: NahbarColors.rose)),
                  ],
                ),
                const SizedBox(height: 4),
                Text(inv.clientName, style: const TextStyle(fontSize: 13, fontWeight: FontWeight.w600)),
                Text(inv.payerName, style: AppText.small),
                const SizedBox(height: 8),
                Row(
                  children: [
                    Text(euro(inv.totalCents), style: const TextStyle(fontSize: 13, fontWeight: FontWeight.w700)),
                    if (inv.dunningFeeCents > 0) Text(' + ${euro(inv.dunningFeeCents)}', style: const TextStyle(fontSize: 10.5, color: NahbarColors.muted)),
                    const Spacer(),
                    TextButton(
                      onPressed: () => _DunningRow._showReminder(context, inv),
                      child: const Text('Mahnung', style: TextStyle(fontSize: 11)),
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
