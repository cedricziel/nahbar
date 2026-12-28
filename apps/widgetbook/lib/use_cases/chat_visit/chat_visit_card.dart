import 'package:nahbar/chat_visit.dart';
import 'package:widgetbook/widgetbook.dart';

import '../../chat_fixtures.dart';
import '../../use_case.dart';

WidgetbookComponent chatVisitCard() => component('ChatVisitCard', [
  useCase('ohne Kunde', (_) => ChatVisitCard(visit: fixtureVisit)),
  useCase(
    'mit Kunde',
    (context) =>
        ChatVisitCard(visit: fixtureClientVisit, onOpen: tapped(context)),
  ),
  useCase(
    'am Eingabefeld',
    (context) => ChatVisitCard(visit: fixtureVisit, onRemove: tapped(context)),
  ),
]);
