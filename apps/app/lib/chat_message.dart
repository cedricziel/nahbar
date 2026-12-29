import 'package:flutter/semantics.dart';
import 'package:flutter/services.dart';
import 'package:material_ui/material_ui.dart';

import 'buttons.dart';
import 'chat_emoji.dart';
import 'chat_models.dart';
import 'chat_rooms.dart' show ChatNewMark;
import 'chat_visit.dart';
import 'models.dart';
import 'theme.dart';
import 'widgets.dart';

export 'chat_emoji.dart';

/// Side of a message's avatar and width of the column that holds it.
const _avatarSize = 36.0;

/// The avatar of a person in the chat: initials, or a question mark for a
/// pseudonym.
Widget chatAvatar(
  BuildContext context,
  ChatPerson person, {
  double size = _avatarSize,
}) {
  final words = person.name.trim().split(RegExp(r'\s+'));
  final series = context.colors.chartSeries;
  return Avatar(
    size: size,
    color: person.pseudonymised
        ? context.colors.muted
        // The same colour for a person on every device and in every session.
        : series[person.id.codeUnits.fold(0, (a, b) => a + b) % series.length],
    initials: person.pseudonymised
        ? '?'
        : initials(words.first, words.length > 1 ? words.last : ''),
  );
}

/// One message of a room: compact, left-aligned and without a bubble. A
/// [continued] message follows one of the same author and leaves out name and
/// avatar. The actions are behind a button that shows under the mouse or the
/// keyboard focus, and behind a long press.
class ChatMessage extends StatefulWidget {
  const ChatMessage({
    super.key,
    required this.message,
    this.actions = const ChatActions(),
    this.continued = false,
    this.inThread = false,
  });

  final ChatMessageView message;
  final ChatActions actions;
  final bool continued;

  /// Shown among the replies, where nothing leads further into them.
  final bool inThread;

  @override
  State<ChatMessage> createState() => _ChatMessageState();
}

class _ChatMessageState extends State<ChatMessage> {
  final _menu = MenuController();
  var _hovered = false;
  var _focused = false;
  var _menuOpen = false;

  ChatMessageView get _message => widget.message;
  ChatActions get _actions => widget.actions;
  bool get _sent => _message.delivery == ChatDelivery.sent;
  bool get _deleted => _message.deletion != null;

