import 'package:material_ui/material_ui.dart';

import '../app_state.dart';
import '../buttons.dart';
import '../form_dialog.dart';
import '../models.dart';
import '../theme.dart';
import '../widgets.dart';

/// How the tenant numbers new clients. Whoever may manage the tenant edits it.
class ClientNumbersCard extends StatefulWidget {
  const ClientNumbersCard({super.key, this.state});

  /// Defaults to the global app state.
  final AppState? state;

  @override
  State<ClientNumbersCard> createState() => _ClientNumbersCardState();
}

class _ClientNumbersCardState extends State<ClientNumbersCard> {
  late final AppState _app = widget.state ?? appState;
  late Future<ClientNumberFormat> _format = _app.clientNumberFormat();

  Future<void> _edit(ClientNumberFormat format) async {
    final saved = await showDialog<bool>(
      context: context,
      builder: (_) => _FormatDialog(state: _app, format: format),
    );
    if (saved == true && mounted) {
      setState(() {
        _format = _app.clientNumberFormat();
      });
    }
  }

  @override
  Widget build(BuildContext context) => SectionCard(
    title: 'Kundennummern',
    subtitle:
        'Jeder neue Kunde erhält automatisch die nächste Nummer. '
        'Vergebene Nummern bleiben gleich.',
    child: FutureBuilder<ClientNumberFormat>(
      future: _format,
      builder: (context, snapshot) {
        if (snapshot.hasError) {
          return Text(
            'Die Einstellung konnte nicht geladen werden.',
            style: context.smallText,
          );
        }
        final format = snapshot.data;
        if (format == null) return const SoftProgress.loading();
        return Material(
          type: MaterialType.transparency,
          child: ListTile(
            contentPadding: EdgeInsets.zero,
            title: const Text('Nächste Kundennummer'),
            subtitle: Text(format.example),
            trailing: _app.can('mandant.verwalten')
                ? AppIconButton(
                    tooltip: 'Kundennummern einstellen',
                    icon: Icons.edit_outlined,
                    size: ButtonSize.small,
                    onPressed: () => _edit(format),
                  )
                : null,
          ),
        );
      },
    ),
  );
}

class _FormatDialog extends StatefulWidget {
  const _FormatDialog({required this.state, required this.format});

  final AppState state;
  final ClientNumberFormat format;

  @override
  State<_FormatDialog> createState() => _FormatDialogState();
}

class _FormatDialogState extends State<_FormatDialog>
    with SaveFlow<_FormatDialog> {
  late final prefix = TextEditingController(text: widget.format.prefix);
  late final next = TextEditingController(text: '${widget.format.nextNumber}');
  late final digits = TextEditingController(text: '${widget.format.digits}');

  @override
  void dispose() {
    prefix.dispose();
    next.dispose();
    digits.dispose();
    super.dispose();
  }

  int? get _next => int.tryParse(next.text.trim());
  int? get _digits => int.tryParse(digits.text.trim());

  bool get _digitsValid => _digits != null && _digits! >= 1 && _digits! <= 9;

  ClientNumberFormat get _entered => ClientNumberFormat(
    prefix: prefix.text.trim(),
    nextNumber: _next!,
    digits: _digits!,
  );

  Future<void> save() => submit({
    if (_next == null || _next! < 1)
      'nextNumber': 'Gib eine ganze Zahl ab 1 an.',
    if (!_digitsValid) 'digits': 'Gib 1 bis 9 Stellen an.',
  }, () => widget.state.setClientNumberFormat(_entered));

  @override
  Widget build(BuildContext context) => FormDialog(
    title: 'Kundennummern',
    saveLabel: 'Speichern',
    saving: saving,
    onSave: save,
    error: error,
    children: [
      textField(
        prefix,
        'Vorsatz (freiwillig)',
        errorText: fieldError('prefix'),
      ),
      textField(
        next,
        'Nächste Zahl',
        errorText: fieldError('nextNumber'),
        keyboard: TextInputType.number,
      ),
      textField(
        digits,
        'Mindestens so viele Stellen',
        errorText: fieldError('digits'),
        keyboard: TextInputType.number,
      ),
      ListenableBuilder(
        listenable: Listenable.merge([prefix, next, digits]),
        builder: (context, _) => Text(
          _next == null || !_digitsValid
              ? 'Neue Kunden erhalten die Nummer in diesem Format.'
              : 'Der nächste Kunde erhält ${_entered.example}.',
          style: context.smallText,
        ),
      ),
    ],
  );
}
