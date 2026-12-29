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
          ),
          (
            id: '2',
            room: 'Pausenraum',
            at: DateTime(2026, 12, 3, 7, 14),
            text: 'Kuchen steht im Büro.',
            reason: 'Du gehörst nicht mehr zu diesem Raum.',
          ),
        ],
        onDiscard: (id) => tapped(context, 'Verwerfen $id')(),
      ),
    ),
  ),
]);
