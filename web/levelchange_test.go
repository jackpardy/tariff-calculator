package web

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
)

// ownLevel is one of the browser's own levels as the forms post it: Club
// novice-style, one set option (set-x) whose rules are given.
func ownLevel(name, id, from, rules string) string {
	out := `{"level":{"format":1,"name":"` + name + `","first":{"options":["set-x"]}},"sets":{"set-x":{"format":1,"name":"Novice voluntary","rules":[` + rules + `]}},"id":"` + id + `"`
	if from != "" {
		out += `,"from":"` + from + `"`
	}
	return out + "}"
}

// threeBacks is a rule the test voluntary doesn't meet.
const threeBacks = `{"type":"count","label":"Three back somersaults","match":{"rotation":{"min":4,"max":4},"direction":"backward"},"min":3}`

// A competition's trampoline levels change from Settings: built-ins and own
// levels added and taken away, an own level replaced by a later copy, which
// its entries are then checked against, and a change that would leave no
// level refused.
func TestChangeTrampolineLevels(t *testing.T) {
	h := competitionServer(t)
	form := newCompetition()
	form.Add("custom", ownLevel("Club novice", "level-a", "", ""))
	admin := created(t, h, form)
	settings := do(t, h, http.MethodGet, admin+"/settings", nil).Body.String()
	for _, want := range []string{"Trampoline levels", "3 levels: 2 built-in, 1 your own", `data-held-level="Club novice"`, `data-held-id="level-a"`, `name="keep" value="Club novice" checked> Club novice`, `id="own-levels-change"`} {
		if !strings.Contains(settings, want) {
			t.Errorf("Settings should show %q", want)
		}
	}
	enter := pathIn(t, settings, "/competitions/enter/")
	redirected(t, h, enter, url.Values{"gymnast": {"Fay"}, "level": {"Club novice"}, "ex1Option": {"set-x"}, "ex1Skills": {voluntary}, "ex2Option": {"set-x"}, "ex2Skills": {voluntary}})

	// The latest copy asks for more than Fay's routine has.
	loc := redirected(t, h, admin+"/levels", url.Values{"level": {"builtin-level:bucs-l3", "builtin-level:fig-ag3"}, "custom": {ownLevel("Club novice", "level-a", "Club novice", threeBacks)}})
	if got := noticeOf(t, loc); !strings.HasPrefix(got, "Trampoline levels changed.") || !strings.Contains(got, "1 entry is at a level with a new copy: 1 now shows problems (0 before). Coaches' sign-offs and your checks are kept.") {
		t.Errorf("replacing a copy says what it did to the entries: %q", got)
	}
	if !strings.HasSuffix(withoutQuery(loc), "/settings") || !strings.HasSuffix(loc, "#events") {
		t.Errorf("back at Events and levels: %s", loc)
	}
	if page := do(t, h, http.MethodGet, admin, nil).Body.String(); !strings.Contains(page, "Three back somersaults") {
		t.Error("the entry is checked against the new copy")
	}

	// A built-in added, BUCS L3 taken away, and Club novice with its entry.
	loc = redirected(t, h, admin+"/levels", url.Values{"level": {"builtin-level:fig-ag3", "builtin-level:bucs-l1"}})
	if got := noticeOf(t, loc); got != "Trampoline levels changed. 1 entry is in a level no longer offered (Club novice): each shows a problem on Entries until moved or removed." {
		t.Errorf("taking a level with entries away: %q", got)
	}
	if page := do(t, h, http.MethodGet, admin, nil).Body.String(); !strings.Contains(page, "the competition doesn&#39;t offer the level") && !strings.Contains(page, "doesn&#39;t offer") {
		t.Error("the entry shows it isn't offered")
	}
	settings = do(t, h, http.MethodGet, admin+"/settings", nil).Body.String()
	if !strings.Contains(settings, "2 levels, all built-in") || strings.Contains(settings, `data-held-level`) {
		t.Error("the summary follows")
	}

	// The form sent as it is: nothing to change.
	if got := noticeOf(t, redirected(t, h, admin+"/levels", url.Values{"level": {"builtin-level:fig-ag3", "builtin-level:bucs-l1"}})); got != "Nothing changed." {
		t.Errorf("the same levels again: %q", got)
	}
	// Nothing left: refused, nothing changed.
	rec := do(t, h, http.MethodPost, admin+"/levels", url.Values{})
	if got := noticeOf(t, rec.Header().Get("Location")); !strings.HasPrefix(got, "Trampoline levels weren't changed: ") || !strings.Contains(got, "at least one level") {
		t.Errorf("no level at all is refused: %q", got)
	}
	// Two own levels of one name: refused.
	rec = do(t, h, http.MethodPost, admin+"/levels", url.Values{"custom": {ownLevel("Club", "a", "", ""), ownLevel("Club", "b", "", "")}})
	if got := noticeOf(t, rec.Header().Get("Location")); !strings.Contains(got, "two levels are called") && !strings.Contains(got, "Two levels are called") {
		t.Errorf("two levels of one name are refused: %q", got)
	}
	if settings := do(t, h, http.MethodGet, admin+"/settings", nil).Body.String(); !strings.Contains(settings, "2 levels, all built-in") {
		t.Error("a refused change changes nothing")
	}
}

