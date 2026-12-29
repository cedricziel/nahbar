/// Reads the JSON of `/chat/*`.
library;

import 'api_mapping.dart';
import 'chat_api.dart';
import 'chat_models.dart';

/// The API's name of each kind of membership.
const chatMembershipKinds = {
  ChatMembership.all: 'alle',
  ChatMembership.roles: 'rollen',
  ChatMembership.people: 'personen',
};

const _membershipKinds = {
  'alle': ChatMembership.all,
  'rollen': ChatMembership.roles,
  'personen': ChatMembership.people,
};

ChatRoom chatRoomFromJson(Json row) {
  final last = row['lastMessage'] as Json?;
  return ChatRoom(
    id: row['id'] as String,
    name: row['name'] as String,
    membership: _membershipKinds[row['kind']] ?? ChatMembership.people,
    memberCount: (row['memberCount'] as num?)?.toInt() ?? 0,
    joined: row['isMember'] == true,
    canTakeOver: row['canTakeOver'] == true,
    purpose: row.text('purpose'),
    roleKeys: [...?(row['roleKeys'] as List?)?.cast<String>()],
    general: row['general'] == true,
    archived: row['archived'] == true,
    muted: row['muted'] == true,
    unread: row['unread'] == true,
    mentions: (row['mentions'] as num?)?.toInt() ?? 0,
    preview: last == null ? null : _preview(last),
    lastAt: last?.timestamp('at'),
  );
}

/// The last message of a room as one line, under the author's first name.
String _preview(Json last) {
  final author = ((last['author'] as Json)['name'] as String).split(' ').first;
  final text = last['deleted'] == true
      ? 'Nachricht gelöscht'
      : last.text('text').replaceAll(RegExp(r'\s+'), ' ').trim();
  return '$author: ${text.isEmpty ? 'Einsatz verknüpft' : text}';
}

ChatCounters chatCountersFromJson(Json data) => ChatCounters(
  mentions: (data['mentions'] as num?)?.toInt() ?? 0,
  rooms: {
    for (final room in jsonRows(data['rooms']))
      room['id'] as String: (
        unread: room['unread'] == true,
        mentions: (room['mentions'] as num?)?.toInt() ?? 0,
      ),
  },
);

ChatPage chatPageFromJson(Json data) => ChatPage(
  entries: jsonRows(data['items']).map(chatEntryFromJson).toList(),
  root: data['parent'] is Map
      ? chatMessageFromJson(data['parent'] as Json)
      : null,
  hasOlder: data['hasOlder'] == true,
  firstUnreadId: data.optionalText('firstUnreadId'),
);

ChatEntry chatEntryFromJson(Json row) => row['type'] == 'note'
    ? ChatRoomNoteView(
        id: row['id'] as String,
        at: row.timestamp('at')!,
        text: row.text('text'),
      )
    : chatMessageFromJson(row);

ChatPerson _author(Json row) => ChatPerson(
  id: row.text('id'),
  name: row.text('name'),
  role: row.optionalText('role'),
  pseudonymised: row['pseudonymised'] == true,
);

ChatDeletion _deletion(Json row) {
  final by = _author(row['by'] as Json);
  return ChatDeletion(by: by.name, role: by.role, at: row.timestamp('at')!);
}

/// A member of a room.
ChatPerson chatPersonFromJson(Json row) => ChatPerson(
  id: row['userId'] as String,
  name: row['name'] as String,
  inactive: row['inactive'] == true,
);

ChatMessageView chatMessageFromJson(Json row) {
  final replies = row['replies'] as Json?;
  final visit = row['visit'] as Json?;
  final deletion = row['deletion'] as Json?;
  return ChatMessageView(
    id: row['id'] as String,
    author: _author(row['author'] as Json),
    at: row.timestamp('at')!,
    text: row.text('text'),
    mentions: [
      for (final mention in jsonRows(row['mentions'] ?? const []))
        ChatMention(
          personId: mention['personId'] as String,
          name: mention['name'] as String,
          start: (mention['start'] as num).toInt(),
          end: (mention['end'] as num).toInt(),
          isMe: mention['isMe'] == true,
        ),
    ],
    reactions: [
      for (final reaction in jsonRows(row['reactions'] ?? const []))
        ChatReaction(
          emoji: reaction['emoji'] as String,
          count: (reaction['count'] as num).toInt(),
          mine: reaction['mine'] == true,
          names: [...?(reaction['names'] as List?)?.cast<String>()],
        ),
    ],
    replies: replies == null
        ? null
        : ChatReplies(
            count: (replies['count'] as num).toInt(),
            lastAt: replies.timestamp('lastAt')!,
            people: [
              for (final person in jsonRows(replies['people'] ?? const []))
                _author(person),
            ],
            unread: replies['unread'] == true,
            mentions: (replies['mentions'] as num?)?.toInt() ?? 0,
          ),
    visit: visit == null
        ? null
        : ChatVisitView(
            // Empty once the visit is gone.
            id: visit.text('id'),
            start: visit.timestamp('start')!,
            end: visit.timestamp('end')!,
            service: visit.text('service'),
            client: visit.optionalText('client'),
            address: visit.optionalText('address'),
          ),
    deletion: deletion == null ? null : _deletion(deletion),
  );
}

/// A row of `/visits` as the picker offers it.
ChatVisitView chatVisitOptionFromJson(Json row) => ChatVisitView(
  id: row['id'] as String,
  start: row.timestamp('plannedStart')!,
  end: row.timestamp('plannedEnd')!,
  service: row.text('serviceName'),
  client: row.optionalText('clientName'),
);

/// Who may be chosen for a room, and the staff roles by key. A person's role
/// names tell namesakes apart.
ChatCandidates chatCandidatesFromJson(Json data) {
  final roles = {
    for (final role in jsonRows(data['roles']))
      role['key'] as String: role['name'] as String,
  };
  return ChatCandidates(
    roles: roles,
    people: [
      for (final row in jsonRows(data['users']))
        ChatPerson(
          id: row['userId'] as String,
          name: row['name'] as String,
          roleKeys: [...?(row['roleKeys'] as List?)?.cast<String>()],
          role: switch ([
            for (final key in row['roleKeys'] as List? ?? const []) ?roles[key],
          ]) {
            [] => null,
            final names => names.join(', '),
          },
        ),
    ],
  );
}
