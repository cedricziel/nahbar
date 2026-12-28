/// What the chat components show. A screen maps its data to these; they know
/// nothing about the API. Times are local.
library;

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
    this.carer,
    this.client,
    this.address,
  });

  final String id;
  final DateTime start;
  final DateTime end;
  final String service;
  final String? carer;

  /// Null for a person who may not open the visit, as is [address].
  final String? client;
  final String? address;
}
