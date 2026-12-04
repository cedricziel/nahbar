import 'package:flutter/foundation.dart';
import 'package:url_launcher/url_launcher.dart';

/// The link that opens a route to [address] in a maps app. Android asks for
/// any installed maps app through a `geo:` URI, iOS goes to Apple Maps, and a
/// browser (or any other platform) gets a Google Maps URL, which opens the
/// maps app on a phone and a route page on a desktop.
Uri mapsUri(String address, {TargetPlatform? platform, bool web = kIsWeb}) {
  final target = platform ?? defaultTargetPlatform;
  if (!web && target == TargetPlatform.android) {
    return Uri.parse('geo:0,0?q=${Uri.encodeComponent(address)}');
  }
  if (!web && target == TargetPlatform.iOS) {
    return Uri.https('maps.apple.com', '/', {'daddr': address, 'dirflg': 'd'});
  }
  return Uri.https('www.google.com', '/maps/dir/', {
    'api': '1',
    'destination': address,
  });
}

typedef UrlOpener = Future<bool> Function(Uri uri);

Future<bool> launchExternally(Uri uri) async {
  try {
    return await launchUrl(uri, mode: LaunchMode.externalApplication);
  } on Object {
    return false;
  }
}

/// Swapped for a fake in tests.
UrlOpener urlOpener = launchExternally;

/// Opens the route to [address] in an external maps app. Where no app takes the
/// native link, the web URL is tried before giving up. False means nothing
/// could be opened.
Future<bool> openNavigation(String address, {TargetPlatform? platform}) async {
  if (await urlOpener(mapsUri(address, platform: platform))) return true;
  return urlOpener(mapsUri(address, web: true));
}