  @override
  Widget build(BuildContext context) {
    final colors = context.colors;
    final message = _message;
    final mentionsMe = !_deleted && message.mentions.any((m) => m.isMe);
    final items = _menuItems(context);
    final shown = _hovered || _focused || _menuOpen;

    final VoidCallback? open = items.isEmpty ? null : _menu.open;

    return MouseRegion(
      onEnter: (_) => setState(() => _hovered = true),
      onExit: (_) => setState(() => _hovered = false),
      child: Semantics(
        container: true,
        explicitChildNodes: true,
        label: [
          if (widget.continued) '${message.author.name}, ${timeDe(message.at)}',
          if (mentionsMe) 'erwähnt dich',
        ].join(', '),
        customSemanticsActions: open == null
            ? null
            : {
                const CustomSemanticsAction(label: 'Aktionen zur Nachricht'):
                    open,
              },
        child: GestureDetector(
          behavior: HitTestBehavior.opaque,
          onLongPress: open,
          onSecondaryTap: open,
          child: ColoredBox(
            color: mentionsMe
                ? colors.amberSoft.withValues(alpha: 0.45)
                : Colors.transparent,
            child: Stack(
              children: [
                Padding(
                  padding: EdgeInsets.fromLTRB(
                    AppSpacing.md,
                    widget.continued ? AppSpacing.xs / 2 : AppSpacing.sm,
                    AppSpacing.md,
                    AppSpacing.xs,
                  ),
                  child: Row(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      SizedBox(
                        width: _avatarSize,
                        child: widget.continued
                            ? null
                            : ExcludeSemantics(
                                child: chatAvatar(context, message.author),
                              ),
                      ),
                      const SizedBox(width: AppSpacing.md),
                      Expanded(child: _body(context)),
                    ],
                  ),
                ),
                if (items.isNotEmpty)
                  Positioned(
                    top: 0,
                    right: AppSpacing.xs,
                    child: Focus(
                      canRequestFocus: false,
                      skipTraversal: true,
                      onFocusChange: (focused) =>
                          setState(() => _focused = focused),
                      // A screen reader presses the button whether or not it
                      // shows; a finger only hits it while it does.
                      child: Semantics(
                        container: true,
                        button: true,
                        label: _menuLabel,
                        onTap: _menu.open,
                        excludeSemantics: true,
                        child: IgnorePointer(
                          ignoring: !shown,
                          child: Opacity(
                            opacity: shown ? 1 : 0,
                            child: _menuButton(context, items),
                          ),
                        ),
                      ),
                    ),
                  ),
              ],
            ),
          ),
        ),
      ),
    );
  }

  String get _menuLabel => 'Aktionen zur Nachricht von ${_message.author.name}';

  Widget _menuButton(BuildContext context, List<Widget> items) => MenuAnchor(
    controller: _menu,
    onOpen: () => setState(() => _menuOpen = true),
    onClose: () => setState(() => _menuOpen = false),
    menuChildren: items,
    builder: (context, menu, _) => Material(
      color: context.colors.surface,
      shape: RoundedRectangleBorder(
        borderRadius: AppRadius.md,
        side: BorderSide(color: context.colors.border),
      ),
      child: AppIconButton(
        icon: Icons.more_horiz,
        tooltip: _menuLabel,
        size: ButtonSize.small,
        onPressed: () => menu.isOpen ? menu.close() : menu.open(),
      ),
    ),
  );

  List<Widget> _menuItems(BuildContext context) {
    final message = _message;
    final usable = _sent && !_deleted;
    return [
      if (usable)
        if (_actions.onReact case final react?)
          Padding(
            padding: const EdgeInsets.symmetric(horizontal: AppSpacing.sm),
            child: ChatEmojiPicker(
              onPick: (emoji) {
                _menu.close();
                react(message, emoji);
              },
            ),
          ),
      if (_sent && !widget.inThread)
        if (_actions.onOpenReplies case final reply?)
          MenuItemButton(
            leadingIcon: const Icon(Icons.reply),
            onPressed: () => reply(message),
            child: const Text('Antworten'),
          ),
      if (_sent)
        if (_actions.onCopyLink case final copy?)
          MenuItemButton(
            leadingIcon: const Icon(Icons.link),
            onPressed: () => copy(message),
            child: const Text('Link kopieren'),
          ),
      if (usable)
        if (_actions.onDelete case final delete?)
          MenuItemButton(
            leadingIcon: Icon(Icons.delete_outline, color: context.colors.rose),
            onPressed: () => _confirm(
              title: 'Nachricht löschen?',
              message:
                  'Der Text verschwindet für alle. Dass du sie gelöscht '
                  'hast, bleibt sichtbar.',
              confirm: 'Löschen',
              then: () => delete(message),
            ),
            child: Text(
              'Nachricht löschen',
              style: TextStyle(color: context.colors.rose),
            ),
          ),
    ];
  }

  Future<void> _confirm({
    required String title,
    required String message,
    required String confirm,
    required VoidCallback then,
  }) async {
    final confirmed = await confirmAction(
      context,
      title: title,
      message: message,
      confirmLabel: confirm,
    );
    if (confirmed) then();
  }

  Widget _body(BuildContext context) {
    final message = _message;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        if (!widget.continued) _header(context),
        if (message.deletion case final deletion?)
          _deletedLine(context, deletion)
        else ...[
          _text(context),
          if (message.visit case final visit?)
            Padding(
              padding: const EdgeInsets.only(top: AppSpacing.sm),
              child: ChatVisitCard(
                visit: visit,
                onOpen: switch (_actions.onOpenVisit) {
                  final open? => () => open(visit),
                  null => null,
                },
              ),
            ),
          if (message.reactions.isNotEmpty)
            Padding(
              padding: const EdgeInsets.only(top: AppSpacing.xs),
              child: Wrap(
                spacing: AppSpacing.sm,
                children: [
                  for (final reaction in message.reactions)
                    _Reaction(
                      reaction,
                      onTap: switch (_actions.onReact) {
                        final react? when _sent => () => react(
                          message,
                          reaction.emoji,
                        ),
                        _ => null,
                      },
                    ),
                ],
              ),
            ),
        ],
        if (!_sent) _delivery(context),
        if (message.replies case final replies? when !widget.inThread)
          _replies(context, replies),
      ],
    );
  }

  Widget _header(BuildContext context) {
    final author = _message.author;
    return Wrap(
      spacing: AppSpacing.sm,
      crossAxisAlignment: WrapCrossAlignment.center,
      children: [
        Text(
          author.name,
          style: author.pseudonymised
              ? AppText.chatAuthor.copyWith(
                  color: context.colors.muted,
                  fontStyle: FontStyle.italic,
                )
              : AppText.chatAuthor,
        ),
        if (author.role case final role? when !author.pseudonymised)
          Text(role, style: context.smallText),
        Text(timeDe(_message.at), style: context.smallText),
      ],
    );
  }

  /// The text with every mention marked and naming the person as they are
  /// called now, the reader's own in the warmer colour. A mention that does not
  /// fit the text is left as written.
  Widget _text(BuildContext context) {
    final colors = context.colors;
    final text = _message.text;
    final children = <TextSpan>[];
    var end = 0;
    final mentions = [..._message.mentions]
      ..sort((a, b) => a.start.compareTo(b.start));
    for (final ChatMention(:start, end: stop, :name, :isMe) in mentions) {
      if (start < end ||
          stop <= start ||
          stop > text.length ||
          text[start] != '@') {
        continue;
      }
      children
        ..add(TextSpan(text: text.substring(end, start)))
        ..add(
          TextSpan(
            text: '@$name',
            style: TextStyle(
              fontWeight: FontWeight.w700,
              color: isMe ? colors.amberInk : colors.tealInk,
              backgroundColor: isMe ? colors.amberSoft : colors.tealSoft,
            ),
          ),
        );
      end = stop;
    }
    children.add(TextSpan(text: text.substring(end)));
    return Text.rich(TextSpan(children: children), style: AppText.chatText);
  }

  Widget _deletedLine(BuildContext context, ChatDeletion deletion) {
    final by = deletion.role == null
        ? deletion.by
        : '${deletion.by} (${deletion.role})';
    return _status(
      context,
      Icons.delete_outline,
      'Nachricht gelöscht von $by, ${_clock(deletion.at)} Uhr',
    );
  }

  /// The time of something that happened to the message, with the date when it
  /// was another day.
  String _clock(DateTime at) =>
      DateUtils.isSameDay(at, _message.at) ? timeDe(at) : dateTimeDe(at);

  /// An icon and a line of secondary text.
  Widget _status(
    BuildContext context,
    IconData icon,
    String text, {
    Color? color,
  }) {
    color ??= context.colors.muted;
    return Padding(
      padding: const EdgeInsets.only(top: AppSpacing.xs),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Icon(icon, size: AppIconSize.sm, color: color),
          const SizedBox(width: AppSpacing.sm),
          Expanded(
            child: Text(text, style: context.smallText.copyWith(color: color)),
          ),
        ],
      ),
    );
  }

  Widget _delivery(BuildContext context) {
    final waiting = _message.delivery == ChatDelivery.waiting;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        if (waiting)
          _status(
            context,
            Icons.schedule,
            _message.kept
                ? 'Wartet – wird gesendet, sobald du online bist'
                : 'Wartet – Gerätespeicher voll, bitte die App offen lassen',
          )
        else
          _status(
            context,
            Icons.error_outline,
            'Nicht gesendet: ${_message.rejection ?? 'abgelehnt'}',
            color: context.colors.rose,
          ),
        Wrap(
          spacing: AppSpacing.sm,
          children: [
            // What was refused would otherwise have to be typed again.
            if (!waiting)
              AppButton.tertiary(
                label: 'Text kopieren',
                size: ButtonSize.small,
                onPressed: _copyText,
              ),
            if (_actions.onDiscard case final discard?)
              AppButton.tertiary(
                label: 'Nachricht verwerfen',
                size: ButtonSize.small,
                tone: ButtonTone.destructive,
                onPressed: () => _confirm(
                  title: 'Nachricht verwerfen?',
                  // A waiting one may be under way, or have arrived with its
                  // answer lost.
                  message: waiting
                      ? 'Vielleicht ist sie schon angekommen, dann bleibt sie '
                            'im Raum. Sie wird nicht erneut gesendet.'
                      : 'Sie wird nicht gesendet.',
                  confirm: 'Verwerfen',
                  then: () => discard(_message),
                ),
              ),
          ],
        ),
      ],
    );
  }

  Future<void> _copyText() async {
    await Clipboard.setData(ClipboardData(text: _message.text));
    if (mounted) showNotice(context, 'Text kopiert');
  }

  Widget _replies(BuildContext context, ChatReplies replies) {
    return Wrap(
      spacing: AppSpacing.xs,
      crossAxisAlignment: WrapCrossAlignment.center,
      children: [
        for (final person in replies.people.take(3))
          ExcludeSemantics(
            child: chatAvatar(context, person, size: AppIconSize.xl),
          ),
        AppButton.tertiary(
          label: antworten(replies.count),
          size: ButtonSize.small,
          onPressed: switch (_actions.onOpenReplies) {
            final open? => () => open(_message),
            null => null,
          },
        ),
        Text('zuletzt ${_clock(replies.lastAt)}', style: context.smallText),
        if (replies.unread || replies.mentions > 0)
          ChatNewMark(
            mentions: replies.mentions,
            unreadLabel: 'Neue Antworten',
          ),
      ],
    );
  }
}

