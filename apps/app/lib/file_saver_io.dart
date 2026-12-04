import 'dart:io';

import 'package:share_plus/share_plus.dart';

import 'device_files.dart';
import 'download.dart';

/// Writes the file into [deviceFiles] before sharing it, so signing out
/// removes it; share_plus would otherwise keep its own copy in the temp folder.
Future<void> saveDownload(Download file) async {
  final folder = await deviceFiles.folder();
  final name = file.name.split(RegExp(r'[/\\]')).last;
  final copy = File('${folder.path}/${name.isEmpty ? 'datei' : name}');
  await copy.writeAsBytes(file.bytes);
  await SharePlus.instance.share(
    ShareParams(files: [XFile(copy.path, mimeType: file.mimeType)]),
  );
}
