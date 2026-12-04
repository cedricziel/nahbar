'use strict';

// Network first for the app's own files: online, every start loads the
// current deployment; offline, the last loaded copy still starts the app, and
// the app's offline queue takes over. The API never goes through the cache.
const CACHE = 'nahbar-app';
// Keep in step with the proxied locations in deploy/hive/nginx.conf.
const NETWORK_ONLY = /^\/(api|mcp|healthz|readyz)(\/|$)/;

self.addEventListener('install', () => self.skipWaiting());

self.addEventListener('activate', (event) => {
  event.waitUntil(self.clients.claim());
});

// The page sends what it loaded before this worker controlled it.
self.addEventListener('message', (event) => {
  if (event.data?.type !== 'cache') return;
  event.waitUntil(
    caches.open(CACHE).then((cache) =>
      Promise.all(
        event.data.urls.filter(cacheable).map((url) =>
          cache.add(url).catch(() => {}),
        ),
      ),
    ),
  );
});

self.addEventListener('fetch', (event) => {
  const request = event.request;
  if (request.method !== 'GET' || !cacheable(request.url)) return;
  event.respondWith(networkFirst(event, request));
});

function cacheable(href) {
  const url = new URL(href);
  return url.origin === self.location.origin && !NETWORK_ONLY.test(url.pathname);
}

async function networkFirst(event, request) {
  const cache = await caches.open(CACHE);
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
