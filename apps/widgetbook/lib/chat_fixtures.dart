import 'package:material_ui/material_ui.dart';
import 'package:nahbar/chat_models.dart';

import 'use_case.dart';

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

/// A colleague's visit: no client for someone who may not open it.
final fixtureVisit = ChatVisitView(
  id: 'visit-1',
  start: _on(17, 14, 0),
  end: _on(17, 16, 0),
  service: 'Hauswirtschaft',
);

/// The same kind of visit for someone who may open it.
final fixtureClientVisit = ChatVisitView(
  id: 'visit-2',
  start: _on(18, 8, 30),
  end: _on(18, 10, 0),
  service: 'Einzelbetreuung',
  client: 'Anna Berger',
  address: 'Aachener Straße 18, 40223 Düsseldorf',
);

/// The people of the chat, invented like the demo data they come from. The
/// reader is Petra.
const chatPetra = ChatPerson(id: 'e-petra', name: 'Petra Lindner');
const chatNicole = ChatPerson(
  id: 'e-nicole',
  name: 'Nicole Hartmann',
  role: 'Teamleitung',
);
const chatThomas = ChatPerson(id: 'e-thomas', name: 'Thomas Klein');
const chatAylin = ChatPerson(id: 'e-aylin', name: 'Aylin Demir');
const chatFatima = ChatPerson(id: 'e-fatima', name: 'Fatima Yilmaz');

/// Every action, each answering with a snack bar.
ChatActions fixtureActions(BuildContext context) => ChatActions(
  onReact: (_, emoji) => tapped(context, 'Reaktion $emoji')(),
  onOpenReplies: (_) => tapped(context, 'Antworten öffnen')(),
  onCopyLink: (_) => tapped(context, 'Link kopiert')(),
  onDelete: (_) => tapped(context, 'Gelöscht')(),
  onDiscard: (_) => tapped(context, 'Verworfen')(),
  onOpenVisit: (_) => tapped(context, 'Einsatz öffnen')(),
);

final fixtureGreeting = ChatMessageView(
  id: 'm1',
  author: chatNicole,
  at: _on(14, 7, 12),
  text:
      'Guten Morgen zusammen! Heute wird bei Bus und Bahn gestreikt. Bitte '
      'plant für die Wege mehr Zeit ein.',
  reactions: const [
    ChatReaction(emoji: '👍', count: 6, mine: true),
    ChatReaction(emoji: '☕', count: 2, names: ['Thomas Klein', 'Aylin Demir']),
  ],
);

final fixtureFollowUp = ChatMessageView(
  id: 'm2',
  author: chatNicole,
  at: _on(14, 7, 13),
  text: 'Wer sich verspätet, schreibt kurz hier.',
);

final fixtureSwapRequest = ChatMessageView(
  id: 'm4',
  author: chatAylin,
  at: _on(14, 7, 48),
  text:
      'Kann jemand am Donnerstag meinen Nachmittag übernehmen? Ich muss die '
      'Kinder früher abholen.',
  visit: fixtureVisit,
  replies: ChatReplies(
    count: 4,
    lastAt: _on(14, 8, 5),
    people: const [chatPetra, chatNicole],
  ),
);

/// The mention of „@[name]“ in [text].
ChatMention _mention(String text, String id, String name, {bool isMe = false}) {
  final start = text.indexOf('@$name');
  return ChatMention(
    personId: id,
    name: name,
    start: start,
    end: start + name.length + 1,
    isMe: isMe,
  );
}

const _gloves =
    '@Nicole Hartmann @Petra Lindner die Handschuhe in Größe M sind leer. '
    'Wisst ihr, ob im Lager noch welche sind?';

final fixtureMention = ChatMessageView(
  id: 'm5',
  author: chatFatima,
  at: _on(14, 8, 20),
  text: _gloves,
  mentions: [
    _mention(_gloves, 'e-nicole', 'Nicole Hartmann'),
    _mention(_gloves, 'e-petra', 'Petra Lindner', isMe: true),
  ],
);

/// Replies the person has not read, two of them for them.
final fixtureNewReplies = ChatMessageView(
  id: 'm6',
  author: chatPetra,
  at: _on(14, 8, 22),
  text: 'Wer fährt heute am Lager vorbei?',
  replies: ChatReplies(
    count: 3,
    lastAt: _on(14, 8, 40),
    people: const [chatThomas, chatFatima],
    unread: true,
    mentions: 2,
  ),
);

final fixtureWaiting = ChatMessageView(
  id: 'm7',
  author: chatPetra,
  at: _on(14, 8, 26),
  text: 'Im Lager ist noch eine Packung, zweites Regal links. 🙌',
  delivery: ChatDelivery.waiting,
);

final fixtureRejected = ChatMessageView(
  id: 'm8',
  author: chatPetra,
  at: _on(14, 8, 27),
  text: 'Bis gleich!',
  delivery: ChatDelivery.rejected,
  rejection: 'Der Raum wurde archiviert.',
);

final fixtureDeleted = ChatMessageView(
  id: 'm9',
  author: chatThomas,
  at: _on(14, 9, 5),
  deletion: ChatDeletion(
    by: 'Nicole Hartmann',
    role: 'PDL',
    at: _on(14, 9, 20),
  ),
);

final fixtureFormer = ChatMessageView(
  id: 'm0',
  author: const ChatPerson(
    id: 'e-former',
    name: 'Ehemalige Person 12',
    pseudonymised: true,
  ),
  at: _on(14, 6, 58),
  text: 'Der Schlüssel für das Lager hängt wieder am Brett.',
);

/// A room the person manages but is not in.
const fixtureClosedRoom = ChatRoomView.notJoined(
  id: 'leitung',
  name: 'Leitungsrunde',
  membership: ChatMembership.people,
  memberCount: 4,
);
