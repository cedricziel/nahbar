import 'package:material_ui/material_ui.dart';
import 'package:nahbar/chat_message.dart';
import 'package:nahbar/chat_models.dart';
import 'package:widgetbook/widgetbook.dart';

import '../../chat_fixtures.dart';
import '../../use_case.dart';

Widget _message(
  BuildContext context,
  ChatMessageView message, {
  bool continued = false,
}) => capped(
  ChatMessage(
    message: message,
    continued: continued,
    actions: fixtureActions(context),
  ),
  maxWidth: 560,
);

WidgetbookComponent chatMessage() => component('ChatMessage', [
  useCase('Standard', (context) => _message(context, fixtureGreeting)),
  useCase(
    'Folgenachricht',
    (context) => _message(context, fixtureFollowUp, continued: true),
  ),
  useCase(
    'mit Einsatz und Antworten',
    (context) => _message(context, fixtureSwapRequest),
  ),
  useCase('neue Antworten', (context) => _message(context, fixtureNewReplies)),
  useCase('Erwähnung an mich', (context) => _message(context, fixtureMention)),
  useCase('wartet', (context) => _message(context, fixtureWaiting)),
  useCase('abgelehnt', (context) => _message(context, fixtureRejected)),
  useCase('gelöscht', (context) => _message(context, fixtureDeleted)),
  useCase('Pseudonym', (context) => _message(context, fixtureFormer)),
]);
