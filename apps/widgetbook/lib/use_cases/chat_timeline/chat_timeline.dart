import 'package:material_ui/material_ui.dart';
import 'package:nahbar/chat_timeline.dart';
import 'package:widgetbook/widgetbook.dart';

import '../../chat_fixtures.dart';
import '../../use_case.dart';

/// The timeline fills the height it gets, so these use cases do not scroll.
Widget _room(Widget child) => Align(
  alignment: Alignment.topLeft,
  child: ConstrainedBox(
    constraints: const BoxConstraints(maxWidth: 640),
    child: child,
  ),
);

WidgetbookComponent chatTimeline() => component('ChatTimeline', [
  useCase(
    'Raum mit Ungelesenem',
    scroll: false,
    (context) => _room(
      ChatTimeline(
        entries: fixtureHistory,
        firstUnreadId: fixtureMention.id,
        actions: fixtureActions(context),
      ),
    ),
  ),
  useCase(
    'Antworten',
    scroll: false,
    (context) => _room(
      ChatTimeline.thread(
        root: fixtureSwapRequest,
        replies: fixtureReplies,
        actions: fixtureActions(context),
      ),
    ),
  ),
  useCase(
    'ältere werden geladen',
    scroll: false,
    (_) => _room(ChatTimeline(entries: [fixtureGreeting], loadingOlder: true)),
  ),
  useCase(
    'ältere nicht geladen',
    scroll: false,
    (context) => _room(
      ChatTimeline(
        entries: [fixtureGreeting],
        onLoadOlder: tapped(context),
        olderFailed: true,
      ),
    ),
  ),
  useCase(
    'ältere Antworten',
    scroll: false,
    (context) => _room(
      ChatTimeline.thread(
        root: fixtureSwapRequest,
        replies: fixtureReplies,
        onLoadOlder: tapped(context),
      ),
    ),
  ),
  useCase('leer', scroll: false, (_) => const ChatTimeline(entries: [])),
  useCase('lädt', scroll: false, (_) => const ChatTimeline.loading()),
  useCase(
    'Fehler',
    scroll: false,
    (context) => ChatTimeline.failed(onRetry: tapped(context)),
  ),
]);

WidgetbookComponent chatDivider() => component('ChatDivider', [
  useCase('Tag', (_) => ChatDivider.day(chatNow)),
  useCase('Neu', (_) => const ChatDivider.unread()),
  useCase('Antworten', (_) => const ChatDivider.replies(4)),
]);

WidgetbookComponent chatRoomNote() => component('ChatRoomNote', [
  useCase('Standard', (_) => ChatRoomNote(fixtureRoomNote)),
]);
