import 'package:flutter/material.dart';

import 'app_state.dart';
import 'buttons.dart';
import 'models.dart';
import 'screens/form_dialog.dart';
import 'theme.dart';
import 'widgets.dart';

/// Opens the payment dialog for [invoice]; it books and closes itself.
Future<void> recordPayment(
  BuildContext context,
  AppState state,
  Invoice invoice,
) => showDialog<bool>(
  context: context,
  builder: (_) => PaymentDialog(state: state, invoice: invoice),
);

/// Whether the open rest of [invoice] can be moved onto the next invoice.
bool canCarryOver(Invoice invoice) =>
    invoice.status == 'issued' && invoice.openCents > 0;

/// Asks for confirmation, then books the whole open amount as a carry-over
/// that the next invoice for the same recipient carries.
Future<void> carryOverRest(
  BuildContext context,
  AppState state,
  Invoice invoice,
) async {
  final confirmed = await confirmAction(
    context,
    title: 'Rest auf Folgerechnung übertragen',
    message:
        '${euro(invoice.openCents, precise: true)} von ${invoice.title} '
        'gehen als eigene Position auf die nächste Rechnung. '
        'Diese Rechnung gilt dann als übertragen und wird nicht gemahnt.',
    confirmLabel: 'Übertragen',
  );
  if (!confirmed || !context.mounted) return;
  await runApiAction(context, () => state.carryOver(invoice.id));
}

/// Books a payment, a cut by the payer, or both, against an issued invoice.
/// The amount starts as the open amount, so a full payment is one click.
class PaymentDialog extends StatefulWidget {
  const PaymentDialog({super.key, required this.state, required this.invoice});
  final AppState state;
  final Invoice invoice;

  @override
  State<PaymentDialog> createState() => _PaymentDialogState();
}

