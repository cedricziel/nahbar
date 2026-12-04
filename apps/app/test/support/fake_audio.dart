import 'dart:async';

import 'package:nahbar/audio_playback.dart';
import 'package:nahbar/download.dart';

/// Records what the player widget asks for and lets the test push the
/// platform's position, length and completion events.
class FakeAudio implements AudioBackend {
  FakeAudio({this.length = const Duration(seconds: 65)});

  final Duration? length;
  final calls = <String>[];
  Download? opened;
  final position = StreamController<Duration>.broadcast();
  final duration = StreamController<Duration>.broadcast();
  final complete = StreamController<void>.broadcast();

  @override
  Future<Duration?> open(Download file) async {
    opened = file;
    calls.add('open');
    return length;
  }

  @override
  Future<void> play() async => calls.add('play');

  @override
  Future<void> pause() async => calls.add('pause');

  @override
  Future<void> seek(Duration to) async => calls.add('seek ${to.inSeconds}');

  @override
  Stream<Duration> get onPosition => position.stream;

  @override
  Stream<Duration> get onDuration => duration.stream;

  @override
  Stream<void> get onComplete => complete.stream;

  @override
  Future<void> dispose() async => calls.add('dispose');
}
