// sets.js: the requirement sets and levels saved in this browser (ADR 0003),
// shared by the calculator, the tariff sheet and the requirements page. Sets
// are stored as a list of {id, set, described} under
// 'trampolineRequirementSets', where set is the set's JSON and described its
// rules in plain English, for listing. Levels (LevelStore), their exercises
// and tabs (Exercises), and the levels a coach is working on (LevelEntries)
// follow, then FormDraft, which keeps a half-filled form while a level is made.
const SetStore = (() => {
    const key = 'trampolineRequirementSets';

    function load() {
        try {
            const sets = JSON.parse(localStorage.getItem(key) || '[]');
            return Array.isArray(sets) ? sets.filter((s) => s && s.id && s.set) : [];
        } catch (e) {
            return [];
        }
    }

    function save(sets) {
        try { localStorage.setItem(key, JSON.stringify(sets)); } catch (e) { console.error('Could not save requirement sets:', e); }
    }

    const newId = () => 'set-' + Date.now().toString(36) + Math.random().toString(36).slice(2, 6);

    // payload is what the server needs to check a routine: a built-in reference
    // ("builtin:<id>") as it is, or a saved set's JSON ('' for none or unknown).
    function payload(ref) {
        if (!ref) { return ''; }
        if (ref.startsWith('builtin:')) { return ref; }
        const saved = load().find((s) => s.id === ref);
        return saved ? JSON.stringify(saved.set) : '';
    }

    return { load, save, newId, payload };
})();

// LevelStore: the levels saved in this browser, stored as a list of {id, level}
// under 'trampolineLevels'. A level pairs requirements for a competition
// level's two exercises (requirements.Level); its options refer to built-in
// requirements or to sets in SetStore by id.
const LevelStore = (() => {
    const key = 'trampolineLevels';

    function load() {
        try {
            const levels = JSON.parse(localStorage.getItem(key) || '[]');
            return Array.isArray(levels) ? levels.filter((l) => l && l.id && l.level) : [];
        } catch (e) {
            return [];
        }
    }

    function save(levels) {
        try { localStorage.setItem(key, JSON.stringify(levels)); } catch (e) { console.error('Could not save levels:', e); }
    }

    const newId = () => 'level-' + Date.now().toString(36) + Math.random().toString(36).slice(2, 6);

    // payload is what the server needs: a built-in reference as it is, or a
    // saved level's JSON ('' for none or unknown).
    function payload(ref) {
        if (!ref) { return ''; }
        if (ref.startsWith('builtin-level:')) { return ref; }
        const saved = load().find((l) => l.id === ref);
        return saved ? JSON.stringify(saved.level) : '';
    }

    return { key, load, save, newId, payload };
})();