// Replacing an own level with a copy of another name renames it: its place
// in the order, the men and women split, the timetable's separate flights
// and judges' offers follow it.
func TestRenameTrampolineLevel(t *testing.T) {
	h := competitionServer(t)
	form := newCompetition()
	form.Add("custom", ownLevel("Club novice", "level-a", "", ""))
	admin := created(t, h, form)
	redirected(t, h, admin+"/split", url.Values{"split": {"some"}, "splitLevel": {"Club novice", "BUCS L3"}})
	redirected(t, h, admin+"/officials/add", url.Values{"name": {"Ann"}, "judge-trampoline": {"1"}, "execution-trampoline": {"Club novice"}, "difficulty-trampoline": {"no"}, "chair-trampoline": {"no"}})
	timetable := do(t, h, http.MethodGet, admin+"/timetable", nil)
	if timetable.Code != http.StatusOK {
		t.Fatalf("timetable: %d", timetable.Code)
	}
	redirected(t, h, admin+"/timetable/setup/timings", timingsWith(url.Values{"separate": {"some"}, "separateLevel": {"Club novice"}}))

	loc := redirected(t, h, admin+"/levels", url.Values{"level": {"builtin-level:bucs-l3", "builtin-level:fig-ag3"}, "keep": {"Club novice"},
		"custom": {ownLevel("Club starter", "level-a", "Club novice", ""), ownLevel("Zed", "level-z", "", "")}})
	if !strings.Contains(loc, "carry=1") {
		t.Errorf("Ann's offer names the old name: asked to carry it: %s", loc)
	}
	settings := do(t, h, http.MethodGet, withoutFragment(loc), nil).Body.String()
	for _, want := range []string{"You renamed Club novice to Club starter", "Carry them over to Club starter"} {
		if !strings.Contains(settings, want) {
			t.Errorf("Settings should say %q", want)
		}
	}
	if i, j := strings.Index(settings, `data-held-level="Club starter"`), strings.Index(settings, `data-held-level="Zed"`); i < 0 || j < i {
		t.Error("the renamed level keeps its place, the new one after it")
	}
	if !strings.Contains(settings, `name="splitLevel" value="Club starter" checked`) {
		t.Error("the split follows the rename")
	}
	if page := do(t, h, http.MethodGet, admin+"/timetable/setup", nil).Body.String(); !strings.Contains(page, `name="separateLevel" value="Club starter" checked`) {
		t.Error("the timetable's separate flights follow the rename")
	}

	// Taken away, it's split no more.
	redirected(t, h, admin+"/levels", url.Values{"level": {"builtin-level:bucs-l3", "builtin-level:fig-ag3"}})
	settings = do(t, h, http.MethodGet, admin+"/settings", nil).Body.String()
	if strings.Contains(settings, `value="Club starter"`) || !strings.Contains(settings, `name="splitLevel" value="BUCS L3" checked`) {
		t.Error("a level taken away leaves the split; the others stay")
	}
}

