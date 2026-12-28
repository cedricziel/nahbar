import 'package:flutter/foundation.dart';
import 'package:flutter/services.dart';
import 'package:material_ui/material_ui.dart';

import 'buttons.dart';
import 'chat_emoji.dart';
import 'chat_message.dart' show chatAvatar;
import 'chat_models.dart';
import 'chat_visit.dart';
import 'theme.dart';

export 'chat_visit.dart';

/// Where a message is written: text with mentions of [members], a linked visit
/// and emoji. On a desktop Enter sends and Shift+Enter starts a new line; on a
/// phone Enter starts a new line. [onSend] takes the message over, so the field
/// is empty afterwards: a message that cannot be delivered shows in the
/// timeline as waiting or rejected. The draft lives in the widget, so give it a
/// key per room and thread, or what was typed in one is sent to the next.
class ChatComposer extends StatefulWidget {
  const ChatComposer({
    super.key,
    required this.hint,
    required this.onSend,
    this.members = const [],
    this.loadVisits,
    this.archived = false,
  });

  /// What the empty field says, e.g. „Nachricht an Frühdienst“.
  final String hint;
  final ValueChanged<ChatDraft> onSend;

  /// Who can be mentioned: the members of the room.
  final List<ChatPerson> members;

  /// The visits the person may link; null offers no link, as in a thread of a
  /// person without visits.
  final Future<List<ChatVisitView>> Function()? loadVisits;

  /// An archived room stays readable but takes no messages.
  final bool archived;

  @override
  State<ChatComposer> createState() => _ChatComposerState();
}

/// An „@“ before the cursor and what has been typed of the name after it.
typedef _Mention = ({int at, int end, String query});

class _ChatComposerState extends State<ChatComposer> {
  static const _archivedHint =
      'Dieser Raum ist archiviert. Der Verlauf bleibt lesbar.';
  static const _pickerHeight = 192.0;
  static final _mentionAtCursor = RegExp(r'(^|\s)@([^@\n\s][^@\n]{0,39})?$');

  final _controller = TextEditingController();
  late final _focus = FocusNode(onKeyEvent: _handleKey);
  final _emojiMenu = MenuController();
  final _highlightedKey = GlobalKey();

  /// Chosen from the list, so two members of one name stay apart.
  final _picked = <ChatPerson>[];
  ChatVisitView? _visit;
  var _highlight = 0;
  String? _query;

  /// Where the „@“ is whose list was closed with Escape.
  int? _dismissedAt;

  @override
  void initState() {
    super.initState();
    _controller.addListener(_changed);
  }

  @override
  void dispose() {
    _controller.dispose();
    _focus.dispose();
    super.dispose();
  }

  void _changed() {
    final text = _controller.text;
    final dismissed = _dismissedAt;
    if (dismissed != null &&
        (dismissed >= text.length || text[dismissed] != '@')) {
      _dismissedAt = null;
    }
    final query = _mention?.query;
    if (query != _query) {
      _query = query;
      _highlight = 0;
    }
    setState(() {});
  }

  /// The cursor, or the end of the text while the field never had one.
  TextSelection get _selection => _controller.selection.isValid
      ? _controller.selection
      : TextSelection.collapsed(offset: _controller.text.length);

  _Mention? get _mention {
    final selection = _selection;
    if (!selection.isCollapsed) return null;
    final match = _mentionAtCursor.firstMatch(
      _controller.text.substring(0, selection.start),
    );
    if (match == null) return null;
    return (
      at: match.start + match[1]!.length,
      end: selection.start,
      query: match[2] ?? '',
    );
  }

  List<ChatPerson> get _candidates {
    final mention = _mention;
    if (widget.archived || mention == null || mention.at == _dismissedAt) {
      return const [];
    }
    final query = mention.query.toLowerCase();
    // The name is complete and the text goes on.
    if (query.endsWith(' ') &&
        widget.members.any((p) => p.name.toLowerCase() == query.trimRight())) {
      return const [];
    }
    return [
      for (final person in widget.members)
        if (person.name.toLowerCase().contains(query)) person,
    ];
  }