// Exercises: a level's exercises and their tabs, one per option (e.g. BUCS
// L7: Set 1, Set 2, Voluntary), shared by the builder's Levels mode and the
// view screen.
const Exercises = {
    // data is the page's built-in levels and requirements (views.LevelData in
    // #level-data): {levels, names, set_routines}, read once.
    data() {
        if (!this._data) {
            try { this._data = JSON.parse(document.getElementById('level-data').textContent); } catch (e) { this._data = {}; }
        }
        return this._data;
    },
    findLevel(ref) {
        if (!ref) { return undefined; }
        if (ref.startsWith('builtin-level:')) { return this.data().levels?.[ref]; }
        return LevelStore.load().find((l) => l.id === ref)?.level;
    },
    isSetRoutine(ref) {
        if (ref?.startsWith('builtin:')) { return (this.data().set_routines || []).includes(ref); }
        const saved = SetStore.load().find((s) => s.id === ref);
        return (saved?.set.rules || []).some((r) => r.type === 'sequence');
    },
    requirementName(ref) {
        if (ref?.startsWith('builtin:')) { return this.data().names?.[ref] || ref; }
        return SetStore.load().find((s) => s.id === ref)?.set.name || 'Requirements no longer saved';
    },
    options(level, n) { return ((n === 2 && level?.second) || level?.first)?.options || []; },
    // count is how many exercises a level has to fill in: two, unless both are
    // the same set routine (BG Club), when there's one.
    count(level) {
        if (!level) { return 0; }
        return level.second || !this.options(level, 1).every((ref) => this.isSetRoutine(ref)) ? 2 : 1;
    },
    // tabs are a level's tabs, in order: {exercise, ref, set, label, key}. Set
    // routines are "Set 1", "Set 2" (or "Set routine" alone); a voluntary is
    // "Voluntary", or "1st voluntary" and "2nd voluntary" when both are, or
    // named after its requirements when an exercise offers several. A set the
    // gymnast makes up to its requirements, named so ("ISTO Level 6 · set"),
    // is "Set".
    tabs(level) {
        const out = [];
        for (let n = 1; n <= this.count(level); n++) {
            const options = this.options(level, n);
            const sets = options.filter((ref) => this.isSetRoutine(ref));
            const voluntaries = options.filter((ref) => !this.isSetRoutine(ref));
            for (const ref of options) {
                const set = sets.includes(ref);
                let label;
                if (set) {
                    label = sets.length > 1 ? `Set ${sets.indexOf(ref) + 1}` : 'Set routine';
                } else if (voluntaries.length > 1) {
                    label = this.requirementName(ref);
                } else {
                    label = / · set$/.test(this.requirementName(ref)) ? 'Set' : 'Voluntary';
                }
                out.push({ exercise: n, ref, set, label, key: `${n}:${ref}` });
            }
        }
        const voluntaryTabs = out.filter((t) => t.label === 'Voluntary');
        if (voluntaryTabs.length > 1) { voluntaryTabs.forEach((t) => { t.label = t.exercise === 1 ? '1st voluntary' : '2nd voluntary'; }); }
        return out;
    },

    // values are what /routine, /tariff-sheet and /view need to check a routine
    // against its requirements.
    values(routine) {
        return {
            routineData: JSON.stringify(routine?.skills || []),
            requirementSet: SetStore.payload(routine?.requirements),
            checks: JSON.stringify(routine?.checks || {}),
        };
    },
};

