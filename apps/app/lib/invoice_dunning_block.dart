import 'package:material_ui/material_ui.dart';

import 'app_state.dart';
import 'date_time_fields.dart';
import 'models.dart';
import 'form_dialog.dart';
import 'theme.dart';

/// Whether [invoice] can carry a Mahnsperre: it is issued and owes something.
bool canBlockDunning(Invoice invoice) =>
    invoice.status == 'issued' && invoice.openCents > 0;

/// Opens the dialog that blocks [invoice] from dunning.
Future<void> blockDunning(
  BuildContext context,
  AppState state,
  Invoice invoice,
) => showDialog<bool>(
  context: context,
  builder: (_) => DunningBlockDialog(state: state, invoice: invoice),
);

/// Sets a Mahnsperre with a reason and an optional end date. The reason
/// stays with the invoice for staff; letters and the dunning list never show it.
class DunningBlockDialog extends StatefulWidget {
  const DunningBlockDialog({
    super.key,
    required this.state,
    required this.invoice,
  });
  final AppState state;
  final Invoice invoice;

  @override
  State<DunningBlockDialog> createState() => _DunningBlockDialogState();
}

class _DunningBlockDialogState extends State<DunningBlockDialog>
    with SaveFlow<DunningBlockDialog> {
  final _reason = TextEditingController();
  DateTime? _until;

  @override
  void dispose() {
    _reason.dispose();
    super.dispose();
  }

  void _save() {
    final reason = _reason.text.trim();
    final today = DateTime.now();
    final problems = <String, String>{
      if (reason.isEmpty)
        'reason': 'Bitte einen Grund für die Mahnsperre angeben.',
      if (reason.runes.length > 500)
        'reason': 'Der Grund darf höchstens 500 Zeichen lang sein.',
      if (_until != null &&
          _until!.isBefore(DateTime(today.year, today.month, today.day)))
        'until': 'Das Enddatum liegt in der Vergangenheit.',
    };
    submit(
      problems,
      () => widget.state.setDunningBlock(widget.invoice.id, reason, _until),
    );
  }

  @override
  Widget build(BuildContext context) {
    final invoice = widget.invoice;
    final today = DateTime.now();
    return FormDialog(
      title: 'Mahnsperre setzen',
      saveLabel: 'Sperren',
      saving: saving,
      error: error,
      onSave: _save,
      children: [
        Text(
          '${invoice.title} · ${invoice.clientName}',
          style: context.smallText,
        ),
        textField(
          _reason,
          'Grund der Mahnsperre',
          errorText: fieldError('reason'),
        ),
        DateField(
          clearable: true,
          value: _until,
          label: 'Gesperrt bis (optional)',
          valuePrefix: 'Gesperrt bis',
          emptyText: 'Ohne Enddatum',
          icon: Icons.event_busy_outlined,
          firstDate: DateTime(today.year, today.month, today.day),
          lastDate: DateTime(today.year + 3),
          errorText: fieldError('until'),
          onChanged: (d) => setState(() => _until = d),
        ),
        Text(
          'Der Grund ist nur im Rechnungsverlauf sichtbar, nicht im '
          'Mahnschreiben. Bitte keine Gesundheitsdaten eintragen.',
          style: context.smallText,
        ),
      ],
    );
  }
}
