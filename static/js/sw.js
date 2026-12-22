// sw.js: the service worker for the competition tools. It shows push
// notifications (ADR 0008 Decision 3) and opens the page each is about when
// tapped, and keeps a person's pages on their phone so they open offline
// (below). Served at /sw.js, so it covers the whole site.
self.addEventListener('push', (event) => {
    let m = {};
    try {
        m = event.data ? event.data.json() : {};
    } catch (e) {
        m = { body: event.data ? event.data.text() : '' };
    }
    event.waitUntil(self.registration.showNotification(m.title || 'Competition changes', {
        body: m.body || '',
        data: { url: m.url || '/' },
    }));
});

self.addEventListener('notificationclick', (event) => {
    event.notification.close();
    let url = (event.notification.data && event.notification.data.url) || '/';
    if (new URL(url, self.location.origin).origin !== self.location.origin) {
        url = '/';
    }
    event.waitUntil(self.clients.matchAll({ type: 'window', includeUncontrolled: true }).then((open) => {
        for (const c of open) {
            if (c.url === url && 'focus' in c) {
                return c.focus();
            }
        }
        return self.clients.openWindow(url);
    }));
});

// Offline pages. The competition tools are used at venues with poor wifi, so
// a person's own pages are kept on their phone and open as last seen when the
// connection drops. Nothing leaves the phone: the copies live in this
// browser's Cache Storage, for this site only.
//
// The pages are server-rendered and sent with Cache-Control: no-store. That
// stops the browser's HTTP cache keeping them, but the Cache API ignores it,
// so a copy put here is kept anyway. That is meant: they are the person's own
// secret-link pages, on their own phone. Only pages (text/html) are kept, not
// files such as certificates, CSVs or calendars, which are sent no-store and
// stay out of the cache.
// competitions.js takes a link's pages out of this cache too (Remove from this
// device), so it knows the name.
const PAGES = 'pages-v1';
const STATIC = 'static-v1';
const MAX_PAGES = 60;
// A copy older than this is dropped, so a phone doesn't keep an admin or
// helper page for good.
const MAX_AGE_MS = 30 * 24 * 60 * 60 * 1000;
// How long the server gets to start answering before a kept copy is shown, and
// before the offline page is when there is no copy to show.
const NETWORK_WAIT_MS = 4000;
const NETWORK_WAIT_NO_COPY_MS = 15000;
const OFFLINE_PAGE = '<!DOCTYPE html><html lang="en"><head><meta charset="UTF-8">' +
    '<meta name="viewport" content="width=device-width, initial-scale=1"><title>Offline</title></head>' +
    '<body style="font-family: sans-serif; max-width: 30rem; margin: 3rem auto; padding: 0 1rem">' +
    "<h1>You're offline</h1><p>You're offline, or the server is slow to answer, and this page hasn't been opened on this phone before.</p>" +
    '<p><a href="" style="display: inline-block; padding: 0.5rem 1rem; background: #485fc7; color: #fff; border-radius: 6px; text-decoration: none">Try again</a></p></body></html>';

self.addEventListener('install', () => {
    self.skipWaiting();
});

// activate takes over open pages at once and drops caches left by older
// versions of this file (any not named above), and pages kept too long.
self.addEventListener('activate', (event) => {
    event.waitUntil(
        caches.keys()
            .then((keys) => Promise.all(keys.filter((k) => k !== PAGES && k !== STATIC).map((k) => caches.delete(k))))
            .then(() => caches.open(PAGES))
            .then((cache) => trimPages(cache))
            .then(() => self.clients.claim()));
});

// tooOld is whether a kept page is past MAX_AGE_MS, by the Date the server
// sent it with. A copy without one is kept to MAX_PAGES like any other.
function tooOld(response) {
    const sent = Date.parse(response.headers.get('Date') || '');
    return !Number.isNaN(sent) && Date.now() - sent > MAX_AGE_MS;
}

// isHTML is whether a response is a page, by its Content-Type.
function isHTML(response) {
    return (response.headers.get('Content-Type') || '').split(';')[0].trim().toLowerCase() === 'text/html';
}

// bodyHeaders are a response's headers for a new Response built from its body
// as read: that body is already decoded and its length may change, so
// Content-Encoding and Content-Length no longer describe it.
function bodyHeaders(headers) {
    const copy = new Headers(headers);
    copy.delete('Content-Encoding');
    copy.delete('Content-Length');
    return copy;
}

// isPage is whether a path is one of the competition tools' pages (admin pages
// included). The calculator's own pages and its APIs are left to the network.
function isPage(path) {
    return path.startsWith('/clubs/') || path.startsWith('/competitions/') || path.startsWith('/notify/');
}

// trimPages keeps the newest MAX_PAGES copies (keys come back oldest first),
// and drops any older than MAX_AGE_MS or that aren't pages (a certificate kept
// by an earlier version of this file).
async function trimPages(cache) {
    const keys = await cache.keys();
    const over = Math.max(0, keys.length - MAX_PAGES);
    for (const [i, key] of keys.entries()) {
        const kept = i < over ? null : await cache.match(key);
        if (!kept || !isHTML(kept) || tooOld(kept)) {
            await cache.delete(key);
        }
    }
}

