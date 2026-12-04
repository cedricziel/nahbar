{{flutter_js}}
{{flutter_build_config}}

// Keep the engine from loading fallback fonts from a third-party server: the app
// bundles Roboto, and a glyph it lacks renders as a box instead of leaking the
// user's IP address to a third party.
_flutter.loader.load({
  config: {
    fontFallbackBaseUrl: "fallback-fonts/",
  },
});

window.addEventListener("flutter-first-frame", () => {
  document.getElementById("splash")?.remove();
  registerServiceWorker();
});

// Registered after the first frame so it does not compete with the app's own
// downloads. On the first visit the worker then caches what the page loaded
// before it took control, so the installed app also starts offline.
async function registerServiceWorker() {
  if (!("serviceWorker" in navigator)) return;
  try {
    const firstInstall = !navigator.serviceWorker.controller;
    await navigator.serviceWorker.register("sw.js");
    if (!firstInstall) return;
    const registration = await navigator.serviceWorker.ready;
    const urls = performance
      .getEntriesByType("resource")
      .map((entry) => entry.name);
    registration.active.postMessage({
      type: "cache",
      urls: [document.baseURI, ...urls],
    });
  } catch (error) {
    console.warn("Service worker not registered:", error);
  }
}
