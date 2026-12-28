import 'package:material_ui/material_ui.dart';

import 'buttons.dart';
import 'chat_message.dart' show chatAvatar;
import 'chat_models.dart';
import 'theme.dart';
import 'widgets.dart';

/// Who is in a room. People who cannot take part just now are marked, and
/// offered for removal where [onRemove] is given.
class ChatMemberList extends StatelessWidget {
  const ChatMemberList({super.key, required this.members, this.onRemove});

  final List<ChatPerson> members;
  final void Function(ChatPerson person)? onRemove;

  @override
  Widget build(BuildContext context) => Column(
    mainAxisSize: MainAxisSize.min,
    children: [
      for (final person in members)
        Padding(
          key: ValueKey(person.id),
          padding: const EdgeInsets.symmetric(vertical: AppSpacing.xs),
          child: MergeSemantics(
            child: Row(
              children: [
                ExcludeSemantics(child: chatAvatar(context, person, size: 28)),
                const SizedBox(width: AppSpacing.md),
                Expanded(child: Text(person.name, style: AppText.infoValue)),
                if (person.inactive)
                  StatusChip('Inaktiv', context.colors.muted),
                if (person.inactive && onRemove != null)
                  AppIconButton(
                    icon: Icons.person_remove_outlined,
                    tooltip: '${person.name} entfernen',
                    size: ButtonSize.small,
                    onPressed: () => onRemove!(person),
                  ),
              ],
            ),
          ),
        ),
    ],
  );
}

/// The members of a room in a dialog. [load] also runs again after [onRemove],
/// whose refusal it shows.
Future<void> showChatMembers(
  BuildContext context, {
  required Future<List<ChatPerson>> Function() load,
  Future<void> Function(ChatPerson person, List<ChatPerson> members)? onRemove,
}) => showDialog<void>(
  context: context,
  builder: (_) => _Members(load, onRemove),
);

class _Members extends StatefulWidget {
  const _Members(this.load, this.onRemove);

  final Future<List<ChatPerson>> Function() load;
  final Future<void> Function(ChatPerson person, List<ChatPerson> members)?
  onRemove;

  @override
  State<_Members> createState() => _MembersState();
}

class _MembersState extends State<_Members> {
  late var _members = widget.load();

  Future<void> _remove(ChatPerson person, List<ChatPerson> members) async {
    final removed = await runApiAction(
      context,
      () => widget.onRemove!(person, members),
    );
    if (removed && mounted) {
      setState(() {
        _members = widget.load();
      });
    }
  }

  @override
  Widget build(BuildContext context) => AlertDialog(
    title: const Text('Mitglieder'),
    scrollable: true,
    content: SizedBox(
      width: 360,
      child: FutureBuilder(
        future: _members,
        builder: (context, snapshot) {
          if (snapshot.connectionState != ConnectionState.done) {
            return const LoadingState();
          }
          if (snapshot.hasError) {
            return LoadError(
              title: 'Mitglieder konnten nicht geladen werden.',
              error: snapshot.error,
              onRetry: () => setState(() {
                _members = widget.load();
              }),
            );
          }
          final members = snapshot.requireData;
          return ChatMemberList(
            members: members,
            onRemove: widget.onRemove == null
                ? null
                : (person) => _remove(person, members),
          );
        },
      ),
    ),
    actions: [
      AppButton.tertiary(
        label: 'Schließen',
        onPressed: () => Navigator.pop(context),
      ),
    ],
  );
}
