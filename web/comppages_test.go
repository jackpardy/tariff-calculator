package web

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"testing"

	"tariffCalculator/views"
)

// competitionServer is the app with storage in a fresh directory, on the
// real clock.
func competitionServer(t *testing.T) http.Handler {
	t.Helper()
	return newTestServer(t).h
}

func do(t *testing.T, h http.Handler, method, path string, form url.Values) *httptest.ResponseRecorder {
	t.Helper()
	var req *http.Request
	if form != nil {
		req = httptest.NewRequest(method, path, strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	} else {
		req = httptest.NewRequest(method, path, nil)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	// An entry's own link opens its person's page for the competition, at
	// its row: the tests read that page, as a browser would land on it.
	if method == http.MethodGet && rec.Code == http.StatusSeeOther && strings.HasPrefix(path, "/competitions/entry/") && !strings.Contains(strings.TrimPrefix(path, "/competitions/entry/"), "/") {
		if to := rec.Header().Get("Location"); strings.HasPrefix(to, "/competitions/gymnast/") {
			return do(t, h, method, to, nil)
		}
	}
	return rec
}

func newCompetition() url.Values {
	return url.Values{
		"name": {"Student Open"}, "date": {"2030-03-16"}, "deadlineDate": {"2030-03-09"}, "deadlineTime": {"23:59"},
		"individuals": {"1"}, "level": {"builtin-level:bucs-l3", "builtin-level:fig-ag3"}, "opens": {"now"},
	}
}

// created creates a competition and returns its admin link's path.
func created(t *testing.T, h http.Handler, form url.Values) string {
	t.Helper()
	rec := do(t, h, http.MethodPost, "/competitions", form)
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("creating: %d %s", rec.Code, rec.Body.String())
	}
	return strings.TrimSuffix(rec.Header().Get("Location"), "?new=created")
}

// pathIn finds the first link in a page with this prefix.
func pathIn(t *testing.T, html, prefix string) string {
	t.Helper()
	m := regexp.MustCompile(`http://example\.com(` + regexp.QuoteMeta(prefix) + `[A-Za-z0-9_-]+)`).FindStringSubmatch(html)
	if m == nil {
		t.Fatalf("no %s link in the page", prefix)
	}
	return m[1]
}

const voluntary = `[{"rotation":4,"twist_distribution":[0],"takeoff_position":"Feet","shape":"Tuck","backward":true},
	{"rotation":4,"twist_distribution":[1],"takeoff_position":"Feet","shape":"Tuck"}]`

func TestCompetitionPagesNeedStorage(t *testing.T) {
	rec := do(t, routes(), http.MethodGet, "/competitions/new", nil)
	if rec.Code != http.StatusServiceUnavailable || !strings.Contains(rec.Body.String(), "aren&#39;t available on this server yet") {
		t.Errorf("without DATA_DIR the pages say storage is off: %d", rec.Code)
	}
	if rec := do(t, routes(), http.MethodGet, "/", nil); rec.Code != http.StatusOK {
		t.Error("the calculator works without storage")
	}
}

func TestCreateCompetition(t *testing.T) {
	h := competitionServer(t)
	page := do(t, h, http.MethodGet, "/competitions/new", nil)
	if body := page.Body.String(); page.Code != http.StatusOK || !strings.Contains(body, `value="builtin-level:bucs-l3"`) || !strings.Contains(body, `content="noindex"`) {
		t.Errorf("the form lists built-in levels: %d", page.Code)
	}
	if page.Header().Get("Referrer-Policy") != "no-referrer" || page.Header().Get("Cache-Control") != "no-store" {
		t.Error("competition pages don't leak links through referrers or caches")
	}

	bad := newCompetition()
	bad.Set("name", "")
	bad.Set("deadlineDate", "2020-01-01")
	bad.Del("level")
	rec := do(t, h, http.MethodPost, "/competitions", bad)
	if body := rec.Body.String(); rec.Code != http.StatusUnprocessableEntity || !strings.Contains(body, "The competition needs a name.") ||
		!strings.Contains(body, "The closing time has already passed.") || !strings.Contains(body, "The competition needs at least one level.") {
		t.Errorf("problems are listed: %d %s", rec.Code, body)
	}
	// A competition in the past: its closing time has passed, and that's all.
	past := newCompetition()
	past.Set("date", "2025-03-20")
	past.Set("deadlineDate", "2025-03-01")
	if body := do(t, h, http.MethodPost, "/competitions", past).Body.String(); !strings.Contains(body, "The closing time has already passed.") || strings.Contains(body, "by the end of the competition date") {
		t.Errorf("only the closing time is wrong: %s", body)
	}

	custom := newCompetition()
	custom.Add("custom", `{"level":{"format":1,"name":"Club novice","first":{"options":["set-x"]}},"sets":{"set-x":{"format":1,"name":"Novice voluntary","rules":[]}}}`)
	admin := created(t, h, custom)
	if page := do(t, h, http.MethodGet, admin+"?new=created", nil).Body.String(); !strings.Contains(page, "Competition created.") || !strings.Contains(page, "http://example.com"+admin) {
		t.Error("just created, the dashboard says to save the admin link")
	}
	dash := do(t, h, http.MethodGet, admin, nil).Body.String()
	if strings.Contains(dash, "Competition created.") {
		t.Error("only just after creating")
	}
	for _, want := range []string{"Saturday 16 March 2030", "Entries close Saturday 9 March 2030, 23:59", "BUCS L3", "FIG AG3", "Club novice", "No entries yet"} {
		if !strings.Contains(dash, want) {
			t.Errorf("the dashboard should say %q", want)
		}
	}
	if rec := do(t, h, http.MethodGet, "/competitions/admin/wrong", nil); rec.Code != http.StatusNotFound {
		t.Errorf("a wrong admin link: %d", rec.Code)
	}

	// Replacing the admin link asks first, on Settings, then ends the old one.
	rec = do(t, h, http.MethodPost, admin+"/replace-link", url.Values{})
	if page := rec.Body.String(); rec.Code != http.StatusOK || !strings.Contains(page, "Replace the admin link?") ||
		!strings.Contains(page, "stops working at once, for everyone who has it, wherever it&#39;s saved") || !strings.Contains(page, `name="anyway" value="1"`) ||
		do(t, h, http.MethodGet, admin, nil).Code != http.StatusOK {
		t.Fatalf("replacing the admin link asks first: %d %s", rec.Code, page)
	}
	if history := do(t, h, http.MethodGet, admin+"/history", nil).Body.String(); strings.Contains(history, "admin link") {
		t.Error("asking isn't in the history")
	}
	rec = do(t, h, http.MethodPost, admin+"/replace-link", url.Values{"anyway": {"1"}})
	fresh := strings.TrimSuffix(rec.Header().Get("Location"), "/settings?new=replaced")
	if page := do(t, h, http.MethodGet, rec.Header().Get("Location"), nil).Body.String(); !strings.Contains(page, "Your new admin link.") {
		t.Error("the new link is shown")
	}
	if do(t, h, http.MethodGet, admin, nil).Code != http.StatusNotFound || do(t, h, http.MethodGet, fresh, nil).Code != http.StatusOK {
		t.Error("the replaced admin link stops working; the new one works")
	}

	// Deleting needs "delete" typed: nothing, the old tick box's "1" or
	// another word deletes nothing, and says why.
	for _, typed := range []string{"", "1", "yes", "deleted"} {
		if got := redirected(t, h, fresh+"/delete", url.Values{"confirm": {typed}}); !strings.HasPrefix(got, fresh+"/settings") || !strings.Contains(got, "Type+delete") {
			t.Errorf("%q typed: it goes back to the settings, saying to type delete: %s", typed, got)
		}
	}
	if do(t, h, http.MethodGet, fresh, nil).Code != http.StatusOK {
		t.Error("not deleted without delete typed")
	}
	if page := do(t, h, http.MethodGet, fresh+"/settings", nil).Body.String(); !strings.Contains(page, `name="confirm" autocomplete="off"`) || !strings.Contains(page, ">Delete the competition</button>") {
		t.Error("Settings asks for delete to be typed")
	}
	if got := redirected(t, h, fresh+"/delete", url.Values{"confirm": {"delete"}}); got != fresh {
		t.Errorf("deleted, its page says so: %s", got)
	}
	if rec := do(t, h, http.MethodGet, fresh, nil); rec.Code != http.StatusGone || !strings.Contains(rec.Body.String(), "Student Open is deleted") {
		t.Errorf("deleted: %d", rec.Code)
	}
}

func TestCompetitionRateLimit(t *testing.T) {
	h := competitionServer(t)
	for i := range maxCompetitionsPerHour {
		if rec := do(t, h, http.MethodPost, "/competitions", newCompetition()); rec.Code != http.StatusSeeOther {
			t.Fatalf("competition %d: %d", i+1, rec.Code)
		}
	}
	if rec := do(t, h, http.MethodPost, "/competitions", newCompetition()); rec.Code != http.StatusTooManyRequests {
		t.Errorf("one address can create %d an hour: %d", maxCompetitionsPerHour, rec.Code)
	}
	req := httptest.NewRequest(http.MethodPost, "/competitions", strings.NewReader(newCompetition().Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("X-Forwarded-For", "203.0.113.9, 198.51.100.7")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusSeeOther {
		t.Errorf("another address (the rightmost forwarded one) can: %d", rec.Code)
	}
}

func TestIndividualEntry(t *testing.T) {
	h := competitionServer(t)
	admin := created(t, h, newCompetition())
	enter := pathIn(t, do(t, h, http.MethodGet, admin+"/settings", nil).Body.String(), "/competitions/enter/")

	form := do(t, h, http.MethodGet, enter, nil).Body.String()
	for _, want := range []string{"Enter Student Open", `value="builtin:bucs-l3-option-1"`, `data-set-routine="true"`, "deleted on 14 July 2030"} {
		if !strings.Contains(form, want) {
			t.Errorf("the entry form should have %q", want)
		}
	}

	// A voluntary needs a routine.
	rec := do(t, h, http.MethodPost, enter, url.Values{"gymnast": {"C. Ryan"}, "level": {"BUCS L3"}, "ex1Option": {"builtin:bucs-l3-option-1"}, "ex2Option": {"builtin:bucs-l3-second"}})
	if rec.Code != http.StatusUnprocessableEntity || !strings.Contains(rec.Body.String(), "Choose a routine for the second exercise.") {
		t.Errorf("a voluntary without a routine: %d", rec.Code)
	}

	rec = do(t, h, http.MethodPost, enter, url.Values{
		"gymnast": {"C. Ryan"}, "level": {"BUCS L3"}, "ex1Option": {"builtin:bucs-l3-option-1"}, "ex1Skills": {"ignored for a set routine"},
		"ex2Option": {"builtin:bucs-l3-second"}, "ex2Skills": {voluntary},
	})
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("entered: %d %s", rec.Code, rec.Body.String())
	}
	own := strings.TrimSuffix(rec.Header().Get("Location"), "?saved=1")
	page := do(t, h, http.MethodGet, own+"?saved=1", nil).Body.String()
	for _, want := range []string{"Entry saved.", "C. Ryan", `<span class="has-text-grey is-size-7">· BUCS L3</span>`, "set routine as written", "Tuck Back", "Change the entry", "Keep the routine entered · 2 skills"} {
		if !strings.Contains(page, want) {
			t.Errorf("the entry page should say %q", want)
		}
	}
	if n := len(byTag(parsePage(t, page), "h1")); n != 1 {
		t.Errorf("the name heads the page once, not %d times", n)
	}

	// The organiser sees it, checked, with its problems.
	dash := do(t, h, http.MethodGet, admin, nil).Body.String()
	if row := rowOf(t, dash, "C. Ryan"); !slices.Contains(row, "Gymnast · on their own") || !slices.Contains(row, "2 elements, needs 10 · difficulty 1.1, needs at least 3.2") {
		t.Errorf("the dashboard lists the entry as an individual's, with its problems: %q", row)
	}
	if problems := do(t, h, http.MethodGet, admin+"?problems=1", nil).Body.String(); !strings.Contains(problems, "C. Ryan") {
		t.Error("a two-skill voluntary has problems, so it's listed under problems only")
	}
	// (Its name is still sent for the filters' counts, but not as a row.)
	if other := do(t, h, http.MethodGet, admin+"?club=UCD", nil).Body.String(); strings.Contains(other, `data-name="C. Ryan"`) {
		t.Error("filtered to another club, it's not listed")
	}
	entry := regexp.MustCompile(`href="(` + regexp.QuoteMeta(admin) + `/entries/[A-Za-z0-9_-]+)"`).FindStringSubmatch(dash)
	if entry == nil {
		t.Fatal("no link to the entry")
	}
	if detail := do(t, h, http.MethodGet, entry[1], nil).Body.String(); !strings.Contains(detail, "First exercise") || !strings.Contains(detail, "Second exercise") || !strings.Contains(detail, `aria-label="Sections"`) {
		t.Error("the organiser sees both exercises")
	}

	// Changing it keeps the routine already entered.
	rec = do(t, h, http.MethodPost, own, url.Values{
		"gymnast": {"C. Ryan"}, "level": {"BUCS L3"}, "ex1Option": {"builtin:bucs-l3-option-2"}, "ex2Option": {"builtin:bucs-l3-second"}, "ex2Skills": {voluntary},
	})
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("changed: %d", rec.Code)
	}
	if page := do(t, h, http.MethodGet, own, nil).Body.String(); !strings.Contains(page, "option 2") {
		t.Error("the change is saved")
	}
	// A change with problems comes back on their page, its row and form open.
	rec = do(t, h, http.MethodPost, own, url.Values{"gymnast": {"C. Ryan"}, "level": {"BUCS L3"}, "ex1Option": {"builtin:bucs-l3-option-2"}})
	if body := rec.Body.String(); rec.Code != http.StatusUnprocessableEntity || !strings.Contains(body, `<details class="box comp-event-row" open>`) ||
		!strings.Contains(body, `<details class="comp-opens comp-opens-action" open>`) || !strings.Contains(body, `aria-label="Sections"`) {
		t.Errorf("a change with problems: %d %s", rec.Code, body)
	}

	// Individual entry can be turned off.
	do(t, h, http.MethodPost, admin+"/individuals", url.Values{"on": {"0"}})
	if do(t, h, http.MethodGet, enter, nil).Code != http.StatusNotFound {
		t.Error("the individual link stops working")
	}

	// Withdrawn, it stays on their page, to put back until the deadline.
	if to := redirected(t, h, own+"/withdraw", url.Values{"confirm": {"1"}}); !strings.Contains(noticeOf(t, to), "Withdrawn from") {
		t.Errorf("withdrawn: %s", to)
	}
	page = do(t, h, http.MethodGet, own, nil).Body.String()
	if !strings.Contains(page, "You withdrew this entry") || !strings.Contains(page, `action="`+own+`/restore"`) || strings.Contains(page, "Change the entry") {
		t.Errorf("withdrawn, with Put it back: %s", page)
	}
	redirected(t, h, own+"/restore", nil)
	if strings.Contains(do(t, h, http.MethodGet, own, nil).Body.String(), "You withdrew this entry") {
		t.Error("put back")
	}
}

func TestOrganiserTools(t *testing.T) {
	h := competitionServer(t)
	admin := created(t, h, newCompetition())
	enter := pathIn(t, do(t, h, http.MethodGet, admin+"/settings", nil).Body.String(), "/competitions/enter/")
	entry := url.Values{
		"gymnast": {"=SUM(A1)"}, "level": {"BUCS L3"}, "ex1Option": {"builtin:bucs-l3-option-1"},
		"ex2Option": {"builtin:bucs-l3-second"}, "ex2Skills": {voluntary},
	}
	own := withoutQuery(redirected(t, h, enter, entry))

	dash := do(t, h, http.MethodGet, admin, nil).Body.String()
	id := regexp.MustCompile(regexp.QuoteMeta(admin) + `/entries/([A-Za-z0-9_-]+)`).FindStringSubmatch(dash)[1]

	// Printing: two exercises, two cards, filled in.
	cards := do(t, h, http.MethodGet, admin+"/cards", nil).Body.String()
	if strings.Count(cards, `class="card-page"`) != 2 || !strings.Contains(cards, `value="=SUM(A1)"`) ||
		!strings.Contains(cards, `value="1st exercise · option 1"`) || !strings.Contains(cards, `value="Student Open"`) {
		t.Error("each exercise prints on its own card, with the gymnast, level, competition and exercise filled in")
	}
	if one := do(t, h, http.MethodGet, admin+"/cards?entry="+id, nil).Body.String(); strings.Count(one, `class="card-page"`) != 2 {
		t.Error("one entry's cards")
	}
	if other := do(t, h, http.MethodGet, admin+"/cards?level=FIG+AG3+%2817%E2%80%9321%29", nil).Body.String(); strings.Contains(other, `class="card-page"`) {
		t.Error("another level's cards don't include it")
	}

	// CSV, with formulas made harmless.
	rec := do(t, h, http.MethodGet, admin+"/entries.csv", nil)
	csv, marked := strings.CutPrefix(rec.Body.String(), "\ufeff")
	if !marked {
		t.Error("marked as UTF-8, so Excel reads accented names")
	}
	if rec.Header().Get("Content-Type") != "text/csv; charset=utf-8" || !strings.Contains(rec.Header().Get("Content-Disposition"), `filename="Student-Open.csv"`) {
		t.Errorf("a CSV download: %v", rec.Header())
	}
	if !strings.HasPrefix(csv, "Gymnast,Club,Level,1st exercise,1st difficulty,2nd exercise,2nd difficulty,Problems,Checked,Note,Sent,Video,Withdrawn,Signed off by,Category,Problem details\n") ||
		!strings.Contains(csv, "'=SUM(A1),On their own,BUCS L3,BUCS L3 · option 1,,BUCS L3 · second exercise,1.1,2,no,,") ||
		!strings.Contains(csv, ",no,,,Second exercise: Exactly 10 elements") {
		t.Errorf("CSV:\n%s", csv)
	}

	// Marking it checked, with a note the gymnast sees.
	redirected(t, h, admin+"/entries/"+id+"/check", url.Values{"checked": {"1"}, "note": {"Please add 8 elements"}})
	if page := do(t, h, http.MethodGet, admin+"/entries/"+id, nil).Body.String(); !strings.Contains(page, chip(t, views.Done, "Checked")) || !strings.Contains(page, "Please add 8 elements") {
		t.Error("the entry shows it's checked, with the note")
	}
	if dash := do(t, h, http.MethodGet, admin, nil).Body.String(); !strings.Contains(dash, `title="Please add 8 elements"`) || !strings.Contains(dash, chip(t, views.Done, "Checked")) {
		t.Error("the dashboard shows the check and note")
	}
	if page := do(t, h, http.MethodGet, own, nil).Body.String(); !strings.Contains(page, chip(t, views.Done, "Checked by the organiser")) || !strings.Contains(page, "Please add 8 elements") {
		t.Error("the gymnast sees the check and the note")
	}
	if none := do(t, h, http.MethodGet, admin+"/cards?unchecked=1", nil).Body.String(); !strings.Contains(none, "No entries to print.") {
		t.Error("nothing left unchecked to print")
	}
	// Changing the entry means checking it again.
	entry.Set("ex1Option", "builtin:bucs-l3-option-2")
	redirected(t, h, own, entry)
	if page := do(t, h, http.MethodGet, own, nil).Body.String(); strings.Contains(page, chip(t, views.Done, "Checked by the organiser")) || !strings.Contains(page, "Please add 8 elements") {
		t.Error("a changed entry is no longer checked; the note stays")
	}

	// Closing entries, and changing when they close.
	location := redirected(t, h, admin+"/deadline", url.Values{"close": {"1"}})
	if page := do(t, h, http.MethodGet, location, nil).Body.String(); !strings.HasPrefix(location, admin+"/settings") || !strings.Contains(page, "Entries are closed.") {
		t.Error("closed, and back to the settings")
	}
	if page := do(t, h, http.MethodGet, admin, nil).Body.String(); !strings.Contains(page, "Entries closed") {
		t.Error("the entries page says entries are closed")
	}
	if rec := do(t, h, http.MethodPost, own, entry); rec.Code != http.StatusConflict {
		t.Errorf("no changes once closed: %d", rec.Code)
	}
	location = redirected(t, h, admin+"/deadline", url.Values{"deadlineDate": {"2030-03-20"}, "deadlineTime": {"12:00"}})
	if page := do(t, h, http.MethodGet, location, nil).Body.String(); !strings.Contains(page, "the closing time wasn") {
		t.Error("entries can't close after the competition date")
	}
	location = redirected(t, h, admin+"/deadline", url.Values{"deadlineDate": {"2030-03-12"}, "deadlineTime": {"18:00"}})
	if page := do(t, h, http.MethodGet, location, nil).Body.String(); !strings.Contains(page, "Entries now close Tuesday 12 March 2030, 18:00.") {
		t.Error("reopened")
	}
	redirected(t, h, own, entry)
}

func TestVideoProof(t *testing.T) {
	h := competitionServer(t)
	form := newCompetition()
	form.Set("video", "skills")
	if rec := do(t, h, http.MethodPost, "/competitions", form); rec.Code != http.StatusUnprocessableEntity || !strings.Contains(rec.Body.String(), "Video for some skills needs to say which.") {
		t.Errorf("video for some skills needs at least one: %d", rec.Code)
	}
	form.Set("video", "") // ticking a skill is enough
	form.Set("videoDoubles", "1")
	admin := created(t, h, form)
	dash := do(t, h, http.MethodGet, admin, nil).Body.String()
	settings := do(t, h, http.MethodGet, admin+"/settings", nil).Body.String()
	if !strings.Contains(dash, "Video of any double somersault or more, as a link.") || !strings.Contains(settings, `name="videoDoubles" value="1" checked`) {
		t.Error("the dashboard says what video is asked for; the settings offer to change it")
	}
	enter := pathIn(t, settings, "/competitions/enter/")
	if page := do(t, h, http.MethodGet, enter, nil).Body.String(); !strings.Contains(page, `name="ex1Video"`) || !strings.Contains(page, "unlisted, not private") {
		t.Error("the entry form asks for video links, with the YouTube hint")
	}

	doubleBack := `[{"rotation":8,"twist_distribution":[0,0],"takeoff_position":"Feet","shape":"Tuck","backward":true}]`
	entry := url.Values{"gymnast": {"D"}, "level": {"FIG AG3 (17–21)"}, "ex1Skills": {doubleBack}, "ex2Skills": {voluntary}, "ex1Video": {"https://example.com/v"}}
	if rec := do(t, h, http.MethodPost, enter, entry); rec.Code != http.StatusUnprocessableEntity || !strings.Contains(rec.Body.String(), "should be to YouTube") {
		t.Errorf("a link that isn't a video host is refused: %d", rec.Code)
	}
	entry.Del("ex1Video")
	own := withoutQuery(redirected(t, h, enter, entry))
	if page := do(t, h, http.MethodGet, own, nil).Body.String(); !strings.Contains(page, "Video needed for:") || !strings.Contains(page, "No video yet.") {
		t.Error("the gymnast sees which skill needs video")
	}
	dash = do(t, h, http.MethodGet, admin, nil).Body.String()
	if !strings.Contains(dash, "<th>Video</th>") || !slices.Contains(rowOf(t, dash, "D"), "Missing") {
		t.Error("the dashboard shows the video missing")
	}

	entry.Set("ex1Video", "https://youtu.be/abc")
	entry.Set("ex1VideoNote", "Double back at 0:12")
	redirected(t, h, own, entry)
	id := regexp.MustCompile(regexp.QuoteMeta(admin) + `/entries/([A-Za-z0-9_-]+)`).FindStringSubmatch(do(t, h, http.MethodGet, admin, nil).Body.String())[1]
	detail := do(t, h, http.MethodGet, admin+"/entries/"+id, nil).Body.String()
	if !strings.Contains(detail, `href="https://youtu.be/abc" target="_blank" rel="noopener noreferrer nofollow"`) || !strings.Contains(detail, "Double back at 0:12") {
		t.Error("the organiser opens the video in a new tab; it's never embedded")
	}
	if strings.Contains(detail, "<iframe") || strings.Contains(detail, "<video") {
		t.Error("no video is embedded")
	}
	if dash := do(t, h, http.MethodGet, admin, nil).Body.String(); !strings.Contains(dash, chip(t, views.InProgress, "Provided")) {
		t.Error("provided")
	}

	redirected(t, h, admin+"/entries/"+id+"/video", url.Values{"review": {"more"}, "note": {"The double isn't in it"}})
	if page := do(t, h, http.MethodGet, own, nil).Body.String(); !strings.Contains(page, "The organiser needs more video:") || !strings.Contains(page, "The double isn&#39;t in it") {
		t.Error("the gymnast sees what more is needed")
	}
	if dash := do(t, h, http.MethodGet, admin, nil).Body.String(); !strings.Contains(dash, chip(t, views.Attention, "Need more")) {
		t.Error("need more")
	}
	redirected(t, h, admin+"/entries/"+id+"/video", url.Values{"review": {"ok"}})
	if page := do(t, h, http.MethodGet, own, nil).Body.String(); !strings.Contains(page, "Video accepted by the organiser.") {
		t.Error("accepted")
	}
	if rec := do(t, h, http.MethodPost, admin+"/entries/"+id+"/video", url.Values{"review": {"maybe"}}); rec.Code != http.StatusBadRequest {
		t.Errorf("an unknown review: %d", rec.Code)
	}

	// The organiser can change what's asked for.
	location := redirected(t, h, admin+"/video", url.Values{"video": {"routine"}})
	if page := do(t, h, http.MethodGet, location, nil).Body.String(); !strings.HasPrefix(location, admin+"/settings") || !strings.Contains(page, "Video proof changed.") {
		t.Error("changed to the whole routine, back on the settings")
	}
	if page := do(t, h, http.MethodGet, admin, nil).Body.String(); !strings.Contains(page, "Video of each whole routine") {
		t.Error("the entries page says so")
	}
	location = redirected(t, h, admin+"/video", url.Values{"video": {"skills"}, "videoTariff": {"lots"}})
	if page := do(t, h, http.MethodGet, location, nil).Body.String(); !strings.Contains(page, "Video proof wasn") || !strings.Contains(page, `name="video" value="routine" checked`) {
		t.Error("a bad tariff changes nothing")
	}
}

func TestLevelOrderPages(t *testing.T) {
	h := competitionServer(t)
	form := newCompetition()
	form["level"] = []string{"builtin-level:bucs-l1", "builtin-level:bucs-l5", "builtin-level:bucs-l7"}
	form.Set("tumbling", "Novice\nElite")
	admin := created(t, h, form)
	order := func() string {
		t.Helper()
		page := do(t, h, http.MethodGet, admin+"/settings", nil).Body.String()
		start := strings.Index(page, `id="level-order"`)
		if start < 0 {
			t.Fatal("no order of levels on the settings")
		}
		section := page[start:]
		section = section[:strings.Index(section, "</form>")]
		var names []string
		for _, m := range regexp.MustCompile(`<span class="comp-level-name">([^<]+)</span>`).FindAllStringSubmatch(section, -1) {
			names = append(names, m[1])
		}
		return strings.Join(names, ", ")
	}
	if got := order(); got != "BUCS L7, BUCS L5, BUCS L1, Novice, Elite" {
		t.Errorf("BUCS's levels, ticked as listed (hardest first), are kept easiest first: %s", got)
	}

	rec := do(t, h, http.MethodPost, admin+"/levels/move", url.Values{"move": {":2:-1"}})
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("moving: %d %s", rec.Code, rec.Body.String())
	}
	do(t, h, http.MethodPost, admin+"/levels/move", url.Values{"move": {"tumbling:1:-1"}})
	if got := order(); got != "BUCS L7, BUCS L1, BUCS L5, Elite, Novice" {
		t.Errorf("moved by the organiser: %s", got)
	}
	for _, bad := range []string{":0:-1", "tumbling:1:1", "dmt:0:1", "nonsense"} {
		if rec := do(t, h, http.MethodPost, admin+"/levels/move", url.Values{"move": {bad}}); rec.Code != http.StatusBadRequest {
			t.Errorf("moving %q: %d", bad, rec.Code)
		}
	}
}

// A refused form keeps the own levels ticked (named for the page to tick again).
func TestRefusedFormKeepsOwnLevelsTicked(t *testing.T) {
	h := competitionServer(t)
	bad := newCompetition()
	bad.Set("name", "")
	bad.Add("custom", `{"level":{"format":1,"name":"Club novice","first":{"options":["set-x"]}},"sets":{"set-x":{"format":1,"name":"Novice voluntary","rules":[]}}}`)
	rec := do(t, h, http.MethodPost, "/competitions", bad)
	if body := rec.Body.String(); rec.Code != http.StatusUnprocessableEntity || !strings.Contains(body, `data-ticked="[&#34;Club novice&#34;]"`) {
		t.Errorf("the refused form names the own levels ticked: %d %s", rec.Code, body)
	}
}