// LevelEntries: the levels a coach is working on, saved in this browser as
// {current, entries} under 'trampolineLevelEntries'. An entry is {id, name,
// level, exercises: [{option, routine}, {option, routine}], open, beside}:
// option is the requirements chosen for each exercise (the set routine
// performed, or the voluntary's), routine the id of the routine doing that
// exercise's voluntary, and open and beside the keys of the tabs shown
// ("<exercise>:<ref>"). Set routines aren't stored: they're shown as
// prescribed. Several entries can be for the same level, e.g. one per gymnast.
const LevelEntries = {
    key: 'trampolineLevelEntries',
    load() {
        let state;
        try { state = JSON.parse(localStorage.getItem(this.key) || 'null'); } catch (e) { state = null; }
        const entries = Array.isArray(state?.entries) ? state.entries.filter((e) => e && e.id && e.level) : [];
        for (const e of entries) {
            e.exercises = Array.isArray(e.exercises) ? e.exercises : [];
            while (e.exercises.length < 2) { e.exercises.push({}); }
        }
        return { current: entries.some((e) => e.id === state?.current) ? state.current : entries[0]?.id || null, entries };
    },
    save(state) {
        try { localStorage.setItem(this.key, JSON.stringify(state)); } catch (e) { console.error('Could not save levels:', e); }
    },
    newId() { return 'entry-' + Date.now().toString(36) + Math.random().toString(36).slice(2, 6); },

    // chosen is the option an entry's exercise n is on: the one chosen, or the
    // exercise's first.
    chosen(entry, n) {
        const options = Exercises.options(Exercises.findLevel(entry.level), n);
        const option = entry.exercises?.[n - 1]?.option;
        return options.includes(option) ? option : options[0];
    },
    // routineFor is the routine doing exercise n's voluntary, if there is one.
    routineFor(entry, n, routines) {
        const id = entry.exercises?.[n - 1]?.routine;
        return id ? routines.find((r) => r.id === id) : undefined;
    },

    // values are what the server needs to check exercise n of an entry with
    // the other one: the level, the exercise, and the other exercise's chosen
    // option and skills (empty for a set routine, which the server builds).
    values(entry, n, routines) {
        const level = Exercises.findLevel(entry.level);
        const values = { level: LevelStore.payload(entry.level), exercise: String(n) };
        if (Exercises.count(level) < 2) { return values; }
        const m = n === 2 ? 1 : 2;
        const ref = this.chosen(entry, m);
        const routine = Exercises.isSetRoutine(ref) ? undefined : this.routineFor(entry, m, routines);
        // A voluntary with no routine yet isn't checked: the level says so,
        // rather than counting an empty routine's requirements as unmet.
        if (!Exercises.isSetRoutine(ref) && !routine) { return values; }
        values.pairData = routine ? JSON.stringify(routine.skills) : '';
        values.pairSet = SetStore.payload(ref);
        values.pairChecks = JSON.stringify(routine?.checks || {});
        values.pairName = Exercises.tabs(level).find((t) => t.exercise === m && t.ref === ref)?.label || '';
        return values;
    },

    // migrate turns routines that held a level's exercises as tabs (an earlier
    // version) into level entries: each voluntary with skills becomes (or stays)
    // a routine of its own, linked to the entry. It needs the page's level data.
    migrate(routineState) {
        const old = routineState.routines.filter((r) => r.level);
        if (old.length === 0) { return false; }
        const state = this.load();
        for (const r of old) {
            const level = Exercises.findLevel(r.level);
            const entry = { id: this.newId(), name: level ? r.name : `${r.name} (level no longer saved)`, level: r.level, exercises: [{}, {}] };
            const openN = r.exercise === 2 ? 2 : 1;
            let reused = false;
            for (const tab of Exercises.tabs(level)) {
                const open = tab.exercise === openN && tab.ref === r.requirements;
                const slot = open ? { skills: r.skills, checks: r.checks } : r.exercises?.[tab.exercise - 1]?.slots?.[tab.ref];
                if (r.exercises?.[tab.exercise - 1]?.option === tab.ref || open) { entry.exercises[tab.exercise - 1].option = tab.ref; }
                if (tab.set || !slot?.skills?.length) { continue; }
                let routine = r;
                if (reused) {
                    routine = { id: RoutineStore.newId(), name: `${r.name} · ${tab.label}`.slice(0, 60), skills: slot.skills };
                    routineState.routines.splice(routineState.routines.indexOf(r) + 1, 0, routine);
                } else {
                    r.skills = slot.skills;
                    reused = true;
                }
                routine.requirements = tab.ref;
                if (slot.checks) { routine.checks = slot.checks; } else { delete routine.checks; }
                entry.exercises[tab.exercise - 1].routine = routine.id;
            }
            // A routine that only held set routines stays, checked against the one on screen.
            delete r.level;
            delete r.exercise;
            delete r.exercises;
            entry.open = Exercises.tabs(level).find((t) => t.exercise === openN && t.ref === entry.exercises[openN - 1].option)?.key;
            state.entries.push(entry);
        }
        state.current = state.current || state.entries[0]?.id || null;
        this.save(state);
        RoutineStore.save(routineState);
        return true;
    },
};