  /// Puts [text] in place of the characters from [start] to [end] and keeps the
  /// keyboard in the field.
  void _replace(int start, int end, String text) {
    _focus.requestFocus();
    _controller.value = TextEditingValue(
      text: _controller.text.replaceRange(start, end, text),
      selection: TextSelection.collapsed(offset: start + text.length),
    );
  }

  void _insert(String text) => _replace(_selection.start, _selection.end, text);

  void _startMention() {
    final start = _selection.start;
    final spaced = start == 0 || _controller.text[start - 1].trim().isEmpty
        ? '@'
        : ' @';
    _dismissedAt = null;
    _insert(spaced);
  }

  void _pick(ChatPerson person) {
    final mention = _mention;
    if (mention == null) return;
    _picked.add(person);
    _replace(mention.at, mention.end, '@${person.name} ');
  }

  void _move(int by) {
    setState(() => _highlight = (_highlight + by) % _candidates.length);
    WidgetsBinding.instance.addPostFrameCallback((_) {
      final row = _highlightedKey.currentContext;
      if (row != null) Scrollable.ensureVisible(row, alignment: 0.5);
    });
  }

  bool get _desktop => switch (defaultTargetPlatform) {
    TargetPlatform.android || TargetPlatform.iOS => false,
    _ => true,
  };

  KeyEventResult _handleKey(FocusNode node, KeyEvent event) {
    final composing = _controller.value.composing;
    if (event is KeyUpEvent || (composing.isValid && !composing.isCollapsed)) {
      return KeyEventResult.ignored;
    }
    final key = event.logicalKey;
    final enter =
        key == LogicalKeyboardKey.enter ||
        key == LogicalKeyboardKey.numpadEnter;
    final shift = HardwareKeyboard.instance.isShiftPressed;
    final candidates = _candidates;
    if (candidates.isNotEmpty) {
      if (key == LogicalKeyboardKey.arrowDown) {
        _move(1);
      } else if (key == LogicalKeyboardKey.arrowUp) {
        _move(-1);
      } else if ((enter || key == LogicalKeyboardKey.tab) && !shift) {
        _pick(candidates[_highlight % candidates.length]);
      } else if (key == LogicalKeyboardKey.escape) {
        setState(() => _dismissedAt = _mention?.at);
      } else {
        return KeyEventResult.ignored;
      }
      return KeyEventResult.handled;
    }
    if (enter && !shift && _desktop) {
      _send();
      return KeyEventResult.handled;
    }
    return KeyEventResult.ignored;
  }

  bool get _canSend => !widget.archived && _controller.text.trim().isNotEmpty;

  /// The members named in [text], each once.
  List<ChatPerson> _mentionsIn(String text) {
    final byName = <String, ChatPerson>{};
    for (final person in [..._picked, ...widget.members]) {
      byName.putIfAbsent(person.name, () => person);
    }
    if (byName.isEmpty) return const [];
    return {
      for (final match in mentionPattern(byName.keys).allMatches(text))
        byName[match[1]]!,
    }.toList();
  }

  void _send() {
    if (!_canSend) return;
    final text = _controller.text.trim();
    final draft = ChatDraft(
      text: text,
      mentions: _mentionsIn(text),
      visit: _visit,
    );
    _visit = null;
    _dismissedAt = null;
    _controller.clear();
    _picked.clear();
    widget.onSend(draft);
  }

  Future<void> _linkVisit() async {
    final visit = await showChatVisitPicker(context, load: widget.loadVisits!);
    if (visit == null || !mounted) return;
    setState(() => _visit = visit);
    _focus.requestFocus();
  }

