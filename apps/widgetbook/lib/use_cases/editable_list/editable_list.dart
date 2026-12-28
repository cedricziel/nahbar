import 'package:material_ui/material_ui.dart';
import 'package:nahbar/editable_list.dart';
import 'package:widgetbook/widgetbook.dart';

import '../../use_case.dart';

List<EditableListItem> _tasks() => [
  EditableListItem(id: 'a', label: 'Saugen'),
  EditableListItem(id: 'b', label: 'Wischen'),
  EditableListItem(id: 'c', label: 'Bad'),
  EditableListItem(id: 'd', label: 'Fenster'),
];

/// An [EditableList] that keeps its own items, like a settings screen does.
/// [unsaved] starts with a change against the saved state.
Widget _list(
  List<EditableListItem> saved, {
  bool editable = true,
  bool unsaved = false,
  Map<int, String> errors = const {},
}) => Interactive<List<EditableListItem>>(
  initial: [
    ...saved,
    if (unsaved) EditableListItem(label: 'Einkaufen'),
  ],
  builder: (context, items, set) => EditableList(
    items: items,
    saved: saved,
    editable: editable,
    errors: errors,
    onChanged: set,
    onDiscard: () => set([...saved]),
    onSave: tapped(context, 'Gespeichert'),
  ),
);

WidgetbookComponent editableList() => component('EditableList', [
  useCase('Standard', (_) => _list(_tasks())),
  useCase(
    'mit deaktiviertem Eintrag',
    (_) => _list([
      EditableListItem(id: 'a', label: 'Saugen'),
      EditableListItem(id: 'b', label: 'Wischen', active: false),
      EditableListItem(id: 'c', label: 'Bad'),
    ]),
  ),
  useCase(
    'Fehler',
    (_) => _list(
      [
        EditableListItem(id: 'a', label: 'Saugen'),
        EditableListItem(id: 'b', label: 'Saugen'),
        EditableListItem(id: 'c', label: ''),
      ],
      errors: {
        1: EditableList.duplicateMessage,
        2: EditableList.requiredMessage,
      },
    ),
  ),
  useCase('leer', (_) => _list([])),
  useCase('nur lesen', (_) => _list(_tasks(), editable: false)),
  useCase('ungespeichert', (_) => _list(_tasks(), unsaved: true)),
]);
