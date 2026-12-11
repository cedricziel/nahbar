import 'package:flutter/material.dart';

import 'api_client.dart';
import 'app_state.dart';
import 'buttons.dart';
import 'models.dart';
import 'screens/form_dialog.dart';
import 'theme.dart';
import 'widgets.dart';

/// The carry-over and the use at other providers the office entered for a
/// client's account of [year]. Users who may edit clients add and delete them.
class BudgetAdjustmentsSection extends StatefulWidget {
  const BudgetAdjustmentsSection({
    super.key,
    required this.state,
    required this.clientId,
    required this.year,
  });
  final AppState state;
  final String clientId;
  final int year;

  @override
  State<BudgetAdjustmentsSection> createState() =>
      _BudgetAdjustmentsSectionState();
}

class _BudgetAdjustmentsSectionState extends State<BudgetAdjustmentsSection> {
  List<BudgetAdjustment> _adjustments = const [];
  String? _loadError;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    try {
      _show(await widget.state.budgetAdjustments(widget.clientId, widget.year));
    } on ApiError catch (error) {
      if (mounted) setState(() => _loadError = error.message);
    }
  }

  void _show(List<BudgetAdjustment> adjustments) {
    if (mounted) setState(() => _adjustments = adjustments);
  }

  BudgetAdjustment? get _carryOver =>
      _adjustments.where((a) => a.isCarryOver).firstOrNull;

  Future<void> _edit(BudgetAdjustment template) => showDialog<bool>(
    context: context,
    builder: (_) => _AdjustmentDialog(
      template: template,
      save: (a) =>
          widget.state.addBudgetAdjustment(widget.clientId, a).then(_show),
    ),
  );

  Future<void> _delete(BudgetAdjustment a) async {
    final confirmed = await confirmAction(
      context,
      title: 'Eintrag löschen',
      message:
          '${a.label} über ${euro(a.amountCents, precise: true)} löschen? '
          'Das Budgetkonto wird neu berechnet.',
      confirmLabel: 'Löschen',
    );
    if (!confirmed || !mounted) return;
    await runApiAction(
      context,
      () => widget.state
          .deleteBudgetAdjustment(widget.clientId, a.id)
          .then(_show),
    );
  }

  @override
  Widget build(BuildContext context) {
    final canEdit = widget.state.can('klienten.bearbeiten');
    if (_adjustments.isEmpty && !canEdit) return const SizedBox.shrink();
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        const Divider(height: 24),
        Text('Übertrag und Fremdnutzung', style: context.labelText),
        const SizedBox(height: 4),
        if (_loadError case final message?)
          Text(message, style: context.smallText)
        else if (_adjustments.isEmpty)
          Text(
            'Kein Übertrag und keine Nutzung bei anderen Anbietern erfasst.',
            style: context.smallText,
          ),
        for (final a in _adjustments)
          Row(
            children: [
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(
                      a.label,
                      style: context.labelText.copyWith(
                        color: context.colors.ink,
                      ),
                    ),
                    if (a.note.isNotEmpty)
                      Text(
                        a.note,
                        style: context.smallText,
                        overflow: TextOverflow.ellipsis,
                      ),
                  ],
                ),
              ),
              Text(
                euro(a.amountCents, precise: true),
                style: context.labelText.copyWith(color: context.colors.ink),
              ),
              if (canEdit)
                AppIconButton(
                  tooltip: 'Eintrag löschen',
                  size: ButtonSize.small,
                  tone: ButtonTone.destructive,
                  onPressed: () => _delete(a),
                  icon: Icons.delete_outline,
                ),
            ],
          ),
        if (canEdit) ...[
          const SizedBox(height: 8),
          Wrap(
            spacing: 8,
            runSpacing: 8,
            children: [
              AppButton.secondary(
                onPressed: () => _edit(
                  _carryOver ??
                      BudgetAdjustment(
                        kind: 'carry_over',
                        year: widget.year,
                        amountCents: 0,
                      ),
                ),
                icon: Icons.redo,
                label: 'Übertrag festlegen',
              ),
              AppButton.secondary(
                onPressed: () => _edit(
                  BudgetAdjustment(
                    kind: 'external_use',
                    year: widget.year,
                    date: DateTime.now(),
                    amountCents: 0,
                  ),
                ),
                icon: Icons.storefront_outlined,
                label: 'Fremdnutzung erfassen',
              ),
            ],
          ),
        ],
      ],
    );
  }
}

/// Enters a carry-over or a use at another provider, starting from
/// [template].
class _AdjustmentDialog extends StatefulWidget {
  const _AdjustmentDialog({required this.template, required this.save});
  final BudgetAdjustment template;
  final Future<void> Function(BudgetAdjustment) save;

  @override
  State<_AdjustmentDialog> createState() => _AdjustmentDialogState();
}

class _AdjustmentDialogState extends State<_AdjustmentDialog>
    with SaveFlow<_AdjustmentDialog> {
  late final _amount = TextEditingController(
    text: widget.template.amountCents == 0
        ? ''
        : decimalText(widget.template.amountCents / 100),
  );
  late final _note = TextEditingController(text: widget.template.note);
  late var _fund = widget.template.fund;
  late var _date = widget.template.date;

  bool get _carryOver => widget.template.isCarryOver;

  @override
  void dispose() {
    _amount.dispose();
    _note.dispose();
    super.dispose();
  }

  void _save() {
    final cents = parseCents(_amount.text);
    submit(
      {
        if (cents == null || cents < 0 || (!_carryOver && cents == 0))
          'amount': 'Bitte einen gültigen Betrag angeben.',
      },
      () => widget.save(
        BudgetAdjustment(
          kind: widget.template.kind,
          fund: _fund,
          year: widget.template.year,
          date: _date,
          amountCents: cents!,
          note: _note.text.trim(),
        ),
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final year = widget.template.year;
    return FormDialog(
      title: _carryOver ? 'Übertrag festlegen' : 'Fremdnutzung erfassen',
      saveLabel: 'Speichern',
      saving: saving,
      error: error,
      onSave: _save,
      children: [
        Text(
          _carryOver
              ? 'Nicht verbrauchter Entlastungsbetrag aus ${year - 1}, '
                    'nutzbar bis 30.06.$year. Er ersetzt den berechneten '
                    'Übertrag.'
              : 'Budget, das bei einem anderen Anbieter abgerechnet wurde. '
                    'Es mindert das verfügbare Budget.',
          style: context.smallText,
        ),
        if (!_carryOver) ...[
          dropdownField<String>(
            label: 'Budget',
            value: _fund,
            options: budgetFundLabels,
            onChanged: (v) => setState(() => _fund = v ?? _fund),
          ),
          DateField(
            value: _date,
            label: 'Leistungsdatum',
            valuePrefix: 'Genutzt am',
            icon: Icons.event,
            onChanged: (d) => setState(() => _date = d ?? _date),
          ),
        ],
        textField(
          _amount,
          'Betrag (€)',
          errorText: fieldError('amount'),
          keyboard: const TextInputType.numberWithOptions(decimal: true),
        ),
        textField(_note, 'Anbieter oder Notiz'),
        Text(
          'Bitte keine Gesundheitsdaten eintragen.',
          style: context.smallText,
        ),
      ],
    );
  }
}
