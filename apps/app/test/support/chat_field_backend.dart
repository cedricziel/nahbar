import 'package:dio/dio.dart';
import 'package:nahbar/access.dart';
import 'package:nahbar/app_state.dart';

import 'fake_api.dart';
import 'me.dart';

/// The API of one signed-in carer with a small chat: rooms, members and the
/// messages of each room, which grow as the app sends.
class FieldChatBackend {
  FieldChatBackend({this.role = 'field'});

  final String role;

  /// Rows of `/chat/rooms`.
  final rooms = <Map<String, dynamic>>[
    chatRoomRow('general', 'Allgemein', preview: 'Morgen ist Teamtreffen.'),
    chatRoomRow('early', 'Frühdienst', mentions: 1),
  ];
  var mentions = 1;

  /// Rows of `.../messages` by room or `room/message` for replies.
  final messages = <String, List<Map<String, dynamic>>>{};
  var members = <Map<String, dynamic>>[
    {'userId': 'user', 'name': 'Sabine Vogt'},
    {'userId': 'aylin', 'name': 'Aylin Demir'},
  ];

  /// The person who signs in.
  var userId = 'user';

  /// Off: the chat module is not part of the tenant any more.
  var chat = true;

  /// The status the server answers chat requests for history with.
  int? broken;

  /// The chat requests do not reach the server.
  var offline = false;

  /// The status the server refuses new messages with.
  int? refuse;

  /// The texts of the messages the server has taken.
  final sent = <String>[];

  late final api = FakeApi(_respond);

  Future<AppState> signIn() async {
    final state = api.state();
    await state.connect('feld@matthias.de', 'demo1234');
    return state;
  }

  Map<String, dynamic> _respond(RequestOptions request) {
    final path = request.path;
    if (offline && path.startsWith('/chat')) throw const FakeOffline();
    if (broken case final status? when path.endsWith('/messages')) {
      throw FakeHttpError(status);
    }
    switch (path) {
      case '/auth/login':
        return {'token': 'test-token'};
      case '/me':
        return {
          'id': userId,
          'name': 'Sabine Vogt',
          'email': 'feld@matthias.de',
          ...meAccess(role),
          if (!chat) 'modules': [...allModules.where((m) => m != 'chat')],
          'tenantId': 'tenant',
          'tenantName': 'Testbetrieb',
          'team': '',
        };
      case '/chat/rooms':
        return {'items': rooms};
      case '/chat/counters':
        return {
          'mentions': mentions,
          'rooms': [
            for (final room in rooms)
              {
                'id': room['id'],
                'unread': room['unread'],
                'mentions': room['mentions'],
              },
          ],
        };
    }
    final segments = Uri.parse(path).pathSegments;
    if (segments case ['chat', 'rooms', final room, ...final rest]) {
      switch (rest) {
        case ['members']:
          return {'items': members};
        case ['messages']:
          return _page(request, room);
        case ['messages', final message, 'replies']:
          return _page(
            request,
            '$room/$message',
            parent: messages[room]!.firstWhere((m) => m['id'] == message),
          );
        case ['read' || 'mute']:
          return {};
      }
    }
    return {'items': []};
  }

  Map<String, dynamic> _page(
    RequestOptions request,
    String key, {
    Map<String, dynamic>? parent,
  }) {
    final rows = messages[key] ??= [];
    if (request.method == 'POST') {
      final data = request.data as Map<String, dynamic>;
      if (refuse case final status?) throw FakeHttpError(status);
      sent.add(data['text'] as String);
      rows.add(
        chatMessageRow(data['id'] as String, data['text'] as String, me: true),
      );
      return {'id': data['id'], 'at': '2026-12-01T09:00:00Z'};
    }
    return {'items': rows, 'hasOlder': false, 'parent': ?parent};
  }
}

Map<String, dynamic> chatRoomRow(
  String id,
  String name, {
  String? preview,
  int mentions = 0,
  bool archived = false,
}) => {
  'id': id,
  'name': name,
  'kind': 'alle',
  'memberCount': 2,
  'isMember': true,
  'archived': archived,
  'unread': mentions > 0,
  'mentions': mentions,
  if (preview != null)
    'lastMessage': {
      'at': '2026-12-01T08:15:00Z',
      'author': {'name': 'Aylin Demir'},
      'text': preview,
    },
};

Map<String, dynamic> chatMessageRow(
  String id,
  String text, {
  bool me = false,
}) => {
  'type': 'message',
  'id': id,
  'author': me
      ? {'id': 'user', 'name': 'Sabine Vogt'}
      : {'id': 'aylin', 'name': 'Aylin Demir'},
  'at': '2026-12-01T08:00:00Z',
  'text': text,
};
