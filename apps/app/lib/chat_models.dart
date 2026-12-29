/// What the chat components show. A screen maps its data to these; they know
/// nothing about the API. Times are local.
library;

/// The emoji a person reacts with and inserts while writing. Each needs a glyph
/// in the bundled `NotoColorEmoji` subset.
const chatReactions = [
  '👍',
  '\u2764\uFE0F',
  '😊',
  '😂',
  '🙏',
  '🙌',
  '🎉',
  '👀',
  '✅',
  '☕',
];

/// A member of staff as the chat shows them.
class ChatPerson {
  const ChatPerson({
    required this.id,
    required this.name,
    this.role,
    this.roleKeys = const [],
    this.pseudonymised = false,
    this.inactive = false,
  });

  final String id;

  /// The pseudonym when [pseudonymised].
  final String name;

  /// The role beside the name, where it matters, e.g. „Teamleitung“.
  final String? role;

  /// The roles the login holds; only a new room for certain roles needs them.
  final List<String> roleKeys;
  final bool pseudonymised;

  /// Chosen for a room but not able to take part just now.
  final bool inactive;
}

/// Someone named in a text: the characters from [start] to [end] are „@“ and
/// their name as it was written. The offsets count UTF-16 code units, as Dart
/// strings do.
class ChatMention {
  const ChatMention({
    required this.personId,
    required this.name,
    required this.start,
    required this.end,
    this.isMe = false,
  });

  final String personId;

  /// The name shown after the „@“: the one the person has now, or their
  /// pseudonym, whatever was written.
  final String name;
  final int start;
  final int end;
  final bool isMe;
}

class ChatReaction {
  const ChatReaction({
    required this.emoji,
    required this.count,
    this.mine = false,
    this.names = const [],
  });

  final String emoji;
  final int count;

  /// Whether the person reading is one of them.
  final bool mine;

  /// Who reacted, if known; shown as a tooltip.
  final List<String> names;
}

/// The replies below a message.
class ChatReplies {
  const ChatReplies({
    required this.count,
    required this.lastAt,
    this.people = const [],
    this.unread = false,
    this.mentions = 0,
  });

  final int count;
  final DateTime lastAt;
  final List<ChatPerson> people;

  /// A reply the person has not read: a dot.
  final bool unread;

  /// Unread replies that mention the person or answer their own message: a
  /// number.
  final int mentions;
}

/// Who removed a message's content, and when.
class ChatDeletion {
  const ChatDeletion({required this.by, required this.at, this.role});

  final String by;
  final String? role;
  final DateTime at;
}

/// Whether a message reached the server. A [waiting] one is queued on the
/// device, a [rejected] one was refused.
enum ChatDelivery { sent, waiting, rejected }

/// Matches „@“ followed by one of [names], which must not be empty; group 1 is
/// the name. The longest wins, so „@Anna Berger“ is not also „@Anna“, and
/// „@Annabel“ is neither.
RegExp mentionPattern(Iterable<String> names) {
  final longestFirst = names.toList()
    ..sort((a, b) => b.length.compareTo(a.length));
  return RegExp(
    '@(${longestFirst.map(RegExp.escape).join('|')})(?![\\p{L}\\p{N}])',
    unicode: true,
  );
}

/// Something in the history of a room.
sealed class ChatEntry {
  const ChatEntry({required this.id, required this.at});

  /// Unique among all entries of a room, and the same for as long as the entry
  /// exists.
  final String id;
  final DateTime at;
}

/// What the system records in a room, such as „Nicole hat Aylin hinzugefügt“.
class ChatRoomNoteView extends ChatEntry {
  const ChatRoomNoteView({
    required super.id,
    required super.at,
    required this.text,
  });

  final String text;
}

/// A message keeps its [id] from waiting to sent: it must not come back under
/// another one, or the reader's place and the row's state are lost.
class ChatMessageView extends ChatEntry {
  const ChatMessageView({
    required super.id,
    required this.author,
    required super.at,
    this.text = '',
    this.mentions = const [],
    this.reactions = const [],
    this.replies,
    this.visit,
    this.delivery = ChatDelivery.sent,
    this.rejection,
    this.deletion,
    this.kept = true,
  });

