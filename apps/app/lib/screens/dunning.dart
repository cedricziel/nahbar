import 'dart:math' as math;

import 'package:material_ui/material_ui.dart';

import '../api_client.dart';
import '../app_state.dart';
import '../csv_export.dart';
import '../download.dart';
import '../buttons.dart';
import '../models.dart';
import '../nahbar_table.dart';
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
    final billing = appState.billing;
    final term =
        'Privat ${billing.paymentTermDays} Tage, '
        'Kostenträger ${billing.payerPaymentTermDays} Tage';
    final total = _totalCents(overdue);
    final fees = _feesCents(overdue);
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
      padding: context.pagePadding,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          PageHeader(
            title: 'Mahnwesen',
            subtitle:
                '${overdue.length} überfällige Rechnungen · Zahlungserinnerung und Mahnstufen',
            actions: [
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
          KpiGrid(
            cards: [
              KpiCard(
                label: 'Überfällig',
                value: euro(total),
                icon: Icons.gavel_outlined,
                color: context.colors.rose,
                footnote: '${overdue.length} Rechnungen',
              ),
              KpiCard(
                label: 'Mahngebühren',
                value: euro(fees),
                icon: Icons.receipt_outlined,
                color: context.colors.amber,
                footnote: '$feeText je Stufe',
              ),
              KpiCard(
                label: 'Stufe 1 + 2',
                value: '${level1 + level2}',
                icon: Icons.mark_email_unread_outlined,
                color: context.colors.blue,
                footnote: 'Erinnerung und 1. Mahnung',
              ),
              KpiCard(
                label: 'Stufe 3',
                value: '$level3',
                icon: Icons.report_gmailerrorred_outlined,
                color: context.colors.violet,
                footnote: 'Letzte Mahnung vor Übergabe',
              ),
            ],
          ),
          const SizedBox(height: 14),
          Container(
            padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 12),
            decoration: BoxDecoration(
              color: context.colors.roseSoft,
              borderRadius: BorderRadius.circular(12),
              border: Border.all(
                color: context.colors.rose.withValues(alpha: 0.2),
              ),
            ),
            child: Row(
              children: [
                Icon(Icons.info_outline, size: 18, color: context.colors.rose),
                const SizedBox(width: 10),
                Expanded(
                  child: Text(
                    'Zahlungsziel: $term. Überfällige Rechnungen lassen sich in drei Stufen mahnen (Erinnerung, 1. und 2. Mahnung), Gebühren: $feeText. Öffentliche Kostenträger wie Pflegekasse und Sozialamt erhalten Zahlungserinnerungen ohne Gebühren. Mahnungen werden im Audit-Trail protokolliert.',
                    style: TextStyle(
                      fontSize: 12,
                      color: context.colors.roseInk,
                      height: 1.4,
                    ),
                  ),
                ),
              ],
            ),
          ),
          const SizedBox(height: 16),
          SizedBox(
            height: math.max(520, MediaQuery.sizeOf(context).height * 0.85),
            child: NahbarTable<DunningItem>(
              title: 'Überfällige Rechnungen',
              subtitle: 'Nach Tagen überfällig sortiert',
              minTableWidth: 1040,
              rows: overdue,
              initialSort: 'days',
              initialAscending: false,
              pageFilter: _filter.matches,
              pageFilters: [
                Wrap(
                  spacing: AppSpacing.xs,
                  runSpacing: AppSpacing.xs,
                  children: [
                    for (final filter in _BlockFilter.values)
                      StatusChip.filter(
                        filter.label,
                        context.colors.teal,
                        selected: _filter == filter,
                        onSelected: (_) => setState(() => _filter = filter),
                      ),
                  ],
                ),
              ],
              columns: _columns,
              summary: (rows) => [
                _countText(rows),
                euro(_totalCents(rows)),
                '${euro(_feesCents(rows))} Gebühren',
              ],
              empty: EmptyState(
                icon: Icons.gavel_outlined,
                title: overdue.isEmpty
                    ? 'Keine überfälligen Rechnungen.'
                    : 'Keine Rechnung in dieser Auswahl.',
                message: overdue.isEmpty
                    ? 'Sobald eine Rechnung das Zahlungsziel überschreitet, erscheint sie hier.'
                    : 'Setze einen Filter zurück, um mehr Rechnungen zu sehen.',
              ),
              exportLabel: 'Mahnliste',
              export: _dunningCsv,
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
                        color: _levelColor(context, item.level),
                      ),
                    if (history.isEmpty)
                      Padding(
                        padding: EdgeInsets.all(12),
                        child: Text(
                          'Noch keine Mahnungen erfasst.',
                          style: context.smallText,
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
                      value: '$term nach Rechnungsdatum',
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
                    Text(
                      'Jede Mahnung wird mit Zeitpunkt und Gebühr am Rechnungsverlauf gespeichert. Mit der Zahlung endet das Mahnwesen.',
                      style: context.smallText,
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

Color _levelColor(BuildContext context, int level) => level >= 3
    ? context.colors.violet
    : level >= 2
    ? context.colors.rose
    : context.colors.amber;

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

String _countText(List<DunningItem> rows) =>
    rows.length == 1 ? '1 Rechnung' : '${rows.length} Rechnungen';

int _totalCents(List<DunningItem> rows) =>
    rows.fold(0, (sum, i) => sum + i.totalCents);

int _feesCents(List<DunningItem> rows) =>
    rows.fold(0, (sum, i) => sum + i.feesCents);

/// The columns of the overdue invoices. The narrow layout shows them as one
/// card per invoice, with the action buttons last.
final _columns = <NahbarTableColumn<DunningItem>>[
  NahbarTableColumn(
    id: 'number',
    label: 'Rechnung',
    summary: _countText,
    compare: (a, b) => a.number.compareTo(b.number),
    cell: (context, i) => Text(
      i.number,
      style: context.smallText.copyWith(fontWeight: FontWeight.w700),
    ),
  ),
  NahbarTableColumn(
    id: 'client',
    label: 'Kunde',
    flex: 2,
    compare: (a, b) => a.clientName.compareTo(b.clientName),
    filterValue: (i) => i.clientName,
    cell: (context, i) => Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      spacing: AppSpacing.xs,
      children: [
        Text(
          i.clientName,
          style: context.smallText.copyWith(fontWeight: FontWeight.w600),
        ),
        if (i.block case final block?)
          StatusChip(block.label, context.colors.blue),
      ],
    ),
  ),
  NahbarTableColumn(
    id: 'payer',
    label: 'Kostenträger',
    flex: 2,
    compare: (a, b) => a.payerName.compareTo(b.payerName),
    filterValue: (i) => i.payerName,
    cell: (context, i) => Text(
      i.payerLine,
      maxLines: 1,
      overflow: TextOverflow.ellipsis,
      style: context.smallText,
    ),
  ),
  NahbarTableColumn(
    id: 'due',
    label: 'Fällig',
    compare: (a, b) => a.dueDate.compareTo(b.dueDate),
    cell: (context, i) => Text(dateDe(i.dueDate), style: context.smallText),
  ),
  NahbarTableColumn(
    id: 'days',
    label: 'Tage',
    compare: (a, b) => a.daysOverdue.compareTo(b.daysOverdue),
    cell: (context, i) => Text(
      '${i.daysOverdue}',
      style: AppText.body.copyWith(
        fontWeight: FontWeight.w800,
        color: _levelColor(context, i.level),
      ),
    ),
  ),
  NahbarTableColumn(
    id: 'amount',
    label: 'Betrag',
    summary: (rows) {
      final fees = _feesCents(rows);
      final total = euro(_totalCents(rows));
      return fees == 0 ? total : '$total\n+ ${euro(fees)} Gebühren';
    },
    compare: (a, b) => a.totalCents.compareTo(b.totalCents),
    cell: (context, i) => Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(
          euro(i.totalCents),
          style: context.smallText.copyWith(fontWeight: FontWeight.w700),
        ),
        if (i.feesCents > 0)
          Text('+ ${euro(i.feesCents)} Gebühr', style: context.smallText),
      ],
    ),
  ),
  NahbarTableColumn(
    id: 'level',
    label: 'Mahnstufe',
    compare: (a, b) => a.level.compareTo(b.level),
    filterValue: (i) => '${i.level}',
    filterOptions: const {
      '0': 'Überfällig',
      '1': 'Erinnerung',
      '2': '1. Mahnung / 2. Erinnerung',
      '3': '2. Mahnung / 3. Erinnerung',
    },
    cell: (context, i) =>
        StatusChip(i.levelLabel, _levelColor(context, i.level)),
  ),
  NahbarTableColumn(
    id: 'actions',
    label: '',
    width: 150,
    cell: (context, i) => Row(
      mainAxisSize: MainAxisSize.min,
      children: [
        AppButton.tertiary(
          label: i.actionLabel,
          size: ButtonSize.small,
          onPressed: _canEscalate(i) ? () => _showReminder(context, i) : null,
        ),
        DunningLetterButton(item: i),
      ],
    ),
  ),
];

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
    return AppIconButton(
      tooltip: 'Mahnschreiben als PDF',
      icon: Icons.picture_as_pdf_outlined,
      size: ButtonSize.small,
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
                style: context.smallText,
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
                  color: context.colors.sand,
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
                style: context.smallText,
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
                  style: TextStyle(fontSize: 10.5, color: context.colors.muted),
                ),
              ],
            ),
          ),
          Text(
            date,
            style: TextStyle(fontSize: 10, color: context.colors.muted),
          ),
        ],
      ),
    );
  }
}
