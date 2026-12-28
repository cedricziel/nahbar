import 'package:flutter/foundation.dart' show listEquals;
import 'package:material_ui/material_ui.dart';

import '../api_client.dart';
import '../app_state.dart';
import '../buttons.dart';
import '../theme.dart';
import '../widgets.dart';

const _levelLabels = ['Zahlungserinnerung', '1. Mahnung', '2. Mahnung'];
const _maxFeeCents = 100000;

String _feeText(int cents) =>
    (cents / 100).toStringAsFixed(2).replaceAll('.', ',');

int? _parseFee(String text) {
  final euros = double.tryParse(text.trim().replaceAll(',', '.'));
  if (euros == null) return null;
  final cents = (euros * 100).round();
  return cents < 0 || cents > _maxFeeCents ? null : cents;
}

/// The fee charged per dunning level. Office staff edit it; a change applies
/// to the next escalation only.
class DunningFeesCard extends StatefulWidget {
  const DunningFeesCard({super.key, this.state});

  /// Defaults to the global app state.
  final AppState? state;

  @override
  State<DunningFeesCard> createState() => _DunningFeesCardState();
}

class _DunningFeesCardState extends State<DunningFeesCard> {
  late final AppState _app = widget.state ?? appState;
  final _controllers = [for (final _ in _levelLabels) TextEditingController()];
  List<int> _shown = const [];
  List<String?> _errors = List.filled(_levelLabels.length, null);
  String? _failure;
  bool _saved = false;
  bool _saving = false;

  bool get _canEdit => !_app.connected || _app.can('mahnwesen.einstellen');

  @override
  void initState() {
    super.initState();
    _app.addListener(_syncFromState);
    _syncFromState();
  }

  @override
  void dispose() {
    _app.removeListener(_syncFromState);
    for (final c in _controllers) {
      c.dispose();
    }
    super.dispose();
  }

  /// Shows the fees the state holds, e.g. after they finished loading.
  void _syncFromState() {
    final fees = _app.dunningFees;
    if (fees.length != _controllers.length || listEquals(fees, _shown)) return;
    _shown = List.of(fees);
    for (var i = 0; i < fees.length; i++) {
      _controllers[i].text = _feeText(fees[i]);
    }
  }

  Future<void> _save() async {
    final fees = [for (final c in _controllers) _parseFee(c.text)];
    setState(() {
      _saved = false;
      _failure = null;
      _errors = [
        for (final fee in fees)
          fee == null
              ? 'Bitte einen Betrag zwischen 0,00 und 1.000,00 € angeben.'
              : null,
      ];
    });
    if (fees.contains(null)) return;
    setState(() => _saving = true);
    try {
      await _app.setDunningFees(fees.cast<int>());
      if (mounted) setState(() => _saved = true);
    } on ApiError catch (error) {
      if (mounted) setState(() => _failure = error.message);
    } finally {
      if (mounted) setState(() => _saving = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    return SectionCard(
      title: 'Mahngebühren',
      subtitle:
          'Gebühr je Stufe. Eine Änderung gilt für die nächste Mahnung; '
          'bereits erhobene Gebühren bleiben unverändert. Öffentliche '
          'Kostenträger wie Pflegekasse und Sozialamt zahlen keine Gebühren.',
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          for (var i = 0; i < _controllers.length; i++) ...[
            if (i > 0) const SizedBox(height: 10),
            TextField(
              controller: _controllers[i],
              enabled: _canEdit && !_saving,
              keyboardType: const TextInputType.numberWithOptions(
                decimal: true,
              ),
              decoration: InputDecoration(
                labelText: _levelLabels[i],
                suffixText: '€',
                errorText: _errors[i],
              ),
            ),
          ],
          if (_failure != null) ...[
            const SizedBox(height: 10),
            Text(
              _failure!,
              style: TextStyle(fontSize: 12.5, color: context.colors.rose),
            ),
          ],
          if (_saved) ...[
            const SizedBox(height: 10),
            Text('Mahngebühren gespeichert.', style: context.smallText),
          ],
          if (_canEdit) ...[
            const SizedBox(height: 14),
            Align(
              alignment: Alignment.centerLeft,
              child: AppButton.primary(
                onPressed: _save,
                label: 'Speichern',
                busy: _saving,
              ),
            ),
          ],
        ],
      ),
    );
  }
}
