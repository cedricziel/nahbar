import 'package:material_ui/material_ui.dart';
import 'package:nahbar/chat_composer.dart';
import 'package:nahbar/chat_models.dart';
import 'package:widgetbook/widgetbook.dart';

import '../../chat_fixtures.dart';
import '../../use_case.dart';

WidgetbookComponent chatComposer() => component('ChatComposer', [
  useCase('Standard', (context) => _composer(context)),
  useCase(
    'ohne Einsatzverweis',
    (context) => _composer(context, visits: false),
  ),
  useCase('mit Entwurf', (context) => _composer(context, draft: _draft)),
  useCase(
    'Name mehrfach',
    (context) => _composer(
      context,
      draft: const ChatDraft(text: '@Petra Lindner kannst du übernehmen?'),
      others: const [_otherPetra],
    ),
  ),
  useCase('archiviert', (context) => _composer(context, archived: true)),
]);

const _otherPetra = ChatPerson(
  id: 'e-petra-2',
  name: 'Petra Lindner',
  role: 'Betreuung',
);

final _draft = ChatDraft(
  text: '@Nicole Hartmann magst du kurz draufschauen?',
  mentions: const [
    ChatMention(
      personId: 'e-nicole',
      name: 'Nicole Hartmann',
      start: 0,
      end: 16,
    ),
  ],
  visit: fixtureVisit,
);

Widget _composer(
  BuildContext context, {
  bool visits = true,
  bool archived = false,
  ChatDraft? draft,
  List<ChatPerson> others = const [],
}) => ChatComposer(
  hint: 'Nachricht an Frühdienst',
  members: [
    chatPetra,
    chatNicole,
    chatThomas,
    chatAylin,
    chatFatima,
    ...others,
  ],
  loadVisits: visits ? () async => [fixtureVisit, fixtureClientVisit] : null,
  archived: archived,
  initialDraft: draft,
  onSend: (ChatDraft draft) => tapped(context, 'Gesendet: ${draft.text}')(),
);

WidgetbookComponent chatVisitPicker() => component('showChatVisitPicker', [
  _picker('mit Einsätzen', () async => [fixtureVisit, fixtureClientVisit]),
  _picker('keine Einsätze', () async => const []),
  _picker('Fehler', () async => throw StateError('nicht geladen')),
]);

WidgetbookUseCase _picker(
  String name,
  Future<List<ChatVisitView>> Function() load,
) => useCase(
  name,
  (_) => trigger(
    'Einsatz verknüpfen',
    (context) => showChatVisitPicker(context, load: load),
  ),
);
