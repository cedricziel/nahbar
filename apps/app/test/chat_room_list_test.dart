import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:nahbar/chat_models.dart';
import 'package:nahbar/chat_rooms.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/widgets.dart';

import 'support/chat.dart';
import 'support/text_contrast.dart';

final _now = DateTime(2026, 12, 14, 9);

const _longName =
    'Vertretung und Tausch für die Frühdienste in Düsseldorf-Bilk und Umgebung';

List<ChatRoomView> _rooms() => [
  ChatRoomView(
    id: 'r1',
    name: 'Allgemein',
    unread: true,
    preview: 'Nicole: Die Weihnachtsfeier beginnt um 18 Uhr.',
    lastAt: DateTime(2026, 12, 14, 8, 2),
  ),
  ChatRoomView(
    id: 'r2',
    name: 'Autos & Material',
    preview: 'Thomas: Winterreifen sind drauf.',
    lastAt: DateTime(2026, 12, 11, 16),
  ),
  ChatRoomView(
    id: 'r3',
    name: 'Frühdienst',
    unread: true,
    mentions: 1,
    preview: 'Fatima: @Petra Lindner die Handschuhe sind leer.',
    lastAt: DateTime(2026, 12, 14, 8, 20),
  ),
  ChatRoomView(id: 'r4', name: 'Fortbildung', muted: true),
  ChatRoomView(id: 'r5', name: 'Sommerfest 2025', archived: true),
  const ChatRoomView(id: 'r6', name: _longName, unread: true, mentions: 120),
];

const _closed = ChatRoomView.notJoined(
  id: 'r9',
  name: _longName,
  membership: ChatMembership.people,
  memberCount: 4,
);

Widget _list({
  ChatRoomListStyle style = ChatRoomListStyle.compact,
  List<ChatRoomView>? rooms,
  String? selectedId,
  ValueChanged<ChatRoomView>? onSelect,
}) => SingleChildScrollView(
  child: ChatRoomList(
    rooms: rooms ?? _rooms(),
    style: style,
    selectedId: selectedId,
    onSelect: onSelect ?? (_) {},
    now: _now,
  ),
);

