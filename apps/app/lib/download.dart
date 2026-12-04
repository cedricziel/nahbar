import 'dart:typed_data';

/// A file the API served, ready to be saved or shared by the platform.
class Download {
  const Download({
    required this.name,
    required this.bytes,
    required this.mimeType,
  });

  final String name;
  final Uint8List bytes;
  final String mimeType;
}

/// Hands a [Download] to the platform: a browser download on the web, the
/// share sheet on devices.
typedef FileSaver = Future<void> Function(Download file);