/// One emoji with the number of people behind it; a tap sets or takes back the
/// reader's own.
class _Reaction extends StatelessWidget {
  const _Reaction(this.reaction, {required this.onTap});

  final ChatReaction reaction;
  final VoidCallback? onTap;

  @override
  Widget build(BuildContext context) {
    final colors = context.colors;
    final ChatReaction(:emoji, :count, :mine, :names) = reaction;
    // Material's own rule for how small a tap target may be.
    final padded =
        Theme.of(context).materialTapTargetSize == MaterialTapTargetSize.padded;
    return Tooltip(
      message: names.isEmpty
          ? 'Reagieren mit ${chatEmojiName(emoji)}'
          : names.join(', '),
      child: Semantics(
        container: true,
        button: true,
        enabled: onTap != null,
        toggled: mine,
        label: [
          chatEmojiName(emoji),
          count == 1 ? '1 Reaktion' : '$count Reaktionen',
          if (mine) 'deine eingeschlossen',
        ].join(', '),
        onTap: onTap,
        excludeSemantics: true,
        child: InkWell(
          onTap: onTap,
          borderRadius: AppRadius.pill,
          child: ConstrainedBox(
            constraints: BoxConstraints(minHeight: padded ? 48 : 32),
            child: Center(
              widthFactor: 1,
              heightFactor: 1,
              child: DecoratedBox(
                decoration: BoxDecoration(
                  color: mine ? colors.tealSoft : colors.surface,
                  borderRadius: AppRadius.pill,
                  border: Border.all(color: mine ? colors.teal : colors.border),
                ),
                child: Padding(
                  padding: const EdgeInsets.symmetric(
                    horizontal: AppSpacing.md,
                    vertical: AppSpacing.xs,
                  ),
                  child: Row(
                    mainAxisSize: MainAxisSize.min,
                    children: [
                      Text(emoji, style: AppText.chatReaction),
                      const SizedBox(width: AppSpacing.xs),
                      Text(
                        '$count',
                        style: AppText.chatReaction.copyWith(
                          color: mine ? colors.tealInk : colors.muted,
                        ),
                      ),
                    ],
                  ),
                ),
              ),
            ),
          ),
        ),
      ),
    );
  }
}
