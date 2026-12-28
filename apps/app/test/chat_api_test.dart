import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/chat_store.dart';
import 'package:shared_preferences/shared_preferences.dart';

import 'support/fake_api.dart';
import 'support/me.dart';

const _at = '2026-12-01T08:00:00Z';

/// Answers like the API, signed in as [role].
FakeApi _server({
  String role = 'office',
  Map<String, Object?>? sent,
  List<Object> visits = const [],
}) {
  return FakeApi((request) {
    final key =
        '${request.method} ${request.uri.path.replaceFirst('/api/v1', '')}';
    sent?[key] = request.data;
    return switch (key) {
      'POST /auth/login' => {'token': 'token'},
      'GET /me' => {
        'id': 'u',
        'name': 'Petra Weber',
        'email': 'p@x.de',
        ...meAccess(role),
        'tenantId': 't',
        'tenantName': 'Betrieb',
        'team': '',
      },
      'GET /visits' => {'items': visits},
      'GET /chat/rooms' => {
        'items': [
          {
            'id': 'r',
            'name': 'Allgemein',
            'kind': 'alle',
            'memberCount': 4,
            'isMember': true,
            'purpose': '',
            'roleKeys': <String>[],
            'general': true,
            'archived': false,
            'muted': false,
            'unread': true,
            'mentions': 2,
            'lastMessage': {
              'author': {'id': 'o', 'name': 'Thomas Berg'},
              'text': 'Reifen\nsind drauf.',
              'at': _at,
              'deleted': false,
            },
          },
          {
            'id': 's',
            'name': 'Frühdienst',
            'kind': 'personen',
            'memberCount': 3,
            'isMember': false,
            'canTakeOver': true,
          },
        ],
      },
      'GET /chat/rooms/r/messages' => {
        'items': [
          {
            'id': 'n',
            'type': 'note',
            'at': _at,
            'author': {'id': 'o', 'name': 'Thomas Berg'},
            'text': 'Thomas Berg hat den Raum übernommen',
          },
          {
            'id': 'm',
            'type': 'message',
            'at': _at,
            'author': {'id': 'o', 'name': 'Thomas Berg'},
            'text': '@Petra Weber ja',
            'mentions': [
              {
                'personId': 'u',
                'name': 'Petra Weber',
                'start': 0,
                'end': 12,
                'isMe': true,
              },
            ],
            'reactions': [
              {
                'emoji': '👍',
                'count': 1,
                'mine': false,
                'names': ['Aylin'],
              },
            ],
            'replies': {
              'count': 2,
              'lastAt': _at,
              'people': [
                {'id': 'u', 'name': 'Petra Weber'},
              ],
              'unread': true,
              'mentions': 1,
            },
            'visit': {
              'id': null,
              'start': _at,
              'end': _at,
              'service': 'Betreuung',
            },
          },
        ],
        'hasOlder': true,
        'hasNewer': false,
        'firstUnreadId': 'm',
      },
      'POST /chat/rooms/r/messages' => {'id': 'x', 'at': _at},
      _ => {'items': <Object>[], 'mentions': 0, 'rooms': <Object>[]},
    };
  });
}

Future<AppState> _signIn(FakeApi api) async {
  final state = api.state();
  addTearDown(state.dispose);
  expect(await state.connect('p@x.de', 'pw'), isTrue, reason: state.error);
  return state;
}

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));
  setUp(() => SharedPreferences.setMockInitialValues({}));

  test('rooms: joined with a preview, others with name and size', () async {
    final state = await _signIn(_server());
    final [general, other] = await state.chatStore!.api.rooms();

    expect(general.view.preview, 'Thomas: Reifen sind drauf.');
    expect(general.view.mentions, 2);
    expect(other.view.joined, isFalse);
    expect(other.view.memberCount, 3);
    expect(other.canTakeOver, isTrue);
  });

  test('a page maps notes, mentions, reactions, replies and visit', () async {
    final server = _server();
    final state = await _signIn(server);
    final page = await state.chatStore!.api.messages('r', poll: true);

    expect(
      server.calls,
      contains('GET /api/v1/chat/rooms/r/messages?limit=50&poll=true'),
    );
    expect(page.firstUnreadId, 'm');
    expect(page.hasOlder, isTrue);
    final [note as ChatRoomNoteView, message as ChatMessageView] = page.entries;
    expect(note.text, 'Thomas Berg hat den Raum übernommen');
    expect(message.mentions.single.isMe, isTrue);
    expect(message.reactions.single.names, ['Aylin']);
    expect(message.replies?.mentions, 1);
    expect(message.visit?.id, '');
    expect(message.visit?.client, isNull);
  });

  test('the chat belongs to the session and its right', () async {
    final state = await _signIn(_server());
    final store = state.chatStore;
    expect(store, isNotNull);
    expect(store!.me.name, 'Petra Weber');

    await state.signOut();
    expect(state.chatStore, isNull);

    final client = await _signIn(_server(role: 'kunde'));
    expect(client.chatStore, isNull);
  });

  test('rooms are written with the fields their membership takes', () async {
    final sent = <String, Object?>{};
    final state = await _signIn(_server(sent: sent));
    final api = state.chatStore!.api;

    await api.updateRoom(
      'r',
      const ChatRoomDraft(
        name: 'Nacht',
        purpose: 'Übergaben',
        membership: ChatMembership.roles,
        roleKeys: ['pdl'],
      ),
    );
    expect(sent['PATCH /chat/rooms/r'], {
      'name': 'Nacht',
      'purpose': 'Übergaben',
      'kind': 'rollen',
      'roleKeys': ['pdl'],
    });

    await api.setSelection('r', ['u']);
    expect(sent['PATCH /chat/rooms/r'], {
      'userIds': ['u'],
    });
  });

  test('a visit awaiting replanning is not offered to link', () async {
    Map<String, dynamic> visit(String id, {String replanReason = ''}) => {
      'id': id,
      'plannedStart': _at,
      'plannedEnd': _at,
      'serviceName': 'Betreuung',
      'status': 'planned',
      'publishState': 'published',
      'replanReason': replanReason,
    };
    // Filled after signing in, which reads visits of its own.
    final visits = <Object>[];
    final state = await _signIn(_server(visits: visits));
    visits.addAll([visit('a'), visit('b', replanReason: 'sick')]);

    final offered = await state.chatStore!.linkableVisits();

    expect(offered.map((v) => v.id), ['a']);
  });
}
