{{flutter_js}}
{{flutter_build_config}}

// The web image moves the build's files to v/<content hash>/, which browsers
// may cache for good, and fills this in (deploy/hive/version-web.sh). Empty,
// the files are loaded from where `flutter build web` put them.
const BUILD_DIR = "";

// Keep the engine from loading fallback fonts from a third-party server, which
// would get the user's IP address. It asks this origin instead, when a text
// needs a glyph the bundled fonts lack. Only the emoji fonts are there
// (fallback-fonts/, checked by tool/emoji_fonts.sh); any other missing glyph
// renders as a box. The address is relative to <base href>, not to BUILD_DIR:
// the fonts carry their version in their names and stay put across builds.
_flutter.loader.load({
  config: {
    entrypointBaseUrl: BUILD_DIR,
    // Flutter asserts that an explicit asset base ends with a slash.
    assetBase: BUILD_DIR || undefined,
    canvasKitBaseUrl: BUILD_DIR + "canvaskit/",
    fontFallbackBaseUrl: "fallback-fonts/",
  },
});

window.addEventListener("flutter-first-frame", () => {
  document.getElementById("splash")?.remove();
  registerServiceWorker();
});

// Registered after the first frame so it does not compete with the app's own
// downloads. A worker that takes control, on the first visit or with a new
// build, gets the list of what the page loaded before, so the installed app
// also starts offline.
async function registerServiceWorker() {
  if (!("serviceWorker" in navigator)) return;
  navigator.serviceWorker.addEventListener("controllerchange", sendLoadedFiles);
  try {
    await navigator.serviceWorker.register("sw.js");
    sendLoadedFiles();
  } catch (error) {
    console.warn("Service worker not registered:", error);
  }
}

function sendLoadedFiles() {
  const urls = performance.getEntriesByType("resource").map((e) => e.name);
  navigator.serviceWorker.controller?.postMessage({
    type: "cache",
    urls: [document.baseURI, ...urls],
  });
}
