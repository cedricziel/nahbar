// Runs web/sw.js against stand-ins for the browser's caches and network and
// checks that emoji fonts already loaded survive a new build and show offline.
// Usage: node deploy/hive/test/service-worker.mjs
import { readFileSync } from 'node:fs';
import vm from 'node:vm';

const origin = 'https://app.example';
const source = readFileSync(
  new URL('../../../apps/app/web/sw.js', import.meta.url),
  'utf8',
);

const stores = new Map();
const open = async (name) => {
  if (!stores.has(name)) stores.set(name, new Map());
  const store = stores.get(name);
  const key = (request) => request.url ?? String(request);
  return {
    match: async (request) => store.get(key(request))?.clone(),
    put: async (request, response) => void store.set(key(request), response),
    add: async (url) => void store.set(url, await network(url)),
  };
};
const caches = {
  open,
  keys: async () => [...stores.keys()],
  delete: async (name) => stores.delete(name),
  match: async (request, { cacheName }) => (await open(cacheName)).match(request),
};

let online = true;
let fetched = [];
async function network(request) {
  const url = request.url ?? String(request);
  if (!online) throw new TypeError('offline');
  fetched.push(url);
  return new Response(url, { status: url.includes('missing') ? 404 : 200 });
}

// A worker of one build: `cache` is what version-web.sh puts into CACHE.
function worker(cache) {
  const listeners = {};
  const self = {
    addEventListener: (type, listener) => (listeners[type] = listener),
    skipWaiting: () => {},
    clients: { claim: async () => {} },
    location: { origin },
    registration: { scope: `${origin}/` },
  };
  vm.runInNewContext(
    source.replace("const CACHE = 'nahbar-app';", `const CACHE = '${cache}';`),
    { self, caches, fetch: network, URL },
  );
  const dispatch = async (type, event) => {
    const waits = [];
    let response;
    listeners[type]({
      ...event,
      waitUntil: (promise) => waits.push(promise),
      respondWith: (promise) => (response = promise),
    });
    const result = await response;
    await Promise.all(waits);
    return result;
  };
  return {
    activate: () => dispatch('activate', {}),
    message: (urls) => dispatch('message', { data: { type: 'cache', urls } }),
    get: (path) =>
      dispatch('fetch', { request: { method: 'GET', url: origin + path } }),
  };
}

let failures = 0;
function expect(name, got, want) {
  if (got === want) return console.log(`ok   ${name}`);
  console.log(`FAIL ${name}: want ${want}, got ${got}`);
  failures++;
}
const offline = async (worker, path) => {
  online = false;
  try {
    return (await worker.get(path))?.status;
  } catch {
    return 'unavailable';
  } finally {
    online = true;
  }
};

const font = '/fallback-fonts/notocoloremoji/v1/emoji.0.woff2';
const early = '/fallback-fonts/notocoloremoji/v1/emoji.1.woff2';
const missing = '/fallback-fonts/notocoloremoji/v1/missing.woff2';

const first = worker('nahbar-1111111111111111');
await first.activate();
await first.get(font);
// Loaded by the page before the worker controlled it.
await first.message([origin + early]);
await first.get(missing);
fetched = [];
await first.get(font);
expect('a font already loaded is not fetched again', fetched.length, 0);

const next = worker('nahbar-2222222222222222');
await next.activate();
expect('the old build cache is gone', stores.has('nahbar-1111111111111111'), false);
expect('a fetched font shows offline after a new build', await offline(next, font), 200);
expect('a font loaded early shows offline too', await offline(next, early), 200);
expect('a missing font is not kept', await offline(next, missing), 'unavailable');

process.exit(failures ? 1 : 0);
