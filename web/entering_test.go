package web

import (
	"encoding/json"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/kb"
)

// ownVoluntary is a level of the competition's own, its requirements two
// elements or more.
const ownVoluntary = `{"level":{"format":1,"name":"Club novice","first":{"options":["set-x"]}},"sets":{"set-x":{"format":1,"name":"Novice voluntary","rules":[{"type":"elements","min":2}]}}}`

// Someone who hasn't entered sees one card with a button for each discipline,
// and My competition only once there's something of theirs on it.
func TestEnterCard(t *testing.T) {
	s := newTestServer(t, atTime(inDublin(2030, time.March, 1, 12, 0)))
	form := eventsCompetition()
	form.Set("deadlineTime", "18:00")
	admin := created(t, s.h, form)
	ucd := aClub(t, s.h, admin, "UCD", false, "Ann", "Bob", "Cat")
	page := memberCompetitionPage(t, s.h, ucd.members["Ann"])
	for _, want := range []string{"You haven't entered yet", "Choose your level and routines. You can change it until 9 March, 18:00.", ">Enter DMT</summary>"} {
		if !strings.Contains(page, want) {
			t.Errorf("yet to enter, the page says %q", want)
		}
	}
	if strings.Contains(page, "My competition →") || strings.Contains(page, ">Not entered</span>") {
		t.Error("nothing of theirs yet, and no row repeats that they haven't entered")
	}
	if strings.Index(page, "You haven't entered yet") > strings.Index(page, "Tell me about changes") && strings.Contains(page, "Tell me about changes") {
		t.Error("the card comes first")
	}

	// Entered in one: that first, then the others as rows.
	save := formAction(t, page, ucd.members["Ann"]+"/competitions/")
	redirected(t, s.h, save, url.Values{"discipline": {"tumbling"}, "level": {"Novice"}})
	page = memberCompetitionPage(t, s.h, ucd.members["Ann"])
	names := regexp.MustCompile(`comp-event-name">([^<]+)`).FindAllStringSubmatch(page, -1)
	if strings.Contains(page, "You haven't entered yet") || !strings.Contains(page, "My competition →") || len(names) != 4 || names[0][1] != "Tumbling" || names[1][1] != "Trampoline" {
		t.Errorf("their entry first, then the others: %v", names)
	}

	// Offering to help: My competition is useful to them.
	bob := ucd.members["Bob"]
	redirected(t, s.h, formAction(t, memberCompetitionPage(t, s.h, bob), bob+"/competitions/")+"/offer", url.Values{"marshal": {"1"}})
	if page := memberCompetitionPage(t, s.h, bob); !strings.Contains(page, "My competition →") || !strings.Contains(page, "You haven't entered yet") {
		t.Error("someone offering to help has My competition, and can still enter")
	}

	// Closed: no button.
	s.clock.set(inDublin(2030, time.March, 10, 12, 0))
	if page := memberCompetitionPage(t, s.h, ucd.members["Cat"]); strings.Contains(page, "Enter trampoline") || strings.Contains(page, "You haven't entered yet") || !strings.Contains(page, ">Not entered</span>") || !strings.Contains(page, "Entries closed") {
		t.Error("closed, there's no button and the page says so")
	}
}

// Every choice of a set routine lists its skills, named as the builder names
// them; a voluntary lists nothing.
func TestSetSkillsOnTheForm(t *testing.T) {
	h := competitionServer(t)
	admin := created(t, h, eventsCompetition())
	enter := pathIn(t, do(t, h, http.MethodGet, admin+"/settings", nil).Body.String(), "/competitions/enter/")
	page := do(t, h, http.MethodGet, enter, nil).Body.String()
	lists := regexp.MustCompile(`(?s)<ol class="comp-set-skills">(.*?)</ol>`).FindAllStringSubmatch(page, -1)
	if len(lists) != 2 || strings.Count(lists[0][1], "<li>") != 10 {
		t.Fatalf("BUCS L3 has two sets of ten: %v", lists)
	}
	if !regexp.MustCompile(`<li>[A-Z][A-Za-z ]+ <span class="comp-nowrap">\(4 [0-9-] (o|/|&lt;)\)</span></li>`).MatchString(lists[0][1]) || strings.Contains(lists[0][1], "S/S") {
		t.Errorf("skills by their usual names and notation: %s", lists[0][1])
	}
	if !strings.Contains(page, `class="comp-set-note is-size-7" data-always`) {
		t.Error("with only sets to choose from, the note is always there, so nothing moves")
	}
}

