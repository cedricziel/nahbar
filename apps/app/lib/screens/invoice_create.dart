import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../api_client.dart';
import '../app_state.dart';
import '../models.dart';
import '../theme.dart';
import '../widgets.dart';

/// Opens the invoice dialog and, once a draft exists, its detail view.
Future<void> showInvoiceCreateDialog(
  BuildContext context, {
  AppState? state,
}) async {
  final created = await showDialog<Invoice>(
    context: context,
    builder: (_) => _InvoiceCreateDialog(state: state ?? appState),
  );
  if (created != null && context.mounted) {
    context.push('/invoices/${created.id}');
  }
}

class _InvoiceCreateDialog extends StatefulWidget {
  const _InvoiceCreateDialog({required this.state});
  final AppState state;

  @override
  State<_InvoiceCreateDialog> createState() => _InvoiceCreateDialogState();
}

class _InvoiceCreateDialogState extends State<_InvoiceCreateDialog> {
  String? _payerId;
  Client? _client;
  late DateTime _month = _previousMonth();
  BillablePreview? _preview;
  String? _error;
  bool _loadingPreview = false;
  bool _creating = false;
  int _previewRequest = 0;

  AppState get _state => widget.state;

  static DateTime _previousMonth() {
    final now = DateTime.now();
    return DateTime(now.year, now.month - 1);
  }

  List<Client> get _clients => _state.clients
      .where((c) => c.status == 'active')
      .where((c) => _payerId == null || c.payerId == _payerId)
      .toList();

  Future<void> _loadPreview() async {
    final client = _client;
    final request = ++_previewRequest;
    if (client == null) {
      setState(() {
        _preview = null;
        _error = null;
        _loadingPreview = false;
      });
      return;
    }
    setState(() {
      _preview = null;
      _error = null;
      _loadingPreview = true;
    });
    try {
      final preview = await _state.previewInvoice(client, _month);
      if (mounted && request == _previewRequest) {
        setState(() => _preview = preview);
      }
    } on ApiError catch (error) {
      if (mounted && request == _previewRequest) {
        setState(() => _error = error.message);
      }
    } finally {
      if (mounted && request == _previewRequest) {
        setState(() => _loadingPreview = false);
      }
    }
  }

  Future<void> _create() async {
    final client = _client;
    if (client == null) return;
    setState(() {
      _creating = true;
      _error = null;
    });
    try {
      final invoice = await _state.createInvoice(client, _month);
      if (mounted) Navigator.pop(context, invoice);
    } on ApiError catch (error) {
      if (mounted) {
        setState(() {
          _creating = false;
          _error = error.message;
        });
      }
    }
  }

  void _shiftMonth(int delta) {
    _month = DateTime(_month.year, _month.month + delta);
    _loadPreview();
  }

