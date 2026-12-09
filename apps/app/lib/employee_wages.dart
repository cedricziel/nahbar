import 'package:flutter/material.dart';

import 'api_client.dart';
import 'app_state.dart';
import 'models.dart';
import 'screens/form_dialog.dart';
import 'theme.dart';
import 'widgets.dart';

/// The wage history of an employee: the wage valid today and every entry.
/// Only logins with `verguetung.lesen` get it, and only those with
/// `verguetung.bearbeiten` enter or delete entries.
class EmployeeWagesSection extends StatefulWidget {
  const EmployeeWagesSection({super.key, required this.employeeId});
  final String employeeId;

  @override
  State<EmployeeWagesSection> createState() => _EmployeeWagesSectionState();
}

class _EmployeeWagesSectionState extends State<EmployeeWagesSection> {
  List<EmployeeWage> _wages = const [];
  String? _loadError;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    try {
      _show(await appState.employeeWages(widget.employeeId));
    } on ApiError catch (error) {
      if (mounted) setState(() => _loadError = error.message);
    }
  }

  void _show(List<EmployeeWage> wages) {
    if (mounted) {
      setState(() {
        _wages = wages;
        _loadError = null;
      });
    }
  }

  /// The entry with the latest start that is not after [today].
  EmployeeWage? get _current {
    final now = DateTime.now();
    final today = DateTime(now.year, now.month, now.day);
    EmployeeWage? current;
    for (final wage in _wages) {
      if (wage.validFrom.isAfter(today)) continue;
      if (current == null || wage.validFrom.isAfter(current.validFrom)) {
        current = wage;
      }
    }
    return current;
  }

  Future<void> _enter() => showDialog<bool>(
    context: context,
    builder: (_) => _WageDialog(
      save: (wage) =>
          appState.saveEmployeeWage(widget.employeeId, wage).then(_show),
    ),
  );

  Future<void> _delete(EmployeeWage wage) async {
    final confirmed = await confirmAction(
      context,
      title: 'Lohneintrag löschen',
      message: '${wage.label} löschen?',
      confirmLabel: 'Löschen',
    );
    if (!confirmed || !mounted) return;
    await runApiAction(
      context,
      () => appState.deleteEmployeeWage(widget.employeeId, wage.id).then(_show),
    );
  }

  @override
  Widget build(BuildContext context) {
    final canEdit = appState.can('verguetung.bearbeiten');
    final current = _current;
    return SectionCard(
      title: 'Vergütung',
      subtitle: 'Gültig ist der Eintrag mit dem spätesten Datum bis heute',
      action: canEdit
          ? TextButton.icon(
              onPressed: _enter,
              icon: const Icon(Icons.add, size: AppIconSize.sm),
              label: const Text('Lohn eintragen'),
            )
          : null,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          InfoRow(
            label: 'Aktueller Lohn',
            value:
                current?.label ??
                (_loadError ?? 'Kein Lohn gültig oder erfasst.'),
            icon: Icons.payments_outlined,
          ),
          if (_wages.isNotEmpty) ...[
            const Divider(height: 24),
            const Text('Historie', style: AppText.label),
            const SizedBox(height: AppSpacing.sm),
            for (final wage in _wages)
              Padding(
                padding: const EdgeInsets.only(bottom: AppSpacing.sm),
                child: EntryCard(
                  children: [
                    Row(
                      children: [
                        Expanded(child: Text(wage.label, style: AppText.body)),
                        if (canEdit)
                          IconButton(
                            tooltip: 'Lohneintrag löschen',
                            onPressed: () => _delete(wage),
                            icon: const Icon(
                              Icons.delete_outline,
                              size: AppIconSize.md,
                            ),
                          ),
                      ],
                    ),
                  ],
                ),
              ),
          ],
        ],
      ),
    );
  }
}

/// Enters one wage: from when, and an hourly wage, a monthly salary or both.
class _WageDialog extends StatefulWidget {
  const _WageDialog({required this.save});
  final Future<void> Function(EmployeeWage) save;

  @override
  State<_WageDialog> createState() => _WageDialogState();
}

class _WageDialogState extends State<_WageDialog> with SaveFlow<_WageDialog> {
  final _hourly = TextEditingController();
  final _monthly = TextEditingController();
  DateTime _from = DateTime.now();

  @override
  void dispose() {
    _hourly.dispose();
    _monthly.dispose();
    super.dispose();
  }

  void _save() {
    final hourly = _hourly.text.trim().isEmpty
        ? null
        : parseCents(_hourly.text);
    final monthly = _monthly.text.trim().isEmpty
        ? null
        : parseCents(_monthly.text);
    final unreadable =
        (_hourly.text.trim().isNotEmpty && hourly == null) ||
        (_monthly.text.trim().isNotEmpty && monthly == null);
    submit(
      {
        if (unreadable)
          'amount': 'Gib die Beträge in Euro an, etwa 15,00.'
        else if ((hourly ?? 0) == 0 && (monthly ?? 0) == 0)
          'amount': 'Bitte einen Stundenlohn oder ein Monatsgehalt angeben',
      },
      () => widget.save(
        EmployeeWage(
          validFrom: _from,
          hourlyCents: (hourly ?? 0) > 0 ? hourly : null,
          monthlyCents: (monthly ?? 0) > 0 ? monthly : null,
        ),
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    const decimal = TextInputType.numberWithOptions(decimal: true);
    return FormDialog(
      title: 'Lohn eintragen',
      saveLabel: 'Speichern',
      saving: saving,
      error: error,
      onSave: _save,
      children: [
        const Text(
          'Ein Eintrag am selben Datum ersetzt den bisherigen.',
          style: AppText.small,
        ),
        DateField(
          value: _from,
          label: 'Gültig ab',
          valuePrefix: 'Gültig ab',
          icon: Icons.event,
          onChanged: (d) => setState(() => _from = d ?? _from),
        ),
        textField(
          _hourly,
          'Stundenlohn in €',
          errorText: fieldError('amount'),
          keyboard: decimal,
        ),
        textField(_monthly, 'Monatsgehalt in €', keyboard: decimal),
      ],
    );
  }
}
