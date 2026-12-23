// competitions.js: the competition and club pages (views/competitions.templ,
// views/clubs.templ). Copies links; keeps organisers', comp secs', members'
// and gymnasts' links in this browser and lists them; offers the levels saved
// here when creating a competition, and the clubs saved here when entering
// one; fills each voluntary on an entry form from the routines saved here;
// remembers which levels of the organiser's dashboard are open; updates the
// On the day page in place as its buttons are tapped, keeping taps made
// without signal on the phone until they can be sent (taps.js); and registers the
// service worker that keeps pages for offline, with a banner when offline.
(function () {
    // Links saved in this browser: {name, url} lists under these keys.
    const linkKeys = {
        competitions: 'trampolineCompetitions',
        clubs: 'trampolineClubs',
        members: 'trampolineMemberLinks',
        coaches: 'trampolineCoachLinks',
        gymnasts: 'trampolineGymnastLinks',
        entries: 'trampolineEntryLinks',
    };

    function loadLinks(key) {
        try {
            const links = JSON.parse(localStorage.getItem(key) || '[]');
            return Array.isArray(links) ? links.filter((l) => l && l.url) : [];
        } catch (e) {
            return [];
        }
    }

    // keepLink saves a link, replacing one with the same URL, with anything
    // more to know about it (extra: e.g. that a member coaches too). A
    // replaced admin link, or a personal link (named for the person and the
    // club or competition), takes the place of the one with its name
    // (replaces); otherwise two competitions or clubs of one name are both kept.
    // replaces can be a function saying which saved link is the one replaced:
    // a member's link replaces only the same member's (a new link for them),
    // never another person's of the same name; both are kept, and the newer
    // is told apart by "(2)".
    function keepLink(key, name, url, extra = {}, replaces = false) {
        const others = loadLinks(key).filter((l) => l.url !== url);
        const same = typeof replaces === 'function' ? replaces : (l) => replaces && l.name === name;
        const links = others.filter((l) => !same(l));
        if (typeof replaces === 'function') {
            const taken = new Set(links.map((l) => l.name));
            const base = name;
            for (let n = 2; taken.has(name); n++) { name = `${base} (${n})`; }
        }
        links.unshift({ name, url, ...extra });
        try { localStorage.setItem(key, JSON.stringify(links)); } catch (e) { /* not saved: the page says to copy it */ }
    }

    // forgetDeadLink drops, from every list of links saved in this browser,
    // the one this page found leads nowhere: the link itself, or a
    // competition's admin link just deleted (".../delete").
    function forgetDeadLink() {
        if (!document.querySelector('[data-dead-link]')) { return; }
        forget(location.pathname.replace(/\/delete$/, ''));
    }

    // isAt says whether a saved link is the one at a path.
    function isAt(link, path) {
        try { return new URL(link.url, location.href).pathname === path; } catch (e) { return false; }
    }

    // forget drops the link at a path from every list saved in this browser.
    function forget(path) {
        for (const key of Object.values(linkKeys)) {
            const links = loadLinks(key);
            const kept = links.filter((l) => !isAt(l, path));
            if (kept.length !== links.length) {
                try { localStorage.setItem(key, JSON.stringify(kept)); } catch (e) { /* nothing saved to change */ }
            }
        }
    }

    // replacedLink offers, on a replaced admin link's page, to take it off this
    // browser's list, if it's there. It isn't dropped by itself: someone
    // locked out needs to find the page again.
    function replacedLink() {
        const box = document.querySelector('[data-forget-link]');
        const path = location.pathname.split('/').slice(0, 4).join('/');
        if (!box || !Object.values(linkKeys).some((key) => loadLinks(key).some((l) => isAt(l, path)))) { return; }
        box.hidden = false;
        box.querySelector('button').addEventListener('click', (e) => {
            forget(path);
            e.target.hidden = true;
            box.querySelector('[role=status]').textContent = "Taken off this browser's list.";
        });
    }

    // copyButtons copy their link; where the browser won't, the link is
    // shown (if it wasn't) and picked out, to copy by hand.
    function copyButtons(root = document) {
        for (const button of root.querySelectorAll('[data-copy]')) {
            button.addEventListener('click', async () => {
                try {
                    await navigator.clipboard.writeText(button.dataset.copy);
                    button.textContent = 'Copied';
                } catch (e) {
                    const input = button.closest('.comp-link')?.querySelector('input');
                    if (!input) { return; }
                    const byHand = input.closest('[data-copy-by-hand]');
                    if (byHand) { byHand.hidden = false; }
                    input.select();
                }
            });
            // One that does nothing without this script stays away until it's here.
            if ('copyReveal' in button.dataset) { button.hidden = false; }
        }
    }

    function saveLinks() {
        const admin = document.querySelector('[data-competition-admin]');
        if (admin) { keepLink(linkKeys.competitions, admin.dataset.competitionName, admin.dataset.competitionAdmin, {}, admin.hasAttribute('data-replaces')); }
        const entry = document.querySelector('[data-entry-link]');
        if (entry) { keepLink(linkKeys.entries, entry.dataset.entryName, entry.dataset.entryLink, {}, true); }
        const club = document.querySelector('[data-club-admin]');
        if (club) { keepLink(linkKeys.clubs, club.dataset.clubName, club.dataset.clubAdmin, {}, club.hasAttribute('data-replaces')); }
        const member = document.querySelector('[data-member-link]');
        if (member) {
            // club and who say which club and member the link is for (one-way tags, not ids).
            const { memberClub: club, memberWho: who, memberPerson: person } = member.dataset;
            keepLink(linkKeys.members, member.dataset.memberName, member.dataset.memberLink, { coach: member.hasAttribute('data-member-coach'), club, who, person },
                (l) => !!who && l.who === who);
        }
        const coach = document.querySelector('[data-coach-link]');
        if (coach) { keepLink(linkKeys.coaches, coach.dataset.coachName, coach.dataset.coachLink, {}, true); }
        const gymnast = document.querySelector('[data-gymnast-link]');
        if (gymnast) { keepLink(linkKeys.gymnasts, gymnast.dataset.gymnastName, gymnast.dataset.gymnastLink, {}, true); }
        // An organiser's or comp sec's admin page saves its link whenever it's
        // opened, as the other pages do; never a helper's link or a page opened
        // through someone's own link (a "~" in the path), which isn't theirs to keep.
        if (location.pathname.includes('~')) { return; }
        const competition = document.querySelector('[data-competition-page]');
        if (competition) { keepLink(linkKeys.competitions, competition.dataset.competitionName, location.origin + competition.dataset.competitionPage); }
        const clubPage = document.querySelector('[data-club-page]');
        if (clubPage) { keepLink(linkKeys.clubs, clubPage.dataset.clubName, location.origin + clubPage.dataset.clubPage); }
    }

    // joinedHere says, on a club's join page, which pages this browser
    // already has at the club, each to open, so joining again as the same
    // person isn't done by mistake. Links saved before the club was kept with
    // them aren't matched.
    function joinedHere() {
        const box = document.querySelector('[data-joined-here]');
        if (!box) { return; }
        const mine = loadLinks(linkKeys.members).filter((l) => l.club && l.club === box.dataset.joinedHere);
        if (mine.length === 0) { return; }
        const list = box.querySelector('[data-joined-list]');
        for (const l of mine) {
            const a = Object.assign(document.createElement('a'), { href: l.url, className: 'button is-small ml-2', textContent: 'Open' });
            const item = document.createElement('li');
            item.append(`${l.person || l.name}`, a);
            list.append(item);
        }
        box.hidden = false;
        const else_ = document.querySelector('[data-joined-else]');
        if (else_) { else_.hidden = false; }
    }

    // linkItem is a list item linking to a saved link.
    function linkItem(link) {
        const a = Object.assign(document.createElement('a'), { href: link.url, textContent: link.name });
        const item = document.createElement('li');
        item.append(a);
        return item;
    }

    // linkPath is a saved link's path, which says which link it is.
    function linkPath(url) {
        try { return new URL(url, location.href).pathname.replace(/\/+$/, ''); } catch (e) { return url; }
    }

    // removeLink takes a link off this device, and only off it: out of every
    // list of links saved here, whatever else the browser holds that names it,
    // and the copies of its pages kept for offline (sw.js). Nothing changes on
    // the server, and opening the link again saves it again.
    async function removeLink(url) {
        const path = linkPath(url);
        const token = path.split('/')[3];
        // A page of the link's: its path, or one through it ("token~…").
        const its = (href) => {
            const t = linkPath(href).split('/')[3];
            return !!token && !!t && (t === token || t.startsWith(token + '~'));
        };
        const rewrite = (key, change) => {
            try {
                const before = localStorage.getItem(key);
                if (before === null) { return; }
                const after = JSON.stringify(change(JSON.parse(before)));
                if (after !== before) { localStorage.setItem(key, after); }
            } catch (e) { /* nothing saved to change */ }
        };
        for (const key of Object.values(linkKeys)) {
            rewrite(key, (links) => links.filter((l) => !l || !l.url || linkPath(l.url) !== path));
        }
        // Requirements and levels copied from its page become this browser's
        // own, as when they're taken off the page (sets.js).
        for (const key of ['trampolineRequirementSets', 'trampolineLevels']) {
            rewrite(key, (list) => {
                for (const item of list) {
                    if (item?.kept && linkPath(item.kept) === path) { delete item.kept; }
                }
                return list;
            });
        }
        // An entry form left for the Routine Builder (EntryTrip).
        rewrite('trampolineEntryTrips', (trips) => Object.fromEntries(Object.entries(trips)
            .filter(([, t]) => !its(String(t?.form).split('\n')[0]))));
        // What's open and filtered on its pages, remembered under their paths.
        for (const name of ['localStorage', 'sessionStorage']) {
            try {
                const storage = window[name];
                for (const key of Object.keys(storage)) {
                    const at = key.indexOf(':/');
                    if (at >= 0 && its(key.slice(at + 1).split(':')[0])) { storage.removeItem(key); }
                }
            } catch (e) { /* no storage */ }
        }
        try {
            if ('caches' in window && await caches.has('pages-v1')) {
                const cache = await caches.open('pages-v1');
                for (const request of await cache.keys()) {
                    if (its(request.url)) { await cache.delete(request); }
                }
            }
        } catch (e) { /* no kept copies to drop */ }
    }

    // hub lists every link saved in this browser, each to take off this
    // device, asked first in its place.
    function hub() {
        const boxes = [...document.querySelectorAll('[data-hub-list]')];
        const row = document.querySelector('[data-hub-row]');
        const ask = document.querySelector('[data-hub-ask]');
        if (!row || !ask) { return; }
        // shown hides the lists with nothing in them, and says so if all are.
        const shown = () => {
            for (const box of boxes) { box.hidden = !box.querySelector('li'); }
            const empty = document.querySelector('[data-hub-empty]');
            if (empty) { empty.hidden = boxes.some((box) => !box.hidden); }
        };
        const item = (link) => {
            const li = row.content.firstElementChild.cloneNode(true);
            const a = li.querySelector('a');
            a.href = link.url;
            a.textContent = link.name;
            const remove = li.querySelector('[data-remove-link]');
            remove.setAttribute('aria-label', `Remove ${link.name} from this device`);
            remove.addEventListener('click', () => {
                const box = ask.content.firstElementChild.cloneNode(true);
                box.querySelector('[data-ask-name]').textContent = link.name;
                const full = new URL(link.url, location.href).href;
                box.querySelector('[data-copy]').dataset.copy = full;
                box.querySelector('input').value = full;
                copyButtons(box);
                const back = () => {
                    box.remove();
                    li.classList.remove('is-asking');
                    remove.focus();
                };
                box.querySelector('[data-ask-keep]').addEventListener('click', back);
                box.querySelector('[data-ask-remove]').addEventListener('click', async () => {
                    await removeLink(link.url);
                    // Every row of it, were it saved in two lists.
                    for (const other of document.querySelectorAll('[data-hub-list] li')) {
                        if (linkPath(other.querySelector('a').href) === linkPath(link.url)) { other.remove(); }
                    }
                    shown();
                });
                li.classList.add('is-asking');
                li.append(box);
                box.querySelector('[data-ask-keep]').focus();
            });
            return li;
        };
        for (const box of boxes) {
            box.querySelector('ul').append(...loadLinks(box.dataset.hubList).map(item));
        }
        shown();
    }

    // clubLink offers the clubs saved in this browser for entering a competition.
    function clubLink() {
        const field = document.querySelector('[data-saved-clubs]');
        const input = document.getElementById('club-admin');
        const clubs = loadLinks(linkKeys.clubs);
        if (!field || !input || clubs.length === 0) { return; }
        // Someone with a club here: theirs comes first, and entering it is
        // the page's main thing.
        const newHere = document.querySelector('[data-new-club]');
        if (newHere) {
            field.closest('form').after(newHere);
            newHere.querySelector('[data-new-club-go]').classList.remove('is-primary');
            field.closest('form').querySelector('[data-enter-club]').classList.add('is-primary');
        }
        const select = field.querySelector('select');
        for (const c of clubs) { select.append(new Option(c.name, c.url)); }
        select.append(new Option('Another club (paste its admin link)', ''));
        const choose = () => {
            input.value = select.value;
            input.closest('.field').hidden = select.value !== '';
        };
        select.addEventListener('change', choose);
        field.hidden = false;
        choose();
    }

    // newCompetition lists this browser's competitions and offers its own levels,
    // each posted as {level, sets}: the level and copies of the requirements it
    // names, which the server keeps with the competition.
    function newCompetition() {
        const saved = document.getElementById('saved-competitions');
        const competitions = loadLinks(linkKeys.competitions);
        if (saved && competitions.length > 0) {
            saved.querySelector('ul').append(...competitions.map(linkItem));
            saved.hidden = false;
        }

        ownLevels(document.getElementById('own-levels'), document.getElementById('new-competition'), location.pathname + location.search);
    }

    // canonical is a value as JSON with its keys sorted and empty values ("",
    // null, false, {} and []) left out, as the server leaves them out, so a
    // level saved here and the server's copy of it compare alike: a level
    // naming only built-in requirements has no sets on the server, {} here.
    function canonical(value) {
        if (Array.isArray(value)) { return `[${value.map(canonical).join(',')}]`; }
        if (value && typeof value === 'object') {
            const keys = Object.keys(value).filter((k) => !emptyValue(value[k])).sort();
            return `{${keys.map((k) => `${JSON.stringify(k)}:${canonical(value[k])}`).join(',')}}`;
        }
        return JSON.stringify(value);
    }

    // emptyValue says whether a value counts as left out (canonical).
    function emptyValue(value) {
        if (value === '' || value == null || value === false) { return true; }
        if (Array.isArray(value)) { return value.length === 0; }
        return typeof value === 'object' && Object.keys(value).every((k) => emptyValue(value[k]));
    }

    // ownLevels offers this browser's own levels in a group (own) of a form,
    // each posted as custom: {level, sets, id}, the level, copies of the
    // requirements it names, and its id here, with "+ New level"
    // (newLevelFromForm) coming back to url. On the settings page, a level
    // the competition already holds (data-held-level) isn't offered again: a
    // copy here that differs is offered beside it instead, to replace the
    // competition's (from). A held level is this browser's if it came from
    // here (the same id), else if it has the same name.
    function ownLevels(own, form, url) {
        if (!own || !form || typeof LevelStore === 'undefined') { return; }
        const sets = SetStore.load();
        const ticked = JSON.parse(own.dataset.ticked || 'null') || []; // levels ticked when the form was refused
        const end = own.querySelector('[data-own-end]');
        const saved = LevelStore.load();
        const held = [...form.querySelectorAll('[data-held-level]')];
        const heldFor = ({ id, level }) => held.find((h) => h.dataset.heldId && h.dataset.heldId === id)
            || held.find((h) => !saved.some((l) => l.id === h.dataset.heldId) && h.dataset.heldLevel === level.name);
        for (const { id, level } of saved) {
            const named = {};
            for (const n of [1, 2]) {
                for (const ref of ((n === 2 && level.second) || level.first)?.options || []) {
                    const set = sets.find((s) => s.id === ref);
                    if (set) { named[ref] = set.set; }
                }
            }
            const copy = { level, sets: named, id };
            const label = document.createElement('label');
            label.className = 'checkbox comp-level';
            const input = Object.assign(document.createElement('input'), { type: 'checkbox', name: 'custom' });
            input.dataset.levelId = id;
            const h = heldFor({ id, level });
            if (!h) {
                input.value = JSON.stringify(copy);
                input.checked = ticked.includes(level.name);
                label.append(input, ' ' + level.name);
                end.before(label);
                continue;
            }
            let theirs = {};
            try { theirs = JSON.parse(h.dataset.heldCopy || '{}'); } catch (e) { /* offered as different */ }
            if (canonical({ level: theirs.level, sets: theirs.sets }) === canonical({ level, sets: named })) { continue; }
            copy.from = h.dataset.heldLevel;
            input.value = JSON.stringify(copy);
            const renamed = level.name !== copy.from ? ` (now called ${level.name})` : '';
            label.append(input, ` Use my latest copy${renamed}`);
            h.querySelector('[data-latest-copy]')?.append(label);
        }
        const none = own.querySelectorAll('input[name="custom"]').length === 0;
        own.querySelector('[data-own-none]').hidden = !none;
        newLevelFromForm(own, form, url);
        // Open with nothing else in it (the help and the button), or with a level ticked.
        own.open = none || own.querySelector('input[name="custom"]:checked') !== null;
    }

    // pairOpens puts the forms of two buttons that sit side by side
    // (data-opens-pair: Enter a member, Take a member out) under both, one
    // open at a time. Without this script each opens under its own button.
    function pairOpens() {
        for (const pair of document.querySelectorAll('[data-opens-pair]')) {
            const all = [...pair.querySelectorAll(':scope > details')];
            if (all.length < 2) { continue; }
            const forms = all.map((d) => d.querySelector(':scope > .comp-opens-form'));
            pair.append(...forms);
            all.forEach((d, i) => {
                forms[i].hidden = !d.open;
                d.addEventListener('toggle', () => {
                    forms[i].hidden = !d.open;
                    if (d.open) { all.forEach((o) => { if (o !== d) { o.open = false; } }); }
                });
            });
        }
    }

    // tickAll gives each group of levels a button ticking every one of them,
    // or unticking them once they all are, and says how many are ticked. It
    // runs after anything that ticks boxes as the page loads.
    function tickAll() {
        for (const row of document.querySelectorAll('[data-tick-all]')) {
            const boxes = [...row.parentElement.querySelectorAll(':scope > label > input[type="checkbox"]')];
            const button = row.querySelector('button');
            const count = row.querySelector('span');
            const say = () => {
                const ticked = boxes.filter((b) => b.checked).length;
                button.textContent = ticked === boxes.length ? 'Untick all' : `Tick all ${boxes.length}`;
                count.textContent = `${ticked} ticked`;
            };
            button.addEventListener('click', () => {
                const on = !boxes.every((b) => b.checked);
                for (const b of boxes) {
                    if (b.checked === on) { continue; }
                    b.checked = on;
                    b.dispatchEvent(new Event('change', { bubbles: true }));
                }
            });
            row.parentElement.addEventListener('change', say);
            row.closest('form')?.addEventListener('reset', () => setTimeout(say));
            // The browser can put ticks back after going back to the page.
            window.addEventListener('pageshow', say);
            row.hidden = false;
            say();
        }
    }

    // newLevelFromForm wires "+ New level": the form is kept as a draft and the
    // Requirements page opens a new level; on return (url) the draft is put
    // back with the new level ticked and shown, in its row opened if the form
    // folds away (Settings).
    function newLevelFromForm(own, form, url) {
        own.querySelector('[data-own-new]').addEventListener('click', () => {
            FormDraft.save(form, url);
            location.href = '/requirements?new=level';
        });
        const draft = FormDraft.take(url);
        if (!draft) { return; }
        FormDraft.restore(form, draft);
        const row = form.closest('details.comp-opens');
        if (row) { row.open = true; }
        // Every group holding a level ticked is open, as the server draws it.
        for (const group of form.querySelectorAll('details.comp-level-group')) {
            if (group.querySelector('input:checked')) { group.open = true; }
        }
        for (const input of form.querySelectorAll('input[name="custom"][data-level-id]')) {
            if (draft.ticked?.includes(input.dataset.levelId) || input.dataset.levelId === draft.added) { input.checked = true; }
        }
        const added = draft.added && own.querySelector(`input[data-level-id="${draft.added}"]`);
        own.open = own.open || own.querySelector('input[name="custom"]:checked') !== null;
        if (!added) { return; }
        const note = document.createElement('div');
        note.className = 'notification is-success is-light';
        note.setAttribute('role', 'status');
        note.textContent = `Added ${added.closest('label').textContent.trim()}.`;
        form.before(note);
        added.closest('label').scrollIntoView({ block: 'center' });
    }

    // entryForms show the chosen level's exercises, and for each voluntary a
    // choice of the routines kept on the member's page (from the server) and
    // those saved in this browser, whose skills are posted.
    function entryForms() {
        for (const form of document.querySelectorAll('.comp-entry-form')) {
            const levelSelect = form.querySelector('select[name="level"]');
            const checks = [];
            const routines = typeof RoutineStore === 'undefined' ? [] : RoutineStore.load().routines.filter((r) => r.skills.length > 0);

            const category = form.querySelector('.comp-entry-category');
            const showLevel = () => {
                let split = false;
                for (const fieldset of form.querySelectorAll('.comp-entry-level')) {
                    const on = fieldset.dataset.level === levelSelect.value;
                    fieldset.hidden = !on;
                    fieldset.disabled = !on;
                    if (on && fieldset.dataset.split === 'true') { split = true; }
                }
                // One Men or Women choice, kept as the level changes.
                category.hidden = !split;
                category.disabled = !split;
                category.querySelector('[data-category-level]').textContent = levelSelect.value;
            };

            for (const box of form.querySelectorAll('.comp-entry-exercise')) {
                const skills = box.querySelector(`input[name="${box.dataset.exercise}Skills"]`);
                const select = box.querySelector('select[data-routine-for]');
                const kept = select.querySelector('optgroup[data-kept]');
                if (!select.querySelector('option[value="current"]')) {
                    const any = routines.length > 0 || kept;
                    const prompt = new Option(any ? 'Choose a routine' : 'No routines yet: build one (link below)', '');
                    select.prepend(prompt);
                    prompt.selected = true;
                }
                if (routines.length > 0) {
                    const group = kept ? Object.assign(document.createElement('optgroup'), { label: 'Saved in this browser' }) : select;
                    for (const r of routines) {
                        group.append(new Option(RoutineStore.label(r), r.id));
                    }
                    if (kept) { select.append(group); }
                }
                // The routine entered already comes back with its choice.
                const current = select.querySelector('option[value="current"]');
                if (current) { current.dataset.skills = skills.value; }
                select.addEventListener('change', () => {
                    const option = select.selectedOptions[0];
                    if (option?.dataset.skills) { skills.value = option.dataset.skills; return; }
                    const routine = routines.find((r) => r.id === select.value);
                    skills.value = routine ? JSON.stringify(routine.skills) : '';
                });
                // A set routine is performed as written: no routine to choose.
                const showRoutine = () => {
                    const option = box.querySelector('input[type="radio"]:checked, input[type="hidden"][data-set-routine]');
                    const setRoutine = option?.dataset.setRoutine === 'true';
                    box.querySelector('.comp-routine').hidden = setRoutine || !option;
                    const note = box.querySelector('.comp-set-note');
                    note.hidden = !setRoutine && !('always' in note.dataset);
                };
                box.querySelectorAll('input[type="radio"]').forEach((radio) => radio.addEventListener('change', showRoutine));
                showRoutine();
                checks.push(() => checkChosen(form, box));
            }
            levelSelect.addEventListener('change', showLevel);
            showLevel();
            // The second exercise is checked knowing the first, so a change to
            // either checks both.
            form.addEventListener('change', () => checks.forEach((check) => check()));
            builderTrips(form);
            checks.forEach((check) => check());
        }
    }

    // chosenOption is the option chosen for an exercise: the one ticked, or
    // its only one.
    const chosenOption = (box) => box.querySelector('input[type="radio"]:checked, input[type="hidden"][data-set-routine]');

    // checkChosen says under an exercise's routine whether it meets the
    // level, as the server checks it, with a link to change it; with none
    // chosen, how to build one. Asked again only when what's chosen changes.
    async function checkChosen(form, box) {
        const select = box.querySelector('select[data-routine-for]');
        const status = box.querySelector('[data-routine-check]');
        const skills = box.querySelector(`input[name="${box.dataset.exercise}Skills"]`).value;
        const option = chosenOption(box);
        const chosen = skills !== '' && select.value !== '';
        box.querySelector('[data-no-routine]').hidden = chosen;
        box.querySelector('a[data-builder]').textContent = chosen ? 'Change it in the Routine Builder →' : 'Open the Routine Builder →';
        const fieldset = box.closest('.comp-entry-level');
        if (!chosen || !option || option.dataset.setRoutine === 'true' || fieldset.disabled) {
            status.hidden = true;
            status.dataset.asked = '';
            return;
        }
        const body = new URLSearchParams({
            routineData: skills, requirementSet: option.dataset.requirements, level: fieldset.dataset.level, exercise: box.dataset.exercise.slice(2),
        });
        const other = [...fieldset.querySelectorAll('.comp-entry-exercise')].find((b) => b !== box);
        const otherOption = other && chosenOption(other);
        if (otherOption) {
            const set = otherOption.dataset.setRoutine === 'true';
            const data = set ? '' : other.querySelector(`input[name="${other.dataset.exercise}Skills"]`).value;
            if (set || data) {
                body.set('pairSet', otherOption.dataset.requirements);
                body.set('pairData', data);
            }
        }
        const asked = body.toString();
        if (status.dataset.asked === asked) { return; }
        status.dataset.asked = asked;
        status.hidden = true;
        try {
            const response = await fetch('/entry-routine', { method: 'POST', body });
            if (!response.ok || status.dataset.asked !== asked) { return; }
            status.innerHTML = await response.text();
            if (status.dataset.asked !== asked) { return; }
            status.hidden = false;
            // Its difficulty joins its name in the list.
            const total = status.querySelector('[data-routine-total]').dataset.routineTotal;
            const shown = select.selectedOptions[0];
            shown.text = shown.text.replace(/ · \d+ skills?( · [\d.]+)?$/, '') + ' · ' + total;
        } catch (e) {
            status.dataset.asked = ''; // no signal: asked again on the next change
        }
    }

    // --- To the Routine Builder and back (EntryTrip in routines.js) ---

    // controlsOf are a form's fields to keep, each with a key that finds it
    // again: its level, its name (or id), and for a choice, its value.
    function controlsOf(form) {
        const out = [];
        for (const el of form.elements) {
            if (!el.matches('input:not([type="hidden"]):not([type="file"]), select, textarea')) { continue; }
            const level = el.closest('.comp-entry-level')?.dataset.level ?? '';
            const tick = el.type === 'radio' || el.type === 'checkbox';
            out.push({ el, tick, key: [level, el.dataset.routineFor || el.name || el.id, tick ? el.value : ''].join('\n') });
        }
        return out;
    }

    // formOf says which form it is: where it posts, and its discipline.
    const formOf = (form) => [new URL(form.getAttribute('action'), location.href).pathname, form.elements.discipline.value].join('\n');

    // skillsOf is where an exercise's chosen routine is posted.
    const skillsOf = (box) => box.querySelector(`input[name="${box.dataset.exercise}Skills"]`);

    // tripFrom is the draft of a form as it is now, leaving for the builder
    // from an exercise.
    function tripFrom(form, box) {
        const option = chosenOption(box);
        const select = box.querySelector('select[data-routine-for]');
        const fieldset = box.closest('.comp-entry-level');
        const chosen = select.value === '' ? null : select.selectedOptions[0];
        const named = (o) => o.text.replace(/ · \d+ skills?( · [\d.]+)?$/, '');
        let routine = null;
        if (chosen && skillsOf(box).value) {
            const name = select.value === 'current' ? `${form.dataset.competition} routine` : named(chosen);
            routine = { id: select.value, name: name.slice(0, 60), skills: JSON.parse(skillsOf(box).value) };
        }
        return {
            form: formOf(form),
            fields: controlsOf(form).map(({ el, key, tick }) => {
                if (tick) { return { key, on: el.checked }; }
                const field = { key, value: el.value };
                if (el.dataset.routineFor && el.value !== '') {
                    Object.assign(field, { label: el.selectedOptions[0].text, skills: skillsOf(el.closest('.comp-entry-exercise')).value });
                }
                return field;
            }),
            box: { level: fieldset.dataset.level, exercise: box.dataset.exercise },
            competition: form.dataset.competition,
            whose: form.dataset.whose,
            level: fieldset.dataset.level,
            exercise: box.dataset.exerciseName,
            requirements: option?.dataset.requirements || '',
            against: option?.dataset.label || '',
            routine,
            // Another exercise's routine isn't the one to build this one in.
            others: [...fieldset.querySelectorAll('select[data-routine-for]')].filter((s) => s !== select && s.value).map((s) => s.value),
        };
    }

    // restoreTrip puts a form back as its draft has it, with the routine the
    // builder came back with (used) chosen, and shows the exercise it's for.
    function restoreTrip(form, trip) {
        const kept = new Map(trip.fields.map((f) => [f.key, f]));
        for (const { el, key, tick } of controlsOf(form)) {
            const field = kept.get(key);
            if (!field) { continue; }
            if (tick) {
                el.checked = field.on;
            } else if (el.dataset.routineFor) {
                chooseRoutine(el, field);
            } else {
                el.value = field.value;
            }
            el.dispatchEvent(new Event('change', { bubbles: true }));
        }
        const level = [...form.querySelectorAll('.comp-entry-level')].find((f) => f.dataset.level === trip.box.level);
        const box = level?.querySelector(`.comp-entry-exercise[data-exercise="${trip.box.exercise}"]`);
        if (!box) { return; }
        const select = box.querySelector('select[data-routine-for]');
        if (trip.used && [...select.options].some((o) => o.value === trip.used)) {
            select.value = trip.used;
            select.dispatchEvent(new Event('change', { bubbles: true }));
        }
        for (let d = box.closest('details'); d; d = d.parentElement.closest('details')) { d.open = true; }
        box.scrollIntoView({ block: 'center' });
    }

    // chooseRoutine chooses a draft's routine again: the one saved in this
    // browser, as it is now; the one kept on the page with the same skills;
    // or the one entered, whose skills the draft has.
    function chooseRoutine(select, field) {
        const options = [...select.options];
        let option = options.find((o) => o.value === field.value && !field.value.startsWith('kept:'));
        if (field.value.startsWith('kept:')) { option = options.find((o) => o.value.startsWith('kept:') && o.dataset.skills === field.skills); }
        if (field.value === 'current') {
            if (!option) {
                option = new Option('', 'current');
                select.prepend(option);
            }
            option.text = field.label;
            option.dataset.skills = field.skills;
        }
        if (option) { select.value = option.value; }
    }

    // builderTrips keeps a form's draft as someone goes to the builder from
    // it, and puts it back as they return, by the builder's way back
    // (#trip=) or the browser's (its place in the tab's history).
    function builderTrips(form) {
        if (typeof EntryTrip === 'undefined') { return; }
        let id = '', from = null, sent = false;
        for (const box of form.querySelectorAll('.comp-entry-exercise')) {
            const link = box.querySelector('a[data-builder]');
            const back = new URL(link.href).searchParams.get('back');
            const leave = (e) => {
                // A key, or a middle or long press, may open it in a new tab.
                if (e.type === 'auxclick' && e.button !== 1) { return; }
                id = id || EntryTrip.newId();
                from = box;
                sent = false;
                if (!EntryTrip.put(id, tripFrom(form, box))) { return; }
                link.href = `/?${new URLSearchParams({ back, trip: id })}`;
                // A form sent back with problems is at the address it was sent
                // to: coming back to it opens the form instead.
                const posted = formOf(form).split('\n')[0] === location.pathname;
                history.replaceState({ ...history.state, entryTrip: id }, '', posted ? back + EntryTrip.hash(id) : '');
            };
            for (const type of ['click', 'auxclick', 'contextmenu']) { link.addEventListener(type, leave); }
        }
        form.addEventListener('submit', () => {
            sent = true;
            if (id) { EntryTrip.drop(id); }
        });
        // Back at the form and then away again (to the builder, by the
        // browser's Back): the trip is still on, with the form as it is now.
        window.addEventListener('pagehide', () => {
            if (id && from && !sent) { EntryTrip.put(id, tripFrom(form, from)); }
        });
        // Shown again as it was left: loaded afresh, it has the routines as
        // they are now, and what was sent.
        window.addEventListener('pageshow', (e) => { if (e.persisted && id) { location.reload(); } });

        const arrived = location.hash.startsWith('#trip=') ? location.hash.slice('#trip='.length) : history.state?.entryTrip;
        const trip = EntryTrip.get(arrived);
        if (!trip || trip.form !== formOf(form)) { return; }
        id = arrived;
        EntryTrip.drop(id);
        history.replaceState({ ...history.state, entryTrip: id }, '', location.pathname + location.search);
        restoreTrip(form, trip);
        from = [...form.querySelectorAll('.comp-entry-exercise')].find((b) => b.closest('.comp-entry-level').dataset.level === trip.box.level && b.dataset.exercise === trip.box.exercise) || null;
    }

    // savedPeople offers the people's pages saved in this browser in a field's
    // select, filling in the input with the one chosen, or showing it to paste
    // another when the last option (other) is. With a prompt, the select starts
    // on it, choosing no one, and has to be changed.
    function savedPeople(field, input, people, other, prompt) {
        if (!field || !input || people.length === 0) { return; }
        const select = field.querySelector('select');
        if (prompt) {
            select.append(new Option(prompt, '', true, true));
            select.options[0].disabled = true;
            select.required = true;
        }
        for (const p of people) { select.append(new Option(p.name, p.url)); }
        select.append(new Option(other, ''));
        const choose = () => {
            input.value = select.value;
            input.closest('.field').hidden = select.value !== '' || (Boolean(prompt) && select.selectedIndex === 0);
        };
        select.addEventListener('change', choose);
        field.hidden = false;
        choose();
    }

    // partnerLink offers the member pages, own pages and entries saved in this
    // browser for a synchro partner to say who they are, starting on no one and
    // leaving out the synchro entry itself.
    // The one saved under the partner's name, as entered, is chosen already.
    function partnerLink() {
        const field = document.querySelector('[data-saved-people]');
        const self = (field?.dataset.savedSelf || '').split('\n');
        const input = document.getElementById('partner-link');
        savedPeople(field, input,
            [...loadLinks(linkKeys.members), ...loadLinks(linkKeys.gymnasts), ...loadLinks(linkKeys.entries)].filter((p) => !self.includes(p.name)),
            'Someone else, or no other entry', 'Choose who you are');
        const named = (field?.dataset.partner || '').trim().toLowerCase();
        const select = field?.querySelector('select');
        if (!named || !select || field.hidden) { return; }
        const match = [...select.options].filter((o) => o.value && o.text.split(' · ')[0].trim().toLowerCase() === named);
        if (match.length === 1) {
            select.value = match[0].value;
            select.dispatchEvent(new Event('change'));
        }
    }

    // enterAs offers the own pages, member pages and entries saved in this
    // browser for entering a competition as someone who has a page already.
    // Choosing someone fills in the gymnast's name, the part of the saved
    // name before " · " (unless it's been typed over).
    function enterAs() {
        const field = document.querySelector('[data-saved-as]');
        savedPeople(field, document.getElementById('enter-as'),
            [...loadLinks(linkKeys.gymnasts), ...loadLinks(linkKeys.members), ...loadLinks(linkKeys.entries)], 'Someone new, or another page (paste its link)');
        const name = field?.closest('form')?.querySelector('input[name="gymnast"]');
        const select = field?.querySelector('select');
        if (!name || !select) { return; }
        let filled = '';
        const fill = () => {
            if (name.value !== filled && name.value !== '') { return; }
            const chosen = select.value ? select.selectedOptions[0].text.split(' · ')[0] : '';
            name.value = filled = chosen;
        };
        select.addEventListener('change', fill);
        fill();
    }

    // partnerClubs fill in a synchro partner's club when they're chosen from
    // the club's members (the list on the partner's name), unless typed.
    function partnerClubs() {
        for (const name of document.querySelectorAll('input[name="partnerName"][list]')) {
            const club = name.form.querySelector('input[name="partnerClub"]');
            const members = [...(document.getElementById(name.getAttribute('list'))?.options || [])].map((o) => o.value);
            name.addEventListener('change', () => {
                if (club && club.value === '' && members.includes(name.value)) { club.value = name.dataset.club || ''; }
            });
        }
    }

    // videoChoices select "Video of some skills" when one of its skills is chosen.
    // The tariff's box ticks when a tariff is typed, and unticking it empties
    // the tariff.
    function videoChoices() {
        for (const fieldset of document.querySelectorAll('.comp-video')) {
            const tick = fieldset.querySelector('[data-video-tariff]');
            const tariff = fieldset.querySelector('input[name="videoTariff"]');
            if (tick && tariff) {
                tick.addEventListener('change', () => {
                    if (!tick.checked) { tariff.value = ''; } else { tariff.focus(); }
                });
                tariff.addEventListener('input', () => { tick.checked = tariff.value !== ''; });
            }
            const some = fieldset.querySelector('input[name="video"][value="skills"]');
            fieldset.querySelectorAll('.comp-video-skills input').forEach((input) => input.addEventListener('input', () => {
                if (input.type !== 'checkbox' || input.checked) { some.checked = true; }
            }));
        }
    }

    // openLevels remembers, in this browser, which levels of an organiser's
    // dashboard are open, and opens them again next time. A search or filter
    // opens the levels it finds people in instead, so it isn't remembered.
    function openLevels() {
        const levels = document.querySelectorAll('details.comp-dash-level[data-remember]');
        if (levels.length === 0) {
            return;
        }
        const key = 'trampolineOpenLevels:' + location.pathname;
        let open = [];
        try { open = JSON.parse(localStorage.getItem(key) || '[]'); } catch (e) { /* none remembered */ }
        if (!Array.isArray(open)) {
            open = [];
        }
        levels.forEach((d) => { if (open.includes(d.dataset.level)) { d.open = true; } });
        const save = () => {
            // A level opened only because a search found a match in it isn't remembered.
            const now = Array.from(levels).filter((d) => d.open && !('listOpened' in d.dataset)).map((d) => d.dataset.level);
            try { localStorage.setItem(key, JSON.stringify(now)); } catch (e) { /* not remembered */ }
        };
        levels.forEach((d) => d.addEventListener('toggle', save));
    }

    // lazyRows puts rows that wait in a <template data-lazy> (a folded level
    // of the dashboard, views/dashboard.templ) in the page: those inside a
    // <details> when it opens, and every one in root when a search needs
    // them. tables.js hears "lazy-rows" and sets the new rows' columns.
    function lazyRows(root) {
        const waiting = root.querySelectorAll('template[data-lazy]');
        if (waiting.length === 0) { return; }
        waiting.forEach((t) => t.replaceWith(t.content));
        document.dispatchEvent(new CustomEvent('lazy-rows'));
    }
    document.addEventListener('toggle', (e) => {
        if (e.target.tagName === 'DETAILS' && e.target.open) { lazyRows(e.target); }
    }, true);

    // reveal goes to a place in a list marked data-reveal (the timetable's
    // days) that may be folded away: the address's #id after a change, or a
    // link to a day or area. Its rows come into the page, the days around it
    // open, and it scrolls into view.
    function reveal(id) {
        const list = document.querySelector('[data-reveal]');
        if (!list || !id) { return false; }
        const waiting = [...list.querySelectorAll('template[data-lazy]')].find((t) => t.content.getElementById(id));
        if (waiting) {
            const details = waiting.closest('details');
            if (details) { details.open = true; }
            lazyRows(details || list);
        }
        const target = document.getElementById(id);
        if (!target || !list.contains(target)) { return false; }
        for (let d = target.closest('details'); d; d = d.parentElement.closest('details')) {
            // Its rows now, not when the toggle event comes, so the page is
            // as long as it will be before it scrolls.
            if (d.classList.contains('comp-tt-day')) { d.open = true; lazyRows(d); }
        }
        target.scrollIntoView();
        return true;
    }
    document.addEventListener('click', (e) => {
        const a = e.target.closest?.('a[href^="#"]');
        if (a && reveal(decodeURIComponent(a.getAttribute('href').slice(1)))) {
            e.preventDefault();
            try { history.replaceState(history.state, '', a.getAttribute('href')); } catch (err) { /* the address keeps its old place */ }
        }
    });

    // dayPick is the timetable's button for each day (an open day is one
    // shown). On a phone they're tabs: one day at a time. On a wider screen
    // each shows or hides its day, those shown side by side, at least one;
    // the choice is kept in this browser, unless the address goes to a place
    // (after a change), which opens its own day.
    function dayPick() {
        const pick = document.querySelector('.comp-tt-daypick');
        if (!pick) { return; }
        const wide = window.matchMedia('(min-width: 769px)');
        const days = [...document.querySelectorAll('.comp-tt-dayrow > .comp-tt-day')];
        const dayOf = (id) => document.getElementById(id)?.closest('details');
        const key = 'timetableDays:' + location.pathname;
        const row = document.querySelector('.comp-tt-dayrow');
        // tail leaves room after the last day shown when the days don't all
        // fit, so it can scroll to the left edge rather than stop part-way.
        // Measured where the last day ends, not by taking the room away first,
        // which would pull back a row scrolled to the end.
        // The row is padded at each side (the fade's room, in styles.css):
        // places are measured from inside that.
        const pads = () => {
            const cs = getComputedStyle(row);
            return [parseFloat(cs.paddingLeft) || 0, parseFloat(cs.paddingRight) || 0];
        };
        const tail = () => {
            const shown = days.filter((d) => d.open);
            const last = shown[shown.length - 1];
            let room = 0;
            if (wide.matches && last) {
                const [left, right] = pads();
                const end = last.getBoundingClientRect().right - row.getBoundingClientRect().left - row.clientLeft + row.scrollLeft;
                if (end > row.clientWidth - right + 1) { room = Math.max(0, row.clientWidth - left - right - last.offsetWidth); }
            }
            row.style.setProperty('--tail', room + 'px');
        };
        // ‹ and › move the row along an area at a time, to the next area's
        // edge; they show only when the days shown don't all fit, and each
        // is greyed out at its end.
        const arrows = pick.querySelector('.comp-tt-scroll');
        const edgesOf = () => [...row.querySelectorAll('.comp-tt-area')].filter((a) => a.offsetParent)
            .map((a) => Math.round(a.getBoundingClientRect().left - row.getBoundingClientRect().left - row.clientLeft + row.scrollLeft - pads()[0]));
        const arrowsNow = () => {
            const max = row.scrollWidth - row.clientWidth;
            arrows.hidden = !wide.matches || max <= 1;
            arrows.querySelector('[data-scroll="-1"]').disabled = row.scrollLeft <= 1;
            arrows.querySelector('[data-scroll="1"]').disabled = row.scrollLeft >= max - 1;
        };
        arrows.addEventListener('click', (e) => {
            const b = e.target.closest('[data-scroll]');
            if (!b) { return; }
            const at = row.scrollLeft;
            const edges = edgesOf();
            // An edge a few pixels off isn't a move (each day's areas start
            // just inside it), and one that close to the start is the start.
            let to = b.dataset.scroll === '1' ? edges.find((x) => x > at + 8) : edges.reverse().find((x) => x < at - 8);
            to = to ?? (b.dataset.scroll === '1' ? row.scrollWidth : 0);
            const smooth = !window.matchMedia('(prefers-reduced-motion: reduce)').matches;
            row.scrollTo({ left: to <= 8 ? 0 : to, behavior: smooth ? 'smooth' : 'auto' });
        });
        // While the row is being scrolled its edges' fade steps aside
        // (is-scrolling, in styles.css), coming back once it stops.
        let still;
        row.addEventListener('scroll', () => {
            row.classList.add('is-scrolling');
            clearTimeout(still);
            still = setTimeout(() => row.classList.remove('is-scrolling'), 200);
            arrowsNow();
        }, { passive: true });
        const sync = () => {
            pick.querySelectorAll('[data-day]').forEach((b) => {
                b.setAttribute('aria-pressed', dayOf(b.dataset.day)?.open ? 'true' : 'false');
            });
            tail();
            arrowsNow();
        };
        window.addEventListener('resize', () => { tail(); arrowsNow(); });
        const save = () => {
            const shown = days.filter((d) => d.open).map((d) => d.querySelector('summary').id);
            try { localStorage.setItem(key, JSON.stringify(shown)); } catch (e) { /* this visit only */ }
        };
        if (wide.matches && !location.hash) {
            let kept = null;
            try { kept = JSON.parse(localStorage.getItem(key) || 'null'); } catch (e) { /* none kept */ }
            if (Array.isArray(kept) && days.some((d) => kept.includes(d.querySelector('summary').id))) {
                days.forEach((d) => {
                    d.open = kept.includes(d.querySelector('summary').id);
                    if (d.open) { lazyRows(d); }
                });
            }
        }
        pick.addEventListener('click', (e) => {
            const b = e.target.closest('[data-day]');
            const d = b && dayOf(b.dataset.day);
            if (!d) { return; }
            if (!wide.matches) {
                days.forEach((x) => { x.open = x === d; });
                lazyRows(d);
                sync();
                return;
            }
            if (d.open && days.filter((x) => x.open).length === 1) { return; }
            d.open = !d.open;
            if (d.open) { lazyRows(d); }
            sync();
            save();
        });
        days.forEach((d) => {
            d.addEventListener('toggle', sync);
            // A day's heading is a heading: the buttons show and hide days.
            d.querySelector('summary').addEventListener('click', (e) => e.preventDefault());
        });
        sync();
    }

    // tickBar is the Entries page's bar once entries are ticked: how many, and
    // Remove or Hold, which open the form below with that chosen.
    function tickBar() {
        const bar = document.getElementById('tick-bar');
        const form = document.getElementById('remove-form');
        if (!bar || !form) { return; }
        const boxes = () => [...document.querySelectorAll('input[name="entry"][form="remove-form"]')];
        const update = () => {
            const n = boxes().filter((b) => b.checked).length;
            bar.hidden = n === 0;
            bar.querySelector('[data-tick-count]').textContent = n === 1 ? '1 ticked' : `${n} ticked`;
        };
        document.addEventListener('change', (e) => { if (e.target.closest?.('table')) { update(); } });
        bar.addEventListener('click', (e) => {
            const go = e.target.closest('[data-tick-go]');
            if (go) {
                const choice = form.querySelector(`input[name="action"][value="${go.dataset.tickGo}"]`);
                if (choice) { choice.checked = true; }
                const opens = form.closest('details');
                if (opens) { opens.open = true; }
                form.scrollIntoView({ behavior: 'smooth', block: 'center' });
                form.querySelector('input[name="note"]')?.focus({ preventScroll: true });
            }
            if (e.target.closest('[data-tick-clear]')) {
                document.querySelectorAll('table input[type="checkbox"]').forEach((b) => { if (b.name === 'entry' || /^Tick all/.test(b.getAttribute('aria-label') || '')) { b.checked = false; } });
                update();
            }
        });
        update();
    }

    // expandAll is the entries page's one button opening every level, or,
    // once they're all open, closing them: its words say which it does.
    function expandAll() {
        const button = document.querySelector('[data-expand-all]');
        if (!button) { return; }
        const levels = () => [...document.querySelectorAll('details.comp-dash-level')];
        const sync = () => {
            const open = levels().every((d) => d.open);
            button.textContent = open ? 'Collapse all' : 'Expand all';
            button.setAttribute('aria-expanded', open ? 'true' : 'false');
        };
        button.addEventListener('click', () => {
            const open = !levels().every((d) => d.open);
            levels().forEach((d) => { d.open = open; });
            sync();
        });
        document.addEventListener('toggle', (e) => { if (e.target.matches?.('details.comp-dash-level')) { sync(); } }, true);
        sync();
    }

    // dayPage keeps the On the day page where it is when a button on it is
    // tapped (Here, Scratched, Started, Notify...). The form is sent in the
    // background, then the notice, the scratch warnings and the areas are
    // swapped for fresh ones, with the lists that were open still open and the
    // page not moving. Which lists are open is also kept for this tab, so a
    // reload keeps them. If anything goes wrong the form is posted the usual
    // way, as it is without JavaScript, and the server sends the browser back
    // to the flight's box.
    function dayPage() {
        if (!document.getElementById('day-areas')?.hasAttribute('data-day-page')) {
            return;
        }
        const shownArea = new URLSearchParams(location.search).get('area') || '';
        const key = 'trampolineOpenDay:' + location.pathname + '?day=' + (new URLSearchParams(location.search).get('day') || '') + '&area=' + shownArea;
        // The lists opened by hand, and those "Find a name" opened because
        // they have someone it found (listTools marks them), which close
        // again when the search is cleared and aren't remembered.
        const openKeys = (root) => new Set(Array.from(root.querySelectorAll('details[data-key][open]:not([data-list-opened])'), (d) => d.dataset.key));
        const searchKeys = (root) => new Set(Array.from(root.querySelectorAll('details[data-key][open][data-list-opened]'), (d) => d.dataset.key));
        const reopen = (root, keys) => root.querySelectorAll('details[data-key]').forEach((d) => {
            if ('listOpened' in d.dataset) {
                // Opened by the search, and by hand before: it stays open after it.
                if (keys.has(d.dataset.key)) { delete d.dataset.listOpened; }
                return;
            }
            d.open = keys.has(d.dataset.key);
        });
        // research runs the page's search again, over a fresh copy of the areas.
        const research = () => document.querySelectorAll('[data-list-tools="day-areas"] [data-list-search]').forEach((s) => s.dispatchEvent(new Event('input')));
        const save = () => {
            try { sessionStorage.setItem(key, JSON.stringify(Array.from(openKeys(document)))); } catch (e) { /* not remembered */ }
        };

        try {
            const kept = JSON.parse(sessionStorage.getItem(key) || '[]');
            if (Array.isArray(kept)) { reopen(document, new Set(kept)); }
        } catch (e) { /* none remembered */ }
        // toggle doesn't bubble, so listen on the way down.
        document.addEventListener('toggle', (event) => {
            if (event.target.matches?.('details[data-key]')) { save(); }
        }, true);

        // swap puts a fresh copy of the page's changing parts in place of the
        // current ones. If the areas on the page changed, all of them go.
        const swap = (fresh) => {
            for (const id of ['day-notice', 'day-warnings']) {
                const now = document.getElementById(id);
                const next = fresh.getElementById(id);
                if (now && next) { now.replaceWith(document.importNode(next, true)); }
            }
            const now = document.getElementById('day-areas');
            const next = fresh.getElementById('day-areas');
            const ids = (root) => Array.from(root.querySelectorAll('[id^="area-"]'), (a) => a.id);
            if (ids(now).join() !== ids(next).join()) {
                now.replaceWith(document.importNode(next, true));
                return;
            }
            for (const id of ids(next)) {
                document.getElementById(id).replaceWith(document.importNode(fresh.getElementById(id), true));
            }
        };

        // plainSubmit posts the form the usual way, with the button that was
        // tapped (form.submit() leaves it out).
        const plainSubmit = (form, submitter) => {
            if (!form.isConnected) {
                location.reload();
                return;
            }
            if (submitter) {
                submitter.disabled = false;
                if (submitter.name) {
                    form.append(Object.assign(document.createElement('input'), { type: 'hidden', name: submitter.name, value: submitter.value }));
                }
            }
            form.submit();
        };

        // show swaps in a fresh copy of the page, keeping the box with the id
        // anchor where it is on the screen; shut is the data-key of a list
        // to leave closed.
        const show = (fresh, anchor, shut) => {
            try {
                // Keep the flight where it is on the screen, whatever changes above it.
                if (!document.getElementById(anchor)) { anchor = 'day-areas'; }
                const before = document.getElementById(anchor).getBoundingClientRect().top;
                const keys = openKeys(document);
                keys.delete(shut);
                const searched = searchKeys(document);
                reopen(fresh, keys);
                fresh.querySelectorAll('details[data-key]').forEach((d) => {
                    if (searched.has(d.dataset.key) && d.dataset.key !== shut) {
                        d.open = true;
                        d.dataset.listOpened = '';
                    }
                });
                swap(fresh);
                // Hide again whoever the search doesn't find.
                research();
                const after = document.getElementById(anchor)?.getBoundingClientRect().top;
                if (after !== undefined && after !== before) { window.scrollBy(0, after - before); }
                save();
                // A notice left in the address would come back on a reload.
                const url = new URL(location.href);
                if (url.searchParams.has('notice')) {
                    url.searchParams.delete('notice');
                    history.replaceState(null, '', url);
                }
            } catch (e) {
                location.reload();
            }
        };

        // dayOf reads a page as the day page; null if it's something else.
        const dayOf = (text) => {
            const doc = new DOMParser().parseFromString(text, 'text/html');
            return doc.getElementById('day-areas')?.hasAttribute('data-day-page') ? doc : null;
        };

        // send posts the form, and swaps in the page it ends up at.
        const send = async (form, submitter, body, shut) => {
            let fresh;
            try {
                const response = await fetch(form.action, { method: 'POST', body, credentials: 'same-origin' });
                if (!response.ok) { throw new Error('status ' + response.status); }
                fresh = dayOf(await response.text());
                if (!fresh) { throw new Error('not the day page'); }
            } catch (e) {
                plainSubmit(form, submitter);
                return;
            }
            show(fresh, form.matches('.comp-mark') ? form.id : form.closest(submitter?.value === 'finish' ? '.comp-day-area, .comp-day-card' : '.comp-flight, .comp-day-card')?.id || 'day-areas', shut);
        };

        // hold runs change keeping the element with the id anchor where it is
        // on the screen, whatever appears or goes above it (the count of taps
        // waiting, a notice), so what was tapped stays under the finger.
        const hold = (anchor, change) => {
            const before = document.getElementById(anchor)?.getBoundingClientRect().top;
            change();
            const after = document.getElementById(anchor)?.getBoundingClientRect().top;
            if (before !== undefined && after !== undefined && after !== before) { window.scrollBy(0, after - before); }
        };

        // One at a time, so a slow answer can't undo a newer one.
        let queue = Promise.resolve();

        // Taps (the forms marked data-tap) are kept on the phone first and
        // sent from there (taps.js), so one made without signal isn't lost.
        // Without storage on the phone they're sent as other forms are.
        let storage = null;
        try { storage = window.localStorage; } catch (e) { /* none: sent at once */ }
        const taps = typeof DayTaps === 'undefined' || !storage ? null
            : DayTaps.queue(storage, (url, body) => fetch(url, { method: 'POST', body, credentials: 'same-origin' }), () => Date.now());
        // The flight of the last tap, kept where it is on the screen.
        let tapAnchor = 'day-areas';
        // shownDay is the day the page shows, as its forms post it.
        const shownDay = () => document.querySelector('#day-areas input[name="day"], #day-warnings input[name="day"]')?.value;
        const say = (notices) => {
            const box = document.getElementById('day-notice');
            if (!box || notices.length === 0) { return; }
            // As views.notice: green, with × to put it away.
            box.replaceChildren(...[...new Set(notices)].map((n) => {
                const note = Object.assign(document.createElement('div'), { className: 'notification is-success is-light comp-notice', role: 'status' });
                const close = Object.assign(document.createElement('button'), { className: 'delete', type: 'button', onclick: () => note.remove() });
                close.setAttribute('aria-label', 'Dismiss');
                note.append(close, n);
                return note;
            }));
        };
        const sendTaps = () => {
            if (!taps) { return; }
            queue = queue.then(async () => {
                const flush = () => taps.flush();
                const { answers } = navigator.locks ? await navigator.locks.request('trampolineTaps', flush) : await flush();
                if (answers.length > 0) {
                    // Each answer's notice: done already, refused and why, or
                    // the page the server sent instead of the day's.
                    const notices = [];
                    let fresh = null;
                    for (const a of answers) {
                        const doc = a.gaveUp ? null : dayOf(a.text);
                        if (a.gaveUp) {
                            // The server kept failing on it for minutes.
                            notices.push(DayTaps.givenUp(a.tap));
                        } else if (doc) {
                            const n = doc.getElementById('day-notice')?.textContent.trim();
                            if (n) { notices.push(n); }
                            const u = new URL(a.url || location.href, location.href);
                            fresh = u.pathname === location.pathname && u.searchParams.get('day') === shownDay() && (u.searchParams.get('area') || '') === shownArea ? doc : null;
                        } else {
                            const page = new DOMParser().parseFromString(a.text, 'text/html');
                            const why = [page.querySelector('h1')?.textContent.trim(), page.querySelector('h1 + p')?.textContent.trim()].filter(Boolean).join(': ');
                            notices.push(`${a.tap.label} wasn't recorded. ${why}`);
                        }
                    }
                    if (!fresh) {
                        // Sent from another day's page: this one, as it is now.
                        try {
                            const response = await fetch(location.href, { credentials: 'same-origin' });
                            fresh = response.ok ? dayOf(await response.text()) : null;
                        } catch (e) { /* no signal again: the page stays as it is */ }
                    }
                    if (fresh) { show(fresh, tapAnchor); }
                    hold(tapAnchor, () => say(notices));
                }
                const left = taps.load();
                hold(tapAnchor, () => {
                    DayTaps.markWaiting(left, answers.filter((a) => a.gaveUp).map((a) => a.tap));
                    DayTaps.count(left.length);
                });
            });
        };

        // A quick second tap on a flight's buttons is the first one again: the
        // button it lands on is what the first brought there (Warm-up over in
        // Started's place, the next flight in Finished's), and Next gymnast
        // would pass someone. The check-in buttons never move, so there every
        // tap counts.
        const oneTap = 600; // ms
        let lastTap = { area: '', at: -Infinity };
        const again = (form, at) => {
            if (!form.matches('[data-tap^="flight:"], [data-tap^="up:"]')) { return false; }
            const area = form.closest('.comp-day-area, .comp-day-card')?.id;
            if (area === lastTap.area && at - lastTap.at < oneTap) { return true; }
            lastTap = { area, at };
            return false;
        };

        document.addEventListener('submit', (event) => {
            const form = event.target;
            if (event.defaultPrevented || !form.closest('#day-areas, #day-warnings')) {
                return;
            }
            event.preventDefault();
            if (again(form, event.timeStamp)) { return; }
            const submitter = event.submitter;
            const tap = taps && DayTaps.tapOf(form, submitter, taps.load());
            if (tap && taps.add(tap)) {
                // Finished moves the flight down to those finished: keep the
                // area where it is instead, so the next flight is in its place.
                // A check-in keeps its own row in place (its form has an id).
                const at = submitter?.value === 'finish' ? '.comp-day-area, .comp-day-card' : '.comp-flight, .comp-day-card';
                tapAnchor = form.matches('.comp-mark') ? form.id : form.closest(at)?.id || (form.closest('#day-warnings') ? 'day-warnings' : 'day-areas');
                // Shown as done at once; the count only once it's waiting.
                hold(tapAnchor, () => {
                    DayTaps.markWaiting(taps.load());
                    if (!navigator.onLine) { DayTaps.count(taps.load().length); }
                });
                sendTaps();
                return;
            }
            // Sent as a plain form (not multipart), as the server expects, with
            // the button that was tapped.
            const body = new URLSearchParams(new FormData(form, submitter));
            if (submitter) { submitter.disabled = true; }
            // A Notify list, or the times put right, close once sent.
            const shut = form.closest('details.comp-notify, details.comp-correct')?.dataset.key;
            queue = queue.then(() => send(form, submitter, body, shut));
        });

        if (taps) {
            // Those kept from before: shown, and sent now, when the signal
            // comes back, and every half minute while any are left.
            DayTaps.markWaiting(taps.load());
            DayTaps.count(taps.load().length);
            sendTaps();
            window.addEventListener('online', sendTaps);
            setInterval(() => { if (taps.load().length > 0) { sendTaps(); } }, 30000);
        }
    }

    // offlineBanner shows the "you're offline" banner while the phone has no
    // connection, saying when this page was loaded (the page-time meta, set
    // by the server when it rendered the page, so a copy the service worker
    // kept says when it was last opened).
    function offlineBanner() {
        const banner = document.querySelector('.comp-offline');
        if (!banner) { return; }
        const when = document.querySelector('meta[name="page-time"]')?.content || 'at an unknown time';
        for (const el of banner.querySelectorAll('[data-offline-when]')) { el.textContent = when; }
        // A copy the service worker served because the network was too slow
        // is marked, so the banner shows though the phone counts as online.
        const fromCopy = banner.hasAttribute('data-from-copy');
        // A timeout (not a real failure) says the page is slow instead.
        const slow = banner.hasAttribute('data-from-slow');
        const down = banner.querySelector('[data-offline-down]');
        const slowNote = banner.querySelector('[data-offline-slow]');
        if (down) { down.hidden = slow; }
        if (slowNote) { slowNote.hidden = !slow; }
        // A page that isn't a copy has just come from the server, whatever the
        // phone says: Safari can go on counting itself offline after a change
        // of network. So it shows only when the connection drops later.
        const show = () => { banner.hidden = navigator.onLine && !fromCopy; };
        window.addEventListener('offline', show);
        window.addEventListener('online', show);
        banner.hidden = !fromCopy;
    }

    // keepOffline registers the service worker (sw.js), which keeps the pages
    // opened on this phone so they still open without a connection.
    function keepOffline() {
        if ('serviceWorker' in navigator) {
            navigator.serviceWorker.register('/sw.js').catch(() => { /* no offline copies */ });
        }
    }

    // fold makes text searchable as the server's NameMatches does: only its
    // letters, lower case, without accents, so "o briain" finds "Ó Briain",
    // "oneill" finds "O'Neill" and "marykate" finds "Mary Kate".
    function fold(text) {
        const plain = { 'ø': 'o', 'ł': 'l', 'đ': 'd', 'ı': 'i' }; // letters without a separate accent
        return text.normalize('NFD').replace(/\p{M}/gu, '').replace(/\P{L}/gu, '').toLowerCase().replace(/[øłđı]/g, (c) => plain[c]);
    }

    // searchWords are a search's words, each folded, as NameMatches reads them.
    function searchWords(text) {
        return text.split(/\s+/).map(fold).filter(Boolean);
    }

    // listTools searches and filters each list of people (views/lists.templ):
    // a row shows when its name has every word searched for and it matches
    // every filter chosen. Each choice says how many it would leave, given
    // the search and the other filters, greyed out when that's nobody (unless
    // chosen, so it can be seen and taken off), and each filter chosen is a
    // chip under the search that takes it off. The search and filters are
    // kept for the tab, so a page that reloads after a change comes back the
    // same. A list the server filters (data-form, the dashboard) sends its
    // filters to the server instead, and every row's values for the counts
    // (listAll); its search narrows the rows here as it's typed, and the
    // page's address and links marked data-list-carry follow it.
    function listTools() {
        for (const tools of document.querySelectorAll('[data-list-tools]')) {
            if (!document.getElementById(tools.dataset.listTools)) { continue; }
            const form = tools.hasAttribute('data-form');
            // The list and its rows are read afresh each time, as the On the
            // day page swaps in new copies of them (dayPage).
            const readRow = (el) => {
                let values = {};
                try { values = JSON.parse(el.dataset.values || '{}'); } catch (e) { /* no values: matches no filter */ }
                return { el, name: fold(el.dataset.name || ''), values, counted: !('listUncounted' in el.dataset) };
            };
            const readRows = (list) => [...list.querySelectorAll('[data-list-row]')].map(readRow);
            const search = tools.querySelector('[data-list-search]');
            const filters = [...tools.querySelectorAll('[data-list-filter]')];
            const shownCount = tools.querySelector('[data-list-count]');
            const clear = tools.querySelector('[data-list-clear]');
            const none = tools.querySelector('[data-list-none]');
            const noun = tools.dataset.noun, one = tools.dataset.one || noun;
            const chips = tools.querySelector('[data-list-chips]');
            const stateKey = 'trampolineList:' + location.pathname + ':' + tools.dataset.listTools;
            // Each choice's label, before its count is put on it.
            for (const o of tools.querySelectorAll('[data-list-filter] option')) { o.dataset.label = o.textContent; }

            // has says whether a row has a filter's value: for an "at least"
            // filter, a value with the same prefix and as high a number.
            const has = (row, filter, value) => {
                const have = row.values[filter.dataset.listFilter] || [];
                if (!filter.hasAttribute('data-at-least')) { return have.includes(value); }
                const at = value.lastIndexOf(':');
                const prefix = value.slice(0, at + 1);
                const need = Number(value.slice(at + 1));
                return have.some((v) => v.startsWith(prefix) && Number(v.slice(prefix.length)) >= need);
            };
            // matches says whether a row has a filter's chosen value. The
            // server has already filtered a form's rows.
            const matches = (row, filter) => form || has(row, filter, filter.value);

            // every is each row of the list, to count the choices by: a form
            // sends them all (listAll); otherwise the rows in the page and
            // those still folded away (lazyRows), read without putting them in.
            let sent = null;
            const every = (list) => {
                if (!form) {
                    const waiting = [...list.querySelectorAll('template[data-lazy]')].flatMap((t) => [...t.content.querySelectorAll('[data-list-row]')]);
                    return [...readRows(list), ...waiting.map(readRow)].filter((row) => row.counted);
                }
                if (sent) { return sent; }
                sent = [];
                const all = document.getElementById(tools.dataset.listTools + '-all');
                try {
                    const { keys, values, rows } = JSON.parse(all ? all.textContent : '{}');
                    sent = (rows || []).map(([name, ...at]) => {
                        const row = { name: fold(name), values: {} };
                        keys.forEach((k, i) => {
                            row.values[k] = (Array.isArray(at[i]) ? at[i] : at[i] < 0 ? [] : [at[i]]).map((n) => values[i][n]);
                        });
                        return row;
                    });
                } catch (e) { /* no counts */ }
                return sent;
            };

            // count puts on each choice how many rows it would leave, given
            // the search and the other filters chosen, and greys out those
            // that would leave nobody, but the one chosen.
            const count = (rows, words) => {
                if (rows.length === 0) { return; }
                const found = rows.filter((row) => words.every((w) => row.name.includes(w)));
                for (const f of filters) {
                    const others = filters.filter((g) => g !== f && g.value !== '');
                    const left = found.filter((row) => others.every((g) => has(row, g, g.value)));
                    for (const o of f.options) {
                        const n = o.value === '' ? left.length : left.filter((row) => has(row, f, o.value)).length;
                        o.textContent = `${o.dataset.label} (${n})`;
                        o.disabled = n === 0 && o.value !== '' && o.value !== f.value;
                    }
                }
            };

            // chip is a chosen filter's chip: "Club: UCD", or for a plain
            // filter the choice alone ("Not checked").
            const chipText = (f) => {
                const label = f.selectedOptions[0]?.dataset.label || f.value;
                return f.hasAttribute('data-plain') ? label : `${f.getAttribute('aria-label')}: ${label}`;
            };
            const drawChips = (chosen) => {
                chips.replaceChildren(...chosen.map((f) => {
                    const chip = Object.assign(document.createElement('button'), { type: 'button', className: 'tag is-link is-light comp-list-chip' });
                    chip.setAttribute('aria-label', 'Take off ' + chipText(f));
                    chip.append(chipText(f), Object.assign(document.createElement('span'), { className: 'delete is-small' }));
                    chip.lastChild.setAttribute('aria-hidden', 'true');
                    chip.addEventListener('click', () => {
                        f.value = '';
                        apply();
                        search.focus();
                    });
                    return chip;
                }));
            };

            // carry puts the search in a URL's q, for the server.
            const carry = (href) => {
                const u = new URL(href, location.href);
                if (search.value.trim() === '') { u.searchParams.delete('q'); } else { u.searchParams.set('q', search.value.trim()); }
                return u.pathname + u.search + u.hash;
            };

            const apply = () => {
                const list = document.getElementById(tools.dataset.listTools);
                if (!list) { return; }
                const words = searchWords(search.value);
                // A search looks through every row, folded ones too.
                if (words.length > 0) { lazyRows(list); }
                const rows = readRows(list);
                // A row listed but not counted (data-list-uncounted: a withdrawn
                // entry) shows and filters, but isn't in "N of M".
                let total = form ? Number(tools.dataset.total) : rows.filter((row) => row.counted).length;
                const chosen = filters.filter((f) => f.value !== '');
                let shown = 0;
                for (const row of rows) {
                    const show = words.every((w) => row.name.includes(w)) && chosen.every((f) => matches(row, f));
                    row.el.hidden = !show;
                    if (show && row.counted) { shown++; }
                }
                if (filters.length > 0) { count(every(list), words); }
                // A heading among the rows says how the whole list is laid
                // out, so it goes while the list is searched or filtered.
                for (const head of list.querySelectorAll('[data-list-unfiltered]')) {
                    head.hidden = words.length > 0 || chosen.length > 0;
                }
                if (!form) { drawChips(chosen); }
                const filtered = words.length > 0 || chosen.length > 0;
                // Rows still folded away (lazyRows) count, unfiltered.
                if (!filtered && list.querySelector('template[data-lazy]')) { shown = total = Number(tools.dataset.total) || shown; }
                // A group of rows (a club's box, a level) hides while filtering
                // finds none of its rows. While searching, a closed group with a
                // match opens, and closes again when the search is cleared.
                for (const group of list.querySelectorAll('[data-list-group]')) {
                    const any = !!group.querySelector('[data-list-row]:not([hidden])');
                    // A level's "12 of 96" follows the search too.
                    const counted = group.querySelector(':scope > summary [data-group-count]');
                    if (counted) {
                        counted.dataset.shown ??= counted.textContent;
                        const n = group.querySelectorAll('[data-list-row]:not([hidden]):not([data-list-uncounted])').length;
                        const of = counted.dataset.groupCount;
                        counted.textContent = words.length === 0 ? counted.dataset.shown : String(n) === of ? of : `${n} of ${of}`;
                    }
                    group.hidden = filtered && !any;
                    if (group.tagName !== 'DETAILS') { continue; }
                    if (words.length > 0 && any && !group.open) {
                        group.dataset.listOpened = '';
                        group.open = true;
                    } else if ((words.length === 0 || !any) && 'listOpened' in group.dataset) {
                        delete group.dataset.listOpened;
                        group.open = false;
                    }
                }
                const of = `${total} ${total === 1 ? one : noun}`;
                shownCount.textContent = shown !== total ? `${shown} of ${of}` : of;
                const on = tools.querySelector('[data-list-filters-on]');
                if (on) {
                    on.textContent = String(chosen.length);
                    on.hidden = chosen.length === 0;
                }
                clear.hidden = !filtered;
                none.hidden = shown > 0;
                list.hidden = shown === 0;
                if (form) {
                    try { history.replaceState(history.state, '', carry(location.href)); } catch (e) { /* the address keeps the old search */ }
                    for (const el of document.querySelectorAll('[data-list-carry]')) {
                        const attr = el.tagName === 'FORM' ? 'action' : 'href';
                        el.setAttribute(attr, carry(el.getAttribute(attr)));
                    }
                    return;
                }
                try {
                    sessionStorage.setItem(stateKey, JSON.stringify({ q: search.value, f: filters.map((f) => f.value) }));
                } catch (e) { /* not kept: the page starts unfiltered next time */ }
            };

            if (!form) {
                try {
                    const saved = JSON.parse(sessionStorage.getItem(stateKey) || 'null');
                    if (saved) {
                        search.value = saved.q || '';
                        filters.forEach((f, i) => {
                            // A choice the page no longer offers is dropped.
                            if ([...f.options].some((o) => o.value === saved.f?.[i])) { f.value = saved.f[i]; }
                        });
                    }
                } catch (e) { /* nothing kept */ }
                // A link can choose a filter by its key in the address
                // (?coach=…: a coach's members), over what was kept.
                const asked = new URLSearchParams(location.search);
                for (const f of filters) {
                    const v = asked.get(f.dataset.listFilter);
                    if (v !== null && [...f.options].some((o) => o.value === v)) { f.value = v; }
                }
            }
            search.addEventListener('input', apply);
            // Enter sends a form's search to the server, but must not send a
            // form the list sits in (the desk's).
            search.addEventListener('keydown', (e) => { if (e.key === 'Enter' && !form) { e.preventDefault(); } });
            for (const f of filters) { f.addEventListener('change', form ? () => tools.submit() : apply); }
            // An entry opened from a list the server filters (marked
            // data-list-carry-links) carries the search too, as it's opened,
            // so its page comes back to the list as it was.
            const links = document.getElementById(tools.dataset.listTools);
            if (form && links && links.hasAttribute('data-list-carry-links')) {
                const carryLink = (e) => {
                    const a = e.target.closest?.('a[href*="/entries/"]');
                    if (a && links.contains(a)) { a.setAttribute('href', carry(a.getAttribute('href'))); }
                };
                for (const type of ['click', 'auxclick', 'contextmenu']) { links.addEventListener(type, carryLink, true); }
            }
            // A form sends only the filters chosen, keeping the address short.
            tools.addEventListener('formdata', (e) => {
                for (const [k, v] of [...e.formData]) { if (v === '') { e.formData.delete(k); } }
            });
            if (!form) {
                clear.addEventListener('click', () => {
                    search.value = '';
                    for (const f of filters) { f.value = ''; }
                    apply();
                    search.focus();
                });
            }
            tools.hidden = false;
            apply();
        }
    }

    // keepRoutines lists the routines saved in this browser on a member's
    // Routines tab, or a coach's page for a gymnast, each to tick (ticked to
    // start with, unless data-keep-unticked), and posts the ticked ones to keep
    // on the member's page (ADR 0011). Without routines here, or without the
    // script, it stays hidden.
    function keepRoutines() {
        const form = document.querySelector('[data-keep-routines]');
        if (!form || typeof RoutineStore === 'undefined') { return; }
        const routines = RoutineStore.load().routines.filter((r) => r.skills.length > 0);
        if (routines.length === 0) { return; }
        const list = form.querySelector('.comp-keep-list');
        for (const r of routines) {
            const label = Object.assign(document.createElement('label'), { className: 'checkbox is-block mb-1' });
            const box = Object.assign(document.createElement('input'), { type: 'checkbox', value: r.id, checked: !form.hasAttribute('data-keep-unticked') });
            label.append(box, ` ${r.name} (${r.skills.length} ${r.skills.length === 1 ? 'skill' : 'skills'})`);
            list.append(label);
        }
        form.addEventListener('submit', (event) => {
            const ticked = [...list.querySelectorAll('input:checked')].map((box) => routines.find((r) => r.id === box.value));
            if (ticked.length === 0) { event.preventDefault(); return; }
            form.querySelector('input[name="routines"]').value = JSON.stringify(ticked.map(RoutineStore.keepable));
        });
        form.hidden = false;
    }

    // openToAnchor opens the folded lists (details) that hold the element
    // the address's #anchor names, and scrolls it into view: a skill marked
    // in a folded list comes back to it, open, and a routine a coach marked
    // a skill on (#routine-…) is open again for the next.
    function openToAnchor() {
        if (location.hash.startsWith('#entry-')) { backToEntry(location.hash.slice('#entry-'.length)); return; }
        if (!location.hash.startsWith('#mark-') && !location.hash.startsWith('#routine-')) { return; }
        const target = document.getElementById(location.hash.slice(1));
        if (!target) { return; }
        for (let d = target.closest('details'); d; d = d.parentElement.closest('details')) { d.open = true; }
        target.scrollIntoView({ block: 'center' });
    }

    // backToEntry is the Entries page come back to from an entry (#entry-<id>):
    // its row, found by its link, in its level opened, picked out for a
    // moment. A row the filters no longer show leaves the page at the top.
    function backToEntry(id) {
        const list = document.getElementById('entries');
        if (!list) { return; }
        const its = (a) => new URL(a.getAttribute('href'), location.href).pathname.endsWith('/entries/' + id);
        // Its row may wait in a folded level's template (lazyRows): it comes
        // into the page first.
        const waiting = [...list.querySelectorAll('template[data-lazy]')].find((t) => [...t.content.querySelectorAll('td.comp-stack-title > a')].some(its));
        if (waiting) {
            const level = waiting.closest('details');
            if (level) { level.open = true; }
            lazyRows(level || list);
        }
        const link = [...list.querySelectorAll('td.comp-stack-title > a')].find(its);
        if (!link) { return; }
        const row = link.closest('tr');
        for (let d = row.closest('details'); d; d = d.parentElement.closest('details')) { d.open = true; }
        row.scrollIntoView({ block: 'center' });
        row.classList.add('comp-picked');
    }

    // sharedLevel reads a shared club level from its link's fragment
    // ("#share=j" and base64url JSON, as the server writes it) and posts it to
    // be shown; on the page that shows it, it offers the coach pages saved in
    // this browser to add it to, members' who coach too included (ADR 0011
    // Decision 6, ADR 0010).
    function sharedLevel() {
        const form = document.querySelector('[data-shared-level]');
        if (form) {
            const hash = location.hash;
            const wait = document.querySelector('[data-shared-level-wait]');
            if (!hash.startsWith('#share=j')) {
                if (wait) { wait.textContent = "This link doesn't carry a level. Ask for it again."; }
                return;
            }
            try {
                const binary = atob(hash.slice('#share=j'.length).replace(/-/g, '+').replace(/_/g, '/'));
                form.querySelector('input[name="level"]').value = new TextDecoder().decode(Uint8Array.from(binary, (c) => c.charCodeAt(0)));
                form.submit();
            } catch (e) {
                if (wait) { wait.textContent = "This link's level couldn't be read. Ask for it again."; }
            }
        }
        const saved = document.querySelector('[data-saved-coaches]');
        if (saved) {
            const coaches = [...loadLinks(linkKeys.coaches), ...loadLinks(linkKeys.members).filter((l) => l.coach)];
            const input = document.getElementById('coach-link');
            if (coaches.length === 0 || !input) { return; }
            const select = saved.querySelector('select');
            for (const c of coaches) { select.append(new Option(c.name, c.url)); }
            select.append(new Option('Another club (paste its link)', ''));
            const pick = () => {
                input.value = select.value;
                input.closest('.field').hidden = select.value !== '';
            };
            select.addEventListener('change', pick);
            pick();
            saved.hidden = false;
        }
    }

    // The marshals' link needs no name of its own: choosing it fills one in
    // (data-name), unless something has been typed, and choosing another kind
    // takes it out again.
    document.addEventListener('change', (event) => {
        if (!event.target.matches('input[type="radio"][name="kind"]')) return;
        const name = event.target.form.querySelector('[data-link-name]');
        if (!name || (name.value !== '' && name.value !== name.dataset.filled)) return;
        name.value = name.dataset.filled = event.target.dataset.name || '';
    });

    document.addEventListener('DOMContentLoaded', () => {
        keepOffline();
        listTools();
        offlineBanner();
        openLevels();
        expandAll();
        tickBar();
        dayPick();
        dayPage();
        copyButtons();
        saveLinks();
        joinedHere();
        newCompetition();
        ownLevels(document.getElementById('own-levels-change'), document.getElementById('levels-change'), location.pathname);
        tickAll();
        pairOpens();
        hub();
        clubLink();
        partnerLink();
        enterAs();
        partnerClubs();
        openToAnchor();
        reveal(decodeURIComponent(location.hash.slice(1)));
        forgetDeadLink();
        videoChoices();
        entryForms();
        keepRoutines();
        sharedLevel();
    });
})();
