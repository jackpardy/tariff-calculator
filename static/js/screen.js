// screen.js: the venue screen (views/screen.templ). Fetches the page again
// every 30 seconds and swaps in what it shows, keeping the last one that
// loaded when the connection drops, and says so once it's more than a minute
// old. The clock ticks on from the server's time, in the competition's time
// zone, whatever the screen's own clock says. Announcements take turns, one
// at a time, every 8 seconds. The cards' text shrinks until everything fits,
// down to a size readable across a hall, then shows fewer names, so no name
// is ever cut off unseen; where there's room, the names are bigger, and then
// more of them are shown.
(function () {
    const every = 30 * 1000;
    const staleAfter = 75 * 1000;

    let main = document.querySelector('[data-screen]');
    if (!main) { return; }
    let lastLoaded = Date.now();
    let offset = Number(main.dataset.at) - Date.now(); // server clock less this one
    const zone = main.dataset.zone || undefined;
    const format = (ms, seconds) => new Intl.DateTimeFormat('en-GB', {
        hour: '2-digit', minute: '2-digit', second: seconds ? '2-digit' : undefined, hour12: false, timeZone: zone,
    }).format(new Date(ms));

    function tick() {
        const now = Date.now();
        const clock = main.querySelector('[data-clock]');
        if (clock) { clock.textContent = format(now + offset, false); }
        const stale = main.querySelector('[data-stale]');
        if (stale) {
            stale.hidden = now - lastLoaded < staleAfter;
            const since = stale.querySelector('[data-stale-since]');
            if (since) { since.textContent = format(lastLoaded + offset, false); }
        }
    }

    // fit sizes the cards' text. First it shrinks it all, a step at a time,
    // until none of their parts overflows with every name on one line, giving
    // every card the size the fullest one needed, so they look alike; it stops
    // at a size still readable across a hall. Then Now gets a little more of a
    // card than Next, a part still too full shows fewer names and counts the
    // rest in "+N more", and the names grow as big as their room allows. Last,
    // room still left takes more of the names left out, at that size.
    const floor = () => 0.85 * parseFloat(getComputedStyle(document.documentElement).fontSize);
    const overflows = (part) => part.scrollHeight > part.clientHeight + 1;
    const nowShare = 5 / 9; // of a card's height: Now to Next about 1.25 to 1
    const mostGrowth = 2.5;
    const namesIn = '.screen-name, .screen-up-next-name, .screen-up-name';
    const clubsIn = '.screen-club, .screen-up-next .screen-up-detail';
    const shown = (part, what) => [...part.querySelectorAll(what)].filter((e) => e.getClientRects().length);

    // state is what's wrong in a part: it overflows, something is wider than
    // it, names on more lines than they may be (a synchro pair may take two),
    // and clubs cut down to a stub.
    function state(part) {
        const em = (e) => parseFloat(getComputedStyle(e).fontSize);
        const extraLines = (e) => Math.max(0, Math.round(e.offsetHeight / parseFloat(getComputedStyle(e).lineHeight))
            - (e.textContent.includes(' & ') ? 2 : 1));
        return {
            tall: overflows(part),
            wide: part.scrollWidth > part.clientWidth + 1 || shown(part, namesIn).some((e) => e.scrollWidth > e.clientWidth + 1),
            lines: shown(part, namesIn).reduce((n, e) => n + extraLines(e), 0),
            stubs: shown(part, clubsIn).filter((e) => e.scrollWidth > e.clientWidth + 1 && e.clientWidth < 5 * em(e)).length,
        };
    }

    function fit() {
        const grid = main.querySelector('.screen-grid');
        grid?.classList.remove('is-stacked');
        lay();
        // Side by side, Now and Next can be too narrow for long names, leaving
        // no room for who's up after, or for the card at all: then Now goes above
        // Next, if that loses less.
        const lost = () => 100 * [...main.querySelectorAll('.screen-part')].filter(overflows).length
            + main.querySelectorAll('.screen-up-next li[hidden]').length;
        const before = lost();
        if (before > 0 && grid) {
            grid.classList.add('is-stacked');
            lay();
            if (lost() >= before) {
                grid.classList.remove('is-stacked');
                lay();
            }
        }
    }

    function lay() {
        const cards = [...main.querySelectorAll('.screen-card')];
        if (cards.length === 0) { return; }
        untrim();
        const parts = [...main.querySelectorAll('.screen-part')];
        cards.forEach((c) => { c.style.fontSize = ''; });
        parts.forEach((p) => { p.style.flex = ''; p.style.removeProperty('--grow'); });
        main.classList.add('is-plain');
        let size = parseFloat(getComputedStyle(cards[0]).fontSize);
        const over = () => cards.some((c) => [...c.querySelectorAll('.screen-part')].some(overflows));
        while (over() && size * 0.95 >= floor()) {
            size *= 0.95;
            cards.forEach((c) => { c.style.fontSize = size + 'px'; });
        }
        main.classList.remove('is-plain');
        // On a phone the screen is a page to scroll: nothing to share or fill.
        if (window.matchMedia('(max-width: 600px)').matches) { return; }
        cards.forEach(share);
        cards.forEach(trim);
        const seen = parts.filter((p) => p.getClientRects().length);
        grow(seen);
        seen.forEach(fill);
    }

    // share splits a card with something on now, Now above Next: each its
    // share of the height, or more when what it holds needs it and the other
    // has the room. Side by side, the CSS's columns split it.
    function share(card) {
        const [now, next] = card.querySelectorAll(':scope > .screen-part');
        if (now.classList.contains('is-empty') || getComputedStyle(card).display === 'grid') { return; }
        now.style.flex = next.style.flex = '0 0 auto';
        const a = now.offsetHeight;
        const b = next.offsetHeight;
        const room = card.clientHeight - card.querySelector('.screen-band').offsetHeight;
        let height = room * nowShare;
        if (a + b <= room) {
            height = Math.min(Math.max(height, a), room - b);
        } else {
            // Too full for both: Now takes what it needs, Next keeping its
            // flight and one line.
            const list = next.querySelector('.screen-names');
            const line = list ? parseFloat(getComputedStyle(list).lineHeight) : 0;
            const least = b - (list ? list.offsetHeight - line : 0);
            height = Math.max(height, Math.min(a, room - least));
        }
        now.style.flex = `0 0 ${height}px`;
        next.style.flex = `0 0 ${room - height}px`;
    }

    // untrim puts the lists back as the server sent them: what an earlier fit
    // hid shows again, and the spare names it filled in are hidden, so a fit
    // with more room or less (an announcement gone, or come) starts afresh.
    function untrim() {
        main.querySelectorAll('[data-trimmed]').forEach((e) => { e.hidden = false; delete e.dataset.trimmed; });
        main.querySelectorAll('[data-spare]').forEach((e) => { e.hidden = true; });
        for (const more of main.querySelectorAll('.screen-more')) {
            if (more.dataset.added) { more.remove(); continue; }
            more.dataset.base ??= more.dataset.more;
            count(more, Number(more.dataset.base));
        }
    }

    // count says how many names a list still leaves out; with none, nothing.
    function count(more, n) {
        more.dataset.more = String(n);
        more.textContent = `+${n} more`;
        more.hidden = n === 0;
    }

    function hide(e) {
        e.hidden = true;
        e.dataset.trimmed = '1';
    }

    // trim makes a card's overflowing parts fit. Names go from the end of the
    // list, into its "+N more"; then what matters less than a name (the
    // flight's times, the club and routine under who's on, who's up after).
    function trim(card) {
        for (const part of card.querySelectorAll('.screen-part')) {
            const list = part.querySelector('.screen-names');
            const names = () => (list ? [...list.querySelectorAll('li:not(.screen-more):not([hidden])')] : []);
            const drop = (li) => {
                let more = list.querySelector('.screen-more');
                hide(li);
                if (!more) {
                    more = document.createElement('li');
                    more.className = 'screen-more';
                    more.dataset.more = '0';
                    more.dataset.added = '1';
                    list.append(more);
                }
                count(more, Number(more.dataset.more) + 1);
            };
            while (overflows(part) && names().length > 1) { drop(names().at(-1)); }
            const extras = [...part.querySelectorAll('.screen-sub, .screen-up > .screen-up-detail'),
                ...[...part.querySelectorAll('.screen-up-next li')].reverse()];
            for (const e of extras) {
                if (!overflows(part)) { break; }
                hide(e);
                // "Up next" goes with the last of those up next.
                if (e.parentElement.matches('.screen-up-next') && ![...e.parentElement.children].some((li) => !li.hidden)) {
                    hide(e.parentElement);
                    hide(e.parentElement.previousElementSibling);
                }
            }
            if (overflows(part) && names().length === 1) { drop(names()[0]); }
        }
    }

    // grow makes the names bigger, as big as their room allows without a part
    // overflowing, a name wrapping (a synchro pair may go onto two lines,
    // between the two) or a club cut down to a stub. Parts of a kind grow
    // alike: a card that's all Next; Now with its list; Now with who's up; and
    // Next beside Now, whose names never grow more than Now's.
    function grow(parts) {
        const most = (part, limit) => {
            // Something under who's on had to go: no growing into its place.
            if (part.querySelector('.screen-up [data-trimmed]')) { return 1; }
            const before = state(part);
            const fits = (k) => {
                part.style.setProperty('--grow', k);
                const s = state(part);
                return !s.tall && !s.wide && s.lines <= before.lines && s.stubs <= before.stubs;
            };
            let low = 1;
            let high = limit;
            if (!fits(high)) {
                while (high - low > 0.02) {
                    const mid = (low + high) / 2;
                    if (fits(mid)) { low = mid; } else { high = mid; }
                }
                high = low;
            }
            part.style.removeProperty('--grow');
            return high;
        };
        const alike = (group, limit) => {
            const k = Math.min(limit, ...group.map((p) => most(p, limit)));
            group.forEach((p) => p.style.setProperty('--grow', k));
            return k;
        };
        const whole = (p) => p.previousElementSibling?.classList.contains('is-empty');
        const next = (p) => p.classList.contains('screen-next');
        alike(parts.filter(whole), mostGrowth);
        const up = (p) => !!p.querySelector('.screen-up');
        const now = Math.min(
            alike(parts.filter((p) => !next(p) && !up(p)), mostGrowth),
            alike(parts.filter((p) => !next(p) && up(p)), mostGrowth),
        );
        alike(parts.filter((p) => next(p) && !whole(p)), now);
    }

    // fill shows as many of the names a part leaves out as fit in the room
    // left, in running order, none of them cut or on more lines than it may
    // be. Nothing else changes size, so what was shown stays.
    function fill(part) {
        const list = part.querySelector('.screen-names');
        const more = list?.querySelector('.screen-more');
        if (!more) { return; }
        const before = state(part);
        for (const li of list.querySelectorAll('li[hidden]:not(.screen-more)')) {
            const left = Number(more.dataset.more);
            li.hidden = false;
            count(more, left - 1);
            const s = state(part);
            if (s.tall || s.wide || s.lines > before.lines) {
                li.hidden = true;
                count(more, left);
                return;
            }
        }
    }

    // Announcements take turns: the one shown changes every noticeEvery,
    // and carries on in turn when the page is fetched again.
    const noticeEvery = 8 * 1000;
    let noticeAt = 0;
    function showNotice() {
        const notices = [...main.querySelectorAll('[data-notice]')];
        if (notices.length === 0) { return; }
        noticeAt %= notices.length;
        notices.forEach((n, i) => { n.hidden = i !== noticeAt; });
    }
    // Each announcement takes its own room: the cards fit again around it,
    // or the last names are cut by the card's edge.
    function nextNotice() {
        noticeAt++;
        showNotice();
        fit();
    }

    let refreshing = false;
    async function refresh() {
        if (refreshing) { return; }
        refreshing = true;
        try {
            const response = await fetch(location.href, { cache: 'no-store' });
            // Deleted, on a link that's more than a screen's: the page says so.
            if (response.status === 410) { location.reload(); return; }
            if (!response.ok) { return; }
            const page = new DOMParser().parseFromString(await response.text(), 'text/html');
            const fresh = page.querySelector('[data-screen]');
            if (!fresh) { return; }
            main.replaceWith(fresh);
            main = fresh;
            showNotice();
            fit();
            lastLoaded = Date.now();
            offset = Number(main.dataset.at) - lastLoaded;
            // A new version of the app reloads the whole page, for its new styles.
            if (page.querySelector('link[rel=stylesheet][href*="styles"]')?.getAttribute('href')
                !== document.querySelector('link[rel=stylesheet][href*="styles"]')?.getAttribute('href')) {
                location.reload();
                return;
            }
        } catch (e) {
            // Offline or the server didn't answer: keep what's shown; tick says how old it is.
        } finally {
            refreshing = false;
            tick();
        }
    }

    let resizeTimer = 0;
    const onResize = () => {
        clearTimeout(resizeTimer);
        resizeTimer = setTimeout(fit, 100);
    };

    showNotice();
    fit();
    window.addEventListener('resize', onResize);
    tick();
    setInterval(tick, 1000);
    setInterval(refresh, every);
    setInterval(nextNotice, noticeEvery);
})();
