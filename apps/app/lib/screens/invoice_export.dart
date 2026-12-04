import 'package:flutter/material.dart';

import '../api_client.dart';
import '../app_state.dart';
import '../models.dart';
import '../theme.dart';

/// Lets office and pdl download the invoices of a period for the accounting,
/// as CSV or as a DATEV posting batch.
Future<void> showInvoiceExportDialog(BuildContext context, AppState state) =>
    showDialog<void>(
      context: context,
      builder: (_) => _InvoiceExportDialog(state: state),
    );

class _InvoiceExportDialog extends StatefulWidget {
  const _InvoiceExportDialog({required this.state});
  final AppState state;

  @override
  State<_InvoiceExportDialog> createState() => _InvoiceExportDialogState();
}

class _InvoiceExportDialogState extends State<_InvoiceExportDialog> {
  late DateTimeRange _range = _previousMonth();
  String _format = 'csv';
  String? _error;
  bool _busy = false;

  static DateTimeRange _previousMonth() {
    final now = DateTime.now();
    return DateTimeRange(
      start: DateTime(now.year, now.month - 1),
      end: DateTime(now.year, now.month, 0),
    );
  }

  /// DATEV dates carry no year, so a batch must stay within one year.
  bool get _crossesYear =>
      _format == 'datev' && _range.start.year != _range.end.year;

  static String _isoDay(DateTime d) => d.toIso8601String().substring(0, 10);

  Future<void> _pickRange() async {
    final picked = await showDateRangePicker(
      context: context,
      firstDate: DateTime(2020),
      lastDate: DateTime(DateTime.now().year + 1, 12, 31),
      initialDateRange: _range,
    );
    if (picked != null) setState(() => _range = picked);
  }

  Future<void> _download() async {
    setState(() {
      _busy = true;
      _error = null;
    });
    try {
      await widget.state.download(
        '/invoices/export',
        query: {
          'from': _isoDay(_range.start),
          'to': _isoDay(_range.end),
          'format': _format,
        },
      );
      if (mounted) Navigator.pop(context);
    } on ApiError catch (error) {
      if (mounted) {
        setState(() {
          _busy = false;
          _error = error.message;
        });
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    return AlertDialog(
      title: const Text('Rechnungen exportieren'),
      content: ConstrainedBox(
        constraints: const BoxConstraints(maxWidth: 420),
        child: SingleChildScrollView(
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              const Text('Rechnungsdatum', style: AppText.small),
              const SizedBox(height: 4),
              OutlinedButton.icon(
                onPressed: _busy ? null : _pickRange,
                icon: const Icon(Icons.date_range, size: 16),
                label: Text(
                  '${dateDe(_range.start)} – ${dateDe(_range.end)}',
                  overflow: TextOverflow.ellipsis,
                ),
              ),
              const SizedBox(height: 14),
              SegmentedButton<String>(
                segments: const [
                  ButtonSegment(value: 'csv', label: Text('CSV')),
                  ButtonSegment(value: 'datev', label: Text('DATEV')),
                ],
                selected: {_format},
                showSelectedIcon: false,
                onSelectionChanged: _busy
                    ? null
                    : (value) => setState(() => _format = value.single),
              ),
              const SizedBox(height: 8),
              Text(
                _format == 'csv'
                    ? 'Tabelle mit allen ausgestellten Rechnungen und Stornos.'
                    : 'Buchungsstapel für die Steuerberatung.',
                style: AppText.small,
              ),
              if (_crossesYear) ...[
                const SizedBox(height: 8),
                const Text(
                  'Ein DATEV-Export muss innerhalb eines Kalenderjahres liegen.',
                  style: TextStyle(fontSize: 12, color: NahbarColors.rose),
                ),
              ],
              if (_error case final message?) ...[
                const SizedBox(height: 8),
                Text(
                  message,
                  style: const TextStyle(
                    fontSize: 12,
                    color: NahbarColors.rose,
                  ),
                ),
              ],
            ],
          ),
        ),
      ),
      actions: [
        TextButton(
          onPressed: () => Navigator.pop(context),
          child: const Text('Abbrechen'),
        ),
        FilledButton(
          onPressed: _busy || _crossesYear ? null : _download,
          child: const Text('Herunterladen'),
        ),
      ],
    );
  }
}
