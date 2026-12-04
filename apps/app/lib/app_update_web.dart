import 'dart:js_interop';

import 'package:flutter/foundation.dart';
import 'package:web/web.dart' as web;

/// The ETag of flutter_bootstrap.js, which changes with every deployed build:
/// it names the build's directory. Debug builds have no deployment to follow.
Future<String?> probeServedBuild() async {
  if (!kReleaseMode) return null;
  final response = await web.window
      .fetch(
        'flutter_bootstrap.js'.toJS,
        web.RequestInit(method: 'HEAD', cache: 'no-cache'),
      )
      .toDart;
  return response.ok ? response.headers.get('etag') : null;
}

void reloadApp() => web.window.location.reload();