// pageFromNetwork fetches a page, giving up if the server hasn't started
// answering within waitMs, so that a poor connection falls back to the
// copy at once. Once it has, the page comes through however slowly, as it would
// without this worker. Only good, same-origin responses are kept, and only once
// the whole page has arrived (see keep). A page the server says isn't there
// (404) or is gone (410), such as a replaced or deleted link's, drops its copy.
async function pageFromNetwork(request, event, waitMs) {
    const controller = new AbortController();
    const timer = setTimeout(() => controller.abort(), waitMs);
    let response;
    try {
        response = await fetch(request, { signal: controller.signal });
    } finally {
        clearTimeout(timer);
    }
    if (response.ok && response.type === 'basic') {
        event.waitUntil(keep(request.url, response.clone()).catch(() => {}));
    } else if (response.status === 404 || response.status === 410) {
        event.waitUntil(caches.open(PAGES).then((cache) => cache.delete(request.url)));
    }
    return response;
}

// keep puts a page in the cache once all of it has arrived, replacing the older
// copy (deleted then, so the new one counts as the newest). If the page never
// finishes arriving, the older copy stays. Anything but a page isn't kept, and
// drops any older copy of its address.
async function keep(url, response) {
    if (!isHTML(response)) {
        const cache = await caches.open(PAGES);
        await cache.delete(url);
        return;
    }
    const body = await response.blob();
    const cache = await caches.open(PAGES);
    await cache.delete(url);
    await cache.put(url, new Response(body, {
        status: response.status,
        statusText: response.statusText,
        headers: bodyHeaders(response.headers),
    }));
    await trimPages(cache);
}

// keptCopy is the copy of a page kept on this phone, or undefined if there
// isn't one or it is too old (which is dropped).
async function keptCopy(url) {
    const cache = await caches.open(PAGES);
    const cached = await cache.match(url);
    if (cached && tooOld(cached)) {
        await cache.delete(url);
        return undefined;
    }
    return cached;
}

// page is network first: the live page when the connection answers in time,
// else the copy last seen (unless it's too old), else a short page saying
// there isn't one. With a copy to fall back to the server gets NETWORK_WAIT_MS;
// without one it gets NETWORK_WAIT_NO_COPY_MS, as the alternative is a bare
// page.
async function page(request, event) {
    const copy = await keptCopy(request.url);
    try {
        return await pageFromNetwork(request, event, copy ? NETWORK_WAIT_MS : NETWORK_WAIT_NO_COPY_MS);
    } catch (e) {
        if (copy && !isHTML(copy)) {
            return copy; // kept before only pages were: as it was, no note
        }
        if (copy) {
            // Show the page's "you're offline" note: on a slow connection the
            // phone still counts as online, so the page itself wouldn't. A
            // timeout (our own abort) is marked too, so the note says the
            // page is slow rather than that the phone is offline.
            const mark = e && e.name === 'AbortError' ? ' data-from-copy data-from-slow' : ' data-from-copy';
            const html = (await copy.text()).replace(' comp-offline" hidden>', ' comp-offline"' + mark + '>');
            return new Response(html, { headers: bodyHeaders(copy.headers) });
        }
        return new Response(OFFLINE_PAGE, {
            status: 503,
            headers: { 'Content-Type': 'text/html; charset=utf-8' },
        });
    }
}

// asset is cache first: static URLs carry a version (?v=hash), so a cached one
// is never stale. Keeping a new version of a file drops the older ones, which
// would otherwise pile up with every release. A page kept before a release
// still asks for the older version, which is gone once a newer one has been
// kept, so when the network fails the newest kept copy of the same file is
// served: a slightly newer file beats a page without styles or scripts.
async function asset(request, event) {
    const cache = await caches.open(STATIC);
    const cached = await cache.match(request);
    if (cached) {
        return cached;
    }
    let response;
    try {
        response = await fetch(request);
    } catch (e) {
        const other = await cache.match(request.url, { ignoreSearch: true });
        if (other) {
            return other;
        }
        throw e;
    }
    if (response.ok && response.type === 'basic') {
        await cache.put(request.url, response.clone());
        event.waitUntil(dropOlder(cache, request.url).catch(() => {}));
    }
    return response;
}

// dropOlder deletes the kept copies of the static file at url other than
// that version.
async function dropOlder(cache, url) {
    const path = new URL(url).pathname;
    for (const key of await cache.keys()) {
        const kept = new URL(key.url);
        if (kept.pathname === path && kept.href !== url) {
            await cache.delete(key);
        }
    }
}

self.addEventListener('fetch', (event) => {
    const request = event.request;
    if (request.method !== 'GET') {
        return;
    }
    const url = new URL(request.url);
    if (url.origin !== self.location.origin) {
        return;
    }
    if (request.mode === 'navigate' && isPage(url.pathname)) {
        event.respondWith(page(request, event));
    } else if (url.pathname.startsWith('/static/')) {
        event.respondWith(asset(request, event));
    }
    // Anything else (the calculator's pages and APIs) goes to the network.
});