// A routine chosen on the form is checked against the level, by the server.
func TestEntryRoutineCheck(t *testing.T) {
	h := competitionServer(t)
	check := func(form url.Values) string {
		return do(t, h, http.MethodPost, "/entry-routine", form).Body.String()
	}
	two := `{"format":1,"name":"Two","rules":[{"type":"elements","min":2}]}`
	if got := check(url.Values{"routineData": {voluntary}, "requirementSet": {two}, "level": {"Club novice"}}); !strings.Contains(got, "Meets Club novice") || !strings.Contains(got, `data-routine-total="2 skills · `) {
		t.Errorf("met: %s", got)
	}
	three := strings.ReplaceAll(two, `"min":2`, `"min":3`)
	if got := check(url.Values{"routineData": {voluntary}, "requirementSet": {three}, "level": {"Club novice"}}); !strings.Contains(got, "1 requirement not met") {
		t.Errorf("not met: %s", got)
	}
	// A repeat isn't in the requirements, but the entry's card has it as a problem.
	if got := check(url.Values{"routineData": {tuckBacks(2)}, "requirementSet": {two}, "level": {"Club novice"}}); !strings.Contains(got, "1 problem") || strings.Contains(got, "Meets") {
		t.Errorf("a repeat: %s", got)
	}
	if rec := do(t, h, http.MethodPost, "/entry-routine", url.Values{"routineData": {"{"}}); rec.Code != http.StatusBadRequest {
		t.Errorf("a routine that can't be read: %d", rec.Code)
	}
}

// builderTrip is what a test needs to know of an entry form in a browser.
const (
	twoRoutines = `{"current":"r1","routines":[{"id":"r1","name":"Routine 1","skills":[],"requirements":"builtin:fig-ag3-second"},{"id":"r2","name":"Comp vol","skills":SKILLS}]}`
	// chosenRoutine is the text of the routine chosen for the exercise shown.
	chosenRoutine = `[...document.querySelectorAll('.comp-entry-level:not([hidden]) select[data-routine-for]')].find((s) => s.offsetParent)?.selectedOptions[0].text`
	draftsKept    = `Object.keys(JSON.parse(localStorage.getItem('trampolineEntryTrips') || '{}')).length`
	builderNote   = `(document.getElementById('builder-back')?.innerText || '').replace(/\s+/g, ' ').trim()`
)

// saveRoutines puts routines in the browser, in place of those there.
func saveRoutines() chromedp.Action {
	return chromedp.Evaluate("localStorage.setItem('trampolineRoutines', `"+strings.Replace(twoRoutines, "SKILLS", voluntary, 1)+"`)", nil)
}

// opened loads a page and waits until its scripts have run.
func opened(u string) chromedp.Tasks {
	return chromedp.Tasks{chromedp.Navigate(u), poll(`document.readyState === 'complete'`)}
}

// toBuilder follows the link under the exercise shown.
func toBuilder() chromedp.Tasks {
	return chromedp.Tasks{
		chromedp.Evaluate(`[...document.querySelectorAll('a[data-builder]')].find((a) => a.offsetParent).click()`, nil),
		poll(`location.pathname === '/' && !!document.querySelector('#routine-view .routine-skills') && !document.getElementById('builder-back').hasAttribute('x-cloak')`),
	}
}

// useIt is Use this routine, back to the form.
func useIt() chromedp.Tasks {
	return chromedp.Tasks{
		chromedp.Evaluate(`[...document.querySelectorAll('#builder-back button')].find((b) => b.textContent.startsWith('Use ')).click()`, nil),
		poll(`location.pathname !== '/' && document.readyState === 'complete' && !location.hash`),
	}
}

