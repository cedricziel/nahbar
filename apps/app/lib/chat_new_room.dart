import 'package:material_ui/material_ui.dart';

import 'chat_models.dart';
import 'form_dialog.dart';
import 'theme.dart';
import 'widgets.dart';

/// Opens „Neuer Raum“ and returns whether a room was created. [people] are the
/// active staff, with or without [me], and [roles] the names of the staff roles
/// by key. [onCreate] creates the room; an [ApiError] it throws is shown in the
/// dialog, which then stays open.
Future<bool> showNewRoomDialog(
  BuildContext context, {
  required ChatPerson me,
  required List<ChatPerson> people,
  required Map<String, String> roles,
  required Future<void> Function(ChatRoomDraft room) onCreate,
}) async =>
    await showDialog<bool>(
      context: context,
      builder: (_) => NewRoomDialog(
        me: me,
        people: people,
        roles: roles,
        onCreate: onCreate,
      ),
    ) ??
    false;

/// The dialog of [showNewRoomDialog]. There is no option for a team: whoever
/// needs a room for one chooses its people.
class NewRoomDialog extends StatefulWidget {
  const NewRoomDialog({
    super.key,
    required this.me,
    required this.people,
    required this.roles,
    required this.onCreate,
    this.initial,
    this.general = false,
  });

  /// The room as it is, to change it; null creates one.
  final ChatRoomDraft? initial;

  /// „Allgemein“ keeps its name and stays for everyone.
  final bool general;

  /// Who creates the room.
  final ChatPerson me;
  final List<ChatPerson> people;
  final Map<String, String> roles;
  final Future<void> Function(ChatRoomDraft room) onCreate;

  @override
  State<NewRoomDialog> createState() => _NewRoomDialogState();
}

class _NewRoomDialogState extends State<NewRoomDialog> with SaveFlow {
  late final _name = TextEditingController(text: widget.initial?.name);
  late final _purpose = TextEditingController(text: widget.initial?.purpose);

  /// Unset until chosen, so that no room is open to everyone by accident.
  late ChatMembership? _membership = widget.initial?.membership;
  late var _roleKeys = [...?widget.initial?.roleKeys];
  late var _personIds = [
    for (final id in widget.initial?.personIds ?? const <String>[])
      if (id != widget.me.id) id,
  ];

  bool get _editing => widget.initial != null;

  @override
  void dispose() {
    _name.dispose();
    _purpose.dispose();
    super.dispose();
  }

  List<ChatPerson> get _others => [
    for (final person in widget.people)
      if (person.id != widget.me.id) person,
  ];

  /// Those of them who can take part just now.
  Iterable<ChatPerson> get _active => _others.where((p) => !p.inactive);

  bool get _complete =>
      _name.text.trim().isNotEmpty &&
      switch (_membership) {
        null => false,
        ChatMembership.roles => _roleKeys.isNotEmpty,
        ChatMembership.all || ChatMembership.people => true,
      };

  bool _holdsChosenRole(ChatPerson person) =>
      person.roleKeys.any(_roleKeys.contains);

  /// How many will be in the room, and whether new staff join them.
  String? get _summary {
    final membership = _membership;
    if (membership == null) return null;
    if (membership == ChatMembership.roles && _roleKeys.isEmpty) {
      return 'Wähle mindestens eine Rolle.';
    }
    final (meIncluded, others, later) = switch (membership) {
      ChatMembership.all => (
        true,
        _active.length,
        'Neue Mitarbeitende kommen automatisch dazu.',
      ),
      ChatMembership.roles => (
        _holdsChosenRole(widget.me),
        _active.where(_holdsChosenRole).length,
        'Wer eine dieser Rollen erhält, kommt automatisch dazu.',
      ),
      ChatMembership.people => (
        true,
        _active.where((p) => _personIds.contains(p.id)).length,
        'Neue Mitarbeitende kommen hier nicht automatisch dazu.',
      ),
    };
    final count = others + (meIncluded ? 1 : 0);
    final people = count == 1 ? '1 Person ist' : '$count Personen sind';
    final me = meIncluded ? 'du eingeschlossen' : 'du nicht eingeschlossen';
    return '$people sofort dabei, $me. $later';
  }

  /// Opening a room to everyone shows them what was written before.
  Future<void> _save() async {
    final before = widget.initial?.membership;
    if (before != null &&
        before != ChatMembership.all &&
        _membership == ChatMembership.all &&
        !await confirmAction(
          context,
          title: 'Raum für alle öffnen?',
          message: 'Alle Mitarbeitenden sehen dann den bisherigen Verlauf.',
          confirmLabel: 'Für alle öffnen',
        )) {
      return;
    }
    if (mounted) await _create();
  }

  Future<void> _create() => submit(const {}, () {
    final membership = _membership!;
    return widget.onCreate(
      ChatRoomDraft(
        name: _name.text.trim(),
        purpose: _purpose.text.trim(),
        membership: membership,
        roleKeys: membership == ChatMembership.roles ? _roleKeys : const [],
        personIds: membership == ChatMembership.people
            ? [widget.me.id, ..._personIds]
            : const [],
      ),
    );
  });

  @override
  Widget build(BuildContext context) => FormDialog(
    title: _editing ? 'Raum ändern' : 'Neuer Raum',
    saveLabel: _editing ? 'Speichern' : 'Raum anlegen',
    saving: saving,
    error: error,
    canSave: _complete,
    onSave: _save,
    children: [
      // What is being sent stays as it is until the answer is there.
      ExcludeFocus(
        excluding: saving,
        child: IgnorePointer(
          ignoring: saving,
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            spacing: AppSpacing.md,
            children: _fields(context),
          ),
        ),
      ),
    ],
  );

  List<Widget> _fields(BuildContext context) => [
    textField(
      _name,
      'Name',
      errorText: fieldError('name'),
      enabled: !widget.general,
      onChanged: (_) => setState(() {}),
    ),
    textField(
      _purpose,
      'Wofür ist der Raum?',
      errorText: fieldError('purpose'),
    ),
    Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text('Wer ist automatisch dabei?', style: context.smallText),
        RadioGroup<ChatMembership>(
          groupValue: _membership,
          onChanged: (value) => setState(() => _membership = value),
          child: Column(
            children: [
              for (final membership in ChatMembership.values)
                RadioListTile<ChatMembership>(
                  value: membership,
                  enabled:
                      !saving &&
                      (!widget.general || membership == ChatMembership.all),
                  contentPadding: EdgeInsets.zero,
                  title: Text(membership.label),
                ),
            ],
          ),
        ),
      ],
    ),
    if (_membership == ChatMembership.roles)
      MultiSearchSelect<String>(
        label: 'Rollen',
        options: widget.roles,
        selected: _roleKeys,
        onChanged: (keys) => setState(() => _roleKeys = keys),
      ),
    if (_membership == ChatMembership.people)
      MultiSearchSelect<String>(
        label: 'Person suchen',
        // The role tells people of one name apart.
        options: {
          for (final person in _others)
            person.id: [
              person.name,
              ?person.role,
              if (person.inactive) 'Inaktiv',
            ].join(' · '),
        },
        selected: _personIds,
        fixed: ['${widget.me.name} (du)'],
        onChanged: (ids) => setState(() => _personIds = ids),
      ),
    if (_summary case final summary?)
      Semantics(
        liveRegion: true,
        child: WarningNotice(
          summary,
          icon: Icons.groups_outlined,
          tone: NoticeTone.info,
        ),
      ),
  ];
}
