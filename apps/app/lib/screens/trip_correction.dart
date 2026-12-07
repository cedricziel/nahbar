import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

import '../api_client.dart';
import '../app_state.dart';
import '../models.dart';
import '../theme.dart';
import '../widgets.dart';

String _km(double km) => '${km.toStringAsFixed(1).replaceAll('.', ',')} km';

/// Lets office and team leads correct the kilometres of a trip. Every
/// correction needs a reason; earlier corrections are listed below the form.
class TripCorrectionDialog extends StatefulWidget {
  const TripCorrectionDialog({
    super.key,
    required this.trip,
    required this.state,
  });

  final Trip trip;
  final AppState state;

  @override
  State<TripCorrectionDialog> createState() => _TripCorrectionDialogState();
}

class _TripCorrectionDialogState extends State<TripCorrectionDialog> {
  late final _km = TextEditingController(
    text: widget.trip.km.toStringAsFixed(1).replaceAll('.', ','),
  );
  final _reason = TextEditingController();
  late Future<List<TripCorrection>> _history = widget.state.tripCorrections(
    widget.trip.id,
  );
  String? _kmError;
  String? _reasonError;
  String? _failure;
  bool _saving = false;

  @override
  void dispose() {
    _km.dispose();
    _reason.dispose();
    super.dispose();
  }

  Future<void> _save() async {
    final km = double.tryParse(_km.text.trim().replaceAll(',', '.'));
    final reason = _reason.text.trim();
    setState(() {
      _failure = null;
      _kmError = km == null || km < 0 || km > 5000
          ? 'Bitte Kilometer zwischen 0 und 5000 angeben.'
          : null;
      _reasonError = reason.isEmpty ? 'Bitte einen Grund angeben.' : null;
    });
    if (km == null || _kmError != null || _reasonError != null) return;
    setState(() => _saving = true);
    try {
      await widget.state.correctTrip(widget.trip, km, reason);
      if (mounted) Navigator.pop(context);
    } on ApiError catch (error) {
      if (!mounted) return;
      setState(() {
        _saving = false;
        _failure = error.status == 409
            ? 'Die Fahrt kann nicht mehr korrigiert werden: Die Abrechnung ist '
                  'eingereicht oder genehmigt.'
            : error.message;
        _history = widget.state.tripCorrections(widget.trip.id);
      });
    }
  }

  @override
  Widget build(BuildContext context) {
    final trip = widget.trip;
    return AlertDialog(
      title: const Text('Fahrt korrigieren'),
      scrollable: true,
      content: ConstrainedBox(
        constraints: const BoxConstraints(maxWidth: 420),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          mainAxisSize: MainAxisSize.min,
          children: [
            Text(
              '${dateDe(trip.date)} · ${trip.employeeName}\n${trip.from} → ${trip.to}',
              style: AppText.small,
            ),
            const SizedBox(height: 12),
            TextField(
              controller: _km,
              enabled: !_saving,
              keyboardType: const TextInputType.numberWithOptions(
                decimal: true,
              ),
              inputFormatters: [
                FilteringTextInputFormatter.allow(RegExp(r'[0-9,.]')),
              ],
              decoration: InputDecoration(
                labelText: 'Kilometer',
                suffixText: 'km',
                errorText: _kmError,
              ),
            ),
            const SizedBox(height: 10),
            TextField(
              controller: _reason,
              enabled: !_saving,
              maxLines: 2,
              decoration: InputDecoration(
                labelText: 'Grund',
                errorText: _reasonError,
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
            const SizedBox(height: 16),
            const Text('Bisherige Korrekturen', style: AppText.label),
            const SizedBox(height: 6),
            FutureBuilder<List<TripCorrection>>(
              future: _history,
              builder: (context, snapshot) {
                final items = snapshot.data;
                if (snapshot.hasError) {
                  return const Text(
                    'Der Verlauf konnte nicht geladen werden.',
                    style: AppText.small,
                  );
                }
                if (items == null) return const SoftProgress.loading();
                if (items.isEmpty) {
                  return const Text(
                    'Noch keine Korrekturen.',
                    style: AppText.small,
                  );
                }
                return Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [for (final item in items) _HistoryEntry(item)],
                );
              },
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
          onPressed: _saving ? null : _save,
          child: const Text('Speichern'),
        ),
      ],
    );
  }
}

class _HistoryEntry extends StatelessWidget {
  const _HistoryEntry(this.item);
  final TripCorrection item;

  @override
  Widget build(BuildContext context) => Padding(
    padding: const EdgeInsets.only(bottom: 8),
    child: Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(
          '${dateDe(item.at)} ${timeDe(item.at)} · ${item.userName}',
          style: AppText.small,
        ),
        Text(
          '${_km(item.oldKm)} → ${_km(item.newKm)} · ${item.reason}',
          style: const TextStyle(fontSize: 12.5),
        ),
      ],
    ),
  );
}