// Going to the Routine Builder and back leaves the form as it was, with the
// routine built there chosen; the builder says which entry it's for and
// checks against its level, leaving the routine's own requirements alone. A
// draft is used once, and never by the page opened any other way.
func TestBuilderRoundTripInABrowser(t *testing.T) {
	ctx := browser(t)
	h := competitionServer(t)
	admin := created(t, h, eventsCompetition())
	member := aClub(t, h, admin, "UCD", false, "Ann").members["Ann"]
	path := formAction(t, memberCompetitionPage(t, h, member), member+"/competitions/")
	srv := browserServer(t, h)
	defer srv.Close()

	const asLeft = `(() => { const f = document.querySelector('.comp-enter details[open] form'); return !!f && f.elements.level.value === 'BUCS L3' && f.querySelector('input[value="builtin:bucs-l3-option-2"]').checked; })()`
	step(t, ctx, "filling in the form",
		opened(srv.URL+path), saveRoutines(), chromedp.Reload(), poll(`document.readyState === 'complete'`),
		chromedp.Click(`.comp-enter summary`, chromedp.ByQuery),
		chromedp.SetValue(`select[name=level]`, "BUCS L3", chromedp.ByQuery),
		chromedp.Evaluate(`document.querySelector('select[name=level]').dispatchEvent(new Event('change', { bubbles: true })); document.querySelector('input[value="builtin:bucs-l3-option-2"]').click()`, nil),
		poll(asLeft))

	var note, against, url, own string
	step(t, ctx, "the builder says what it's for", toBuilder(),
		chromedp.Evaluate(builderNote, &note),
		chromedp.Text(`.requirement-picker .chooser-chosen`, &against, chromedp.ByQuery),
		chromedp.Location(&url))
	if !strings.HasPrefix(note, "For your Student Open entry BUCS L3, second exercise. Checked against that level as you go. Use this routine →") {
		t.Errorf("the note: %s", note)
	}
	if !strings.Contains(against, "BUCS L3") {
		t.Errorf("checked against %q", against)
	}
	step(t, ctx, "an empty routine stays", chromedp.Click(`#builder-back button`, chromedp.ByQuery),
		poll(`document.querySelector('.tool-toast').innerText.includes('Routine 1 is empty') && location.pathname === '/'`))
	step(t, ctx, "using the other routine",
		chromedp.Evaluate(`(() => { const s = document.querySelector('select[aria-label=Routine]'); s.value = 'r2'; s.dispatchEvent(new Event('change', { bubbles: true })); })()`, nil),
		poll(`document.querySelectorAll('#routine-view .routine-skill-container').length === 2`),
		useIt(), poll(asLeft), poll(chosenRoutine+`.startsWith('Comp vol · 2 skills · ')`),
		poll(`document.querySelector('.comp-entry-level:not([hidden]) [data-routine-check]:not([hidden]) .chip').textContent.includes('not met')`),
		chromedp.Evaluate(`JSON.parse(localStorage.getItem('trampolineRoutines')).routines.map((r) => r.requirements || '').join()`, &own))
	if own != "builtin:fig-ag3-second," {
		t.Errorf("the routines' own requirements are as they were: %s", own)
	}

	// Opened again any other way, the form is the server's.
	var drafts int
	step(t, ctx, "opening the page afresh", chromedp.Navigate("about:blank"), opened(srv.URL+path),
		poll(`!document.querySelector('.comp-enter details[open]') && document.querySelector('.comp-enter select[name=level]').value === ''`))

	// The browser's Back, from the builder, without using one; then sent.
	step(t, ctx, "the browser's Back",
		chromedp.Evaluate(`document.querySelector('.comp-enter summary').click(); (() => { const s = document.querySelector('select[name=level]'); s.value = 'BUCS L3'; s.dispatchEvent(new Event('change', { bubbles: true })); document.querySelector('input[value="builtin:bucs-l3-option-2"]').click(); })()`, nil),
		toBuilder(), chromedp.Evaluate(`history.back()`, nil),
		poll(`location.pathname !== '/' && document.readyState === 'complete'`), poll(asLeft))
	// Away again by Forward to the builder: the same trip, still usable.
	step(t, ctx, "Forward, and using it", chromedp.Evaluate(`history.forward()`, nil),
		poll(`location.pathname === '/' && document.querySelectorAll('#routine-view .routine-skill-container').length === 2`),
		useIt(), poll(asLeft), poll(chosenRoutine+`.startsWith('Comp vol')`))
	step(t, ctx, "sending the form", chromedp.Evaluate(`document.querySelector('.comp-enter details[open] form button[type=submit]').click()`, nil),
		poll(`document.body.innerText.includes('Entry saved')`), chromedp.Evaluate(draftsKept, &drafts))
	if drafts > 1 { // the page left open afresh above keeps its own until it's a day old
		t.Errorf("%d drafts kept after sending", drafts)
	}

	// Change it opens the routine entered, and coming back keeps the change.
	step(t, ctx, "changing the entry", opened(srv.URL+path+"?discipline="),
		chromedp.Evaluate(`document.querySelector('.comp-event-row[open] .comp-opens > summary').click()`, nil),
		poll(chosenRoutine+`.startsWith('Keep the routine entered')`), toBuilder(),
		poll(`document.querySelector('select[aria-label=Routine]').selectedOptions[0].text.startsWith('Comp vol')`),
		useIt(), poll(`document.querySelector('.comp-event-row[open] .comp-opens[open] form') && `+chosenRoutine+`.startsWith('Comp vol')`))

	// A draft is no use after a day.
	step(t, ctx, "an old draft", toBuilder(),
		chromedp.Evaluate(`(() => { const all = JSON.parse(localStorage.getItem('trampolineEntryTrips')); for (const t of Object.values(all)) { t.at -= 25 * 60 * 60 * 1000; } localStorage.setItem('trampolineEntryTrips', JSON.stringify(all)); })()`, nil),
		chromedp.Reload(), poll(`document.getElementById('builder-back')?.innerText.includes('go back to your entry')`), chromedp.Evaluate(draftsKept, &drafts))
	if drafts != 0 {
		t.Errorf("%d old drafts kept", drafts)
	}
}