// On Settings, the browser's own levels fill the trampoline levels form: a
// later copy of a level the competition holds is offered beside it, found by
// its id though renamed, a copy the same as the competition's isn't, and the
// others are offered to add; ticking the latest copy and changing posts it.
func TestChangeTrampolineLevelsInABrowser(t *testing.T) {
	ctx := browser(t)
	s := newTestServer(t)
	form := newCompetition()
	form.Add("custom", ownLevel("Club novice", "level-a", "", ""))
	form.Add("custom", ownLevel("Club open", "level-b", "", ""))
	admin := created(t, s.h, form)
	srv := browserServer(t, s.h)
	defer srv.Close()

	level := func(id, name, option string) string {
		return `{"id":"` + id + `","level":{"format":1,"name":"` + name + `","first":{"options":["` + option + `"]}}}`
	}
	saved := `[` + level("level-a", "Club starter", "set-x") + `,` + level("level-b", "Club open", "set-x") + `,` + level("level-c", "Club extra", "builtin:bucs-l3-option-1") + `]`
	sets := `[{"id":"set-x","set":{"format":1,"name":"Novice voluntary","rules":[` + threeBacks + `]}}]`
	var got struct {
		Beside, Added string
		Open          bool
	}
	step(t, ctx, "fill the form",
		chromedp.Navigate(srv.URL+admin+"/settings"),
		chromedp.Evaluate(`localStorage.setItem('trampolineLevels', `+"`"+saved+"`"+`); localStorage.setItem('trampolineRequirementSets', `+"`"+sets+"`"+`)`, nil),
		chromedp.Reload(),
		chromedp.WaitReady(`#own-levels-change`),
		chromedp.Evaluate(`({
			Beside: [...document.querySelectorAll('[data-held-level]')].map((h) => h.dataset.heldLevel + ': ' + h.querySelector('[data-latest-copy]').textContent.trim()).join('; '),
			Added: [...document.querySelectorAll('#own-levels-change label')].map((l) => l.textContent.trim()).join(', '),
			Open: document.getElementById('own-levels-change').open,
		})`, &got),
	)
	// Club open's rules here differ too (three backs), so it's offered; Club
	// novice is found by its id, renamed.
	if got.Beside != "Club novice: Use my latest copy (now called Club starter); Club open: Use my latest copy" || got.Added != "Club extra" || got.Open {
		t.Fatalf("the form as filled: %+v", got)
	}
	// What the form posts with the latest copy ticked, posted as the
	// browser would.
	var posted string
	step(t, ctx, "use the latest copy",
		chromedp.Evaluate(`document.querySelector('[data-held-level="Club novice"] [data-latest-copy] input').click();
			document.querySelector('#own-levels-change input').click();
			new URLSearchParams(new FormData(document.querySelector('form[action$="/levels"]'))).toString()`, &posted),
	)
	values, err := url.ParseQuery(posted)
	if err != nil {
		t.Fatal(err)
	}
	notice := noticeOf(t, redirected(t, s.h, admin+"/levels", values))
	if page := do(t, s.h, http.MethodGet, admin+"/settings", nil).Body.String(); !strings.Contains(page, `data-held-level="Club starter"`) || strings.Contains(page, `data-held-level="Club novice"`) {
		t.Errorf("the latest copy replaced the competition's (%s)", notice)
	}
	// Opened again, the copies held are the browser's: nothing to offer for
	// Club starter (its own requirements) or Club extra (built-in ones only).
	step(t, ctx, "open again",
		chromedp.Reload(),
		chromedp.WaitReady(`#own-levels-change`),
		chromedp.Evaluate(`({
			Beside: [...document.querySelectorAll('[data-held-level]')].map((h) => h.dataset.heldLevel + ': ' + h.querySelector('[data-latest-copy]').textContent.trim()).join('; '),
			Added: [...document.querySelectorAll('#own-levels-change label')].map((l) => l.textContent.trim()).join(', '),
			Open: document.getElementById('own-levels-change').open,
		})`, &got),
	)
	if got.Beside != "Club starter: ; Club open: Use my latest copy; Club extra: " || got.Added != "" || !got.Open {
		t.Errorf("after using the latest copy: %+v", got)
	}
}

// A rename takes the level's entries and its limit with it: no entry is left
// in a level no longer offered, and the entry's own page shows the new name.
func TestRenameMovesEntries(t *testing.T) {
	h := competitionServer(t)
	form := newCompetition()
	form.Add("custom", ownLevel("Club novice", "level-a", "", ""))
	admin := created(t, h, form)
	redirected(t, h, admin+"/limits", url.Values{"limit-2": {"5"}}) // BUCS L3, FIG AG3, Club novice
	enter := pathIn(t, do(t, h, http.MethodGet, admin+"/settings", nil).Body.String(), "/competitions/enter/")
	own := withoutQuery(redirected(t, h, enter, url.Values{"gymnast": {"Fay"}, "level": {"Club novice"}, "ex1Option": {"set-x"}, "ex1Skills": {voluntary}, "ex2Option": {"set-x"}, "ex2Skills": {voluntary}}))

	loc := redirected(t, h, admin+"/levels", url.Values{"level": {"builtin-level:bucs-l3", "builtin-level:fig-ag3"}, "custom": {ownLevel("Club starter", "level-a", "Club novice", "")}})
	if got := noticeOf(t, loc); got != "Trampoline levels changed. Club novice is now Club starter: its entry moved with it. 1 entry is at a level with a new copy: 0 now show problems (0 before). Coaches' sign-offs and your checks are kept." {
		t.Errorf("the notice: %q", got)
	}
	dash := do(t, h, http.MethodGet, admin, nil).Body.String()
	if strings.Contains(dash, "doesn&#39;t offer") || !strings.Contains(dash, "Club starter") {
		t.Error("Fay's entry is at Club starter, with no problem about its level")
	}
	if page := do(t, h, http.MethodGet, own, nil).Body.String(); !strings.Contains(page, "Club starter") || strings.Contains(page, "doesn&#39;t offer") {
		t.Error("her own page follows")
	}
	if settings := do(t, h, http.MethodGet, admin+"/settings", nil).Body.String(); !strings.Contains(settings, "Club starter 5") {
		t.Error("the limit follows")
	}
}