// KeptRequirements: requirements kept with the person (ADR 0013). Where a
// personal link (a member's, coach's or individual's page) is saved in this
// browser, that person's requirement sets and levels are kept on their page:
// sync reads them into SetStore and LevelStore (the page's copy wins, and
// each is marked kept: the link), save keeps one there, drop takes one off.
// Without a personal link, nothing changes: the browser keeps them as ever.
const KeptRequirements = (() => {
    const keys = [['trampolineMemberLinks', '/clubs/member/'], ['trampolineCoachLinks', '/clubs/coach/'], ['trampolineGymnastLinks', '/competitions/gymnast/']];

    // links are the personal pages saved in this browser ({name, url}), one
    // each.
    function links() {
        const out = [];
        for (const [key, path] of keys) {
            let saved = [];
            try { saved = JSON.parse(localStorage.getItem(key) || '[]'); } catch (e) { /* none */ }
            for (const l of Array.isArray(saved) ? saved : []) {
                if (l && typeof l.url === 'string' && l.url.includes(path) && !out.some((o) => o.url === l.url)) {
                    out.push({ name: l.name || 'My page', url: l.url.replace(/\/+$/, '') });
                }
            }
        }
        return out;
    }

    // merge puts a page's kept items into a store's list: the page's copy in
    // place of the browser's, and new ones added; it says whether anything
    // changed.
    function merge(list, items, link, key) {
        let changed = false;
        for (const item of items) {
            const existing = list.find((x) => x.id === item.id);
            const fresh = { id: item.id, [key]: item.data, kept: link };
            if (item.described) { fresh.described = item.described; }
            // Written for a level only: listed under it here too.
            if (item.inLevel) { fresh.inLevel = true; }
            if (!existing) {
                list.push(fresh);
                changed = true;
            } else if (JSON.stringify(existing[key]) !== JSON.stringify(item.data) || existing.kept !== link) {
                Object.assign(existing, fresh);
                changed = true;
            }
        }
        // Kept by this link before, and not now: taken off elsewhere, so the
        // browser's copy is just the browser's again.
        for (const x of list) {
            if (x.kept === link && !items.some((i) => i.id === x.id)) {
                delete x.kept;
                changed = true;
            }
        }
        return changed;
    }

    // sync reads every saved personal link's kept requirements into the
    // browser's stores; it resolves to whether anything changed. Without a
    // signal it changes nothing: the browser's copies stand.
    async function sync(also = []) {
        let changed = false;
        const sets = SetStore.load();
        const levels = LevelStore.load();
        const all = links();
        for (const url of also) {
            if (!all.some((l) => l.url === url)) { all.push({ name: 'My page', url }); }
        }
        for (const link of all) {
            try {
                const response = await fetch(`${link.url}/requirements.json`, { credentials: 'same-origin', cache: 'no-store' });
                if (!response.ok) { continue; }
                const kept = await response.json();
                if (merge(sets, kept.sets || [], link.url, 'set')) { changed = true; }
                if (merge(levels, kept.levels || [], link.url, 'level')) { changed = true; }
            } catch (e) { /* no signal: the browser's copies stand */ }
        }
        if (changed) {
            SetStore.save(sets);
            LevelStore.save(levels);
        }
        return changed;
    }

    // post sends items ({id, kind, data}) to keep on a link's page; it
    // resolves to the server's answer ({kept, refused}).
    async function post(link, items) {
        const response = await fetch(`${link}/requirements`, {
            method: 'POST', credentials: 'same-origin',
            body: new URLSearchParams({ items: JSON.stringify(items) }),
        });
        if (!response.ok) { throw new Error((await response.text()).trim() || `status ${response.status}`); }
        return response.json();
    }

    // save keeps a set or level (kind 'set' or 'level', saved: SetStore's or
    // LevelStore's entry) on a link's page, and marks it kept.
    async function save(link, kind, saved) {
        const data = kind === 'set' ? saved.set : saved.level;
        const answer = await post(link, [{ id: saved.id, kind, data, inLevel: Boolean(saved.inLevel) }]);
        if (answer.kept !== 1) { throw new Error((answer.refused || []).join('; ') || 'not kept'); }
        const store = kind === 'set' ? SetStore : LevelStore;
        const list = store.load();
        const entry = list.find((x) => x.id === saved.id);
        if (entry) { entry.kept = link; store.save(list); }
        saved.kept = link;
    }

    // drop takes a kept set or level off its page.
    async function drop(kind, saved) {
        if (!saved.kept) { return; }
        await fetch(`${saved.kept}/requirements/${kind}/${encodeURIComponent(saved.id)}/remove`, { method: 'POST', credentials: 'same-origin' });
    }

    // addFrom fills a person's Requirements tab's "Add from this browser"
    // form (form[data-keep-from-browser]) with what's saved in this browser
    // and isn't kept on a page yet, and shows it if there's any. It reads
    // the pages first (sync), so what was just added counts as kept and what
    // was taken off is offered again.
    async function addFrom() {
        const form = document.querySelector('form[data-keep-from-browser]');
        if (!form) { return; }
        // This page's own link too: on its first visit it isn't saved in the
        // browser yet, and what it keeps would be counted as not kept.
        const own = new URL(form.getAttribute('action'), location.href).pathname.replace(/\/requirements$/, '');
        await sync([location.origin + own]).catch(() => false);
        const items = [
            ...SetStore.load().filter((s) => !s.kept).map((s) => ({ id: s.id, kind: 'set', data: s.set, inLevel: Boolean(s.inLevel) })),
            ...LevelStore.load().filter((l) => !l.kept).map((l) => ({ id: l.id, kind: 'level', data: l.level })),
        ];
        if (items.length === 0) { return; }
        form.querySelector('input[name="items"]').value = JSON.stringify(items);
        form.querySelector('[data-keep-count]').textContent = items.length === 1
            ? 'One set of requirements or level is saved in this browser and not kept here.'
            : `${items.length} sets of requirements and levels are saved in this browser and not kept here.`;
        form.hidden = false;
    }
    document.addEventListener('DOMContentLoaded', addFrom);

    return { links, sync, save, drop, addFrom };
})();

