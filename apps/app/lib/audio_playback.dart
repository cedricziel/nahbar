import 'dart:io';

import 'package:audioplayers/audioplayers.dart';
import 'package:flutter/foundation.dart';

import 'device_files.dart';
import 'download.dart';

/// Plays one audio file held in memory. The player widget talks to this
/// interface so tests can stand in for the platform player.
abstract class AudioBackend {
  /// Loads [file] and returns its length, or null when the format does not
  /// state one (browser WebM recordings, for example).
  Future<Duration?> open(Download file);

  Future<void> play();
  Future<void> pause();
  Future<void> seek(Duration position);

  Stream<Duration> get onPosition;
  Stream<Duration> get onDuration;
  Stream<void> get onComplete;

  Future<void> dispose();
}

/// Swapped for a fake in tests.
AudioBackend Function() audioBackend = DeviceAudio.new;

/// The API only serves attachments with the session token, so the platform
/// player cannot fetch them by URL itself: browsers get the bytes as a data
/// URI, devices a file in [deviceFiles], which signing out removes.
class DeviceAudio implements AudioBackend {
  final _player = AudioPlayer();
  File? _copy;

  @override
  Future<Duration?> open(Download file) async {
    final mimeType = file.mimeType.isEmpty ? null : file.mimeType;
    if (kIsWeb) {
      await _player.setSource(BytesSource(file.bytes, mimeType: mimeType));
    } else {
      final copy = _copy ??= await deviceFiles.write(file.name, file.bytes);
      await _player.setSource(DeviceFileSource(copy.path, mimeType: mimeType));
    }
    final length = await _player.getDuration();
    return length == null || length <= Duration.zero ? null : length;
  }

  @override
  Future<void> play() => _player.resume();

  @override
  Future<void> pause() => _player.pause();

  @override
  Future<void> seek(Duration position) => _player.seek(position);

  @override
  Stream<Duration> get onPosition => _player.onPositionChanged;

  @override
  Stream<Duration> get onDuration => _player.onDurationChanged;

  @override
  Stream<void> get onComplete => _player.onPlayerComplete;

  @override
  Future<void> dispose() async {
    await _player.dispose();
    try {
      await _copy?.parent.delete(recursive: true);
    } on FileSystemException {
      // Removed with the next sign-out.
    }
  }
}
