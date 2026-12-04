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