  @override
  Widget build(BuildContext context) {
    final preview = _preview;
    final canCreate = preview != null && preview.lines.isNotEmpty && !_creating;
    return AlertDialog(
      title: const Text('Rechnung erstellen'),
      content: ConstrainedBox(
        constraints: const BoxConstraints(maxWidth: 520),
        child: SingleChildScrollView(
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              DropdownButtonFormField<String?>(
                key: const Key('invoice-payer'),
                initialValue: _payerId,
                isExpanded: true,
                decoration: const InputDecoration(labelText: 'Kostenträger'),
                items: [
                  const DropdownMenuItem(
                    value: null,
                    child: Text('Alle Kostenträger'),
                  ),
                  for (final p in _state.payers)
                    DropdownMenuItem(
                      value: p.id,
                      child: Text(p.name, overflow: TextOverflow.ellipsis),
                    ),
                ],
                onChanged: (value) {
                  _payerId = value;
                  if (!_clients.contains(_client)) _client = null;
                  _loadPreview();
                },
              ),
              const SizedBox(height: 12),
              DropdownButtonFormField<Client>(
                key: ValueKey('invoice-client-$_payerId'),
                initialValue: _client,
                isExpanded: true,
                decoration: const InputDecoration(labelText: 'Kunde'),
                items: [
                  for (final c in _clients)
                    DropdownMenuItem(
                      value: c,
                      child: Text(c.name, overflow: TextOverflow.ellipsis),
                    ),
                ],
                onChanged: (value) {
                  _client = value;
                  _loadPreview();
                },
              ),
              const SizedBox(height: 12),
              Row(
                children: [
                  IconButton(
                    tooltip: 'Vormonat',
                    onPressed: () => _shiftMonth(-1),
                    icon: const Icon(Icons.chevron_left),
                  ),
                  Expanded(
                    child: Text(
                      monthDe(_month),
                      textAlign: TextAlign.center,
                      style: const TextStyle(
                        fontSize: 14,
                        fontWeight: FontWeight.w600,
                      ),
                    ),
                  ),
                  IconButton(
                    tooltip: 'Folgemonat',
                    onPressed: () => _shiftMonth(1),
                    icon: const Icon(Icons.chevron_right),
                  ),
                ],
              ),
              const SizedBox(height: 12),
              _PreviewBox(
                client: _client,
                preview: preview,
                loading: _loadingPreview,
              ),
              if (_error != null) ...[
                const SizedBox(height: 10),
                Text(
                  _error!,
                  style: const TextStyle(fontSize: 12, color: Colors.red),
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
          onPressed: canCreate ? _create : null,
          child: const Text('Entwurf anlegen'),
        ),
      ],
    );
  }
}

class _PreviewBox extends StatelessWidget {
  const _PreviewBox({
    required this.client,
    required this.preview,
    required this.loading,
  });
  final Client? client;
  final BillablePreview? preview;
  final bool loading;

  @override
  Widget build(BuildContext context) {
    final preview = this.preview;
    final Widget body;
    if (client == null) {
      body = const Text(
        'Kunde wählen, um die abrechenbaren Einsätze zu sehen.',
        style: AppText.small,
      );
    } else if (loading) {
      body = const LinearProgressIndicator();
    } else if (preview == null) {
      body = const SizedBox.shrink();
    } else if (preview.lines.isEmpty) {
      body = const Text(
        'Keine abrechenbaren Einsätze in diesem Zeitraum.',
        style: AppText.small,
      );
    } else {
      body = Column(
        children: [
          for (final l in preview.lines)
            Padding(
              padding: const EdgeInsets.symmetric(vertical: 3),
              child: Row(
                children: [
                  Expanded(
                    child: Text(
                      l.description,
                      style: const TextStyle(fontSize: 12),
                    ),
                  ),
                  Text(
                    '${l.quantity.toStringAsFixed(2).replaceAll('.', ',')} h',
                    style: const TextStyle(
                      fontSize: 11,
                      color: NahbarColors.muted,
                    ),
                  ),
                  const SizedBox(width: 12),
                  Text(
                    euro(l.amountCents, precise: true),
                    style: const TextStyle(
                      fontSize: 12,
                      fontWeight: FontWeight.w600,
                    ),
                  ),
                ],
              ),
            ),
          const Divider(height: 18),
          Row(
            children: [
              const Text(
                'Gesamt',
                style: TextStyle(fontSize: 13, fontWeight: FontWeight.w700),
              ),
              const Spacer(),
              Text(
                euro(preview.totalCents, precise: true),
                style: const TextStyle(
                  fontSize: 14,
                  fontWeight: FontWeight.w700,
                ),
              ),
            ],
          ),
          const SizedBox(height: 6),
          Align(
            alignment: Alignment.centerLeft,
            child: Text(
              'Aus ${preview.visitCount} abgeschlossenen Einsätzen · noch nicht abgerechnet',
              style: const TextStyle(fontSize: 11, color: NahbarColors.muted),
            ),
          ),
          if (preview.unsignedVisitCount > 0) ...[
            const SizedBox(height: 10),
            WarningNotice(
              '${einsaetze(preview.unsignedVisitCount)} ohne Unterschrift',
              icon: Icons.draw_outlined,
            ),
          ],
        ],
      );
    }
    return Container(
      width: double.infinity,
      padding: const EdgeInsets.all(12),
      decoration: BoxDecoration(
        color: const Color(0xFFFBFAF7),
        borderRadius: BorderRadius.circular(10),
      ),
      child: body,
    );
  }
}