// A level made from Settings → Trampoline levels: the form is kept, the
// level made on the Requirements page, and back on Settings the form is open
// as it was left, the new level ticked and said, ready to change the levels.
func TestNewLevelFromSettingsInABrowser(t *testing.T) {
	ctx := browser(t)
	s := newTestServer(t)
	admin := created(t, s.h, newCompetition())
	srv := browserServer(t, s.h)
	defer srv.Close()

	const app = `Alpine.$data(document.querySelector('[x-data]'))`
	var hint string
	var ownOpen bool
	step(t, ctx, "unticking a level and asking for a new one",
		chromedp.Navigate(srv.URL+admin+"/settings"),
		chromedp.WaitReady(`#levels-change`, chromedp.ByQuery),
		chromedp.Evaluate(`document.querySelector('#own-levels-change [data-own-none]').textContent.trim()`, &hint),
		chromedp.Evaluate(`document.getElementById('own-levels-change').open`, &ownOpen),
		chromedp.Evaluate(`document.querySelector('#levels-change input[name=level][value="builtin-level:fig-ag3"]').checked = false`, nil),
		chromedp.Evaluate(`document.querySelector('#own-levels-change [data-own-new]').click()`, nil),
		chromedp.WaitVisible(`#level-name`, chromedp.ByID),
	)
	if !strings.Contains(hint, "Levels you make on the Requirements page appear here") || !ownOpen {
		t.Errorf("Your own levels shows, open, with no levels: %q %v", hint, ownOpen)
	}
	step(t, ctx, "making and saving the level",
		chromedp.Sleep(300*time.Millisecond),
		chromedp.Evaluate(app+`.openLevel({format: 1, name: 'Club open', first: {options: ['builtin:bucs-l7-second']}}, 'New level'); `+app+`.editing.forForm = true`, nil),
		chromedp.Sleep(500*time.Millisecond),
		chromedp.Evaluate(app+`.saveEditing()`, nil),
		chromedp.WaitVisible(`#levels-change`, chromedp.ByID),
		chromedp.Sleep(300*time.Millisecond),
	)
	var back struct {
		Path      string
		RowOpen   bool
		FigTicked bool
		Bucs      bool
		Ticked    string
		Notice    string
	}
	step(t, ctx, "back on Settings",
		chromedp.Evaluate(`({
			Path: location.pathname,
			RowOpen: document.getElementById('levels-change').closest('details.comp-opens').open,
			FigTicked: document.querySelector('#levels-change input[name=level][value="builtin-level:fig-ag3"]').checked,
			Bucs: document.querySelector('#levels-change input[name=level][value="builtin-level:bucs-l3"]').checked,
			Ticked: [...document.querySelectorAll('#own-levels-change input[name=custom]:checked')].map((i) => i.closest('label').textContent.trim()).join(', '),
			Notice: document.querySelector('.notification.is-success')?.textContent.trim() ?? '',
		})`, &back),
	)
	if back.Path != admin+"/settings" || !back.RowOpen || back.FigTicked || !back.Bucs || back.Ticked != "Club open" || back.Notice != "Added Club open." {
		t.Fatalf("back on Settings: %+v", back)
	}

	// The form as it came back, posted as the browser would.
	var posted string
	step(t, ctx, "the form",
		chromedp.Evaluate(`new URLSearchParams(new FormData(document.getElementById('levels-change'))).toString()`, &posted),
	)
	values, err := url.ParseQuery(posted)
	if err != nil {
		t.Fatal(err)
	}
	redirected(t, s.h, admin+"/levels", values)
	if page := do(t, s.h, http.MethodGet, admin+"/settings", nil).Body.String(); !strings.Contains(page, "2 levels: 1 built-in, 1 your own") || !strings.Contains(page, `data-held-level="Club open"`) {
		t.Error("the competition now has BUCS L3 and Club open")
	}
}
