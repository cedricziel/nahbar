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
  });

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
}
