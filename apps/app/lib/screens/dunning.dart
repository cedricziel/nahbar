import 'package:flutter/material.dart';

import '../api_client.dart';
import '../app_state.dart';
import '../csv_export.dart';
import '../download.dart';
import '../models.dart';
import '../theme.dart';
import '../widgets.dart';

/// Which of the overdue invoices the list shows: all, only those with a
/// Mahnsperre, or only those without.
enum _BlockFilter {
  all('Alle'),
  blocked('Gesperrt'),
  open('Nicht gesperrt');

  const _BlockFilter(this.label);
  final String label;

  bool matches(DunningItem item) => switch (this) {
    all => true,
    blocked => item.blocked,
    open => !item.blocked,
  };
}

class DunningPage extends StatefulWidget {
  const DunningPage({super.key});

  @override
  State<DunningPage> createState() => _DunningPageState();
}

class _DunningPageState extends State<DunningPage> {
  var _filter = _BlockFilter.all;

  @override
  Widget build(BuildContext context) {
    final overdue = appState.dunningItems;
    final shown = overdue.where(_filter.matches).toList();
    final term = appState.billing.paymentTermDays;
    final total = overdue.fold<int>(0, (s, i) => s + i.totalCents);
    final fees = overdue.fold<int>(0, (s, i) => s + i.feesCents);
    final level1 = overdue.where((i) => i.level == 1).length;
    final level2 = overdue.where((i) => i.level == 2).length;
    final level3 = overdue.where((i) => i.level == 3).length;
    final feeSchedule = appState.dunningFees;
    final feeText = feeSchedule.map((f) => euro(f)).join(' / ');
    final history =
        (overdue.where((i) => i.lastSentAt != null).toList()
              ..sort((a, b) => b.lastSentAt!.compareTo(a.lastSentAt!)))
            .take(5)
            .toList();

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
              ExportButton(
                label: 'Mahnliste',
                file: shown.isEmpty ? null : () => _dunningCsv(shown),
              ),
              FilledButton.icon(
                onPressed:
                    appState.can('mahnungen.erstellen') &&
                        !appState.dunningRunActive
                    ? () => _startRun(context)
                    : null,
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
                  footnote: '$feeText je Stufe',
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
            child: Row(
              children: [
                const Icon(
                  Icons.info_outline,
                  size: 18,
                  color: NahbarColors.rose,
                ),
                const SizedBox(width: 10),
                Expanded(
                  child: Text(
                    'Zahlungsziel $term Tage. Überfällige Rechnungen lassen sich in drei Stufen mahnen (Erinnerung, 1. und 2. Mahnung), Gebühren: $feeText. Öffentliche Kostenträger wie Pflegekasse und Sozialamt erhalten Zahlungserinnerungen ohne Gebühren. Mahnungen werden im Audit-Trail protokolliert.',
                    style: const TextStyle(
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
          Wrap(
            spacing: 6,
            runSpacing: 6,
            children: [
              for (final filter in _BlockFilter.values)
                StatusChip.filter(
                  filter.label,
                  NahbarColors.teal,
                  selected: _filter == filter,
                  onSelected: (_) => setState(() => _filter = filter),
                ),
            ],
          ),
          const SizedBox(height: 12),
          SectionCard(
            title: 'Überfällige Rechnungen',
            table: true,
            tableMinWidth: 1040,
            mobileChild: _MobileDunningList(invoices: shown),
            subtitle: 'Nach Tagen überfällig sortiert',
            action: const Row(
              children: [
                StatusChip('Erinnerung', NahbarColors.amber),
                SizedBox(width: 6),
                StatusChip('1. Mahnung', NahbarColors.rose),
                SizedBox(width: 6),
                StatusChip('2. Mahnung', NahbarColors.violet),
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
                      Cell(Text('RECHNUNG', style: AppText.label)),
                      Cell(Text('KUNDE', style: AppText.label), flex: 2),
                      Cell(Text('KOSTENTRÄGER', style: AppText.label), flex: 2),
                      Cell(Text('FÄLLIG', style: AppText.label)),
                      Cell(Text('TAGE', style: AppText.label)),
                      Cell(Text('BETRAG', style: AppText.label)),
                      Cell(Text('MAHNSTUFE', style: AppText.label)),
                      SizedBox(width: 130),
                    ],
                  ),
                ),
                for (final inv in shown) _DunningRow(invoice: inv),
                if (shown.isEmpty)
                  Padding(
                    padding: const EdgeInsets.all(30),
                    child: Text(
                      overdue.isEmpty
                          ? 'Keine überfälligen Rechnungen.'
                          : 'Keine Rechnung in dieser Auswahl.',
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
                    for (final item in history)
                      _DunningEvent(
                        date: dateDe(item.lastSentAt!),
                        title: '${item.levelLabel} erfasst',
                        detail: '${item.clientName} · ${euro(item.openCents)}',
                        color: _levelColor(item.level),
                      ),
                    if (history.isEmpty)
                      const Padding(
                        padding: EdgeInsets.all(12),
                        child: Text(
                          'Noch keine Mahnungen erfasst.',
                          style: AppText.small,
                        ),
                      ),
                  ],
                ),
              );
              final rules = SectionCard(
                title: 'Einstellungen',
                subtitle: 'Mahnwesen je Mandant',
                child: Column(
                  children: [
                    InfoRow(
                      label: 'Zahlungsziel',
                      value: '$term Tage nach Rechnungsdatum',
                      icon: Icons.schedule_outlined,
                    ),
                    InfoRow(
                      label: 'Zahlungserinnerung',
                      value: 'Gebühr ${euro(feeSchedule[0], precise: true)}',
                      icon: Icons.mark_email_read_outlined,
                    ),
                    InfoRow(
                      label: '1. Mahnung',
                      value: 'Gebühr ${euro(feeSchedule[1], precise: true)}',
                      icon: Icons.mark_email_unread_outlined,
                    ),
                    InfoRow(
                      label: '2. Mahnung',
                      value: 'Gebühr ${euro(feeSchedule[2], precise: true)}',
                      icon: Icons.report_gmailerrorred_outlined,
                    ),
                    const Divider(height: 24),
                    const Text(
                      'Jede Mahnung wird mit Zeitpunkt und Gebühr am Rechnungsverlauf gespeichert. Mit der Zahlung endet das Mahnwesen.',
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

Download _dunningCsv(List<DunningItem> items) => csvDownload('mahnliste', [
  CsvTable(
    [
      'Rechnung',
      'Kunde',
      'Kostenträger',
      'Fällig',
      'Tage überfällig',
      'Betrag (€)',
      'Mahngebühren (€)',
      'Mahnstufe',
      'Mahnsperre',
    ],
    [
      for (final i in items)
        [
          i.number,
          i.clientName,
          i.payerName,
          i.dueDate,
          i.daysOverdue,
          CsvNumber.cents(i.totalCents),
          CsvNumber.cents(i.feesCents),
          i.levelLabel,
          i.block?.label ?? '',
        ],
    ],
  ),
]);

Color _levelColor(int level) => level >= 3
    ? NahbarColors.violet
    : level >= 2
    ? NahbarColors.rose
    : NahbarColors.amber;

Future<void> _startRun(BuildContext context) async {
  final messenger = ScaffoldMessenger.of(context);
  try {
    final sent = await appState.runDunning();
    showNotice(
      context,
      sent == 0
          ? 'Keine Rechnung ohne Mahnung.'
          : 'Mahnlauf: $sent Rechnungen auf Stufe 1 gesetzt.',
      kind: NoticeKind.success,
      messenger: messenger,
    );
  } on ApiError catch (error) {
    showNotice(
      context,
      error.message,
      kind: NoticeKind.error,
      messenger: messenger,
    );
  }
}

class _DunningRow extends StatelessWidget {
  const _DunningRow({required this.invoice});
  final DunningItem invoice;

  @override
  Widget build(BuildContext context) {
    final color = _levelColor(invoice.level);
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
                  'Fällig ${dateDe(invoice.dueDate)}',
                  style: const TextStyle(
                    fontSize: 10.5,
                    color: NahbarColors.muted,
                  ),
                ),
                if (invoice.blocked)
                  Padding(
                    padding: const EdgeInsets.only(top: 3),
                    child: StatusChip(invoice.block!.label, NahbarColors.blue),
                  ),
              ],
            ),
          ),
          Expanded(
            flex: 2,
            child: Text(
              invoice.payerLine,
              maxLines: 1,
              overflow: TextOverflow.ellipsis,
              style: const TextStyle(fontSize: 12),
            ),
          ),
          Cell(
            Text(dateDe(invoice.dueDate), style: const TextStyle(fontSize: 12)),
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
                if (invoice.feesCents > 0)
                  Text(
                    '+ ${euro(invoice.feesCents)} Gebühr',
                    style: const TextStyle(
                      fontSize: 9.5,
                      color: NahbarColors.muted,
                    ),
                  ),
              ],
            ),
          ),
          Cell(StatusChip(invoice.levelLabel, color)),
          SizedBox(
            width: 130,
            child: Row(
              children: [
                TextButton(
                  onPressed: _canEscalate(invoice)
                      ? () => _showReminder(context, invoice)
                      : null,
                  child: Text(
                    invoice.actionLabel,
                    style: const TextStyle(fontSize: 11),
                  ),
                ),
                DunningLetterButton(item: invoice),
              ],
            ),
          ),
        ],
      ),
    );
  }
}

/// Downloads the letter of the level an invoice has reached. Letters exist
/// only on the server, so the demo mode and level 0 show no button.
class DunningLetterButton extends StatelessWidget {
  const DunningLetterButton({super.key, required this.item, this.state});
  final DunningItem item;

  /// Defaults to the global app state.
  final AppState? state;

  @override
  Widget build(BuildContext context) {
    final app = state ?? appState;
    if (!app.connected || item.level < 1) return const SizedBox.shrink();
    return IconButton(
      tooltip: 'Mahnschreiben als PDF',
      visualDensity: VisualDensity.compact,
      icon: const Icon(Icons.picture_as_pdf_outlined, size: 18),
      onPressed: () => runApiAction(
        context,
        () => app.download(
          '/invoices/${item.invoiceId}/dunning/${item.level}/pdf',
        ),
      ),
    );
  }
}

bool _canEscalate(DunningItem item) =>
    appState.can('mahnungen.erstellen') &&
    !appState.dunningRunActive &&
    !item.blocked &&
    item.nextLevel > 0;

void _showReminder(BuildContext context, DunningItem invoice) => showDialog(
  context: context,
  builder: (_) => ReminderDialog(invoice: invoice),
);

/// Confirms a reminder for [invoice]. It cannot be dismissed while the request
/// is running, so the pop that follows always closes this dialog.
class ReminderDialog extends StatefulWidget {
  const ReminderDialog({super.key, required this.invoice, this.state});
  final DunningItem invoice;

  /// Defaults to the global app state.
  final AppState? state;

  @override
  State<ReminderDialog> createState() => _ReminderDialogState();
}

class _ReminderDialogState extends State<ReminderDialog> {
  AppState get _appState => widget.state ?? appState;

  final _note = TextEditingController();
  bool _saving = false;

  @override
  void dispose() {
    _note.dispose();
    super.dispose();
  }

  Future<void> _submit() async {
    final invoice = widget.invoice;
    final noticeContext = context;
    final navigator = Navigator.of(context);
    final messenger = ScaffoldMessenger.of(context);
    setState(() => _saving = true);
    try {
      final created = await _appState.escalateDunning(
        invoice.invoiceId,
        fromLevel: invoice.level,
        note: _note.text.trim(),
      );
      if (mounted) navigator.pop();
      showNotice(
        noticeContext,
        created
            ? '${invoice.letterName} für ${invoice.number} erstellt.'
            : 'Für ${invoice.number} wurde bereits gemahnt. Die Liste ist aktualisiert.',
        kind: NoticeKind.success,
        messenger: messenger,
      );
    } on ApiError catch (error) {
      if (mounted) setState(() => _saving = false);
      showNotice(
        noticeContext,
        error.message,
        kind: NoticeKind.error,
        messenger: messenger,
      );
    }
  }

  @override
  Widget build(BuildContext context) {
    final invoice = widget.invoice;
    return PopScope(
      canPop: !_saving,
      child: AlertDialog(
        title: Text('${invoice.letterName} zu ${invoice.number}'),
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
                'Offen: ${euro(invoice.openCents)} · ${invoice.daysOverdue} Tage überfällig',
                style: AppText.small,
              ),
              const SizedBox(height: 14),
              Text(
                invoice.publicPayer
                    ? 'Nächste Stufe: ${invoice.nextLevelLabel} · ohne Gebühr'
                    : 'Nächste Stufe: ${invoice.nextLevelLabel} · Gebühr ${euro(invoice.nextFeeCents, precise: true)}',
                style: const TextStyle(
                  fontSize: 12.5,
                  fontWeight: FontWeight.w600,
                ),
              ),
              const SizedBox(height: 12),
              TextField(
                controller: _note,
                maxLength: 500,
                decoration: const InputDecoration(
                  labelText: 'Notiz (optional)',
                ),
              ),
              Container(
                padding: const EdgeInsets.all(10),
                decoration: BoxDecoration(
                  color: NahbarColors.sand,
                  borderRadius: BorderRadius.circular(9),
                ),
                child: Text(
                  'Neuer Gesamtbetrag: ${euro(invoice.openCents + invoice.nextFeeCents)}',
                  style: const TextStyle(
                    fontSize: 12.5,
                    fontWeight: FontWeight.w700,
                  ),
                ),
              ),
              const SizedBox(height: 10),
              Text(
                invoice.publicPayer
                    ? 'Öffentliche Kostenträger erhalten Zahlungserinnerungen ohne Gebühren. Sie wird am Rechnungsverlauf und im Audit-Trail gespeichert.'
                    : 'Die Mahnung wird am Rechnungsverlauf und im Audit-Trail gespeichert.',
                style: AppText.small,
              ),
            ],
          ),
        ),
        actions: [
          TextButton(
            onPressed: _saving ? null : () => Navigator.pop(context),
            child: const Text('Abbrechen'),
          ),
          FilledButton(
            onPressed: _saving ? null : _submit,
            child: Text(
              invoice.publicPayer
                  ? 'Erinnerung erstellen'
                  : 'Mahnung erstellen',
            ),
          ),
        ],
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
  final List<DunningItem> invoices;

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
                    Text(
                      '${inv.daysOverdue} Tage',
                      style: const TextStyle(
                        fontSize: 12,
                        fontWeight: FontWeight.w800,
                        color: NahbarColors.rose,
                      ),
                    ),
                  ],
                ),
                const SizedBox(height: 4),
                Text(
                  inv.clientName,
                  style: const TextStyle(
                    fontSize: 13,
                    fontWeight: FontWeight.w600,
                  ),
                ),
                Text(inv.payerLine, style: AppText.small),
                if (inv.blocked)
                  Align(
                    alignment: Alignment.centerLeft,
                    child: Padding(
                      padding: const EdgeInsets.only(top: 4),
                      child: StatusChip(inv.block!.label, NahbarColors.blue),
                    ),
                  ),
                const SizedBox(height: 8),
                Row(
                  children: [
                    Expanded(
                      child: Text.rich(
                        TextSpan(
                          text: euro(inv.totalCents),
                          style: const TextStyle(
                            fontSize: 13,
                            fontWeight: FontWeight.w700,
                          ),
                          children: [
                            if (inv.feesCents > 0)
                              TextSpan(
                                text: ' + ${euro(inv.feesCents)}',
                                style: const TextStyle(
                                  fontSize: 10.5,
                                  fontWeight: FontWeight.w400,
                                  color: NahbarColors.muted,
                                ),
                              ),
                          ],
                        ),
                      ),
                    ),
                    TextButton(
                      onPressed: _canEscalate(inv)
                          ? () => _showReminder(context, inv)
                          : null,
                      child: Text(
                        inv.actionLabel,
                        style: const TextStyle(fontSize: 11),
                      ),
                    ),
                    DunningLetterButton(item: inv),
                  ],
                ),
              ],
            ),
          ),
      ],
    );
  }
}