void main() {
  setUpAll(initChatTests);

  test('a list time shows the clock today and the day before that', () {
    expect(chatTimeDe(DateTime(2026, 12, 14, 8, 2), _now), '08:02');
    expect(chatTimeDe(DateTime(2026, 12, 13, 23, 59), _now), 'Gestern');
    expect(chatTimeDe(DateTime(2026, 12, 11, 16), _now), 'Fr., 11.12.');
    expect(chatTimeDe(DateTime(2025, 12, 11), _now), '11.12.2025');
  });

  for (final style in ChatRoomListStyle.values) {
    for (final width in chatWidths) {
      for (final brightness in Brightness.values) {
        testWidgets(
          '${style.name} list at ${width.toInt()} px in ${brightness.name} '
          'holds long names and large text',
          (tester) async {
            await pumpChat(
              tester,
              _list(style: style, rooms: [..._rooms(), _closed]),
              width: width,
              brightness: brightness,
              textScale: 2,
            );
            expect(tester.takeException(), isNull);
            expect(find.text('Allgemein'), findsOneWidget);
            expect(
              lowContrastTexts(
                tester,
                page: Theme.of(tester.element(find.byType(ChatRoomList)))
                    .scaffoldBackgroundColor,
              ),
              isEmpty,
            );
          },
        );
      }
    }
  }

  testWidgets('keeps the order it is given, whatever is new', (tester) async {
    await pumpChat(tester, _list());
    final names = tester
        .widgetList<ChatRoomEntry>(find.byType(ChatRoomEntry))
        .map((entry) => entry.room.name);
    expect(names, _rooms().map((room) => room.name));
  });

  testWidgets('a tap selects the room', (tester) async {
    final opened = <String>[];
    await pumpChat(tester, _list(onSelect: (room) => opened.add(room.id)));
    await tester.tap(find.text('Frühdienst'));
    expect(opened, ['r3']);
  });

  testWidgets('a mention shows its number, other news a dot', (tester) async {
    await pumpChat(tester, _list());

    Finder inRoom(String name, Finder matching) => find.descendant(
      of: find.widgetWithText(ChatRoomEntry, name),
      matching: matching,
    );

    expect(inRoom('Frühdienst', find.text('1')), findsOneWidget);
    expect(inRoom('Allgemein', find.byTooltip('Neue Nachrichten')), findsOne);
    expect(
      inRoom('Autos & Material', find.byTooltip('Neue Nachrichten')),
      findsNothing,
    );
    expect(inRoom('Fortbildung', find.byTooltip('Stummgeschaltet')), findsOne);
    expect(inRoom('Sommerfest 2025', find.byTooltip('Archiviert')), findsOne);
    expect(find.text('99+'), findsOneWidget);
  });

  testWidgets('screen readers hear the state of each room', (tester) async {
    final semantics = tester.ensureSemantics();
    await pumpChat(tester, _list(selectedId: 'r3'));

    expect(
      tester.getSemantics(find.widgetWithText(ChatRoomEntry, 'Frühdienst')),
      isSemantics(
        label: 'Raum Frühdienst, 1 Erwähnung oder Antwort',
        isButton: true,
        isSelected: true,
      ),
    );
    expect(
      find.bySemanticsLabel('Raum Allgemein, neue Nachrichten'),
      findsOneWidget,
    );
    expect(
      find.bySemanticsLabel('Raum Fortbildung, stummgeschaltet'),
      findsOneWidget,
    );
    expect(
      find.bySemanticsLabel('Raum Sommerfest 2025, archiviert'),
      findsOneWidget,
    );
    semantics.dispose();
  });

  testWidgets('the roomy form adds the last message and its time', (
    tester,
  ) async {
    final semantics = tester.ensureSemantics();
    await pumpChat(tester, _list(style: ChatRoomListStyle.roomy));
    expect(find.text('Thomas: Winterreifen sind drauf.'), findsOneWidget);
    expect(find.text('Fr., 11.12.'), findsOneWidget);
    expect(find.text('Noch keine Nachrichten'), findsNWidgets(3));
    expect(
      find.bySemanticsLabel(
        'Raum Autos & Material, Thomas: Winterreifen sind drauf., Fr., 11.12.',
      ),
      findsOneWidget,
    );
    semantics.dispose();
  });

  for (final style in ChatRoomListStyle.values) {
    testWidgets('${style.name}: a room one may not read shows name, kind and '
        'size, and does not open', (tester) async {
      final semantics = tester.ensureSemantics();
      final opened = <String>[];
      await pumpChat(
        tester,
        _list(
          style: style,
          rooms: const [_closed],
          onSelect: (room) => opened.add(room.id),
        ),
      );
      expect(find.text('Bestimmte Personen · 4 Personen'), findsOneWidget);
      expect(find.text('Noch keine Nachrichten'), findsNothing);
      await tester.tap(find.text(_longName));
      expect(opened, isEmpty);
      expect(
        tester.getSemantics(find.byType(ChatRoomEntry)),
        isSemantics(
          label:
              'Raum $_longName, Bestimmte Personen, 4 Personen, '
              'du bist nicht dabei',
          isButton: false,
          hasTapAction: false,
        ),
      );
      semantics.dispose();
    });
  }

  testWidgets('shows the loading, failed and empty states', (tester) async {
    await pumpChat(tester, const ChatRoomList.loading());
    expect(find.byType(LoadingState), findsOneWidget);

    var retried = 0;
    await pumpChat(tester, ChatRoomList.failed(onRetry: () => retried++));
    await tester.tap(find.text('Erneut versuchen'));
    expect(retried, 1);

    await pumpChat(tester, _list(rooms: const []));
    expect(find.byType(EmptyState), findsOneWidget);
  });
}
