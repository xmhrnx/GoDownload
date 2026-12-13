import assert from 'node:assert/strict';
import { beforeEach, test } from 'node:test';

const origin = 'chrome-extension://test/';
const file = { url: 'https://example.org/app.IPA', cookies: 'private' };
let tabs, closed, posts, cancels, listener;
let running, unauthorized, permitted, acceptDownloads, openApp;

globalThis.chrome = {
  runtime: { id: 'test', getManifest: () => ({ version: '1' }), getURL: (path) => origin + path },
  permissions: { contains: async () => permitted },
  storage: { local: { get: async () => ({}) }, onChanged: { addListener() {} } },
  tabs: {
    async create({ url }) {
      tabs.push(url);
      running = openApp;
      return { id: 1, url };
    },
    get: async () => ({ url: tabs[0] }),
    remove: async (id) => closed.push(id),
  },
  downloads: {
    onDeterminingFilename: { addListener(fn) { listener = fn; } },
    cancel: async (id) => cancels.push(id),
    erase: async () => {},
  },
};

const { ping, sendDownload, sendBatch } = await import('../src/lib/api.js');
const { registerInterceptor } = await import('../src/lib/interceptor.js');
const { setSkipNext } = await import('../src/lib/bypass.js');
registerInterceptor();

beforeEach(() => {
  tabs = [];
  closed = [];
  posts = [];
  cancels = [];
  running = unauthorized = false;
  permitted = acceptDownloads = openApp = true;
  globalThis.fetch = async (url, { method, body }) => {
    const { port, pathname } = new URL(url);
    if (!running || port !== '18821') throw new Error('offline');
    if (method === 'POST') {
      posts.push({ pathname, body: JSON.parse(body) });
      return Response.json({ id: '1' });
    }
    if (unauthorized) return new Response('', { status: 401 });
    return Response.json({ app: 'GoDownload', interceptEnabled: acceptDownloads });
  };
});

function intercept(overrides = {}) {
  return new Promise((resolve) => listener({ id: 42, url: file.url, ...overrides }, resolve));
}

test('passive status checks never launch an app', async () => {
  assert.equal((await ping({ force: true })).state, 'offline');
  assert.deepEqual(tabs, []);
});

test('concurrent explicit downloads share one launch and discover a nondefault port', async () => {
  const batch = { items: [file] };
  await Promise.all([sendDownload(file), sendBatch(batch)]);
  assert.deepEqual(tabs, [origin + 'launch/launch.html']);
  assert.deepEqual(closed, [1]);
  assert.deepEqual(posts, [
    { pathname: '/api/v1/downloads', body: file },
    { pathname: '/api/v1/downloads/batch', body: batch },
  ]);
});

test('running app receives the download without opening a tab', async () => {
  running = true;
  await sendDownload(file);
  assert.equal(posts.length, 1);
  assert.deepEqual(tabs, []);
});

test('a rejected pairing token never triggers a launch or a hand-off', async () => {
  running = unauthorized = true;
  await assert.rejects(sendDownload(file), { code: 'unauthorized' });
  await intercept();
  assert.deepEqual([tabs, posts, cancels], [[], [], []]);
});

test('matching small IPA files wake the app before takeover', async () => {
  await intercept({ fileSize: 100 });
  assert.equal(tabs.length, 1);
  assert.deepEqual(cancels, [42]);
  assert.equal(posts[0].body.url, file.url);
});

test('an app that disables capture leaves the original download intact', async () => {
  acceptDownloads = false;
  await intercept();
  assert.equal(tabs.length, 1);
  assert.deepEqual([posts, cancels], [[], []]);
});

test('unmatched, private, bypassed and permission-denied downloads stay in browser', async () => {
  await intercept({ url: 'https://example.org/test.unknown' });
  await intercept({ incognito: true });
  await setSkipNext(true);
  await intercept();
  permitted = false;
  await intercept();
  assert.deepEqual([tabs, posts, cancels], [[], [], []]);
});

test('startup timeout preserves the original browser download', async (t) => {
  openApp = false;
  let now = 0;
  t.mock.method(Date, 'now', () => now += 5000);
  await intercept();
  assert.deepEqual(closed, [1]);
  assert.deepEqual([posts, cancels], [[], []]);
});

test('Firefox keeps a download that finished while the app was opening', async () => {
  const downloads = chrome.downloads;
  const chromium = downloads.onDeterminingFilename;
  delete downloads.onDeterminingFilename;
  downloads.search = async () => [{ id: 42, state: 'complete' }];
  try {
    await intercept();
    assert.equal(tabs.length, 1);
    assert.deepEqual([posts, cancels], [[], []]);
  } finally {
    downloads.onDeterminingFilename = chromium;
    delete downloads.search;
  }
});

test('a launch tab reused for another site is never closed', async (t) => {
  t.mock.method(chrome.tabs, 'get', async () => ({ url: 'https://example.org/' }));
  await sendDownload(file);
  assert.equal(tabs.length, 1);
  assert.deepEqual(closed, []);
});

test('a failed POST is never retried automatically', async (t) => {
  const fetch = globalThis.fetch;
  let attempts = 0;
  t.mock.method(globalThis, 'fetch', async (url, options) => {
    if (options.method !== 'POST') return fetch(url, options);
    attempts++;
    throw new Error('connection interrupted');
  });
  await assert.rejects(sendDownload(file), { code: 'offline' });
  assert.equal(attempts, 1);
  assert.equal(tabs.length, 1);
});
