import 'dart:io';

/// The one folder where the app writes attachment and download files on the
/// device, so signing out can remove them all at once.
class DeviceFiles {
  DeviceFiles({Directory? root})
    : _root = root ?? Directory('${Directory.systemTemp.path}/nahbar-dateien');

  final Directory _root;

  /// A fresh, empty subfolder for one file, so the file keeps its own name
  /// without clashing with another one.
  Future<Directory> folder() async {
    await _root.create(recursive: true);
    return _root.createTemp();
  }

  Future<void> clear() async {
    try {
      if (await _root.exists()) await _root.delete(recursive: true);
    } on FileSystemException {
      // A file still held open by the platform is gone with the next sign-out.
    }
  }
}

DeviceFiles deviceFiles = DeviceFiles();