  final ChatPerson author;
  final String text;
  final List<ChatMention> mentions;
  final List<ChatReaction> reactions;
  final ChatReplies? replies;
  final ChatVisitView? visit;
  final ChatDelivery delivery;

  /// Why a [ChatDelivery.rejected] message was refused.
  final String? rejection;

  /// Set for a deleted message; its text, mentions, visit and reactions are
  /// not shown.
  final ChatDeletion? deletion;

  /// False for a waiting message the device had no room to keep: it is lost
  /// with the app.
  final bool kept;
}

/// What a person has written. [mentions] says who is named where in [text], in
/// the order of the text; one person may be named more than once.
class ChatDraft {
  const ChatDraft({required this.text, this.mentions = const [], this.visit});

  final String text;
  final List<ChatMention> mentions;
  final ChatVisitView? visit;
}

/// What a person may do with the messages of a room. A null action is not
/// offered, so the screen passes only what the person's rights and the room
/// allow. Deleting and discarding are confirmed before the callback runs.
class ChatActions {
  const ChatActions({
    this.onReact,
    this.onOpenReplies,
    this.onCopyLink,
    this.onDelete,
    this.onDiscard,
    this.onOpenVisit,
  });

  /// Sets the person's reaction, or takes it back when it is already set.
  final void Function(ChatMessageView message, String emoji)? onReact;

  /// Opens the replies of a message, to read or to answer.
  final void Function(ChatMessageView message)? onOpenReplies;
  final void Function(ChatMessageView message)? onCopyLink;
  final void Function(ChatMessageView message)? onDelete;

  /// Drops a waiting or rejected message.
  final void Function(ChatMessageView message)? onDiscard;
  final void Function(ChatVisitView visit)? onOpenVisit;
}

/// One room of the list.
class ChatRoomView {
  const ChatRoomView({
    required this.id,
    required this.name,
    this.unread = false,
    this.mentions = 0,
    this.muted = false,
    this.archived = false,
    this.preview,
    this.lastAt,
  }) : membership = null,
       memberCount = null;

  /// A room the person may manage but is not in: they see that it exists and
  /// nothing of what is said.
  const ChatRoomView.notJoined({
    required this.id,
    required this.name,
    required ChatMembership this.membership,
    required int this.memberCount,
    this.archived = false,
  }) : unread = false,
       mentions = 0,
       muted = false,
       preview = null,
       lastAt = null;

  final String id;
  final String name;

  /// Something new since the person read the room: a dot.
  final bool unread;

  /// Unread mentions and replies to own messages: a number.
  final int mentions;
  final bool muted;
  final bool archived;

  /// The last message as one line, e.g. „Thomas: Winterreifen sind drauf.“
  final String? preview;
  final DateTime? lastAt;

  /// Who is in a room the person has not joined, and how many; else null.
  final ChatMembership? membership;
  final int? memberCount;

  bool get joined => membership == null;
}

/// Who is in a room: every member of staff, holders of certain roles, or chosen
/// people.
enum ChatMembership {
  all('Alle Mitarbeitenden'),
  roles('Bestimmte Rollen'),
  people('Bestimmte Personen');

  const ChatMembership(this.label);

  final String label;
}

/// A visit linked in a message, as it was when the message was sent.
class ChatVisitView {
  const ChatVisitView({
    required this.id,
    required this.start,
    required this.end,
    required this.service,
    this.client,
    this.address,
  });

  final String id;
  final DateTime start;
  final DateTime end;
  final String service;

  /// Null for a person who may not open the visit, as is [address].
  final String? client;
  final String? address;
}

/// A room a person wants to create.
class ChatRoomDraft {
  const ChatRoomDraft({
    required this.name,
    required this.membership,
    this.purpose = '',
    this.roleKeys = const [],
    this.personIds = const [],
  });

  final String name;
  final String purpose;
  final ChatMembership membership;

  /// Set for [ChatMembership.roles].
  final List<String> roleKeys;

  /// Set for [ChatMembership.people], the creator first.
  final List<String> personIds;
}
