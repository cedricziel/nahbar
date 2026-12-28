import 'dart:math';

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
/// key per room and thread, or what was typed in one is sent to the next; keep
/// what [onChanged] reports and pass it as [initialDraft] to take it up again.
class ChatComposer extends StatefulWidget {
  const ChatComposer({
    super.key,
    required this.hint,
    required this.onSend,
    this.members = const [],
    this.loadVisits,
    this.archived = false,
    this.initialDraft,
    this.onChanged,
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

  /// What the field starts with.
  final ChatDraft? initialDraft;

  /// Told when text, mentions or visit change, the text as typed. After sending
  /// it reports an empty draft.
  final ValueChanged<ChatDraft>? onChanged;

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
  static final _wordCharacter = RegExp(r'[\p{L}\p{N}]', unicode: true);

  late final _controller = TextEditingController.fromValue(
    TextEditingValue(
      text: widget.initialDraft?.text ?? '',
      selection: TextSelection.collapsed(
        offset: widget.initialDraft?.text.length ?? 0,
      ),
    ),
  );
  late final _focus = FocusNode(onKeyEvent: _handleKey);
  final _emojiMenu = MenuController();
  final _highlightedKey = GlobalKey();

  /// The mentions chosen from the list, where they stand now: only that tells
  /// two members of one name apart.
  var _picked = <ChatMention>[];

  /// The text before the latest change.
  var _text = '';
  ChatVisitView? _visit;
  var _highlight = 0;
  String? _query;

  /// Where the „@“ is whose list was closed with Escape.
  int? _dismissedAt;

  @override
  void initState() {
    super.initState();
    _picked = [...?widget.initialDraft?.mentions];
    _text = _controller.text;
    _visit = widget.initialDraft?.visit;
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
    if (text != _text) {
      _moveMentions(_text, text, _controller.selection.end);
      _text = text;
      _report();
    }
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

  void _report() => widget.onChanged?.call(
    ChatDraft(
      text: _controller.text,
      mentions: _pickedIn(_controller.text),
      visit: _visit,
    ),
  );

  static ChatMention _moved(ChatMention mention, int by) => ChatMention(
    personId: mention.personId,
    name: mention.name,
    start: mention.start + by,
    end: mention.end + by,
  );

  /// Keeps the picked mentions on their text through an edit of [before] into
  /// [after], and forgets those the edit touched.
  void _moveMentions(String before, String after, int cursor) {
    final shorter = min(before.length, after.length);
    // An edit ends at the cursor, which settles which of two equal stretches
    // of text changed.
    final behind = cursor < 0 ? shorter : min(shorter, after.length - cursor);
    var suffix = 0;
    while (suffix < behind &&
        before[before.length - 1 - suffix] ==
            after[after.length - 1 - suffix]) {
      suffix++;
    }
    var prefix = 0;
    while (prefix < shorter - suffix && before[prefix] == after[prefix]) {
      prefix++;
    }
    final replaced = before.length - suffix;
    _picked = [
      for (final mention in _picked)
        if (mention.end <= prefix)
          mention
        else if (mention.start >= replaced)
          _moved(mention, after.length - before.length),
    ];
  }

  /// The members by name; several may share one.
  Map<String, List<ChatPerson>> get _byName {
    final byName = <String, List<ChatPerson>>{};
    for (final person in widget.members) {
      (byName[person.name] ??= []).add(person);
    }
    return byName;
  }

  /// The names written in [text], at each „@“ the longest of [names].
  static Iterable<RegExpMatch> _namesIn(String text, Iterable<String> names) =>
      names.isEmpty ? const [] : mentionPattern(names).allMatches(text);

  /// The picked mentions [text] still names, [lead] characters having been cut
  /// from the front of the field's text.
  List<ChatMention> _pickedIn(String text, {int lead = 0}) {
    // A longer name typed on by hand is the one meant.
    final ends = {
      for (final match in _namesIn(text, _byName.keys)) match.start: match.end,
    };
    return [
      for (final mention in _picked)
        if (mention.start >= lead &&
            mention.end - lead <= text.length &&
            (mention.end - lead == text.length ||
                !_wordCharacter.hasMatch(text[mention.end - lead])) &&
            (ends[mention.start - lead] ?? 0) <= mention.end - lead)
          _moved(mention, -lead),
    ];
  }

  /// Who [text] names: the picked mentions, and any name typed in full that
  /// only one member has.
  List<ChatMention> _mentionsIn(String text, {int lead = 0}) {
    final found = _pickedIn(text, lead: lead);
    final byName = _byName;
    for (final match in _namesIn(text, byName.keys)) {
      final people = byName[match[1]]!;
      if (people.length == 1 &&
          !found.any((m) => m.start < match.end && match.start < m.end)) {
        found.add(
          ChatMention(
            personId: people.single.id,
            name: match[1]!,
            start: match.start,
            end: match.end,
          ),
        );
      }
    }
    return found..sort((a, b) => a.start.compareTo(b.start));
  }

  /// A name in the text that several members have, with nobody picked for it.
  String? get _unclearName {
    final text = _controller.text;
    final byName = _byName;
    final named = _mentionsIn(text);
    for (final match in _namesIn(text, byName.keys)) {
      if (byName[match[1]]!.length > 1 &&
          !named.any((m) => m.start == match.start)) {
        return match[1];
      }
    }
    return null;
  }

  /// The cursor, or the end of the text while the field never had one.
  TextSelection get _selection => _controller.selection.isValid
      ? _controller.selection
      : TextSelection.collapsed(offset: _controller.text.length);

  _Mention? get _mention {
    final selection = _selection;
    if (!selection.isCollapsed) return null;
    final text = _controller.text;
    final cursor = selection.start;
    // Only at the end of a word and outside a finished mention: picking there
    // would leave the rest of the old name behind.
    if (cursor < text.length && _wordCharacter.hasMatch(text[cursor])) {
      return null;
    }
    final match = _mentionAtCursor.firstMatch(text.substring(0, cursor));
    if (match == null ||
        _mentionsIn(text).any((m) => m.start < cursor && cursor < m.end)) {
      return null;
    }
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
    // Behind a selection, not in its place.
    final at = _selection.end;
    final spaced = at == 0 || _controller.text[at - 1].trim().isEmpty
        ? '@'
        : ' @';
    _dismissedAt = null;
    _replace(at, at, spaced);
  }

  void _pick(ChatPerson person) {
    final mention = _mention;
    if (mention == null) return;
    // A pick being written over can read like the new one and would stay.
    _picked.removeWhere((m) => m.start < mention.end && mention.at < m.end);
    _replace(mention.at, mention.end, '@${person.name} ');
    _picked.add(
      ChatMention(
        personId: person.id,
        name: person.name,
        start: mention.at,
        end: mention.at + person.name.length + 1,
      ),
    );
    _report();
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
        if (event is! KeyRepeatEvent) {
          _pick(candidates[_highlight % candidates.length]);
        }
      } else if (key == LogicalKeyboardKey.escape) {
        setState(() => _dismissedAt = _mention?.at);
      } else {
        return KeyEventResult.ignored;
      }
      return KeyEventResult.handled;
    }
    if (enter && !shift && _desktop) {
      // A key held after picking a name would send the half-written message.
      if (event is! KeyRepeatEvent) _send();
      return KeyEventResult.handled;
    }
    return KeyEventResult.ignored;
  }

  bool get _canSend => !widget.archived && _controller.text.trim().isNotEmpty;

  void _send() {
    if (!_canSend) return;
    final typed = _controller.text;
    final text = typed.trim();
    final draft = ChatDraft(
      text: text,
      mentions: _mentionsIn(text, lead: typed.length - typed.trimLeft().length),
      visit: _visit,
    );
    _visit = null;
    _dismissedAt = null;
    _picked = [];
    _controller.clear();
    widget.onSend(draft);
  }

  Future<void> _linkVisit() async {
    final visit = await showChatVisitPicker(context, load: widget.loadVisits!);
    if (visit == null || !mounted) return;
    _setVisit(visit);
    _focus.requestFocus();
  }

  void _setVisit(ChatVisitView? visit) {
    setState(() => _visit = visit);
    _report();
  }

  @override
  Widget build(BuildContext context) {
    final colors = context.colors;
    final candidates = _candidates;
    final active = !widget.archived;
    final unclear = active && candidates.isEmpty ? _unclearName : null;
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
                      onRemove: () => _setVisit(null),
                    ),
                  ),
                ),
              if (!active)
                _note(context, Icons.archive_outlined, _archivedHint),
              if (unclear != null)
                Semantics(
                  container: true,
                  liveRegion: true,
                  child: _note(
                    context,
                    Icons.person_off_outlined,
                    '„@$unclear“ erwähnt niemanden, weil mehrere so heißen. '
                    'Setze den Cursor hinter den Namen und wähle aus.',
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
                    hintText: active ? widget.hint : null,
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

  /// A line above the field about what it cannot do.
  Widget _note(BuildContext context, IconData icon, String text) => Padding(
    padding: const EdgeInsets.fromLTRB(
      AppSpacing.md,
      AppSpacing.md,
      AppSpacing.md,
      0,
    ),
    child: Row(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Icon(icon, size: AppIconSize.sm, color: context.colors.muted),
        const SizedBox(width: AppSpacing.sm),
        Expanded(child: Text(text, style: context.smallText)),
      ],
    ),
  );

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
