import 'package:nahbar/api_client.dart';
import 'package:nahbar/chat_models.dart';
import 'package:nahbar/chat_new_room.dart';
import 'package:widgetbook/widgetbook.dart';

import '../../chat_fixtures.dart';
import '../../use_case.dart';

const _people = [chatNicole, chatPetra, chatThomas, chatAylin, chatFatima];

NewRoomDialog _dialog({Future<void> Function(ChatRoomDraft)? onCreate}) =>
    NewRoomDialog(
      me: chatNicole,
      people: _people,
      roles: fixtureRoomRoles,
      onCreate: onCreate ?? (_) async {},
    );

WidgetbookComponent newRoomDialog() => component('NewRoomDialog', [
  useCase('Standard', (_) => _dialog(), scroll: false),
  useCase(
    'Raum ändern',
    (context) => NewRoomDialog(
      me: chatNicole,
      people: _people,
      roles: fixtureRoomRoles,
      initial: const ChatRoomDraft(
        name: 'Frühdienst',
        membership: ChatMembership.people,
        personIds: ['e-nicole', 'e-petra'],
      ),
      onCreate: (_) async => tapped(context)(),
    ),
    scroll: false,
  ),
  useCase(
    'vom Server abgelehnt',
    (_) => _dialog(
      onCreate: (_) async =>
          throw const ApiError('Diesen Raum gibt es schon.', status: 409),
    ),
    scroll: false,
  ),
]);

WidgetbookComponent showNewRoomDialogCase() => component('showNewRoomDialog', [
  useCase(
    'Standard',
    (_) => trigger(
      'Neuer Raum',
      (context) => showNewRoomDialog(
        context,
        me: chatNicole,
        people: _people,
        roles: fixtureRoomRoles,
        onCreate: (room) async => tapped(context, 'Raum ${room.name}')(),
      ),
    ),
  ),
]);
