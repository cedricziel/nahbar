import 'dart:js_interop';

import 'package:flutter/foundation.dart';
import 'package:web/web.dart' as web;

/// The ETag of main.dart.js, which changes with every deployed build. Debug
/// builds have no deployment to follow.
Future<String?> probeServedBuild() async {
  if (!kReleaseMode) return null;
  final response = await web.window
      .fetch(
        'main.dart.js'.toJS,
        web.RequestInit(method: 'HEAD', cache: 'no-cache'),
      )
      .toDart;
  return response.ok ? response.headers.get('etag') : null;
}

void reloadApp() => web.window.location.reload();
