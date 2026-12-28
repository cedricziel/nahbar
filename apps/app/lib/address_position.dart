import 'package:material_ui/material_ui.dart';

import 'app_state.dart';
import 'buttons.dart';
import 'form_dialog.dart';
import 'models.dart';
import 'theme.dart';
import 'widgets.dart';

/// Whether the position of the address of [owner] is known, and the action to
/// set it. An unknown position is a warning that names what it does to the
/// trips; a known one is a plain row. Empty while [status] is null.
class AddressPosition extends StatelessWidget {
  const AddressPosition({
    super.key,
    required this.owner,
    required this.status,
    this.id = '',
    this.state,
  });

  final PositionOwner owner;
  final PositionStatus? status;

  /// The client or employee; empty for the tenant.
  final String id;

  /// Defaults to the global app state.
  final AppState? state;

  @override
  Widget build(BuildContext context) {
    final status = this.status;
    if (status == null) return const SizedBox.shrink();
    final app = state ?? appState;
    void open() => showDialog<bool>(
      context: context,
      builder: (_) => AddressPositionDialog(owner: owner, id: id, state: app),
    );
    final canEdit = app.can(owner.permission);
    if (status.known) {
      return InfoRow(
        label: 'Position der Anschrift',
        value: status.label,
        icon: Icons.my_location_outlined,
        trailing: canEdit
            ? AppIconButton(
                icon: Icons.edit_outlined,
                tooltip: 'Position ändern',
                onPressed: open,
              )
            : null,
      );
    }
    return Padding(
      padding: const EdgeInsets.symmetric(vertical: AppSpacing.sm),
      child: WarningNotice(
        '${status.hint} ${owner.consequence}',
        title: status.label,
        icon: Icons.wrong_location_outlined,
        action: canEdit
            ? AppButton.tertiary(
                label: 'Position setzen',
                size: ButtonSize.small,
                onPressed: open,
              )
            : null,
      ),
    );
  }
}

enum _Way { nearby, coordinates, automatic }

/// Reads coordinates as map services copy them: "51.3951, 8.0641", also with
/// decimal commas. Null unless [text] holds exactly two numbers.
({double lat, double lng})? parseCoordinates(String text) {
  final numbers = RegExp(r'-?\d+[.,]\d+').allMatches(text).toList();
  if (numbers.length != 2) return null;
  double read(Match match) => double.parse(match[0]!.replaceFirst(',', '.'));
  return (lat: read(numbers.first), lng: read(numbers.last));
}

/// Sets the position of an address by hand or returns it to the lookup.
class AddressPositionDialog extends StatefulWidget {
  const AddressPositionDialog({
    super.key,
    required this.owner,
    this.id = '',
    this.state,
  });

  final PositionOwner owner;
  final String id;
  final AppState? state;

  @override
  State<AddressPositionDialog> createState() => _AddressPositionDialogState();
}

class _AddressPositionDialogState extends State<AddressPositionDialog>
    with SaveFlow<AddressPositionDialog> {
  final _street = TextEditingController();
  final _zip = TextEditingController();
  final _city = TextEditingController();
  final _coordinates = TextEditingController();
  _Way _way = _Way.nearby;

  @override
  void dispose() {
    for (final controller in [_street, _zip, _city, _coordinates]) {
      controller.dispose();
    }
    super.dispose();
  }

  void _save() {
    final point = parseCoordinates(_coordinates.text);
    final problems = switch (_way) {
      _Way.nearby => {
        if (_street.text.trim().isEmpty) 'street': 'Pflichtfeld',
        if (_city.text.trim().isEmpty) 'city': 'Pflichtfeld',
      },
      _Way.coordinates => {
        if (point == null)
          'coordinates': 'Gib Breite und Länge an, z. B. 51.3951, 8.0641.',
      },
      _Way.automatic => <String, String>{},
    };
    submit(
      problems,
      () => (widget.state ?? appState).setPosition(
        widget.owner,
        widget.id,
        switch (_way) {
          _Way.nearby => {
            'street': _street.text.trim(),
            'zip': _zip.text.trim(),
            'city': _city.text.trim(),
          },
          _Way.coordinates => {'lat': point!.lat, 'lng': point.lng},
          _Way.automatic => {'automatic': true},
        },
      ),
    );
  }

  String? get _streetError {
    final reason = PositionStatus.parse(serverError?.fields['street']);
    return switch (reason) {
      PositionStatus.ambiguous => 'Diese Adresse ist auch mehrdeutig.',
      PositionStatus.outside => 'Diese Adresse liegt außerhalb von NRW.',
      PositionStatus.open => 'Das Adressverzeichnis ist noch nicht geladen.',
      PositionStatus.notFound => 'Diese Adresse steht nicht im Verzeichnis.',
      _ => fieldError('street'),
    };
  }

  @override
  Widget build(BuildContext context) => FormDialog(
    title: 'Position setzen',
    saveLabel: 'Speichern',
    saving: saving,
    error: error,
    onSave: _save,
    children: [
      Text(
        'Die Position dient der Berechnung der Fahrten. Die Anschrift bleibt '
        'unverändert.',
        style: context.smallText,
      ),
      dropdownField<_Way>(
        label: 'Position bestimmen über',
        value: _way,
        options: const {
          _Way.nearby: 'Adresse in der Nähe',
          _Way.coordinates: 'Koordinaten',
          _Way.automatic: 'Neue Suche nach der Anschrift',
        },
        onChanged: saving
            ? null
            : (way) => setState(() {
                _way = way ?? _way;
                localProblems = {};
                serverError = null;
                error = null;
              }),
      ),
      ...switch (_way) {
        _Way.nearby => [
          textField(
            _street,
            'Straße und Hausnummer',
            errorText: _streetError,
            enabled: !saving,
          ),
          textField(
            _zip,
            'PLZ',
            keyboard: TextInputType.number,
            enabled: !saving,
          ),
          textField(
            _city,
            'Ort',
            errorText: fieldError('city'),
            enabled: !saving,
          ),
        ],
        _Way.coordinates => [
          textField(
            _coordinates,
            'Breite, Länge',
            errorText: fieldError('coordinates'),
            enabled: !saving,
          ),
        ],
        _Way.automatic => [
          Text(
            'Nahbar sucht die Anschrift erneut im Adressverzeichnis. Eine von '
            'Hand gesetzte Position geht dabei verloren.',
            style: context.smallText,
          ),
        ],
      },
    ],
  );
}
