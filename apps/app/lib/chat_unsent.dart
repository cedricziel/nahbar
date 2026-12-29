/// Chat messages the server refused, listed where they can be seen even when
/// their room is out of reach.
library;

import 'package:material_ui/material_ui.dart';

import 'buttons.dart';
import 'chat_store.dart';
import 'models.dart';
import 'theme.dart';
import 'widgets.dart';

/// Room, time, text and reason of each of [messages], with a way to drop it.
/// Takes no room when there is none.
class ChatUnsentList extends StatelessWidget {
  const ChatUnsentList({
    super.key,
    required this.messages,
    required this.onDiscard,
  });

  final List<ChatUnsent> messages;
  final ValueChanged<String> onDiscard;

  @override
  Widget build(BuildContext context) => Column(
    crossAxisAlignment: CrossAxisAlignment.stretch,
    children: [
      if (messages.isNotEmpty) ...[
        Semantics(
          header: true,
          child: Text('Nicht gesendet', style: AppText.h3),
        ),
        const SizedBox(height: AppSpacing.sm),
      ],
      for (final message in messages)
        Padding(
          padding: const EdgeInsets.only(bottom: AppSpacing.sm),
          child: EntryCard(children: _entry(context, message)),
        ),
    ],
  );

  List<Widget> _entry(BuildContext context, ChatUnsent message) => [
    Text(
      '${message.room} · ${dateTimeDe(message.at)}',
      style: context.smallText,
    ),
    const SizedBox(height: AppSpacing.xs),
    Text(message.text, style: AppText.body),
    const SizedBox(height: AppSpacing.xs),
    Text(
      message.reason,
      style: context.smallText.copyWith(color: context.colors.rose),
    ),
    AppButton.tertiary(
      label: 'Verwerfen',
      size: ButtonSize.small,
      tone: ButtonTone.destructive,
      onPressed: () => onDiscard(message.id),
    ),
  ];
}
