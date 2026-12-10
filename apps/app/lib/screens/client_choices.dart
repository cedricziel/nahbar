import 'package:flutter/material.dart';

import '../api_client.dart';
import '../app_state.dart';
import '../client_intake_model.dart';
import '../theme.dart';
import '../widgets.dart';

const _duplicateMessage = 'Diesen Eintrag gibt es schon.';
const _requiredMessage = 'Bitte einen Text eingeben.';

/// The three lists the Erstgespräch of a client chooses from: tasks, health
/// notes and where clients heard of the service. Entries are added, renamed,
/// sorted, deactivated and removed here; what a client chose stays as typed.
class ClientChoicesCard extends StatelessWidget {
  const ClientChoicesCard({super.key});

  @override
  Widget build(BuildContext context) => Column(
    crossAxisAlignment: CrossAxisAlignment.stretch,
    children: [
      for (final kind in ChoiceKind.values) ...[
        _ChoiceList(kind: kind),
        const SizedBox(height: AppSpacing.lg),
      ],
    ],
  );
}

class _Row {
  _Row(ChoiceEntry entry)
    : id = entry.id,
      active = entry.active,
      label = TextEditingController(text: entry.label);

  final String id;
  bool active;
  final TextEditingController label;

  ChoiceEntry get entry =>
      ChoiceEntry(id: id, label: label.text.trim(), active: active);
}

class _ChoiceList extends StatefulWidget {
  const _ChoiceList({required this.kind});
  final ChoiceKind kind;

  @override
  State<_ChoiceList> createState() => _ChoiceListState();
}

class _ChoiceListState extends State<_ChoiceList> {
  late List<_Row> rows = _load();
  final newEntry = TextEditingController();
  Map<int, String> problems = {};
  String? error;
  bool saving = false;

  bool get editable => appState.can('kataloge.bearbeiten');

  List<_Row> _load() => [
    for (final entry in appState.choiceLists[widget.kind]!) _Row(entry),
  ];

  @override
  void dispose() {
    for (final row in rows) {
      row.label.dispose();
    }
    newEntry.dispose();
    super.dispose();
  }

  void _add() {
    final text = newEntry.text.trim();
    if (text.isEmpty) return;
    setState(() {
      rows.add(_Row(ChoiceEntry(label: text)));
      newEntry.clear();
    });
  }

  void _move(int index, int by) => setState(() {
    final target = index + by;
    if (target < 0 || target >= rows.length) return;
    rows.insert(target, rows.removeAt(index));
    problems = {};
  });

  /// What is wrong with the list before it is sent, per row.
  Map<int, String> _check() {
    final seen = <String>{};
    return {
      for (final (index, row) in rows.indexed)
        if (row.label.text.trim().isEmpty)
          index: _requiredMessage
        else if (!seen.add(row.label.text.trim().toLowerCase()))
          index: _duplicateMessage,
    };
  }

  Future<void> _save() async {
    final local = _check();
    setState(() {
      problems = local;
      error = local.isEmpty ? null : 'Bitte prüfe die markierten Einträge.';
    });
    if (local.isNotEmpty) return;
    setState(() => saving = true);
    final messenger = ScaffoldMessenger.maybeOf(context);
    try {
      await appState.saveChoiceList(widget.kind, [
        for (final row in rows) row.entry,
      ]);
    } on ApiError catch (failure) {
      if (!mounted) return;
      setState(() {
        saving = false;
        error = failure.message;
        problems = {
          for (final index in List.generate(rows.length, (i) => i))
            if (failure.fieldMessage('items[$index].label') case final text?)
              index: text,
        };
      });
      return;
    }
    if (!mounted) return;
    for (final row in rows) {
      row.label.dispose();
    }
    setState(() {
      rows = _load();
      saving = false;
      problems = {};
      error = null;
    });
    showNotice(
      context,
      '${widget.kind.label} gespeichert',
      kind: NoticeKind.success,
      messenger: messenger,
    );
  }

  @override
  Widget build(BuildContext context) => SectionCard(
    title: widget.kind.label,
    subtitle: switch (widget.kind) {
      ChoiceKind.task => 'Zur Auswahl im Erstgespräch eines Kunden',
      ChoiceKind.health => 'Gesundheitliche Besonderheiten zur Auswahl',
      ChoiceKind.referral => 'Woher Kunden uns kennen',
    },
    child: Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        for (final (index, row) in rows.indexed)
          Padding(
            padding: const EdgeInsets.only(bottom: AppSpacing.md),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                TextField(
                  controller: row.label,
                  enabled: editable,
                  decoration: InputDecoration(
                    labelText: 'Eintrag ${index + 1}',
                    errorText: problems[index],
                  ),
                ),
                Row(
                  children: [
                    Switch(
                      value: row.active,
                      onChanged: editable
                          ? (value) => setState(() => row.active = value)
                          : null,
                    ),
                    Expanded(
                      child: Text(
                        row.active ? 'Aktiv' : 'Deaktiviert',
                        overflow: TextOverflow.ellipsis,
                      ),
                    ),
                    IconButton(
                      visualDensity: VisualDensity.compact,
                      tooltip: 'Nach oben',
                      onPressed: editable && index > 0
                          ? () => _move(index, -1)
                          : null,
                      icon: const Icon(
                        Icons.arrow_upward,
                        size: AppIconSize.sm,
                      ),
                    ),
                    IconButton(
                      visualDensity: VisualDensity.compact,
                      tooltip: 'Nach unten',
                      onPressed: editable && index < rows.length - 1
                          ? () => _move(index, 1)
                          : null,
                      icon: const Icon(
                        Icons.arrow_downward,
                        size: AppIconSize.sm,
                      ),
                    ),
                    IconButton(
                      visualDensity: VisualDensity.compact,
                      tooltip: 'Eintrag entfernen',
                      onPressed: editable
                          ? () => setState(() {
                              rows.removeAt(index).label.dispose();
                              problems = {};
                            })
                          : null,
                      icon: const Icon(
                        Icons.delete_outline,
                        size: AppIconSize.sm,
                      ),
                    ),
                  ],
                ),
              ],
            ),
          ),
        if (editable) ...[
          TextField(
            controller: newEntry,
            decoration: InputDecoration(
              labelText: 'Neuer Eintrag',
              suffixIcon: IconButton(
                tooltip: 'Hinzufügen',
                onPressed: _add,
                icon: const Icon(Icons.add),
              ),
            ),
            onSubmitted: (_) => _add(),
          ),
          if (error case final message?)
            Padding(
              padding: const EdgeInsets.only(top: AppSpacing.sm),
              child: Text(
                message,
                style: const TextStyle(color: NahbarColors.rose),
              ),
            ),
          const SizedBox(height: AppSpacing.md),
          Align(
            alignment: Alignment.centerRight,
            child: FilledButton(
              onPressed: saving ? null : _save,
              child: Text(saving ? 'Wird gespeichert …' : 'Speichern'),
            ),
          ),
        ],
      ],
    ),
  );
}