// The same from every other form with the link: what's typed comes back, and
// the routine is chosen. One person's draft never shows on another's form.
func TestBuilderFromEveryFormInABrowser(t *testing.T) {
	ctx := browser(t)
	s := newTestServer(t, atTime(inDublin(2030, time.March, 1, 12, 0)))
	form := eventsCompetition()
	form.Set("video", "routine")
	form.Add("custom", ownVoluntary)
	admin := created(t, s.h, form)
	enter := pathIn(t, do(t, s.h, http.MethodGet, admin+"/settings", nil).Body.String(), "/competitions/enter/")
	ucd := aClub(t, s.h, admin, "UCD", false, "Ann", "Bob")
	club, ann := ucd.page, ucd.members["Ann"]
	path := formAction(t, memberCompetitionPage(t, s.h, ann), ann+"/competitions/")
	comp := path[strings.LastIndex(path, "/")+1:]
	id := regexp.MustCompile(`/members/([A-Za-z0-9_-]+)/`).FindStringSubmatch(do(t, s.h, http.MethodGet, club+"/members", nil).Body.String())
	edit := club + "/members/" + id[1] + "/competitions/" + comp
	entry := withoutQuery(redirected(t, s.h, enter, bucsEntry("Róisín")))
	link := pathIn(t, do(t, s.h, http.MethodGet, entry, nil).Body.String(), "/competitions/gymnast/")
	srv := browserServer(t, s.h)
	defer srv.Close()

	step(t, ctx, "routines saved here", opened(srv.URL+enter), saveRoutines())
	// fill types in every field shown and chooses the level; filled says how
	// they are, to compare. Both leave the routine out.
	fill := func(level string) string {
		return `(() => {
			for (const d of document.querySelectorAll('details')) { if (d.querySelector('.comp-entry-form')) { d.open = true; } }
			const f = [...document.querySelectorAll('.comp-entry-form')].find((f) => f.elements.discipline.value === D), s = f.elements.level;
			s.value = '` + level + `'; s.dispatchEvent(new Event('change', { bubbles: true }));
			for (const el of f.querySelectorAll('input:not([type=hidden]):not([type=radio]), textarea')) {
				if (el.offsetParent && el.name !== 'as') { el.value = el.type === 'url' ? 'https://youtu.be/x' : 'typed ' + el.name; el.dispatchEvent(new Event('change', { bubbles: true })); }
			}
			[...f.querySelectorAll('.comp-entry-level:not([hidden]) .comp-entry-exercise')].forEach((b) => { const r = b.querySelectorAll('input[type=radio]'); if (r.length) { r[r.length - 1].click(); } });
		})()`
	}
	filled := `(() => { const f = [...document.querySelectorAll('.comp-entry-form')].find((f) => f.elements.discipline.value === D); return !f || !f.querySelector('select[name=level]').offsetParent ? '' : [...f.elements].filter((el) => el.matches('input:not([type=hidden]), select[name], textarea') && !el.matches(':disabled')).map((el) => el.name + '=' + (el.type === 'radio' ? el.checked : el.value)).join('|'); })()`
	trip := func(name, page, discipline, level, note string) {
		t.Helper()
		set := func(js string) string {
			return strings.NewReplacer("=== D", "=== '"+discipline+"'").Replace(js)
		}
		var before, after, said string
		step(t, ctx, name+": to the builder", opened(srv.URL+page), chromedp.Evaluate(set(fill(level)), nil), chromedp.Evaluate(set(filled), &before),
			toBuilder(), chromedp.Evaluate(builderNote, &said))
		if !strings.Contains(said, note) {
			t.Errorf("%s: the note is %q, not %q", name, said, note)
		}
		step(t, ctx, name+": and back",
			chromedp.Evaluate(`(() => { const s = document.querySelector('select[aria-label=Routine]'); s.value = 'r2'; s.dispatchEvent(new Event('change', { bubbles: true })); })()`, nil),
			poll(`document.querySelector('select[aria-label=Routine]').selectedOptions[0].text.startsWith('Comp vol')`), poll(`document.querySelectorAll('#routine-view .routine-skill-container').length === 2`),
			useIt(), poll(chosenRoutine+`?.startsWith('Comp vol · 2 skills')`), chromedp.Evaluate(set(filled), &after))
		if before == "" || !strings.Contains(before, level) || before != after {
			t.Errorf("%s: the form was\n%s\nand is\n%s", name, before, after)
		}
	}
	trip("the entry link", enter, "", "BUCS L3", "For your Student Open entry BUCS L3, second exercise.")
	step(t, ctx, "someone else opens the entry link", opened(srv.URL+enter),
		poll(`document.querySelector('input[name=gymnast]').value === '' && document.querySelector('select[name=level]').value === ''`))
	trip("the entry link, a pair", enter+"?discipline=synchro", "synchro", "BUCS L3", "BUCS L3, synchro.")
	trip("their own entry", entry, "", "BUCS L3", "For your Student Open entry")
	trip("another discipline", link+"/competitions/"+comp+"/enter?discipline=synchro", "synchro", "BUCS L3", "For your Student Open entry")
	trip("a member's pair", path, "synchro", "BUCS L3", "BUCS L3, synchro.")
	trip("the comp sec's", edit, "", "BUCS L3", "For Ann's Student Open entry")
	trip("the competition's own level", path, "", "Club novice", "Club novice, first exercise. Checked against that level as you go.")
	step(t, ctx, "meeting the own level", poll(`document.querySelector('.comp-entry-level:not([hidden]) [data-routine-check] .chip')?.textContent === 'Meets Club novice'`))

	// A routine kept on their page opens in the builder as a copy, once; back
	// without it, it's still the one chosen.
	page := aRoutine("b1", "Page vol")
	page["skills"] = json.RawMessage(tuckBacks(3))
	redirected(t, s.h, ann+"/routines", keep(t, page))
	step(t, ctx, "a kept routine", opened(srv.URL+path), chromedp.Evaluate(strings.ReplaceAll(fill("BUCS L3"), "=== D", "=== ''"), nil),
		chromedp.Evaluate(`(() => { const s = [...document.querySelectorAll('.comp-entry-level:not([hidden]) select[data-routine-for]')].find((s) => s.offsetParent); s.value = 'kept:0'; s.dispatchEvent(new Event('change', { bubbles: true })); })()`, nil),
		toBuilder(), poll(`document.querySelector('select[aria-label=Routine]').selectedOptions[0].text === 'Page vol · 3 skills'`),
		chromedp.Reload(), poll(`document.querySelector('select[aria-label=Routine]')?.selectedOptions[0]?.text === 'Page vol · 3 skills' && JSON.parse(localStorage.getItem('trampolineRoutines')).routines.filter((r) => r.name === 'Page vol').length === 1`),
		chromedp.Evaluate(`[...document.querySelectorAll('#builder-back a')].find((a) => a.textContent === 'Go back without it').click()`, nil),
		poll(`location.pathname !== '/' && document.readyState === 'complete' && `+chosenRoutine+`?.startsWith('Page vol · 3 skills')`))

	// Sent back with problems, the form's still there on coming back, by the browser's Back too.
	step(t, ctx, "a form with problems", opened(srv.URL+enter), chromedp.Evaluate(strings.ReplaceAll(fill("BUCS L3"), "=== D", "=== ''"), nil),
		chromedp.Evaluate(`document.querySelector('.comp-entry-form').requestSubmit()`, nil), poll(`document.body.innerText.includes('Choose a routine for the second exercise') && document.readyState === 'complete'`),
		toBuilder(), chromedp.Evaluate(`history.back()`, nil),
		poll(`location.pathname !== '/' && document.querySelector('input[name=gymnast]')?.value === 'typed gymnast' && document.querySelector('select[name=level]').value === 'BUCS L3'`))
	trip("their own entry, with problems", entry, "", "BUCS L3", "For your Student Open entry")
	step(t, ctx, "their own entry sent back", chromedp.Evaluate(`(() => { const f = document.querySelector('.comp-entry-form'); f.elements.gymnast.value = 'Kept'; const s = [...f.querySelectorAll('select[data-routine-for]')].find((s) => s.offsetParent); const skills = s.closest('.comp-entry-exercise').querySelector('input[name=ex2Skills]'); skills.value = ''; f.submit(); })()`, nil),
		poll(`document.body.innerText.includes('Choose a routine for the second exercise') && document.readyState === 'complete'`),
		toBuilder(), chromedp.Evaluate(`history.back()`, nil),
		poll(`location.pathname !== '/' && document.querySelector('.comp-entry-form input[name=gymnast]')?.value === 'Kept'`))

	// Late requests: a member's own, and the comp sec's for one.
	redirected(t, s.h, admin+"/late/settings", url.Values{"late-new": {"1"}, "late-level": {"1"}, "late-routines": {"1"}})
	s.clock.set(inDublin(2030, time.March, 10, 12, 0))
	trip("a member's late entry", path+"/late?discipline=", "", "BUCS L3", "For your Student Open entry")
	trip("the comp sec's late entry", edit+"/late?discipline=", "", "BUCS L3", "For Ann's Student Open entry")
	trip("a late change", entry+"/late", "", "BUCS L3", "For your Student Open entry")
	trip("the entry link, late", enter, "", "BUCS L3", "For your Student Open entry")
}

