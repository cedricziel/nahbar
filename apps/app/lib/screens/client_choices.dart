import 'package:material_ui/material_ui.dart';

import '../api_client.dart';
import '../app_state.dart';
import '../client_intake_model.dart';
import '../editable_list.dart';
import '../theme.dart';
import '../widgets.dart';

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

class _ChoiceList extends StatefulWidget {
  const _ChoiceList({required this.kind});
  final ChoiceKind kind;

  @override
  State<_ChoiceList> createState() => _ChoiceListState();
}

class _ChoiceListState extends State<_ChoiceList> {
  late List<EditableListItem> saved = _load();
  late List<EditableListItem> items = [...saved];
  Map<int, String> problems = {};
  String? error;
  bool saving = false;

  bool get editable => appState.can('kataloge.bearbeiten');

  List<EditableListItem> _load() => [
    for (final entry in appState.choiceLists[widget.kind]!)
      EditableListItem(id: entry.id, label: entry.label, active: entry.active),
  ];

  void _change(List<EditableListItem> next) => setState(() {
    items = next;
    problems = {};
  });

  void _discard() => setState(() {
    items = [...saved];
    problems = {};
    error = null;
  });

  Future<void> _save() async {
    final local = EditableList.problems(items);
    setState(() {
      problems = local;
      error = local.isEmpty ? null : 'Bitte prüfe die markierten Einträge.';
    });
    if (local.isNotEmpty) return;
    setState(() => saving = true);
    final messenger = ScaffoldMessenger.maybeOf(context);
    try {
      await appState.saveChoiceList(widget.kind, [
        for (final item in items)
          ChoiceEntry(
            id: item.id ?? '',
            label: item.label.trim(),
            active: item.active,
          ),
      ]);
    } on ApiError catch (failure) {
      if (!mounted) return;
      setState(() {
        saving = false;
        error = failure.message;
        problems = {
          for (final index in List.generate(items.length, (i) => i))
            if (failure.fieldMessage('items[$index].label') case final text?)
              index: text,
        };
      });
      return;
    }
    if (!mounted) return;
    setState(() {
      saved = _load();
      items = [...saved];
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
    child: EditableList(
      items: items,
      saved: saved,
      editable: editable,
      errors: problems,
      error: error,
      saving: saving,
      onChanged: _change,
      onSave: _save,
      onDiscard: _discard,
    ),
  );
}
