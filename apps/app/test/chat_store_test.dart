import 'dart:async';

import 'package:flutter_test/flutter_test.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/chat_store.dart';

import 'support/chat_fake.dart';

void main() {
  late FakeChatApi api;
  late ChatStore store;
  var ids = 0;

  ChatStore build() => ChatStore(
    api,
    me: const ChatPerson(id: 'me', name: 'Petra'),
    newId: () => 'new${++ids}',
    now: () => DateTime(2026, 12, 1, 9),
  );

  setUp(() {
    api = FakeChatApi()..history('r', ['a', 'b']);
    ids = 0;
  });

  /// Runs a test with a store under fake time.
  void chatTest(String name, Future<void> Function(WidgetTester tester) body) =>
      testWidgets(name, (tester) async {
        store = build();
        await body(tester);
        store.dispose();
      });

  List<String> shown(ChatConversation c) => [for (final e in c.entries) e.id];

  ChatDeliveryOf of(ChatConversation c) =>
      (id) =>
          (c.entries.firstWhere((e) => e.id == id) as ChatMessageView).delivery;

  chatTest('opening loads the history and marks it read once seen', (
    tester,
  ) async {
    api.firstUnreadId = 'b';
    final room = store.open('r');
    await tester.pump();

    expect(shown(room), ['a', 'b']);
    expect(room.firstUnreadId, 'b');
    expect(api.calls, isNot(contains('read r b')), reason: 'not seen yet');

    room.atEnd = true;
    await tester.pump();
    expect(api.calls, contains('read r b'));
  });

  chatTest('nothing is marked read while the reader is further up', (
    tester,
  ) async {
    final room = store.open('r')..atEnd = true;
    await tester.pump();
    room.atEnd = false;
    api.history('r', ['a', 'b', 'c']);
    api.calls.clear();

    await tester.pump(chatPollInterval);
    expect(shown(room), ['a', 'b', 'c']);
    expect(api.calls, isNot(contains('read r c')));
  });

  chatTest('a covered conversation is not polled nor marked read', (
    tester,
  ) async {
    final room = store.open('r')..atEnd = true;
    await tester.pump();
    room.covered = true;
    api.history('r', ['a', 'b', 'c']);
    api.calls.clear();

    await tester.pump(chatPollInterval * 3);
    expect(api.calls, isEmpty);

    room.covered = false;
    await tester.pump();
    room.atEnd = true;
    await tester.pump();
    expect(api.calls, containsAllInOrder(['messages r poll', 'read r c']));
  });

  chatTest('a room left and joined again is polled again', (tester) async {
    final room = store.open('r');
    await tester.pump();
    api.fail = const ApiError('weg', status: 404);
    await tester.pump(chatPollInterval);
    expect(room.gone, isTrue);
    store.close(room);

    api.fail = null;
    store.open('r');
    await tester.pump();
    api.history('r', ['a', 'b', 'c']);
    await tester.pump(chatPollInterval);
    expect(shown(room), ['a', 'b', 'c']);
  });

  chatTest('an open room is polled every 5 s until closed', (tester) async {
    final room = store.open('r');
    await tester.pump();
    api.history('r', ['a', 'b', 'c']);
    api.firstUnreadId = 'c';
    api.calls.clear();

    await tester.pump(chatPollInterval);
    expect(api.calls, contains('messages r poll'));
    expect(shown(room), ['a', 'b', 'c']);
    expect(room.firstUnreadId, isNull, reason: 'fixed while open');

    store.close(room);
    api.calls.clear();
    await tester.pump(chatPollInterval * 3);
    expect(api.calls, isEmpty);
  });

  chatTest('reopening says anew where the unread part starts', (tester) async {
    final first = store.open('r');
    await tester.pump();
    store.close(first);
    api.history('r', ['a', 'b', 'c']);
    api.firstUnreadId = 'c';

    final again = store.open('r');
    expect(again.loaded, isFalse);
    await tester.pump();

    expect(again.firstUnreadId, 'c');
    expect(shown(again), ['a', 'b', 'c']);
    store.close(again);
  });

  chatTest('nothing is asked for in the background', (tester) async {
    store.start();
    store.open('r');
    await tester.pump();
    store.foreground = false;
    api.calls.clear();

    await tester.pump(chatCountersInterval * 2);
    expect(api.calls, isEmpty);

    store.foreground = true;
    await tester.pump();
    expect(api.calls, containsAll(['counters', 'messages r poll']));
    store.stop();
  });

  chatTest('counters are asked every 60 s and feed the list', (tester) async {
    api.roomList = [
      const ChatRoom(
        id: 'r',
        name: 'Allgemein',
        membership: ChatMembership.all,
      ),
    ];
    api.counted = const ChatCounters(
      rooms: {'r': (unread: false, mentions: 0)},
    );
    await store.loadRooms();
    store.start();
    await tester.pump();
    api.calls.clear();
    api.counted = const ChatCounters(
      mentions: 1,
      rooms: {'r': (unread: true, mentions: 1)},
    );

    await tester.pump(chatCountersInterval);
    expect(store.mentions, 1);
    expect(api.calls, ['counters', 'rooms']);
    store.stop();
  });

  chatTest('the next shell keeps the counters going', (tester) async {
    store
      ..start()
      ..start()
      ..stop();
    await tester.pump();
    api.calls.clear();

    await tester.pump(chatCountersInterval);
    expect(api.calls, ['counters']);
    store.stop();
    await tester.pump(chatCountersInterval);
    expect(api.calls, ['counters']);
  });

  chatTest('a message waits, is sent once and keeps its id', (tester) async {
    final room = store.open('r');
    await tester.pump();
    api.fail = offline;

    room.send(const ChatDraft(text: 'Bin unterwegs'));
    await tester.pump();
    expect(shown(room), ['a', 'b', 'new1']);
    expect(of(room)('new1'), ChatDelivery.waiting);

    api.fail = null;
    await tester.pump(chatPollInterval);
    await tester.pump(chatPollInterval);

    expect(of(room)('new1'), ChatDelivery.sent);
    expect(shown(room), ['a', 'b', 'new1']);
    expect(api.sent.map((s) => s.id), ['new1']);
    store.close(room);
  });

  chatTest('waiting messages go in order, also with the room closed', (
    tester,
  ) async {
    final room = store.open('r');
    await tester.pump();
    api.fail = offline;
    room.send(const ChatDraft(text: 'eins'));
    room.send(const ChatDraft(text: 'zwei'));
    await tester.pump();
    store.close(room);

    api.fail = null;
    await tester.pump(chatPollInterval);

    expect(api.sent.map((s) => s.draft.text), ['eins', 'zwei']);
    await tester.pump(chatPollInterval);
    expect(api.calls.where((c) => c.startsWith('send')).length, 3);
  });

  chatTest('a refused message says why and can be retried or dropped', (
    tester,
  ) async {
    final room = store.open('r');
    await tester.pump();
    api.fail = const ApiError('x', status: 409);
    room.send(const ChatDraft(text: 'eins'));
    await tester.pump();

    final refused = room.entries.last as ChatMessageView;
    expect(refused.delivery, ChatDelivery.rejected);
    expect(refused.rejection, 'Der Raum ist archiviert.');

    api.fail = null;
    room.retry(refused.id);
    await tester.pump();
    expect(of(room)(refused.id), ChatDelivery.sent);

    api.fail = const ApiError('x', status: 422);
    room.send(const ChatDraft(text: 'zwei'));
    await tester.pump();
    room.discard('new2');
    expect(shown(room), ['a', 'b', 'new1']);
    store.close(room);
  });

  chatTest('older pages come before and survive a poll', (tester) async {
    api.history('r', [for (var i = 0; i < 60; i++) 'm$i']);
    final room = store.open('r');
    await tester.pump();
    expect(room.entries, hasLength(50));
    expect(room.hasOlder, isTrue);

    api.fail = offline;
    await room.loadOlder();
    expect(room.olderFailed, isTrue);

    api.fail = null;
    await room.loadOlder();
    await tester.pump(chatPollInterval);

    expect(shown(room), [for (var i = 0; i < 60; i++) 'm$i']);
    expect(room.hasOlder, isFalse);
    expect(room.olderFailed, isFalse);
    store.close(room);
  });

  chatTest('reactions and deletions replace the message', (tester) async {
    final room = store.open('r');
    await tester.pump();

    await room.react('a', '👍');
    await room.delete('b');

    final [first, second] = room.entries.cast<ChatMessageView>();
    expect(first.reactions.single.mine, isTrue);
    expect(second.deletion?.by, 'Karin');
    store.close(room);
  });

  chatTest('a thread has its root and marks its newest reply read', (
    tester,
  ) async {
    api.history('r', ['x'], threadId: 'a');
    final thread = store.open('r', threadId: 'a')..atEnd = true;
    await tester.pump();

    expect(thread.root?.id, 'a');
    expect(shown(thread), ['x']);
    expect(api.calls, contains('read r x'));
    thread.send(const ChatDraft(text: 'ja'));
    await tester.pump();
    expect(api.sent.single.threadId, 'a');
    store.close(thread);
  });

  chatTest('a room the person has left is emptied and left alone', (
    tester,
  ) async {
    final room = store.open('r');
    await tester.pump();
    api.fail = const ApiError('x', status: 403);
    await tester.pump(chatPollInterval);

    expect(room.gone, isTrue);
    expect(room.entries, isEmpty);
    api.calls.clear();
    await tester.pump(chatPollInterval);
    expect(api.calls, isEmpty);
    store.close(room);
  });

  chatTest('drafts are kept per room and thread', (tester) async {
    store.saveDraft('r', const ChatDraft(text: 'a'));
    store.saveDraft('r', const ChatDraft(text: 'b'), threadId: 't');

    expect(store.draft('r')?.text, 'a');
    expect(store.draft('r', threadId: 't')?.text, 'b');
    store.saveDraft('r', const ChatDraft(text: ''));
    expect(store.draft('r'), isNull);
  });
  int readsOf(String message) =>
      api.calls.where((c) => c == 'read r $message').length;

  chatTest('what arrives is not read before the view has seen it', (
    tester,
  ) async {
    final room = store.open('r')..atEnd = true;
    await tester.pump();
    api.history('r', ['a', 'b', 'c']);

    await tester.pump(chatPollInterval);
    expect(shown(room), ['a', 'b', 'c']);
    expect(readsOf('c'), 0);

    room.atEnd = true;
    await tester.pump();
    expect(readsOf('c'), 1);
  });

  chatTest('reading a thread marks its room read again', (tester) async {
    api.history('r', ['x'], threadId: 'a');
    store.open('r').atEnd = true;
    await tester.pump();

    store.open('r', threadId: 'a').atEnd = true;
    await tester.pump();

    expect(readsOf('x'), 1);
    expect(readsOf('b'), 2);
  });

  chatTest('a room covered by its thread is read again once back', (
    tester,
  ) async {
    api.history('r', ['x'], threadId: 'a');
    final room = store.open('r')..atEnd = true;
    await tester.pump();
    room.covered = true;
    store.open('r', threadId: 'a').atEnd = true;
    await tester.pump();
    expect(readsOf('b'), 1);

    room.covered = false;
    await tester.pump();
    expect(readsOf('b'), 2);
  });

  chatTest('a room counted as unread is marked again, but not by polling', (
    tester,
  ) async {
    store.open('r').atEnd = true;
    await tester.pump();
    api.counted = const ChatCounters(rooms: {'r': (unread: true, mentions: 0)});

    await store.refreshCounters();
    await tester.pump();
    expect(readsOf('b'), 2);

    await tester.pump(chatPollInterval * 3);
    expect(readsOf('b'), 2);
  });

  const general = ChatRoom(
    id: 'r',
    name: 'Allgemein',
    membership: ChatMembership.all,
  );

  chatTest('closing a room reloads the list for its preview', (tester) async {
    api.roomList = [general];
    await store.loadRooms();
    final room = store.open('r');
    await tester.pump();
    api.calls.clear();

    store.close(room);
    await tester.pump();

    expect(api.calls, ['rooms']);
  });

  chatTest('a room the person was removed from leaves the list', (
    tester,
  ) async {
    api.roomList = [general];
    await store.loadRooms();
    store.open('r');
    await tester.pump();
    api.roomList = [];
    api.fail = const ApiError('weg', status: 404);

    await tester.pump(chatPollInterval);

    expect(api.calls.last, 'rooms');
  });

  for (final status in [403, 404, 409]) {
    chatTest('a refusal with $status reloads the room', (tester) async {
      api.roomList = [general];
      await store.loadRooms();
      final room = store.open('r');
      await tester.pump();
      api.fail = ApiError('nein', status: status);
      api.calls.clear();

      await expectLater(room.react('a', '👍'), throwsA(isA<ApiError>()));
      expect(api.calls, ['react a 👍', 'rooms']);

      api.calls.clear();
      await expectLater(room.delete('a'), throwsA(isA<ApiError>()));
      expect(api.calls, ['delete a', 'rooms']);

      api.calls.clear();
      room.send(const ChatDraft(text: 'x'));
      await tester.pump();
      expect(api.calls, containsAllInOrder(['send r new1', 'rooms']));
    });
  }

  chatTest('„Neu“ is found when only a poll gets the first page', (
    tester,
  ) async {
    api.firstUnreadId = 'b';
    api.fail = offline;
    final room = store.open('r');
    await tester.pump();
    api.fail = null;

    await tester.pump(chatPollInterval);

    expect(room.firstUnreadId, 'b');
  });
  chatTest('a room given back while its page is open shows it again', (
    tester,
  ) async {
    api.roomList = [general];
    await store.loadRooms();
    final room = store.open('r')..atEnd = true;
    await tester.pump();
    api.roomList = [];
    api.fail = const ApiError('weg', status: 404);
    await tester.pump(chatPollInterval);
    expect(room.gone, isTrue);

    api.fail = null;
    await store.loadRooms();
    api.roomList = [general];
    await store.loadRooms();
    await tester.pump();

    expect(room.gone, isFalse);
    expect(shown(room), ['a', 'b']);
  });
  chatTest('a room given back shows again after a list that failed', (
    tester,
  ) async {
    api.roomList = [general];
    await store.loadRooms();
    final room = store.open('r')..atEnd = true;
    await tester.pump();
    api.messagesFail = const ApiError('weg', status: 404);
    api.roomsFail = offline;
    await tester.pump(chatPollInterval);
    expect(room.gone, isTrue);

    api.messagesFail = null;
    api.roomsFail = null;
    await store.loadRooms();
    await tester.pump();

    expect(room.gone, isFalse);
    expect(shown(room), ['a', 'b']);
  });
  chatTest('a thread that is gone is asked about only once more', (
    tester,
  ) async {
    api.roomList = [general];
    await store.loadRooms();
    api.messagesFail = const ApiError('weg', status: 404);
    api.roomsFail = offline;
    final thread = store.open('r', threadId: 'a');
    await tester.pump();

    api.roomsFail = null;
    api.calls.clear();
    await store.loadRooms();
    await tester.pump();
    await store.loadRooms();
    await tester.pump();

    expect(thread.gone, isTrue);
    expect(api.calls.where((c) => c.startsWith('messages r/a')), hasLength(1));
  });
  chatTest('an unread room keeps its preview current', (tester) async {
    api.roomList = [
      const ChatRoom(
        id: 'r',
        name: 'Allgemein',
        membership: ChatMembership.all,
        unread: true,
      ),
    ];
    api.counted = const ChatCounters(rooms: {'r': (unread: true, mentions: 0)});
    await store.loadRooms();
    store.showRooms();
    api.calls.clear();

    await store.refreshCounters();

    expect(api.calls, ['counters', 'rooms']);

    store.hideRooms();
    api.calls.clear();
    await store.refreshCounters();
    await store.refreshCounters();
    await store.refreshCounters();

    expect(api.calls, ['counters', 'counters', 'counters']);
  });
  chatTest('a room that keeps refusing is not reloaded in a loop', (
    tester,
  ) async {
    // The list says joined, the messages say otherwise.
    api.roomList = [];
    await store.loadRooms();
    api.messagesFail = const ApiError('weg', status: 404);
    final room = store.open('r');
    await tester.pump();
    api.roomList = [general];
    api.calls.clear();

    await store.loadRooms();
    await tester.pump(chatPollInterval * 5);

    // Revived once for being new, then left alone.
    expect(api.calls, ['rooms', 'messages r', 'rooms']);
    expect(room.gone, isTrue);

    api.roomsFail = offline;
    await store.loadRooms();
    api.roomsFail = null;
    api.calls.clear();
    await store.loadRooms();
    await tester.pump(chatPollInterval * 5);

    expect(api.calls, ['rooms', 'messages r', 'rooms']);
    expect(room.gone, isTrue);
  });

  chatTest('an answer to a send keeps what was loaded meanwhile', (
    tester,
  ) async {
    final room = store.open('r');
    await tester.pump();
    api.sendGate = Completer();
    api.reactionsOnSend = const [
      ChatReaction(emoji: '👍', count: 1, mine: false),
    ];
    room.send(const ChatDraft(text: 'x'));
    await tester.pump(chatPollInterval);

    api.sendGate!.complete();
    await tester.pump();

    final sent = room.entries.last as ChatMessageView;
    expect(sent.reactions, hasLength(1));
    expect(sent.delivery, ChatDelivery.sent);
  });
}

typedef ChatDeliveryOf = ChatDelivery Function(String id);
