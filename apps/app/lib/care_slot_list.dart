import 'package:flutter/material.dart';

import 'app_state.dart';
import 'care_demand_model.dart';
import 'models.dart';
import 'screens/care_demand_dialog.dart';
import 'theme.dart';
import 'widgets.dart';

/// The care demand of a client on its page: one row for a client with a
/// single Einsatz that has no label, time or regular carer (as before), else
/// one row per Einsatz with edit and remove, and a button to add another.
class CareSlotList extends StatelessWidget {
  const CareSlotList({super.key, required this.client, required this.canEdit});

  final Client client;
  final bool canEdit;

  @override
  Widget build(BuildContext context) {
    final slots = client.slots;
    final plain = slots.length <= 1 && (slots.isEmpty || slots.first.isPlain);
    if (plain) {
      return Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          InfoRow(
            label: 'Betreuungsbedarf',
            value: client.careDemand?.label ?? const CareDemand().label,
            icon: Icons.schedule_outlined,
            trailing: canEdit
                ? IconButton(
                    tooltip: 'Betreuungsbedarf bearbeiten',
                    visualDensity: VisualDensity.compact,
                    onPressed: () => showCareDemandDialog(context, client),
                    icon: const Icon(Icons.edit_outlined, size: AppIconSize.sm),
                  )
                : null,
          ),
          if (slots.isNotEmpty && appState.can('dienstplan.bearbeiten'))
            _addButton(context),
        ],
      );
    }
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        for (final slot in slots)
          InfoRow(
            label: 'Betreuungsbedarf · ${slot.displayLabel}',
            value: slot.summary,
            icon: Icons.schedule_outlined,
            trailing: canEdit
                ? PopupMenuButton<String>(
                    tooltip: '${slot.displayLabel} bearbeiten oder entfernen',
                    padding: EdgeInsets.zero,
                    icon: const Icon(Icons.more_vert, size: AppIconSize.sm),
                    onSelected: (action) => action == 'edit'
                        ? showCareDemandDialog(context, client, slot: slot)
                        : _remove(context, slot),
                    itemBuilder: (_) => const [
                      PopupMenuItem(value: 'edit', child: Text('Bearbeiten')),
                      PopupMenuItem(value: 'remove', child: Text('Entfernen')),
                    ],
                  )
                : null,
          ),
        if (canEdit && slots.length < maxCareSlots) _addButton(context),
      ],
    );
  }

  Widget _addButton(BuildContext context) => Align(
    alignment: Alignment.centerLeft,
    child: TextButton.icon(
      onPressed: () => showCareDemandDialog(context, client, add: true),
      icon: const Icon(Icons.add, size: AppIconSize.sm),
      label: const Text('Einsatz hinzufügen'),
    ),
  );

  Future<void> _remove(BuildContext context, CareSlot slot) async {
    final confirmed = await confirmAction(
      context,
      title: '${slot.displayLabel} entfernen?',
      message:
          'Bereits angelegte Serien bleiben bestehen, gehören dann aber zu '
          'keinem Einsatz.',
      confirmLabel: 'Entfernen',
    );
    if (!confirmed || !context.mounted) return;
    await runApiAction(context, () => appState.deleteCareSlot(client, slot));
  }
}
