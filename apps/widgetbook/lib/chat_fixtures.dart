import 'package:nahbar/chat_models.dart';

/// The moment the chat use cases are read at: Monday, 14 December 2026.
final chatNow = DateTime(2026, 12, 14, 9);

DateTime _on(int day, int hour, int minute) =>
    DateTime(2026, 12, day, hour, minute);

/// Rooms in every state.
final fixtureRooms = [
  ChatRoomView(
    id: 'allgemein',
    name: 'Allgemein',
    unread: true,
    preview: 'Nicole: Die Weihnachtsfeier beginnt um 18 Uhr.',
    lastAt: _on(14, 8, 2),
  ),
  ChatRoomView(
    id: 'autos',
    name: 'Autos & Material',
    preview: 'Thomas: Winterreifen sind drauf.',
    lastAt: _on(11, 16, 40),
  ),
  const ChatRoomView(id: 'fortbildung', name: 'Fortbildung', muted: true),
  ChatRoomView(
    id: 'fruehdienst',
    name: 'Frühdienst',
    unread: true,
    mentions: 1,
    preview: 'Fatima: @Petra Lindner die Handschuhe in Größe M sind leer.',
    lastAt: _on(14, 8, 20),
  ),
  ChatRoomView(
    id: 'vertretung',
    name: 'Vertretung und Tausch für alle Teams in Düsseldorf und Umgebung',
    preview: 'Markus: Ich kann ab 11:00 Uhr.',
    lastAt: _on(13, 17, 5),
  ),
  ChatRoomView(
    id: 'sommerfest',
    name: 'Sommerfest',
    archived: true,
    preview: 'Nicole: Danke fürs Kommen!',
    lastAt: DateTime(2026, 7, 3, 12),
  ),
];

/// A room the person manages but is not in.
const fixtureClosedRoom = ChatRoomView.notJoined(
  id: 'leitung',
  name: 'Leitungsrunde',
  membership: ChatMembership.people,
  memberCount: 4,
);
