'use strict';

// Network first for the app's own files: online, every start loads the
// current deployment; offline, the last loaded copy still starts the app, and
// the app's offline queue takes over. The API never goes through the cache.
// The web image names the cache after the build (deploy/hive/version-web.sh),
// so an offline start never mixes files of two builds.
const CACHE = 'nahbar-app';
// Fallback fonts carry their version in their names, so they are kept across
// builds: emoji already seen still show offline after a deployment.
const FONTS = 'nahbar-fonts';
// Keep in step with the proxied locations in deploy/hive/nginx.conf.
const NETWORK_ONLY = /^\/(api|mcp|oauth|healthz|readyz|\.well-known)(\/|$)/;

self.addEventListener('install', () => self.skipWaiting());

self.addEventListener('activate', (event) => {
  event.waitUntil(
    caches
      .keys()
      .then((names) =>
        Promise.all(
          names
            .filter(
              (name) =>
                name.startsWith('nahbar-') && name !== CACHE && name !== FONTS,
            )
            .map((name) => caches.delete(name)),
        ),
      )
      .then(() => self.clients.claim()),
  );
});

// The page sends what it loaded before this worker controlled it.
self.addEventListener('message', (event) => {
  if (event.data?.type !== 'cache') return;
  event.waitUntil(
    Promise.all(
      event.data.urls.filter(cacheable).map(async (url) => {
        const cache = await caches.open(cacheName(url));
        if (await cache.match(url)) return;
        await cache.add(url).catch(() => {});
      }),
    ),
  );
});

self.addEventListener('fetch', (event) => {
  const request = event.request;
  if (request.method !== 'GET' || !cacheable(request.url)) return;
  const name = cacheName(request.url);
  const immutable =
    name === FONTS || new URL(request.url).pathname.startsWith('/v/');
  event.respondWith((immutable ? cacheFirst : networkFirst)(event, request, name));
});

function cacheable(href) {
  const url = new URL(href);
  return url.origin === self.location.origin && !NETWORK_ONLY.test(url.pathname);
}

function cacheName(href) {
  return new URL(href).pathname.startsWith('/fallback-fonts/') ? FONTS : CACHE;
}

// Files under /v/<content hash>/ and the fallback fonts never change, so a
// cached copy is current.
async function cacheFirst(event, request, name) {
  const cached = await caches.match(request, { cacheName: name });
  return cached ?? networkFirst(event, request, name);
}

async function networkFirst(event, request, name) {
  const cache = await caches.open(name);
  try {
    const response = await fetch(request);
    if (response.ok) event.waitUntil(cache.put(request, response.clone()));
    return response;
  } catch (error) {
    const cached =
      (await cache.match(request)) ??
      (request.mode === 'navigate'
        ? await cache.match(self.registration.scope)
        : undefined);
    if (cached) return cached;
    throw error;
  }
}
