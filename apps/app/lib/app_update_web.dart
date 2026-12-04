import 'dart:js_interop';

import 'package:web/web.dart' as web;

/// The ETag of main.dart.js, which changes with every deployed build.
Future<String?> probeServedBuild() async {
  final response = await web.window
      .fetch(
        'main.dart.js'.toJS,
        web.RequestInit(method: 'HEAD', cache: 'no-cache'),
      )
      .toDart;
  return response.ok ? response.headers.get('etag') : null;
}

void reloadApp() => web.window.location.reload();
