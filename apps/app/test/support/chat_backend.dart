import 'package:nahbar/app_state.dart';

import 'fake_api.dart';
import 'me.dart';

const _at = '2026-12-01T08:00:00Z';

/// A signed-in session of [role] whose API serves two rooms and their messages.
class ChatBackend {
  ChatBackend({this.role = 'office', this.messages = 1});

  final String role;

  /// How many messages the room „Allgemein“ holds; the first links a visit.
  final int messages;

  late final api = FakeApi((request) {
    final key =
        '${request.method} ${request.uri.path.replaceFirst('/api/v1', '')}';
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
      'GET /chat/counters' => {
        'mentions': 1,
        'rooms': [
          {'id': 'a', 'unread': true, 'mentions': 1},
          {'id': 'f', 'unread': false, 'mentions': 0},
        ],
      },
      'GET /chat/rooms' => {
        'items': [
          _room('a', 'Allgemein', unread: true, mentions: 1),
          _room('f', 'Frühdienst'),
        ],
      },
      'GET /chat/rooms/a/messages' => {
        'items': [
          {
            ..._message('m1', 'Winterreifen sind drauf.'),
            'visit': {
              'id': 'elsewhere',
              'start': _at,
              'end': _at,
              'service': 'Hauswirtschaft',
              'client': 'Erika Muster',
            },
          },
          for (var i = 2; i <= messages; i++) _message('m$i', 'Nachricht $i'),
        ],
      },
      'GET /chat/rooms/a/messages/m1/replies' => {
        'parent': _message('m1', 'Winterreifen sind drauf.'),
        'items': [_message('r1', 'Danke dir!')],
      },
      _ => {'items': <Object>[]},
    };
  });

  static Map<String, dynamic> _room(
    String id,
    String name, {
    bool unread = false,
    int mentions = 0,
  }) => {
    'id': id,
    'name': name,
    'kind': 'alle',
    'memberCount': 4,
    'isMember': true,
    'unread': unread,
    'mentions': mentions,
  };

  static Map<String, dynamic> _message(String id, String text) => {
    'id': id,
    'type': 'message',
    'at': _at,
    'author': {'id': 'o', 'name': 'Thomas Berg'},
    'text': text,
  };

  Future<AppState> signIn() async {
    final state = api.state();
    await state.connect('p@x.de', 'pw');
    return state;
  }
}
