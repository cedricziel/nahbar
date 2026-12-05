import 'package:flutter/material.dart';
import 'package:intl/intl.dart';

import '../api_client.dart';
import '../app_state.dart';
import '../models.dart';
import '../theme.dart';
import '../widgets.dart';

String _rateLabel(int cents) => euro(cents, precise: true);

/// The per-kilometre reimbursement rate with its validity history. Office
/// staff add a new rate that applies from a date on.
class MileageRateCard extends StatelessWidget {
  const MileageRateCard({super.key, this.state});

  /// Defaults to the global app state.
  final AppState? state;

  @override
  Widget build(BuildContext context) {
    final app = state ?? appState;
    return ListenableBuilder(
      listenable: app,
      builder: (context, _) => SectionCard(
        title: 'Kilometerpauschale',
        subtitle: 'Gilt für Fahrten ab dem Gültigkeitsdatum',
        action: app.can('kilometersaetze.festlegen')
            ? FilledButton(
                onPressed: () => showDialog<void>(
                  context: context,
                  builder: (_) => _RateDialog(state: app),
                ),
                child: const Text('Neuen Satz festlegen'),
              )
            : null,
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Text(
              'Aktuell ${_rateLabel(app.mileageRateCents)} je Kilometer',
              style: const TextStyle(fontSize: 15, fontWeight: FontWeight.w700),
            ),
            const SizedBox(height: 10),
            if (app.mileageRates.isEmpty)
              Text(
                'Noch kein eigener Satz – es gilt ${_rateLabel(defaultMileageRateCents)} je Kilometer.',
                style: AppText.small,
              ),
            for (final rate in app.mileageRates)
              Padding(
                padding: const EdgeInsets.symmetric(vertical: 4),
                child: Row(
                  children: [
                    Expanded(child: Text('ab ${dateDe(rate.validFrom)}')),
                    Text(
                      _rateLabel(rate.rateCents),
                      style: const TextStyle(fontWeight: FontWeight.w600),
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

class _RateDialog extends StatefulWidget {
  const _RateDialog({required this.state});
  final AppState state;

  @override
  State<_RateDialog> createState() => _RateDialogState();
}

class _RateDialogState extends State<_RateDialog> {
  static final _format = DateFormat('dd.MM.yyyy');

  late final _from = TextEditingController(
    text: _format.format(DateTime.now()),
  );
  late final _rate = TextEditingController(
    text: (widget.state.mileageRateCents / 100)
        .toStringAsFixed(2)
        .replaceAll('.', ','),
  );
  String? _fromError;
  String? _rateError;
  String? _failure;
  bool _saving = false;

  @override
  void dispose() {
    _from.dispose();
    _rate.dispose();
    super.dispose();
  }

  DateTime? _parseDate(String text) {
    try {
      return _format.parseStrict(text.trim());
    } on FormatException {
      return null;
    }
  }

  Future<void> _save() async {
    final from = _parseDate(_from.text);
    final euros = double.tryParse(_rate.text.trim().replaceAll(',', '.'));
    final cents = euros == null ? null : (euros * 100).round();
    setState(() {
      _failure = null;
      _fromError = from == null
          ? 'Bitte ein Datum im Format TT.MM.JJJJ angeben.'
          : null;
      _rateError = cents == null || cents < 1 || cents > 500
          ? 'Bitte einen Satz zwischen 0,01 und 5,00 € angeben.'
          : null;
    });
    if (from == null ||
        cents == null ||
        _fromError != null ||
        _rateError != null)
      return;
    setState(() => _saving = true);
    try {
      await widget.state.setMileageRate(from, cents);
      if (mounted) Navigator.pop(context);
    } on ApiError catch (error) {
      if (!mounted) return;
      setState(() {
        _saving = false;
        _failure = error.message;
      });
    }
  }

  @override
  Widget build(BuildContext context) {
    return AlertDialog(
      title: const Text('Kilometerpauschale festlegen'),
      scrollable: true,
      content: ConstrainedBox(
        constraints: const BoxConstraints(maxWidth: 420),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            const Text(
              'Der Satz gilt nur für Fahrten ab dem Datum. Bereits abgerechnete '
              'Fahrten bleiben unverändert, offene Fahrten werden neu bewertet.',
              style: AppText.small,
            ),
            const SizedBox(height: 12),
            TextField(
              controller: _from,
              enabled: !_saving,
              keyboardType: TextInputType.datetime,
              decoration: InputDecoration(
                labelText: 'Gültig ab',
                errorText: _fromError,
              ),
            ),
            const SizedBox(height: 10),
            TextField(
              controller: _rate,
              enabled: !_saving,
              keyboardType: const TextInputType.numberWithOptions(
                decimal: true,
              ),
              decoration: InputDecoration(
                labelText: 'Satz je Kilometer',
                suffixText: '€',
                errorText: _rateError,
              ),
            ),
            if (_failure != null) ...[
              const SizedBox(height: 10),
              Text(
                _failure!,
                style: const TextStyle(
                  fontSize: 12.5,
                  color: NahbarColors.rose,
                ),
              ),
            ],
          ],
        ),
      ),
      actions: [
        TextButton(
          onPressed: _saving ? null : () => Navigator.pop(context),
          child: const Text('Abbrechen'),
        ),
        FilledButton(
          onPressed: _saving ? null : _save,
          child: const Text('Speichern'),
        ),
      ],
    );
  }
}