// swapIn puts an editor's fresh HTML in place of its form (a save posts the
// form once more and shows the server's answer) and wires it up as htmx
// wires what it swaps in: its own triggers, and htmx:load for the
// searchable lists. Without it the redrawn editor does nothing.
function swapIn(form, html) {
    const holder = document.createElement('div');
    holder.innerHTML = html;
    const fresh = holder.firstElementChild;
    form.replaceWith(fresh);
    htmx.process(fresh);
    fresh.dispatchEvent(new CustomEvent('htmx:load', { bubbles: true, detail: { elt: fresh } }));
    return fresh;
}

// saveBody is an editor's form to post for a save: as it is, marked tried,
// so the editor shows its problems from then on (a fresh form doesn't nag).
function saveBody(form) {
    const body = new URLSearchParams(new FormData(form));
    body.set('tried', '1');
    return body;
}

// firstTry says whether a save is the editor's first: its problems, shown
// now at its top, are then for fixing, not yet for saving anyway.
function firstTry(form) {
    return !form.querySelector('input[name="tried"]');
}

// Text typed into an editor while it's redrawing itself (each change posts
// the whole form, and the server's answer replaces it) isn't lost: each
// field's value is noted as the form is sent, and one typed into since is
// put back, with the cursor, once the answer is in. The next change sends it.
(function () {
    const editors = '#set-editor, #level-editor';
    let sent = null;
    const fields = (form) => [...form.querySelectorAll('input[type="text"], input[type="search"], input[type="number"], input:not([type]), textarea')].filter((el) => el.name);
    document.addEventListener('htmx:beforeRequest', (event) => {
        const form = event.detail.elt.closest?.(editors) || (event.detail.elt.matches?.(editors) ? event.detail.elt : null);
        if (!form) { return; }
        sent = new Map(fields(form).map((el) => [el.name, el.value]));
    });
    document.addEventListener('htmx:beforeSwap', (event) => {
        const target = event.detail.target;
        if (!sent || !target.matches?.(editors)) { return; }
        const typed = fields(target).filter((el) => sent.has(el.name) && el.value !== sent.get(el.name)).map((el) => ({
            name: el.name, value: el.value, focused: el === document.activeElement, start: el.selectionStart, end: el.selectionEnd,
        }));
        sent = null;
        if (typed.length === 0) { return; }
        // The answer takes the form's place, in the same parent.
        const parent = target.parentElement;
        document.addEventListener('htmx:afterSwap', function putBack() {
            document.removeEventListener('htmx:afterSwap', putBack);
            const form = parent?.querySelector(editors);
            for (const t of typed) {
                const el = form?.querySelector(`[name="${CSS.escape(t.name)}"]`);
                if (!el) { continue; }
                el.value = t.value;
                if (t.focused) {
                    el.focus();
                    try { el.setSelectionRange(t.start, t.end); } catch (e) { /* not a text field */ }
                }
            }
        });
    });
})();

