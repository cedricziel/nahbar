import 'package:flutter/material.dart';

import 'api_client.dart';
import 'app_state.dart';
import 'models.dart';
import 'theme.dart';
import 'widgets.dart';

/// How the user resolved an invoice over budget: [split] bills the covered
/// part to the payer and the rest to the client, otherwise [reason] justifies
/// issuing it in full.
typedef BudgetOverrunChoice = ({bool split, String reason});

/// Asks whether to split an invoice over budget or to exceed the budget with
/// a reason. Returns null when the user cancelled. Without any budget left
/// there is nothing to split.
Future<BudgetOverrunChoice?> confirmBudgetOverrun(
  BuildContext context, {
  required int amountCents,
  required int budgetCents,
}) => showDialog<BudgetOverrunChoice>(
  context: context,
  builder: (_) =>
      _BudgetOverrunDialog(amountCents: amountCents, budgetCents: budgetCents),
);

/// Issues the draft. When the API asks for a confirmation, for visits the
/// client did not sign, a period the Abtretung does not cover or for
/// exceeding the budget, asks the user and issues again with what they
/// confirmed.
Future<bool> issueInvoiceConfirming(
  BuildContext context,
  AppState state,
  String invoiceId,
) => runApiAction(context, () async {
  var confirmUnsigned = false;
  var confirmAssignment = false;
  BudgetOverrunChoice? overrun;
  while (true) {
    try {
      await state.issueInvoice(
        invoiceId,
        confirmUnsigned: confirmUnsigned,
        confirmAssignment: confirmAssignment,
        splitBudget: overrun?.split ?? false,
        overrideReason: overrun == null || overrun.split
            ? null
            : overrun.reason,
      );
      if ((overrun?.split ?? false) && context.mounted) {
        _announceSplit(context, state, invoiceId);
      }
      return;
    } on ApiError catch (error) {
      if (!context.mounted) rethrow;
      switch (error.reason) {
        case 'unsigned_visits' when !confirmUnsigned:
          confirmUnsigned = await confirmUnsignedVisits(
            context,
            error.intDetail('unsignedCount'),
          );
          if (!confirmUnsigned) return;
        case 'assignment_not_covered' when !confirmAssignment:
          confirmAssignment = await _confirmUncoveredAssignment(
            context,
            error.message,
          );
          if (!confirmAssignment) return;
        case 'budget_exceeded' when overrun == null:
          overrun = await confirmBudgetOverrun(
            context,
            amountCents: error.intDetail('totalCents'),
            budgetCents: error.intDetail('budgetCents'),
          );
          if (overrun == null) return;
        default:
          rethrow;
      }
    }
  }
});

/// Names both invoices a split produced.
void _announceSplit(BuildContext context, AppState state, String invoiceId) {
  final issued = state.invoices.firstWhere((i) => i.id == invoiceId);
  ScaffoldMessenger.of(context).showSnackBar(
    SnackBar(
      content: Text(
        '${issued.number} geht an ${issued.payerName}, '
        '${issued.splitInvoiceNumber} berechnet den Rest privat.',
      ),
    ),
  );
}

/// Asks whether to bill visits the client did not sign.
Future<bool> confirmUnsignedVisits(BuildContext context, int count) =>
    confirmAction(
      context,
      title: 'Unterschriften fehlen',
      message:
          '${einsaetze(count)} ohne Unterschrift der versicherten Person. '
          'Die Pflegekasse kann die Erstattung ablehnen. '
          'Möchtest du die Rechnung trotzdem ausstellen?',
      confirmLabel: 'Trotzdem ausstellen',
    );

/// Asks whether to bill the payer for a period the Abtretung does not cover.
Future<bool> _confirmUncoveredAssignment(
  BuildContext context,
  String message,
) => confirmAction(
  context,
  title: 'Abtretung prüfen',
  message: message,
  confirmLabel: 'An Pflegekasse ausstellen',
);

class _BudgetOverrunDialog extends StatefulWidget {
  const _BudgetOverrunDialog({
    required this.amountCents,
    required this.budgetCents,
  });

  final int amountCents;
  final int budgetCents;

  @override
  State<_BudgetOverrunDialog> createState() => _BudgetOverrunDialogState();
}

class _BudgetOverrunDialogState extends State<_BudgetOverrunDialog> {
  final _reason = TextEditingController();

  @override
  void dispose() {
    _reason.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final reason = _reason.text.trim();
    final overrun = widget.amountCents - widget.budgetCents;
    final canSplit = widget.budgetCents > 0;
    return AlertDialog(
      title: const Text('Budget überschritten'),
      content: ConstrainedBox(
        constraints: const BoxConstraints(maxWidth: 440),
        child: SingleChildScrollView(
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(
                'Die Rechnung über ${euro(widget.amountCents, precise: true)} '
                'übersteigt das verfügbare Budget der Leistungsmonate um '
                '${euro(overrun, precise: true)}. Gedeckt sind '
                '${euro(widget.budgetCents, precise: true)}.',
              ),
              if (canSplit) ...[
                const SizedBox(height: 8),
                const Text(
                  'Aufteilen stellt den gedeckten Teil an die Pflegekasse aus '
                  'und den Rest als zweite, verknüpfte Rechnung an die '
                  'versicherte Person.',
                  style: AppText.small,
                ),
              ],
              const SizedBox(height: 8),
              const Text(
                'Oder gib die ganze Rechnung mit Begründung frei.',
                style: AppText.small,
              ),
              const SizedBox(height: 12),
              TextField(
                controller: _reason,
                autofocus: true,
                maxLines: 2,
                onChanged: (_) => setState(() {}),
                decoration: const InputDecoration(
                  labelText: 'Begründung',
                  hintText: 'z. B. zusätzliche Begleitung',
                ),
              ),
              const SizedBox(height: 10),
              const Text(
                'Die Freigabe wird mit deinem Namen und der Begründung im Audit-Trail protokolliert.',
                style: AppText.small,
              ),
            ],
          ),
        ),
      ),
      actions: [
        TextButton(
          onPressed: () => Navigator.pop(context),
          child: const Text('Abbrechen'),
        ),
        if (canSplit)
          FilledButton.tonal(
            onPressed: () => Navigator.pop(context, (split: true, reason: '')),
            child: const Text('Aufteilen'),
          ),
        FilledButton(
          onPressed: reason.isEmpty
              ? null
              : () => Navigator.pop(context, (split: false, reason: reason)),
          child: const Text('Trotzdem ausstellen'),
        ),
      ],
    );
  }
}
