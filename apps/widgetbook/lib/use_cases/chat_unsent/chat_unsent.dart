import 'package:nahbar/chat_models.dart';
import 'package:nahbar/chat_unsent.dart';
import 'package:widgetbook/widgetbook.dart';

import '../../use_case.dart';

WidgetbookComponent chatUnsentList() => component('ChatUnsentList', [
  useCase(
    'Standard',
    (context) => capped(
      ChatUnsentList(
        messages: [
          (
            id: '1',
            room: 'Frühdienst',
            at: DateTime(2026, 12, 3, 7, 12),
            text: 'Ich übernehme die Frühschicht.',
            reason: 'Der Raum ist archiviert.',
            visit: null,
          ),
          (
            id: '2',
            room: 'Pausenraum',
            at: DateTime(2026, 12, 3, 7, 14),
            text: '',
            reason: 'Du gehörst nicht mehr zu diesem Raum.',
            visit: ChatVisitView(
              id: 'v',
              start: DateTime(2026, 12, 3, 8),
              end: DateTime(2026, 12, 3, 9),
              service: 'Betreuung',
            ),
          ),
        ],
        onDiscard: (id) => tapped(context, 'Verwerfen $id')(),
      ),
    ),
  ),
]);

WidgetbookComponent chatNotSentMark() => component('ChatNotSentMark', [
  useCase(
    'Standard',
    (context) => capped(const ChatNotSentMark(), maxWidth: 80),
  ),
]);
