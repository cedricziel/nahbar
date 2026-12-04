import 'package:share_plus/share_plus.dart';

import 'download.dart';

Future<void> saveDownload(Download file) async {
  await SharePlus.instance.share(
    ShareParams(
      files: [
        XFile.fromData(file.bytes, mimeType: file.mimeType, name: file.name),
      ],
      fileNameOverrides: [file.name],
    ),
  );
}
