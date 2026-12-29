import 'package:flutter_test/flutter_test.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/chat_store.dart';

import 'support/chat_fake.dart';

const _offline = ApiError('offline');

class _Box implements ChatOutbox {
  String? kept;

  @override
  Future<String?> load() async => kept;

  @override
  Future<void> save(String json) async => kept = json;
}

void main() {
  late FakeChatApi api;
  late _Box box;
  var ids = 0;

  ChatStore build() => ChatStore(
    api,
    me: const ChatPerson(id: 'me', name: 'Petra'),
    newId: () => 'new${++ids}',
    now: () => DateTime(2026, 12, 1, 9),
    outbox: box,
  );

  setUp(() {
    api = FakeChatApi()..history('r', ['a']);
    box = _Box();
    ids = 0;
  });

  final visit = ChatVisitView(
    id: 'v',
    start: DateTime(2026, 12, 3, 8),
    end: DateTime(2026, 12, 3, 9),
    service: 'Betreuung',
    client: 'Erika Schmitt',
    address: 'Bilker Allee 12',
  );

  testWidgets('what waits is kept without client and address', (tester) async {
    final store = build();
    api.fail = _offline;
    store.open('r').send(ChatDraft(text: 'Hallo', visit: visit));
    await tester.pump();
    store.dispose();

    expect(box.kept, contains('Hallo'));
    expect(box.kept, isNot(contains('Erika')));
    expect(box.kept, isNot(contains('Bilker')));
  });

  testWidgets('the next store sends it once, under the same id, in order', (
    tester,
  ) async {
    final first = build();
    api.fail = _offline;
    final room = first.open('r');
    room.send(
      const ChatDraft(
        text: '@Aylin eins',
        mentions: [ChatMention(personId: 'o', name: 'Aylin', start: 0, end: 6)],
      ),
    );
    room.send(const ChatDraft(text: 'zwei'));
    await tester.pump();
    first.dispose();

    api.fail = null;
    final next = build();
    await tester.pump();

    expect([for (final s in api.sent) s.id], ['new1', 'new2']);
    expect(api.sent.first.draft.mentions.single.end, 6);
    expect(next.unsent, isEmpty);
    next.dispose();
    final third = build();
    await tester.pump();
    expect(api.sent, hasLength(2));
    third.dispose();
  });

  testWidgets('a new message waits behind the restored ones', (tester) async {
    final first = build();
    api.fail = _offline;
    first.open('r').send(const ChatDraft(text: 'alt'));
    await tester.pump();
    first.dispose();

    api.fail = null;
    final next = build();
    next.open('r').send(const ChatDraft(text: 'neu'));
    await tester.pump();

    expect([for (final s in api.sent) s.draft.text], ['alt', 'neu']);
    next.dispose();
  });

  testWidgets('a refusal is kept with room, time and reason', (tester) async {
    api.roomList = [
      const ChatRoom(
        id: 'r',
        name: 'Frühdienst',
        membership: ChatMembership.all,
      ),
    ];
    final first = build();
    await first.loadRooms();
    api.fail = const ApiError('weg', status: 409);
    first.open('r').send(const ChatDraft(text: 'Hallo'));
    await tester.pump();
    first.dispose();

    final next = build();
    await tester.pump();

    final unsent = next.unsent.single;
    expect(unsent.room, 'Frühdienst');
    expect(unsent.at, DateTime(2026, 12, 1, 9));
    expect(unsent.reason, 'Der Raum ist archiviert.');
    expect(unsent.text, 'Hallo');

    next.discardUnsent(unsent.id);
    expect(next.unsent, isEmpty);
    expect(box.kept, isNot(contains('Hallo')));
    next.dispose();
  });

  testWidgets('a discarded waiting message is not sent later', (tester) async {
    final first = build();
    api.fail = _offline;
    final room = first.open('r')..send(const ChatDraft(text: 'Hallo'));
    await tester.pump();
    room.discard('new1');
    first.dispose();

    api.fail = null;
    final next = build();
    await tester.pump();
    expect(api.sent, isEmpty);
    next.dispose();
  });

  testWidgets('a damaged entry is ignored', (tester) async {
    box.kept = '{"nonsense":';
    final store = build();
    store.open('r').send(const ChatDraft(text: 'Hallo'));
    await tester.pump();
    expect(api.sent, hasLength(1));
    store.dispose();
  });

  testWidgets('offline, loaded history stays with its time', (tester) async {
    final store = build();
    final room = store.open('r');
    await tester.pump();
    expect(room.asOf, isNull);
    store.close(room);

    api.fail = _offline;
    store.open('r');
    await tester.pump();

    expect(room.loaded, isTrue);
    expect(room.entries, hasLength(1));
    expect(room.asOf, DateTime(2026, 12, 1, 9));
    api.fail = null;
    await tester.pump(chatPollInterval);
    expect(room.asOf, isNull);
    store.dispose();
  });
}
