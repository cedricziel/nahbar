import 'package:flutter/material.dart';

import 'api_client.dart';
import 'app_state.dart';
import 'models.dart';
import 'theme.dart';
import 'widgets.dart';

/// Asks whether to exceed a budget anyway. Returns the reason the user gave,
/// or null when they cancelled.
Future<String?> confirmBudgetOverrun(
  BuildContext context, {
  required int amountCents,
  required int budgetCents,
  String subject = 'Die Rechnung',
  String confirmLabel = 'Trotzdem ausstellen',
}) => showDialog<String>(
  context: context,
  builder: (_) => _BudgetOverrunDialog(
    amountCents: amountCents,
    budgetCents: budgetCents,
    subject: subject,
    confirmLabel: confirmLabel,
  ),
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
  String? overrideReason;
  while (true) {
    try {
      return await state.issueInvoice(
        invoiceId,
        confirmUnsigned: confirmUnsigned,
        confirmAssignment: confirmAssignment,
        overrideReason: overrideReason,
      );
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
        case 'budget_exceeded' when overrideReason == null:
          overrideReason = await confirmBudgetOverrun(
            context,
            amountCents: error.intDetail('totalCents'),
            budgetCents: error.intDetail('budgetCents'),
          );
          if (overrideReason == null) return;
        default:
          rethrow;
      }
    }
  }
});

/// Asks whether to bill visits the client did not sign.
Future<bool> confirmUnsignedVisits(BuildContext context, int count) async =>
    await showDialog<bool>(
      context: context,
      builder: (dialogContext) => AlertDialog(
        title: const Text('Unterschriften fehlen'),
        content: ConstrainedBox(
          constraints: const BoxConstraints(maxWidth: 440),
          child: Text(
            '${einsaetze(count)} ohne Unterschrift der versicherten Person. '
            'Die Pflegekasse kann die Erstattung ablehnen. '
            'Möchtest du die Rechnung trotzdem ausstellen?',
          ),
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(dialogContext, false),
            child: const Text('Abbrechen'),
          ),
          FilledButton(
            onPressed: () => Navigator.pop(dialogContext, true),
            child: const Text('Trotzdem ausstellen'),
          ),
        ],
      ),
    ) ??
    false;

/// Asks whether to bill the payer for a period the Abtretung does not cover.
Future<bool> _confirmUncoveredAssignment(
  BuildContext context,
  String message,
) async =>
    await showDialog<bool>(
      context: context,
      builder: (dialogContext) => AlertDialog(
        title: const Text('Abtretung prüfen'),
        content: ConstrainedBox(
          constraints: const BoxConstraints(maxWidth: 440),
          child: Text(message),
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(dialogContext, false),
            child: const Text('Abbrechen'),
          ),
          FilledButton(
            onPressed: () => Navigator.pop(dialogContext, true),
            child: const Text('An Pflegekasse ausstellen'),
          ),
        ],
      ),
    ) ??
    false;

class _BudgetOverrunDialog extends StatefulWidget {
  const _BudgetOverrunDialog({
    required this.amountCents,
    required this.budgetCents,
    required this.subject,
    required this.confirmLabel,
  });

  final int amountCents;
  final int budgetCents;
  final String subject;
  final String confirmLabel;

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
                '${widget.subject} über ${euro(widget.amountCents, precise: true)} '
                'übersteigt das verfügbare Budget der Leistungsmonate um '
                '${euro(overrun, precise: true)}. Gedeckt sind '
                '${euro(widget.budgetCents, precise: true)}. Bitte begründe die Freigabe.',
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
        FilledButton(
          onPressed: reason.isEmpty
              ? null
              : () => Navigator.pop(context, reason),
          child: Text(widget.confirmLabel),
        ),
      ],
    );
  }
}