class _PaymentDialogState extends State<PaymentDialog>
    with SaveFlow<PaymentDialog> {
  late final _amount = TextEditingController(
    text: decimalText(widget.invoice.openCents / 100),
  );
  final _reference = TextEditingController();
  final _cut = TextEditingController();
  final _reason = TextEditingController();
  var _date = DateTime.now();
  var _method = 'ueberweisung';
  var _withCut = false;

  @override
  void dispose() {
    for (final c in [_amount, _reference, _cut, _reason]) {
      c.dispose();
    }
    super.dispose();
  }

  void _save() {
    final open = widget.invoice.openCents;
    final payment = _amount.text.trim().isEmpty ? 0 : parseCents(_amount.text);
    final cut = _withCut ? parseCents(_cut.text) : 0;
    final reason = _reason.text.trim();
    final problems = <String, String>{
      if (payment == null) 'amount': 'Bitte einen gültigen Betrag angeben.',
      if (cut == null) 'cut': 'Bitte einen gültigen Betrag angeben.',
      if (_withCut && cut != null && cut > 0 && reason.isEmpty)
        'reason': 'Bitte einen Grund für die Kürzung angeben.',
    };
    if (problems.isEmpty) {
      final booked = payment! + cut!;
      if (booked <= 0) {
        problems['amount'] = 'Bitte einen Betrag größer als 0 € angeben.';
      } else if (booked > open) {
        problems['amount'] =
            'Höchstens ${euro(open, precise: true)} sind offen.';
      }
    }
    submit(
      problems,
      () => widget.state.bookPayment(
        widget.invoice.id,
        PaymentEntry(
          date: _date,
          paymentCents: payment ?? 0,
          method: _method,
          reference: _reference.text.trim(),
          cutCents: cut ?? 0,
          cutReason: reason,
        ),
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final invoice = widget.invoice;
    return FormDialog(
      title: 'Zahlung erfassen',
      saveLabel: 'Buchen',
      saving: saving,
      error: error,
      onSave: _save,
      children: [
        Text(
          '${invoice.title} · ${euro(invoice.openCents, precise: true)} offen '
          'von ${euro(invoice.totalCents, precise: true)}',
          style: context.smallText,
        ),
        textField(
          _amount,
          'Gezahlter Betrag (€)',
          errorText: fieldError('amount'),
          keyboard: const TextInputType.numberWithOptions(decimal: true),
        ),
        DateField(
          clearable: true,
          value: _date,
          label: 'Zahlungsdatum',
          valuePrefix: 'Gezahlt am',
          icon: Icons.event,
          onChanged: (d) => setState(() => _date = d ?? DateTime.now()),
        ),
        dropdownField<String>(
          label: 'Zahlungsweg',
          value: _method,
          options: paymentMethodLabels,
          onChanged: (v) => setState(() => _method = v ?? _method),
        ),
        textField(_reference, 'Verwendungszweck (optional)'),
        SwitchListTile(
          contentPadding: EdgeInsets.zero,
          value: _withCut,
          onChanged: (v) => setState(() {
            _withCut = v;
            if (v && _cut.text.isEmpty) {
              final paid = parseCents(_amount.text) ?? 0;
              final rest = invoice.openCents - paid;
              _cut.text = decimalText((rest > 0 ? rest : 0) / 100);
            }
          }),
          title: const Text('Kostenträger hat gekürzt'),
          subtitle: Text(
            'Die Kürzung mindert die Forderung und den Budgetverbrauch.',
            style: context.smallText,
          ),
        ),
        if (_withCut) ...[
          textField(
            _cut,
            'Gekürzter Betrag (€)',
            errorText: fieldError('cut'),
            keyboard: const TextInputType.numberWithOptions(decimal: true),
          ),
          textField(
            _reason,
            'Grund der Kürzung',
            errorText: fieldError('reason'),
          ),
          Text(
            'Bitte keine Gesundheitsdaten eintragen.',
            style: context.smallText,
          ),
        ],
      ],
    );
  }
}

/// Paid, cut and open amounts of an invoice with its bookings. Users who may
/// book payments can delete a wrong booking.
class InvoicePaymentsCard extends StatelessWidget {
  const InvoicePaymentsCard({
    super.key,
    required this.state,
    required this.invoice,
    required this.canEdit,
  });
  final AppState state;
  final Invoice invoice;
  final bool canEdit;

  Future<void> _delete(BuildContext context, InvoicePayment payment) async {
    final confirmed = await confirmAction(
      context,
      title: '${payment.label} löschen',
      message:
          '${payment.label} über ${euro(payment.amountCents, precise: true)} '
          'vom ${dateDe(payment.date)} löschen? Der offene Betrag steigt entsprechend.',
      confirmLabel: 'Löschen',
    );
    if (!confirmed || !context.mounted) return;
    await runApiAction(
      context,
      () => state.deletePayment(invoice.id, payment.id),
    );
  }

  @override
  Widget build(BuildContext context) {
    final canDelete = canEdit && invoice.status != 'cancelled';
    return SectionCard(
      title: 'Zahlungen',
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          _Amount('Gezahlt', invoice.paidCents),
          if (invoice.cutCents > 0) _Amount('Gekürzt', invoice.cutCents),
          if (invoice.carriedCents > 0)
            _Amount('Übertragen', invoice.carriedCents),
          _Amount('Offen', invoice.openCents, strong: true),
          if (invoice.payments.isNotEmpty) const Divider(height: 20),
          for (final p in invoice.payments)
            Padding(
              padding: const EdgeInsets.symmetric(vertical: 4),
              child: Row(
                children: [
                  Expanded(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Text(
                          '${p.label} · ${dateDe(p.date)}',
                          style: context.labelText.copyWith(
                            color: context.colors.ink,
                          ),
                        ),
                        if (p.details.isNotEmpty)
                          Text(
                            p.details,
                            style: context.smallText,
                            overflow: TextOverflow.ellipsis,
                          ),
                      ],
                    ),
                  ),
                  Text(
                    euro(p.amountCents, precise: true),
                    style: context.labelText.copyWith(
                      color: context.colors.ink,
                    ),
                  ),
                  if (canDelete)
                    AppIconButton(
                      tooltip: '${p.label} löschen',
                      size: ButtonSize.small,
                      tone: ButtonTone.destructive,
                      onPressed: () => _delete(context, p),
                      icon: Icons.delete_outline,
                    ),
                ],
              ),
            ),
        ],
      ),
    );
  }
}

class _Amount extends StatelessWidget {
  const _Amount(this.label, this.cents, {this.strong = false});
  final String label;
  final int cents;
  final bool strong;

  @override
  Widget build(BuildContext context) => Padding(
    padding: const EdgeInsets.symmetric(vertical: 3),
    child: Row(
      children: [
        Expanded(child: Text(label, style: context.smallText)),
        Text(
          euro(cents, precise: true),
          style: strong
              ? context.labelText.copyWith(
                  color: context.colors.teal,
                  fontWeight: FontWeight.w800,
                )
              : context.labelText.copyWith(color: context.colors.ink),
        ),
      ],
    ),
  );
}
