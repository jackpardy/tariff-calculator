// tables.js: wide tables on the competition pages.
//
// A table that scrolls sideways (in a .table-container), or a row of tabs
// wider than a phone, fades out at the edge where there's more to see, left
// or right, so it's plain there is (styles.css, the scroll fade). The fade
// steps aside while it's being scrolled. A row of tabs starts with the
// current one in view.
//
// Tables marked data-table-view="<id>" (each level's entries, say, all with
// the same columns) can be set up by whoever is looking, with the Columns
// menu (data-table-menu="<id>"): which columns show, long text wrapped or
// clipped to one line, and how wide each column is, by dragging the edge of
// its heading. The choice is kept in this browser, for every table of that id;
// until there is one, the columns in data-table-hidden are hidden.
// On a phone, where such tables stack as cards, only hidden columns count.
(function () {
    // --- Fades at the edges with more to scroll ---
    function edges(box) {
        const more = box.scrollWidth - box.clientWidth > 1;
        box.classList.toggle('has-more-left', more && box.scrollLeft > 1);
        box.classList.toggle('has-more-right', more && box.scrollLeft + box.clientWidth < box.scrollWidth - 1);
    }
    // currentInView scrolls a row of tabs so its current tab shows whole,
    // clear of the fade at either edge.
    function currentInView(box) {
        const tab = box.querySelector('li.is-active');
        if (!tab || box.scrollWidth - box.clientWidth <= 1) { return; }
        const room = 24;
        const b = box.getBoundingClientRect();
        const t = tab.getBoundingClientRect();
        if (t.left < b.left + room) {
            box.scrollLeft -= b.left + room - t.left;
        } else if (t.right > b.right - room) {
            box.scrollLeft += t.right - (b.right - room);
        }
    }
    function watchEdges() {
        document.querySelectorAll('.table-container, .tabs, .comp-tt-areas, .comp-tl-sheets, .comp-tt-dayrow').forEach((box) => {
            if (!box.dataset.edges) {
                box.dataset.edges = '';
                if (box.classList.contains('tabs')) { currentInView(box); }
                // The timetable's row of days does this itself (competitions.js, dayPick).
                let still;
                box.addEventListener('scroll', () => {
                    edges(box);
                    if (box.classList.contains('comp-tt-dayrow')) { return; }
                    box.classList.add('is-scrolling');
                    clearTimeout(still);
                    still = setTimeout(() => box.classList.remove('is-scrolling'), 200);
                }, { passive: true });
            }
            edges(box);
        });
    }

    // --- Set up by the viewer ---
    const wide = window.matchMedia('(min-width: 769px)');
    const key = (id) => 'tableView:' + id;
    // The columns hidden until the viewer chooses: the least used, named in
    // the tables' data-table-hidden ("Sent"), so the rest fit.
    function hiddenFirst(id) {
        const table = document.querySelector(`table[data-table-view="${CSS.escape(id)}"][data-table-hidden]`);
        return table ? table.dataset.tableHidden.split(',').filter(Boolean) : [];
    }
    function load(id) {
        const start = { hidden: hiddenFirst(id), widths: {}, clip: false };
        try { return { ...start, ...JSON.parse(localStorage.getItem(key(id)) || '{}') }; } catch (e) { return start; }
    }
    function save(id, view) {
        try { localStorage.setItem(key(id), JSON.stringify(view)); } catch (e) { /* this visit only */ }
    }
    // A column is known by its heading's words; one without (a tick box) can't be hidden.
    const label = (th) => th.textContent.trim();
    const heads = (table) => [...(table.tHead?.rows[0]?.cells || [])];

    // A column's width when first fixed: as wide as its content wants, up to
    // maxStart, so clipping or resizing starts from something sensible.
    const maxStart = 320;

    function apply(id) {
        const view = load(id);
        document.querySelectorAll(`table[data-table-view="${CSS.escape(id)}"]`).forEach((table) => {
            const cells = heads(table);
            const sized = wide.matches && (view.clip || Object.keys(view.widths).length > 0);
            // Back to the table as it comes, with the hidden columns hidden...
            table.classList.remove('is-sized-view', 'is-clipped-view');
            table.style.width = '';
            cells.forEach((th, i) => {
                const name = label(th);
                const hide = name !== '' && view.hidden.includes(name);
                for (const row of table.rows) {
                    if (row.cells[i]) { row.cells[i].hidden = hide; }
                }
                th.style.width = '';
                if (name !== '' && !th.querySelector('.comp-col-grip')) { grip(id, th); }
            });
            // ...then, sized or clipped, each column measured at its natural
            // width (not stretched across the page), and fixed.
            if (sized) {
                table.style.width = 'max-content';
                const natural = cells.map((th) => Math.ceil(th.getBoundingClientRect().width));
                let total = 0;
                cells.forEach((th, i) => {
                    if (th.hidden) { return; }
                    const w = view.widths[label(th)] || Math.min(natural[i] || 80, maxStart);
                    th.style.width = w + 'px';
                    total += w;
                });
                table.style.width = total + 'px';
                table.classList.add('is-sized-view');
            }
            table.classList.toggle('is-clipped-view', sized && view.clip);
        });
        watchEdges();
    }

    // grip is the handle on a heading's right edge that resizes its column.
    function grip(id, th) {
        const handle = document.createElement('span');
        handle.className = 'comp-col-grip';
        handle.setAttribute('aria-hidden', 'true');
        th.append(handle);
        handle.addEventListener('pointerdown', (event) => {
            if (!wide.matches) { return; }
            event.preventDefault();
            const view = load(id);
            // Fix every column's width first, so only this one changes.
            heads(th.closest('table')).forEach((h) => {
                if (label(h) !== '' && !view.widths[label(h)]) { view.widths[label(h)] = Math.ceil(h.getBoundingClientRect().width); }
            });
            const start = event.clientX;
            const from = view.widths[label(th)];
            handle.setPointerCapture(event.pointerId);
            const move = (e) => {
                view.widths[label(th)] = Math.max(48, from + e.clientX - start);
                save(id, view);
                apply(id);
            };
            const up = () => {
                handle.removeEventListener('pointermove', move);
                handle.removeEventListener('pointerup', up);
            };
            handle.addEventListener('pointermove', move);
            handle.addEventListener('pointerup', up);
        });
    }

    // menu fills in a Columns menu: a tick for each column that can be hidden.
    function menu(details) {
        const id = details.dataset.tableMenu;
        // The table with the most columns: a level of tumbling has fewer.
        const table = [...document.querySelectorAll(`table[data-table-view="${CSS.escape(id)}"]`)]
            .reduce((most, t) => (!most || heads(t).length > heads(most).length ? t : most), null);
        const list = details.querySelector('[data-table-columns]');
        if (!table || !list) { details.hidden = true; return; }
        const view = load(id);
        // Every column with a heading, but the first (whose row it is), can be hidden.
        const names = heads(table).map(label).filter((name) => name !== '');
        list.replaceChildren(...names.slice(1).map((name) => {
            const row = document.createElement('label');
            row.className = 'checkbox comp-table-menu-row';
            const box = document.createElement('input');
            box.type = 'checkbox';
            box.checked = !view.hidden.includes(name);
            box.addEventListener('change', () => {
                const v = load(id);
                v.hidden = box.checked ? v.hidden.filter((h) => h !== name) : [...v.hidden, name];
                save(id, v);
                apply(id);
            });
            row.append(box, ' ' + name);
            return row;
        }));
        const clip = details.querySelector('[data-table-clip]');
        clip.checked = view.clip;
        clip.addEventListener('change', () => {
            const v = load(id);
            v.clip = clip.checked;
            save(id, v);
            apply(id);
        });
        details.querySelector('[data-table-reset]').addEventListener('click', () => {
            try { localStorage.removeItem(key(id)); } catch (e) { /* nothing kept */ }
            menu(details);
            apply(id);
        });
    }

    function init() {
        const ids = new Set();
        document.querySelectorAll('table[data-table-view]').forEach((t) => ids.add(t.dataset.tableView));
        document.querySelectorAll('[data-table-menu]').forEach(menu);
        ids.forEach(apply);
        watchEdges();
    }
    // Levels open later: their tables' edges are measured then. A timetable
    // day shown or hidden changes how wide its row is, either way.
    document.addEventListener('toggle', watchEdges, true);
    // A folded level's rows come into the page when it opens (competitions.js,
    // lazyRows): its hidden columns are hidden in them too.
    document.addEventListener('lazy-rows', () => {
        new Set(Array.from(document.querySelectorAll('table[data-table-view]'), (t) => t.dataset.tableView)).forEach(apply);
    });
    window.addEventListener('resize', () => {
        document.querySelectorAll('table[data-table-view]').forEach((t) => apply(t.dataset.tableView));
        watchEdges();
    });
    if (document.readyState === 'loading') { document.addEventListener('DOMContentLoaded', init); } else { init(); }
    // Safari can run this before the styles have come, when nothing has its
    // width yet: measured again once everything has.
    if (document.readyState !== 'complete') {
        window.addEventListener('load', () => {
            document.querySelectorAll('.tabs').forEach(currentInView);
            document.querySelectorAll('table[data-table-view]').forEach((t) => apply(t.dataset.tableView));
            watchEdges();
        });
    }
})();
