import 'package:material_ui/material_ui.dart';

import '../app_state.dart';
import '../buttons.dart';
import '../care_level_model.dart';
import '../form_dialog.dart';
import '../models.dart';
import '../theme.dart';
import '../widgets.dart';

enum _EntryAction { change, remove }

/// The Pflegegrad history of a client, newest first, in the master data tab.
/// Only who may edit clients gets the buttons.
class ClientCareLevelsCard extends StatefulWidget {
  const ClientCareLevelsCard({super.key, required this.client});
  final Client client;

  @override
  State<ClientCareLevelsCard> createState() => _ClientCareLevelsCardState();
}

class _ClientCareLevelsCardState extends State<ClientCareLevelsCard> {
  var _failed = false;

  bool get _mayEdit => appState.can('klienten.bearbeiten');

  @override
  void initState() {
    super.initState();
    // The load notifies listeners, which must not happen during the build.
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (mounted) _load();
    });
  }

  Future<void> _load() async {
    final ok = await runApiAction(
      context,
      () => appState.loadCareLevels(widget.client.id),
    );
    if (mounted && !ok) setState(() => _failed = true);
  }

  Future<void> _edit([CareLevelEntry? entry]) => showDialog<bool>(
    context: context,
    builder: (_) => _CareLevelDialog(widget.client, entry: entry),
  );

  Future<void> _remove(CareLevelEntry entry) async {
    final confirmed = await confirmAction(
      context,
      title: 'Eintrag löschen?',
      message:
          '${entry.levelLabel}, ${entry.startLabel}. Danach gilt der Eintrag davor.',
      confirmLabel: 'Löschen',
    );
    if (!confirmed || !mounted) return;
    await runApiAction(
      context,
      () => appState.removeCareLevel(widget.client, entry),
    );
  }

  @override
  Widget build(BuildContext context) => ListenableBuilder(
    listenable: appState,
    builder: (context, _) {
      final entries = appState.careLevelsOf(widget.client.id);
      final today = DateUtils.dateOnly(DateTime.now());
      return SectionCard(
        title: 'Pflegegradverlauf',
        action: _mayEdit
            ? AppButton.tertiary(
                onPressed: _edit,
                icon: Icons.add,
                label: 'Pflegegrad',
              )
            : null,
        child: entries == null
            ? Text(
                _failed
                    ? 'Der Verlauf konnte nicht geladen werden.'
                    : 'Verlauf wird geladen …',
                style: context.smallText,
              )
            : Column(
                children: [
                  for (final entry in entries)
                    _EntryRow(
                      entry,
                      upcoming: entry.validFrom?.isAfter(today) ?? false,
                      onChange: _mayEdit ? () => _edit(entry) : null,
                      onRemove: _mayEdit && entries.length > 1
                          ? () => _remove(entry)
                          : null,
                    ),
                ],
              ),
      );
    },
  );
}

class _EntryRow extends StatelessWidget {
  const _EntryRow(
    this.entry, {
    required this.upcoming,
    this.onChange,
    this.onRemove,
  });

  final CareLevelEntry entry;
  final bool upcoming;
  final VoidCallback? onChange;
  final VoidCallback? onRemove;

  @override
  Widget build(BuildContext context) => Padding(
    padding: const EdgeInsets.symmetric(vertical: 4),
    child: Row(
      children: [
        Expanded(
          child: Wrap(
            spacing: AppSpacing.sm,
            runSpacing: 4,
            crossAxisAlignment: WrapCrossAlignment.center,
            children: [
              Text(entry.levelLabel, style: AppText.body),
              Text(entry.startLabel, style: context.smallText),
              if (upcoming) StatusChip('künftig', context.colors.blue),
              if (entry.validFrom == null && onChange != null)
                AppButton.tertiary(
                  onPressed: onChange,
                  label: 'Datum nachtragen',
                  size: ButtonSize.small,
                ),
            ],
          ),
        ),
        if (onChange != null)
          PopupMenuButton<_EntryAction>(
            tooltip: 'Eintrag bearbeiten',
            onSelected: (action) => switch (action) {
              _EntryAction.change => onChange!(),
              _EntryAction.remove => onRemove?.call(),
            },
            itemBuilder: (_) => [
              const PopupMenuItem(
                value: _EntryAction.change,
                child: Text('Ändern'),
              ),
              if (onRemove != null)
                const PopupMenuItem(
                  value: _EntryAction.remove,
                  child: Text('Löschen'),
                ),
            ],
          ),
      ],
    ),
  );
}

class _CareLevelDialog extends StatefulWidget {
  const _CareLevelDialog(this.client, {this.entry});
  final Client client;

  /// The entry to correct, or null for a new one.
  final CareLevelEntry? entry;

  @override
  State<_CareLevelDialog> createState() => _CareLevelDialogState();
}

class _CareLevelDialogState extends State<_CareLevelDialog>
    with SaveFlow<_CareLevelDialog> {
  late int? _level = widget.entry?.careLevel;
  late DateTime? _from = widget.entry?.validFrom;

  /// Only an entry that never had a day may stay without one.
  bool get _needsDay => widget.entry == null || widget.entry!.validFrom != null;

  Future<void> _save() => submit(
    {
      if (_level == null) 'careLevel': 'Wähle einen Pflegegrad.',
      if (_from == null && _needsDay) 'validFrom': 'Gib den ersten Tag an.',
    },
    () => appState.saveCareLevel(
      widget.client,
      entry: widget.entry,
      careLevel: _level!,
      validFrom: _from,
    ),
  );

  @override
  Widget build(BuildContext context) {
    final entry = widget.entry;
    return FormDialog(
      title: entry == null ? 'Pflegegrad eintragen' : 'Pflegegrad berichtigen',
      saveLabel: 'Speichern',
      saving: saving,
      onSave: _save,
      error: error,
      history: entry == null
          ? null
          : (entity: 'client_care_level', id: entry.id),
      children: [
        Text(widget.client.name, style: context.smallText),
        SearchSelect<int>(
          label: 'Pflegegrad',
          value: _level,
          options: {for (var i = 0; i <= 5; i++) i: 'Pflegegrad $i'},
          errorText: fieldError('careLevel'),
          onChanged: saving ? null : (v) => setState(() => _level = v),
        ),
        DateField(
          label: 'Gilt ab',
          valuePrefix: 'Gilt ab ',
          value: _from,
          firstDate: DateTime(1995),
          errorText: fieldError('validFrom'),
          onChanged: saving ? null : (day) => setState(() => _from = day),
        ),
      ],
    );
  }
}
