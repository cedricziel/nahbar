import 'dart:io';

import 'package:flutter/foundation.dart';
import 'package:image_picker/image_picker.dart';
import 'package:record/record.dart';

import 'device_files.dart';

/// A photo or voice memo taken on the device.
class CapturedFile {
  const CapturedFile({required this.filename, required this.bytes});

  final String filename;
  final Uint8List bytes;
}

/// The device's camera and microphone. The field screens talk to this
/// interface so tests can stand in for the hardware.
abstract class CaptureSource {
  /// Opens the camera (the file chooser in a desktop browser). Null when the
  /// user cancels.
  Future<CapturedFile?> takePhoto();

  /// Starts a voice recording. False when the microphone is not allowed.
  Future<bool> startVoice();

  /// Ends the recording and returns it, or null if none was running.
  Future<CapturedFile?> stopVoice();
}

/// The longest voice memo: keeps the file well below the server's size limit.
const maxVoiceMemo = Duration(minutes: 2);

class DeviceCapture implements CaptureSource {
  final _picker = ImagePicker();
  late final _recorder = AudioRecorder();
  String? _extension;

  @override
  Future<CapturedFile?> takePhoto() async {
    // Phone cameras deliver 5–10 MB originals; a 1600 px JPEG is plenty to
    // document a visit and stays small enough for a slow mobile connection.
    final photo = await _picker.pickImage(
      source: ImageSource.camera,
      maxWidth: 1600,
      maxHeight: 1600,
      imageQuality: 80,
    );
    if (photo == null) return null;
    final name = photo.name.toLowerCase();
    final extension = name.endsWith('.png') ? '.png' : '.jpg';
    final bytes = await photo.readAsBytes();
    if (!kIsWeb) {
      // The picker leaves its copy in the app cache, outside [deviceFiles].
      try {
        await File(photo.path).delete();
      } on FileSystemException {
        // Removed by the platform when it needs the space.
      }
    }
    return CapturedFile(filename: 'foto-${_stamp()}$extension', bytes: bytes);
  }

  @override
  Future<bool> startVoice() async {
    if (!await _recorder.hasPermission()) return false;
    // Browsers differ in what they can encode; take the first one they know.
    final (encoder, extension) = await _pickEncoder();
    _extension = extension;
    final path = kIsWeb
        ? ''
        : '${(await deviceFiles.folder()).path}/sprachmemo$extension';
    await _recorder.start(
      RecordConfig(
        encoder: encoder,
        numChannels: 1,
        sampleRate: 16000,
        bitRate: 32000,
      ),
      path: path,
    );
    return true;
  }

  Future<(AudioEncoder, String)> _pickEncoder() async {
    if (!kIsWeb) return (AudioEncoder.aacLc, '.m4a');
    if (await _recorder.isEncoderSupported(AudioEncoder.opus)) {
      return (AudioEncoder.opus, '.webm');
    }
    if (await _recorder.isEncoderSupported(AudioEncoder.aacLc)) {
      return (AudioEncoder.aacLc, '.m4a');
    }
    return (AudioEncoder.wav, '.wav');
  }

  @override
  Future<CapturedFile?> stopVoice() async {
    final path = await _recorder.stop();
    if (path == null) return null;
    // On the web the path is a blob URL; XFile reads both kinds.
    final bytes = await XFile(path).readAsBytes();
    if (!kIsWeb) {
      try {
        await File(path).parent.delete(recursive: true);
      } on FileSystemException {
        // The recording is in memory now; a leftover temp file is harmless.
      }
    }
    return CapturedFile(
      filename: 'sprachmemo-${_stamp()}${_extension ?? '.m4a'}',
      bytes: bytes,
    );
  }

  static String _stamp() {
    final now = DateTime.now();
    String two(int v) => v.toString().padLeft(2, '0');
    return '${now.year}${two(now.month)}${two(now.day)}-'
        '${two(now.hour)}${two(now.minute)}${two(now.second)}';
  }
}

/// Swapped for a fake in tests.
CaptureSource captureSource = DeviceCapture();