  @override
  Widget build(BuildContext context) {
    final colors = context.colors;
    final candidates = _candidates;
    final active = !widget.archived;
    // A tap on the list or a button must not take the keyboard from the field.
    return TextFieldTapRegion(
      child: Padding(
        padding: const EdgeInsets.all(AppSpacing.md),
        child: Material(
          color: colors.surface,
          clipBehavior: Clip.antiAlias,
          shape: RoundedRectangleBorder(
            borderRadius: AppRadius.lg,
            side: BorderSide(color: colors.border),
          ),
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              if (candidates.isNotEmpty) _picker(context, candidates),
              if (_visit case final visit? when active)
                Padding(
                  padding: const EdgeInsets.fromLTRB(
                    AppSpacing.md,
                    AppSpacing.md,
                    AppSpacing.md,
                    0,
                  ),
                  child: Align(
                    alignment: Alignment.centerLeft,
                    child: ChatVisitCard(
                      visit: visit,
                      onRemove: () => setState(() => _visit = null),
                    ),
                  ),
                ),
              Semantics(
                container: true,
                label: 'Nachricht',
                child: TextField(
                  controller: _controller,
                  focusNode: _focus,
                  enabled: active,
                  minLines: 1,
                  maxLines: 6,
                  keyboardType: TextInputType.multiline,
                  textCapitalization: TextCapitalization.sentences,
                  style: AppText.chatText,
                  decoration: InputDecoration(
                    hintText: active ? widget.hint : _archivedHint,
                    hintMaxLines: 3,
                    filled: false,
                    isDense: true,
                    border: InputBorder.none,
                    enabledBorder: InputBorder.none,
                    focusedBorder: InputBorder.none,
                    disabledBorder: InputBorder.none,
                    contentPadding: const EdgeInsets.all(AppSpacing.md),
                  ),
                ),
              ),
              _tools(context, active: active),
            ],
          ),
        ),
      ),
    );
  }

  Widget _tools(BuildContext context, {required bool active}) => Padding(
    padding: const EdgeInsets.fromLTRB(
      AppSpacing.xs,
      0,
      AppSpacing.xs,
      AppSpacing.xs,
    ),
    child: Row(
      children: [
        AppIconButton(
          icon: Icons.alternate_email,
          tooltip: 'Person erwähnen',
          onPressed: active ? _startMention : null,
        ),
        if (widget.loadVisits != null)
          AppIconButton(
            icon: Icons.event_outlined,
            tooltip: 'Einsatz verknüpfen',
            onPressed: active ? _linkVisit : null,
          ),
        MenuAnchor(
          controller: _emojiMenu,
          menuChildren: [
            Padding(
              padding: const EdgeInsets.symmetric(horizontal: AppSpacing.sm),
              child: ChatEmojiPicker(
                onPick: (emoji) {
                  _emojiMenu.close();
                  _insert(emoji);
                },
              ),
            ),
          ],
          builder: (context, menu, _) => AppIconButton(
            icon: Icons.mood,
            tooltip: 'Emoji einfügen',
            onPressed: active
                ? () => menu.isOpen ? menu.close() : menu.open()
                : null,
          ),
        ),
        const Spacer(),
        AppIconButton.filled(
          icon: Icons.send,
          tooltip: 'Senden',
          onPressed: _canSend ? _send : null,
        ),
      ],
    ),
  );

  /// The members that fit what follows the „@“.
  Widget _picker(BuildContext context, List<ChatPerson> candidates) {
    final colors = context.colors;
    final highlight = _highlight % candidates.length;
    return DecoratedBox(
      decoration: BoxDecoration(
        border: Border(bottom: BorderSide(color: colors.border)),
      ),
      child: ConstrainedBox(
        constraints: const BoxConstraints(maxHeight: _pickerHeight),
        child: SingleChildScrollView(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              for (final (index, person) in candidates.indexed)
                Semantics(
                  key: index == highlight ? _highlightedKey : null,
                  button: true,
                  selected: index == highlight,
                  child: InkWell(
                    canRequestFocus: false,
                    onTap: () => _pick(person),
                    child: Ink(
                      color: index == highlight ? colors.tealSoft : null,
                      padding: const EdgeInsets.symmetric(
                        horizontal: AppSpacing.md,
                        vertical: AppSpacing.sm,
                      ),
                      child: Row(
                        children: [
                          ExcludeSemantics(
                            child: chatAvatar(context, person, size: 28),
                          ),
                          const SizedBox(width: AppSpacing.md),
                          Expanded(
                            child: Column(
                              crossAxisAlignment: CrossAxisAlignment.start,
                              children: [
                                Text(person.name, style: AppText.infoValue),
                                if (person.role case final role?)
                                  Text(role, style: context.smallText),
                              ],
                            ),
                          ),
                        ],
                      ),
                    ),
                  ),
                ),
            ],
          ),
        ),
      ),
    );
  }
}
