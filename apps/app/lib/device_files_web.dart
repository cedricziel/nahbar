/// Browsers get files as in-memory blobs or data URIs; nothing is written that
/// would outlive the page.
class DeviceFiles {
  Future<Never> folder() => throw UnsupportedError('Keine Dateien im Browser');

  Future<void> clear() async {}
}

DeviceFiles deviceFiles = DeviceFiles();
