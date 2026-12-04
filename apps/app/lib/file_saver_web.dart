import 'dart:js_interop';

import 'package:web/web.dart' as web;

import 'download.dart';

/// Browsers cannot save a fetched response directly, so the bytes go through a
/// temporary object URL and a synthetic click on a download link.
Future<void> saveDownload(Download file) async {
  final blob = web.Blob(
    [file.bytes.toJS].toJS,
    web.BlobPropertyBag(type: file.mimeType),
  );
  final url = web.URL.createObjectURL(blob);
  final link = web.HTMLAnchorElement()
    ..href = url
    ..download = file.name;
  web.document.body!.append(link);
  link.click();
  link.remove();
  web.URL.revokeObjectURL(url);
}
