import 'package:material_ui/material_ui.dart';

import 'app_state.dart';
import 'date_time_fields.dart';
import 'models.dart';
import 'form_dialog.dart';
import 'theme.dart';

/// Whether the payment date of [invoice] can still be moved: it is issued and
/// owes something.
bool canMoveDueDate(Invoice invoice) =>
    invoice.status == 'issued' && invoice.openCents > 0;

/// Opens the dialog that moves the payment date of [invoice] to an agreed day.
Future<void> moveDueDate(
  BuildContext context,
  AppState state,
  Invoice invoice,
) => showDialog<bool>(
  context: context,
  builder: (_) => MoveDueDateDialog(state: state, invoice: invoice),
);

/// Moves the payment date to a day agreed with the payer, with an optional
/// note. The invoice PDF keeps the date it was issued with.
class MoveDueDateDialog extends StatefulWidget {
  const MoveDueDateDialog({
    super.key,
    required this.state,
    required this.invoice,
  });
  final AppState state;
  final Invoice invoice;

  @override
  State<MoveDueDateDialog> createState() => _MoveDueDateDialogState();
}

class _MoveDueDateDialogState extends State<MoveDueDateDialog>
    with SaveFlow<MoveDueDateDialog> {
  final _note = TextEditingController();
  late DateTime _date = widget.invoice.dueDate ?? DateTime.now();

  DateTime get _issued {
    final at = widget.invoice.issuedAt ?? DateTime.now();
    return DateTime(at.year, at.month, at.day);
  }

  @override
  void dispose() {
    _note.dispose();
    super.dispose();
  }

  void _save() {
    final note = _note.text.trim();
    final problems = <String, String>{
      if (_date.isBefore(_issued))
        'dueDate': 'Der Zahltermin darf nicht vor dem Ausstellungstag liegen.',
      if (note.runes.length > 500)
        'note': 'Die Notiz darf höchstens 500 Zeichen lang sein.',
    };
    submit(
      problems,
      () => widget.state.moveDueDate(widget.invoice.id, _date, note),
    );
  }

  @override
  Widget build(BuildContext context) {
    final invoice = widget.invoice;
    return FormDialog(
      title: 'Zahltermin verschieben',
      saveLabel: 'Verschieben',
      saving: saving,
      error: error,
      onSave: _save,
      children: [
        Text(
          '${invoice.title} · fällig am ${invoice.dueLabel}',
          style: context.smallText,
        ),
        DateField(
          value: _date,
          label: 'Vereinbarter Zahltermin',
          valuePrefix: 'Zahlung bis',
          icon: Icons.event,
          firstDate: _issued,
          lastDate: DateTime(_issued.year + 3),
          errorText: fieldError('dueDate'),
          onChanged: (d) => setState(() => _date = d ?? _date),
        ),
        textField(_note, 'Notiz (optional)', errorText: fieldError('note')),
        Text(
          'Bitte keine Gesundheitsdaten eintragen. Das PDF der Rechnung '
          'bleibt unverändert.',
          style: context.smallText,
        ),
      ],
    );
  }
}
