import 'package:material_ui/material_ui.dart';
import 'package:nahbar/chat_rooms.dart';
import 'package:widgetbook/widgetbook.dart';

import '../../chat_fixtures.dart';
import '../../use_case.dart';

Widget _list(
  BuildContext context, {
  ChatRoomListStyle style = ChatRoomListStyle.compact,
  bool empty = false,
}) => Interactive<String>(
  initial: fixtureRooms.first.id,
  builder: (context, selected, select) => capped(
    ChatRoomList(
      rooms: empty ? const [] : fixtureRooms,
      style: style,
      selectedId: style == ChatRoomListStyle.compact ? selected : null,
      onSelect: (room) => select(room.id),
      now: chatNow,
    ),
    maxWidth: style == ChatRoomListStyle.compact ? 260 : 420,
  ),
);

WidgetbookComponent chatRoomList() => component('ChatRoomList', [
  useCase('kompakt', (context) => _list(context)),
  useCase(
    'Telefon',
    (context) => _list(context, style: ChatRoomListStyle.roomy),
  ),
  useCase('leer', (context) => _list(context, empty: true)),
  useCase('lädt', (_) => const ChatRoomList.loading()),
  useCase('Fehler', (context) => ChatRoomList.failed(onRetry: tapped(context))),
]);

Widget _closedEntry(ChatRoomListStyle style) => capped(
  ChatRoomEntry(room: fixtureClosedRoom, style: style, now: chatNow),
  maxWidth: style == ChatRoomListStyle.compact ? 260 : 420,
);

Widget _entry(
  BuildContext context,
  int index, {
  bool selected = false,
  ChatRoomListStyle style = ChatRoomListStyle.compact,
}) => capped(
  ChatRoomEntry(
    room: fixtureRooms[index],
    selected: selected,
    style: style,
    now: chatNow,
    onTap: tapped(context),
  ),
  maxWidth: style == ChatRoomListStyle.compact ? 260 : 420,
);

WidgetbookComponent chatRoomEntry() => component('ChatRoomEntry', [
  useCase('gelesen', (context) => _entry(context, 1)),
  useCase('ungelesen', (context) => _entry(context, 0)),
  useCase('Erwähnung', (context) => _entry(context, 3)),
  useCase('ausgewählt', (context) => _entry(context, 3, selected: true)),
  useCase('stummgeschaltet', (context) => _entry(context, 2)),
  useCase('archiviert', (context) => _entry(context, 5)),
  useCase(
    'ohne Mitgliedschaft',
    (_) => _closedEntry(ChatRoomListStyle.compact),
  ),
  useCase(
    'ohne Mitgliedschaft, Telefon',
    (_) => _closedEntry(ChatRoomListStyle.roomy),
  ),
  useCase(
    'Telefon',
    (context) => _entry(context, 3, style: ChatRoomListStyle.roomy),
  ),
]);

Widget _mark({int mentions = 0, bool muted = false}) =>
    capped(ChatNewMark(mentions: mentions, muted: muted), maxWidth: 80);

WidgetbookComponent chatNewMark() => component('ChatNewMark', [
  useCase('Punkt', (_) => _mark()),
  useCase('Punkt, stumm', (_) => _mark(muted: true)),
  useCase('Zahl', (_) => _mark(mentions: 1)),
  useCase('über 99', (_) => _mark(mentions: 120)),
]);
