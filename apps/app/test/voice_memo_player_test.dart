import 'dart:async';
import 'dart:typed_data';

import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/audio_playback.dart';
import 'package:nahbar/download.dart';
import 'package:nahbar/voice_memo_player.dart';

import 'support/fake_audio.dart';

final memo = Download(
  name: 'memo.m4a',
  bytes: Uint8List.fromList([1, 2, 3]),
  mimeType: 'audio/mp4',
);

void main() {
  late FakeAudio audio;
  late int loads;

  setUp(() {
    audio = FakeAudio();
    audioBackend = () => audio;
    loads = 0;
    addTearDown(() => audioBackend = DeviceAudio.new);
  });

  Future<void> pump(
    WidgetTester tester,
    Future<Download> Function() load, {
    double width = 320,
  }) async {
    tester.view.physicalSize = Size(width, 600);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    await tester.pumpWidget(
      MaterialApp(
        home: Scaffold(body: VoiceMemoPlayer(load: load)),
      ),
    );
  }

  Future<Download> served() async {
    loads++;
    return memo;
  }

  testWidgets('loads the memo on the first play, then plays and pauses', (
    tester,
  ) async {
    await pump(tester, served);
    expect(loads, 0, reason: 'nothing is fetched before play');

    await tester.tap(find.byTooltip('Abspielen'));
    await tester.pump();
    expect(loads, 1);
    expect(audio.opened, same(memo));
    expect(audio.calls, ['open', 'play']);
    expect(find.text('0:00 / 1:05'), findsOne);

    audio.position.add(const Duration(seconds: 12));
    await tester.pump();
    expect(find.text('0:12 / 1:05'), findsOne);

    await tester.tap(find.byTooltip('Pause'));
    await tester.pump();
    await tester.tap(find.byTooltip('Abspielen'));
    await tester.pump();
    expect(audio.calls, ['open', 'play', 'pause', 'play']);
    expect(loads, 1, reason: 'the loaded memo is reused');
  });

  testWidgets('dragging the progress bar seeks', (tester) async {
    await pump(tester, served);
    await tester.tap(find.byTooltip('Abspielen'));
    await tester.pump();

    final slider = tester.widget<Slider>(find.byType(Slider));
    slider.onChanged!(0.5);
    expect(audio.calls.last, 'seek 32');
  });

  testWidgets('rewinds when the memo ends', (tester) async {
    await pump(tester, served);
    await tester.tap(find.byTooltip('Abspielen'));
    await tester.pump();
    audio.position.add(const Duration(seconds: 65));
    await tester.pump();

    audio.complete.add(null);
    await tester.pump();
    expect(find.text('0:00 / 1:05'), findsOne);
    expect(find.byTooltip('Abspielen'), findsOne);
  });

  testWidgets('a memo without a stated length shows the elapsed time', (
    tester,
  ) async {
    audio = FakeAudio(length: null);
    await pump(tester, served);
    await tester.tap(find.byTooltip('Abspielen'));
    await tester.pump();
    audio.position.add(const Duration(seconds: 3));
    await tester.pump();

    expect(find.text('0:03'), findsOne);
    expect(tester.widget<Slider>(find.byType(Slider)).onChanged, isNull);

    audio.duration.add(const Duration(seconds: 9));
    await tester.pump();
    expect(find.text('0:03 / 0:09'), findsOne);
  });

  // Story: feldapp: Sprachmemo in der App anhören
  testWidgets('says so while loading and when the memo cannot be fetched', (
    tester,
  ) async {
    final pending = Completer<Download>();
    await pump(tester, () => pending.future);

    await tester.tap(find.byTooltip('Abspielen'));
    await tester.pump();
    expect(find.text('Sprachmemo wird geladen …'), findsOne);
    expect(find.byType(CircularProgressIndicator), findsOne);

    pending.completeError(const ApiError('Keine Berechtigung.', status: 403));
    await tester.pump();
    expect(
      find.text('Das Sprachmemo konnte nicht abgespielt werden.'),
      findsOne,
    );
    expect(audio.calls, isEmpty);

    await tester.pumpWidget(const SizedBox());
    expect(audio.calls, isEmpty, reason: 'no player was created');
  });

  testWidgets('retries after a failure and releases the player when closed', (
    tester,
  ) async {
    var attempts = 0;
    await pump(tester, () async {
      if (attempts++ == 0) throw const ApiError('Netzwerkfehler');
      return memo;
    });

    await tester.tap(find.byTooltip('Abspielen'));
    await tester.pump();
    expect(find.textContaining('nicht abgespielt'), findsOne);

    await tester.tap(find.byTooltip('Abspielen'));
    await tester.pump();
    expect(audio.calls, ['open', 'play']);
    expect(find.textContaining('nicht abgespielt'), findsNothing);

    await tester.pumpWidget(const SizedBox());
    expect(audio.calls.last, 'dispose');
  });
}
