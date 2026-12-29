import 'package:nahbar/api_client.dart';
import 'package:nahbar/chat_members.dart';
import 'package:nahbar/chat_models.dart';
import 'package:widgetbook/widgetbook.dart';

import '../../chat_fixtures.dart';
import '../../use_case.dart';

const _lapsed = ChatPerson(id: 'e-jonas', name: 'Jonas Falk', inactive: true);
const _members = [chatNicole, chatPetra, _lapsed];

WidgetbookComponent chatMemberList() => component('ChatMemberList', [
  useCase('Standard', (_) => capped(const ChatMemberList(members: _members))),
  useCase(
    'mit Entfernen',
    (context) => capped(
      ChatMemberList(
        members: _members,
        onRemove: (person) => tapped(context, '${person.name} entfernen')(),
      ),
    ),
  ),
]);

WidgetbookComponent showChatMembersCase() => component('showChatMembers', [
  useCase(
    'Standard',
    (_) => trigger(
      'Mitglieder',
      (context) => showChatMembers(context, load: () async => _members),
    ),
  ),
  useCase(
    'Laden fehlgeschlagen',
    (_) => trigger(
      'Mitglieder',
      (context) => showChatMembers(
        context,
        load: () async =>
            throw const ApiError('Der Server ist nicht erreichbar.'),
      ),
    ),
  ),
]);