// FormDraft keeps a half-filled form in this tab (sessionStorage) while the
// organiser goes off to make something it needs, such as a level, and puts
// it back on return. A draft is {url, at, fields, ticked, added}: the page to
// come back to, when it was kept, every field, the own levels ticked (their
// ids) and, once made, the id of the level just added. Nothing goes in a URL.
const FormDraft = (() => {
    const key = 'trampolineFormDraft';
    const maxAge = 24 * 60 * 60 * 1000;
    const skipped = new Set(['hidden', 'submit', 'button', 'reset', 'file', 'password', 'image']);
    const kept = (el) => el.name && el.name !== 'custom' && !skipped.has(el.type);

    // fieldsOf lists the form's fields to keep: each a name, its value and,
    // for ticks, whether on; nth tells apart fields of one name.
    function fieldsOf(form) {
        const seen = {};
        const fields = [];
        for (const el of form.elements) {
            if (!kept(el)) { continue; }
            const nth = seen[el.name] = (seen[el.name] ?? -1) + 1;
            const tick = el.type === 'checkbox' || el.type === 'radio';
            fields.push({ name: el.name, nth, value: el.value, on: tick ? el.checked : undefined });
        }
        return fields;
    }

    function read() {
        try {
            const draft = JSON.parse(sessionStorage.getItem(key) || 'null');
            return draft && draft.url && Array.isArray(draft.fields) ? draft : null;
        } catch (e) {
            return null;
        }
    }

    function write(draft) {
        try { sessionStorage.setItem(key, JSON.stringify(draft)); } catch (e) { console.error('Could not keep the form:', e); }
    }

    function clear() {
        try { sessionStorage.removeItem(key); } catch (e) { /* nothing kept */ }
    }

    return {
        // save keeps the form, with the ids of its own-level boxes ticked, and
        // the page (default: this one) to return to.
        save(form, url = location.pathname + location.search) {
            const ticked = [...form.querySelectorAll('input[name="custom"][data-level-id]:checked')].map((el) => el.dataset.levelId);
            write({ url, at: Date.now(), fields: fieldsOf(form), ticked });
        },
        // pending is the draft kept, if it's recent enough.
        pending() {
            const draft = read();
            if (!draft) { return null; }
            if (Date.now() - draft.at > maxAge) { clear(); return null; }
            return draft;
        },
        // added notes the level made for the form, to tick on return.
        added(id) {
            const draft = read();
            if (draft) { write({ ...draft, added: id }); }
        },
        // take gives back the draft kept for this page and clears it; a draft
        // for another page, or an old one, is cleared and ignored.
        take(url = location.pathname + location.search) {
            const draft = this.pending();
            clear();
            return draft && draft.url === url ? draft : null;
        },
        // restore puts a draft's fields back in the form, telling the page's
        // own scripts they changed.
        restore(form, draft) {
            const byName = {};
            for (const el of form.elements) {
                if (kept(el)) { (byName[el.name] ??= []).push(el); }
            }
            for (const f of draft.fields) {
                const el = byName[f.name]?.[f.nth];
                if (!el) { continue; }
                if (f.on !== undefined) { el.checked = f.on; } else { el.value = f.value; }
                el.dispatchEvent(new Event('input', { bubbles: true }));
                el.dispatchEvent(new Event('change', { bubbles: true }));
            }
        },
    };
})();