// With two voluntaries, building the second doesn't change the routine
// chosen for the first.
func TestTwoVoluntariesInABrowser(t *testing.T) {
	ctx := browser(t)
	h := competitionServer(t)
	form := newCompetition()
	form.Add("custom", `{"level":{"format":1,"name":"Two vols","first":{"options":["set-x"]},"second":{"options":["set-x"]}},"sets":{"set-x":{"format":1,"name":"Any two","rules":[{"type":"elements","min":2}]}}}`)
	admin := created(t, h, form)
	enter := pathIn(t, do(t, h, http.MethodGet, admin+"/settings", nil).Body.String(), "/competitions/enter/")
	srv := browserServer(t, h)
	defer srv.Close()
	step(t, ctx, "the first chosen", opened(srv.URL+enter), saveRoutines(),
		chromedp.Evaluate(`(() => { const all = JSON.parse(localStorage.getItem('trampolineRoutines')); all.current = 'r2'; all.routines = all.routines.slice(1); localStorage.setItem('trampolineRoutines', JSON.stringify(all)); })()`, nil),
		chromedp.Reload(), poll(`document.readyState === 'complete'`),
		chromedp.SendKeys(`input[name=gymnast]`, "Ann"+kb.Tab, chromedp.ByQuery),
		chromedp.Evaluate(`(() => { const s = document.querySelector('select[name=level]'); s.value = 'Two vols'; s.dispatchEvent(new Event('change', { bubbles: true })); const r = document.querySelector('.comp-entry-level:not([hidden]) select[data-routine-for=ex1]'); r.value = 'r2'; r.dispatchEvent(new Event('change', { bubbles: true })); document.querySelector('.comp-entry-level:not([hidden]) [data-exercise=ex2] a[data-builder]').click(); })()`, nil),
		poll(`location.pathname === '/' && document.querySelector('select[aria-label=Routine]')?.selectedOptions[0]?.text === 'Routine 1 · empty'`))
}
