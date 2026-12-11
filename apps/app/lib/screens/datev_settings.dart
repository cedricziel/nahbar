import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

import '../api_client.dart';
import '../app_state.dart';
import '../buttons.dart';
import '../models.dart';
import '../theme.dart';
import '../widgets.dart';

/// One number of the DATEV batch with the range the API accepts, in the
/// order of [DatevSettings.values].
typedef _Field = ({String label, int min, int max, String error});

const List<_Field> _fields = [
  (
    label: 'Beraternummer',
    min: 1001,
    max: 9999999,
    error: 'Bitte eine Zahl zwischen 1001 und 9999999 angeben.',
  ),
  (
    label: 'Mandantennummer',
    min: 1,
    max: 99999,
    error: 'Bitte eine Zahl zwischen 1 und 99999 angeben.',
  ),
  (
    label: 'Erlöskonto',
    min: 1000,
    max: 9999,
    error: 'Bitte ein vierstelliges Konto angeben.',
  ),
  (
    label: 'Debitorenkonto',
    min: 10000,
    max: 99999,
    error: 'Bitte ein fünfstelliges Konto angeben.',
  ),
];

/// Beraternummer, Mandantennummer and accounts of the DATEV posting batch.
/// Users with `buchhaltung.einstellen` edit them; the next export uses them.
class DatevSettingsCard extends StatefulWidget {
  const DatevSettingsCard({super.key, this.state});

  /// Defaults to the global app state.
  final AppState? state;

  @override
  State<DatevSettingsCard> createState() => _DatevSettingsCardState();
}

class _DatevSettingsCardState extends State<DatevSettingsCard> {
  late final AppState _app = widget.state ?? appState;
  final _controllers = [for (final _ in _fields) TextEditingController()];
  DatevSettings? _shown;
  List<String?> _errors = List.filled(_fields.length, null);
  String? _failure;
  bool _saved = false;
  bool _saving = false;

  bool get _canEdit => !_app.connected || _app.can('buchhaltung.einstellen');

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

  /// Shows the numbers the state holds, e.g. after they finished loading.
  void _syncFromState() {
    final settings = _app.datevSettings;
    if (identical(settings, _shown)) return;
    _shown = settings;
    final values = settings.values;
    for (var i = 0; i < values.length; i++) {
      _controllers[i].text = '${values[i]}';
    }
  }

  Future<void> _save() async {
    final values = [
      for (var i = 0; i < _fields.length; i++)
        switch (int.tryParse(_controllers[i].text.trim())) {
          final v? when v >= _fields[i].min && v <= _fields[i].max => v,
          _ => null,
        },
    ];
    setState(() {
      _saved = false;
      _failure = null;
      _errors = [
        for (var i = 0; i < _fields.length; i++)
          values[i] == null ? _fields[i].error : null,
      ];
    });
    if (values.contains(null)) return;
    setState(() => _saving = true);
    try {
      await _app.setDatevSettings(DatevSettings.fromValues(values.cast<int>()));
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
      title: 'DATEV-Export',
      subtitle:
          'Nummern aus der DATEV-Kanzlei. Eine Änderung gilt für den '
          'nächsten Export.',
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          for (var i = 0; i < _fields.length; i++) ...[
            if (i > 0) const SizedBox(height: 10),
            TextField(
              controller: _controllers[i],
              enabled: _canEdit && !_saving,
              keyboardType: TextInputType.number,
              inputFormatters: [FilteringTextInputFormatter.digitsOnly],
              decoration: InputDecoration(
                labelText: _fields[i].label,
                errorText: _errors[i],
              ),
            ),
          ],
          if (_failure != null) ...[
            const SizedBox(height: 10),
            Text(
              _failure!,
              style: AppText.small.copyWith(color: NahbarColors.rose),
            ),
          ],
          if (_saved) ...[
            const SizedBox(height: 10),
            const Text(
              'DATEV-Einstellungen gespeichert.',
              style: AppText.small,
            ),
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
