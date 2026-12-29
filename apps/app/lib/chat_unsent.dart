/// Chat messages the server refused, listed where they can be seen even when
/// their room is out of reach.
library;

import 'package:flutter/services.dart';
import 'package:material_ui/material_ui.dart';

import 'buttons.dart';
import 'chat_store.dart';
import 'models.dart';
import 'theme.dart';
import 'widgets.dart';

/// Marks the way to the chat while a refused message waits to be seen.
class ChatNotSentMark extends StatelessWidget {
  const ChatNotSentMark({super.key});

  static const label = 'Nachricht nicht gesendet';

  @override
  Widget build(BuildContext context) => Tooltip(
    message: label,
    child: Icon(Icons.error, size: AppIconSize.sm, color: context.colors.rose),
  );
}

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
    if (message.text.isNotEmpty) Text(message.text, style: AppText.body),
    if (message.visit case final visit?)
      Text(
        'Einsatz ${weekdayDateShort(visit.start)} · '
        '${timeDe(visit.start)} – ${timeDe(visit.end)} · ${visit.service}',
        style: context.smallText,
      ),
    const SizedBox(height: AppSpacing.xs),
    Text(
      message.reason,
      style: context.smallText.copyWith(color: context.colors.rose),
    ),
    Wrap(
      spacing: AppSpacing.sm,
      children: [
        if (message.text.isNotEmpty)
          AppButton.tertiary(
            label: 'Text kopieren',
            size: ButtonSize.small,
            onPressed: () => _copy(context, message.text),
          ),
        AppButton.tertiary(
          label: 'Verwerfen',
          size: ButtonSize.small,
          tone: ButtonTone.destructive,
          onPressed: () => _discard(context, message.id),
        ),
      ],
    ),
  ];

  Future<void> _copy(BuildContext context, String text) async {
    await Clipboard.setData(ClipboardData(text: text));
    if (context.mounted) showNotice(context, 'Text kopiert');
  }

  Future<void> _discard(BuildContext context, String id) async {
    final confirmed = await confirmAction(
      context,
      title: 'Nachricht verwerfen?',
      message: 'Sie wird nicht gesendet.',
      confirmLabel: 'Verwerfen',
    );
    if (confirmed) onDiscard(id);
  }
}
