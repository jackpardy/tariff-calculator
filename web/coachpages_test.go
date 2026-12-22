package web

import (
	"bytes"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"testing"

	"tariffCalculator/store"
	"tariffCalculator/views"
)

func TestCoachSignoff(t *testing.T) {
	h := competitionServer(t)
	form := newCompetition()
	form.Set("signoff", "1")
	admin := created(t, h, form)
	dash := do(t, h, http.MethodGet, admin, nil).Body.String()
	if !strings.Contains(dash, "Entries need a coach&#39;s sign-off.") && !strings.Contains(dash, "Entries need a coach's sign-off.") {
		t.Error("the competition says it needs sign-off")
	}
	clubLink := pathIn(t, do(t, h, http.MethodGet, admin+"/settings", nil).Body.String(), "/competitions/club/")
	club := withoutQuery(redirected(t, h, "/clubs", url.Values{"name": {"UCD"}}))
	redirected(t, h, clubLink, url.Values{"clubAdmin": {club}})

	// The comp sec adds two coaches; each link is shown once.
	rec := do(t, h, http.MethodPost, club+"/coaches", url.Values{"name": {"Ann"}})
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Ann&#39;s coach link") {
		t.Fatalf("adding a coach: %d", rec.Code)
	}
	ann := pathIn(t, rec.Body.String(), "/clubs/coach/")
	bob := pathIn(t, do(t, h, http.MethodPost, club+"/coaches", url.Values{"name": {"Bob"}}).Body.String(), "/clubs/coach/")
	// Adding Bob again (a reload of the page with his link, say) adds no one.
	if to := redirected(t, h, club+"/coaches", url.Values{"name": {"bob"}}); !strings.Contains(to, "already+one+of+your+coaches") {
		t.Errorf("a coach of the same name: %s", to)
	}
	if location := redirected(t, h, club+"/coaches", url.Values{"name": {""}}); !strings.Contains(location, "needs+a+name") {
		t.Errorf("a coach needs a name: %s", location)
	}

	// Two members join: X chooses Bob, Y chooses nobody.
	join := pathIn(t, do(t, h, http.MethodGet, club+"/members", nil).Body.String(), "/clubs/join/")
	x := withoutQuery(redirected(t, h, join, url.Values{"name": {"X"}}))
	y := withoutQuery(redirected(t, h, join, url.Values{"name": {"Y"}}))
	page := do(t, h, http.MethodGet, x+"/details", nil).Body.String()
	if !strings.Contains(page, "Your coach") || !strings.Contains(page, ">Ann</option>") {
		t.Error("a member can choose their coach")
	}
	bobID := regexp.MustCompile(`<option value="([^"]+)"[^>]*>Bob</option>`).FindStringSubmatch(page)[1]
	redirected(t, h, x+"/coach", url.Values{"coach": {bobID}})
	if page := do(t, h, http.MethodGet, x+"/details", nil).Body.String(); !strings.Contains(page, `<option value="`+bobID+`" selected>Bob</option>`) {
		t.Error("X's coach is Bob")
	}
	entry := bucsEntry("")
	for _, m := range []string{x, y} {
		redirected(t, h, formAction(t, memberCompetitionPage(t, h, m), m+"/competitions/"), entry)
	}
	if page := memberCompetitionPage(t, h, y); !strings.Contains(page, chip(t, views.InProgress, "Waiting for sign-off")) {
		t.Error("the member sees their entry waiting for sign-off")
	}

	// Ann sees only Y (no coach); Bob sees X and Y.
	if page := do(t, h, http.MethodGet, ann, nil).Body.String(); strings.Contains(page, ">X</a>") || !strings.Contains(page, ">Y</a>") || !strings.Contains(page, "Sign off the 1 waiting") {
		t.Error("Ann sees members without a coach, not Bob's")
	}
	page = do(t, h, http.MethodGet, bob, nil).Body.String()
	if !strings.Contains(page, ">X</a>") || !strings.Contains(page, ">Y</a>") || !strings.Contains(page, "Sign off the 2 waiting") {
		t.Error("Bob sees his member and those without a coach")
	}
	xEntry := regexp.MustCompile(`href="(` + regexp.QuoteMeta(bob) + `/members/[^"]+)">X</a>`).FindStringSubmatch(page)[1]
	if rec := do(t, h, http.MethodGet, strings.Replace(xEntry, bob, ann, 1), nil); rec.Code != http.StatusNotFound {
		t.Errorf("Ann can't open Bob's member's entry: %d", rec.Code)
	}
	if page := do(t, h, http.MethodGet, xEntry, nil).Body.String(); !strings.Contains(page, "Sign off") || !strings.Contains(page, "Second exercise") {
		t.Error("the coach sees the entry checked, with the sign-off form")
	}

	// The comp sec lets every coach see everyone.
	redirected(t, h, club+"/coaches-see-all", url.Values{"on": {"1"}})
	if page := do(t, h, http.MethodGet, ann, nil).Body.String(); !strings.Contains(page, ">X</a>") || !strings.Contains(do(t, h, http.MethodGet, ann+"/gymnasts", nil).Body.String(), "You see every member") {
		t.Error("with see-all, Ann sees X too")
	}

	// Bob signs off X; Y is sent without a sign-off and flagged.
	location := redirected(t, h, xEntry, url.Values{"signed": {"1"}, "note": {"Ready"}})
	if page := do(t, h, http.MethodGet, location, nil).Body.String(); !strings.Contains(page, "Signed off X&#39;s BUCS L3 entry") {
		t.Error("signed off")
	}
	if !strings.Contains(noticeOf(t, location), "Next waiting: Y (1 left).") || !strings.Contains(location, "/members/") {
		t.Errorf("on to Y, the next waiting: %s", location)
	}
	if page := memberCompetitionPage(t, h, x); !signedOffBy(t, page, "Bob") || !strings.Contains(page, "Ready") {
		t.Error("the member sees who signed it off")
	}
	clubPage := clubEntriesPage(t, h, club)
	if x, y := rowOf(t, clubPage, "X"), rowOf(t, clubPage, "Y"); !strings.HasSuffix(x[3], "Signed off by Bob Coach's note: Ready") || !strings.HasSuffix(y[3], "Waiting for sign-off") {
		t.Errorf("the comp sec sees each entry's sign-off: %q, %q", x, y)
	}
	// The comp sec and the coaches count an entry's problems as the
	// organiser does: Y's missing sign-off isn't one, so Y has as many as X,
	// signed off.
	problems := func(page, member string) string {
		for _, row := range tableRows(t, page) {
			// The comp sec's name cell also holds Change, under the name.
			if len(row) > 2 && (row[0] == member || strings.HasPrefix(row[0], member+" ")) && row[1] == "BUCS L3" {
				return row[2]
			}
		}
		return "no row"
	}
	if y, x := problems(clubPage, "Y"), problems(clubPage, "X"); y != "2 problems" || x != "2 problems" {
		t.Errorf("the comp sec's problems: Y %s, X %s", y, x)
	}
	// Each opens what it's about: the problems chip the entry, Bob's name his
	// row on the club's Coaches page.
	if !regexp.MustCompile(`<a href="` + regexp.QuoteMeta(club) + `/members/[^"]+/competitions/[^"]+" title="See the problems">`).MatchString(clubPage) {
		t.Error("the problems chip opens the entry")
	}
	if m := regexp.MustCompile(`<a href="(` + regexp.QuoteMeta(club) + `/coaches)#(coach-[^"]+)">Bob</a>`).FindStringSubmatch(clubPage); m == nil {
		t.Error("Bob's name opens his row on the Coaches page")
	} else if !strings.Contains(do(t, h, http.MethodGet, m[1], nil).Body.String(), `id="`+m[2]+`"`) {
		t.Error("and the Coaches page has it")
	}
	if y, x := problems(do(t, h, http.MethodGet, ann, nil).Body.String(), "Y"), problems(do(t, h, http.MethodGet, ann, nil).Body.String(), "X"); y != "2 problems" || x != "2 problems" {
		t.Errorf("the coach's problems: Y %s, X %s", y, x)
	}
	redirected(t, h, formAction(t, clubPage, club+"/competitions/"), url.Values{"which": {"all"}})
	dash = do(t, h, http.MethodGet, admin, nil).Body.String()
	if !strings.Contains(dash, ">Coach</th>") || !slices.Contains(rowOf(t, dash, "X"), "Bob Signed off") || !slices.Contains(rowOf(t, dash, "Y"), "Waiting") {
		t.Error("the organiser sees who signed off, and the entry waiting for one")
	}
	yEntry := regexp.MustCompile(`href="(` + regexp.QuoteMeta(admin) + `/entries/[^"]+)">Y</a>`).FindStringSubmatch(dash)[1]
	// Waiting for a coach is said by the sign-off, not listed as a problem.
	if page := do(t, h, http.MethodGet, yEntry, nil).Body.String(); !strings.Contains(page, chip(t, views.InProgress, "Waiting for sign-off")) || strings.Contains(page, "Not signed off by a coach") {
		t.Error("waiting for a coach is shown, and isn't a problem")
	}
	// Those waiting have a filter of their own, and the sheet counts no
	// problem for it.
	waiting := do(t, h, http.MethodGet, admin+"?signedoff=waiting", nil).Body.String()
	if !strings.Contains(waiting, ">Y</a>") || strings.Contains(waiting, ">X</a>") || !strings.Contains(waiting, "Waiting for a coach") {
		t.Error("only the entry waiting for a coach is shown")
	}
	csv := do(t, h, http.MethodGet, admin+"/entries.csv", nil).Body.String()
	if strings.Contains(csv, "Not signed off") {
		t.Errorf("waiting isn't a problem in the CSV:\n%s", csv)
	}
	if !strings.Contains(csv, ",Bob,,") {
		t.Errorf("the CSV says who signed off:\n%s", csv)
	}

	// The comp sec assigns Y to Ann from the club page's members list.
	clubPage = do(t, h, http.MethodGet, club+"/members", nil).Body.String()
	assign := regexp.MustCompile(`action="(`+regexp.QuoteMeta(club)+`/members/[^"]+/coach)"`).FindAllStringSubmatch(clubPage, -1)
	if len(assign) != 2 {
		t.Fatalf("each member has a coach choice on the club page: %d", len(assign))
	}
	annID := regexp.MustCompile(`<option value="([^"]+)"[^>]*>Ann</option>`).FindStringSubmatch(clubPage)[1]
	redirected(t, h, assign[1][1], url.Values{"coach": {annID}}) // members are by name: X, then Y
	if page := do(t, h, http.MethodGet, y+"/details", nil).Body.String(); !strings.Contains(page, `<option value="`+annID+`" selected>Ann</option>`) {
		t.Error("Y's page shows the coach the comp sec assigned")
	}
	redirected(t, h, club+"/coaches-see-all", url.Values{"on": {""}})
	if page := do(t, h, http.MethodGet, bob, nil).Body.String(); strings.Contains(page, ">Y</a>") {
		t.Error("once Y has Ann, Bob no longer sees Y")
	}

	// Printed cards name the coach: who signed off, or else the member's coach.
	cards := do(t, h, http.MethodGet, admin+"/cards", nil).Body.String()
	if !strings.Contains(cards, `aria-label="Coach" value="Bob"`) || !strings.Contains(cards, `aria-label="Coach" value="Ann"`) {
		t.Error("X's cards say Bob (signed off), Y's say Ann (assigned)")
	}

	// A change needs signing off again.
	entry.Set("ex1Option", "builtin:bucs-l3-option-2")
	redirected(t, h, formAction(t, memberCompetitionPage(t, h, x), x+"/competitions/"), entry)
	if page := memberCompetitionPage(t, h, x); signedOffBy(t, page, "Bob") {
		t.Error("a changed entry isn't signed off any more")
	}

	// Removing a coach ends their link.
	page = do(t, h, http.MethodGet, club+"/coaches", nil).Body.String()
	remove := regexp.MustCompile(`action="(` + regexp.QuoteMeta(club) + `/coaches/[^"]+/remove)"`).FindStringSubmatch(page)[1]
	if page := do(t, h, http.MethodPost, remove, url.Values{}).Body.String(); !strings.Contains(page, "as a coach?") || !strings.Contains(page, `name="anyway" value="1"`) ||
		do(t, h, http.MethodGet, ann, nil).Code != http.StatusOK {
		t.Errorf("removing a coach asks first, on Coaches: %s", page)
	}
	redirected(t, h, remove, url.Values{"anyway": {"1"}})
	if do(t, h, http.MethodGet, ann, nil).Code != http.StatusNotFound {
		t.Error("the removed coach's link stops working")
	}
}

func TestIndividualSignoff(t *testing.T) {
	h := competitionServer(t)
	form := newCompetition()
	form.Set("signoff", "1")
	admin := created(t, h, form)
	enter := pathIn(t, do(t, h, http.MethodGet, admin+"/settings", nil).Body.String(), "/competitions/enter/")
	own := withoutQuery(redirected(t, h, enter, bucsEntry("I")))
	page := do(t, h, http.MethodGet, own, nil).Body.String()
	if !strings.Contains(page, "Sign-off link for your coach") {
		t.Fatal("the individual gets a sign-off link to send")
	}
	signoff := pathIn(t, page, "/competitions/signoff/")
	if page := do(t, h, http.MethodGet, signoff, nil).Body.String(); !strings.Contains(page, "Your name (coach)") || !strings.Contains(page, "Second exercise") {
		t.Error("the coach sees the entry and gives their name")
	}
	if rec := do(t, h, http.MethodPost, signoff, url.Values{"signed": {"1"}}); rec.Code != http.StatusUnprocessableEntity {
		t.Errorf("the coach must give their name: %d", rec.Code)
	}
	done := redirected(t, h, signoff, url.Values{"signed": {"1"}, "coach": {"Coach C"}})
	if page := do(t, h, http.MethodGet, done, nil).Body.String(); !strings.Contains(page, "Signed off. Thank you") || !strings.Contains(page, "Change the sign-off") {
		t.Error("the coach is thanked, and the form folds away")
	}
	if page := do(t, h, http.MethodGet, own, nil).Body.String(); !signedOffBy(t, page, "Coach C") {
		t.Error("the individual sees it signed off")
	}
	if dash := do(t, h, http.MethodGet, admin, nil).Body.String(); !strings.Contains(dash, chip(t, views.Done, "Signed off")) || !regexp.MustCompile(`<span class="comp-signoff"><a href="[^"]+">Coach C</a>`).MatchString(dash) {
		t.Error("the organiser sees it signed off")
	}
	if cards := do(t, h, http.MethodGet, admin+"/cards", nil).Body.String(); !strings.Contains(cards, `aria-label="Coach" value="Coach C"`) {
		t.Error("the individual's cards name the coach who signed off")
	}

	// "Not yet" asks for changes; once the entry changes, it waits again.
	redirected(t, h, signoff, url.Values{"signed": {"0"}, "coach": {"Coach C"}, "note": {"Fix the second"}})
	if dash := do(t, h, http.MethodGet, admin, nil).Body.String(); !strings.Contains(dash, chip(t, views.Attention, "Needs changes")) {
		t.Error("the coach asked for changes")
	}
	changed := bucsEntry("I")
	changed.Set("ex2Skills", strings.Replace(voluntary, `"shape":"Tuck"`, `"shape":"Pike"`, 1))
	redirected(t, h, own, changed)
	if dash := do(t, h, http.MethodGet, admin, nil).Body.String(); strings.Contains(dash, chip(t, views.Attention, "Needs changes")) || !strings.Contains(dash, chip(t, views.InProgress, "Waiting")) {
		t.Error("changed since: waiting for sign-off again")
	}

	// Without the requirement, there's no sign-off link.
	redirected(t, h, admin+"/signoff", url.Values{"on": {"0"}})
	if page := do(t, h, http.MethodGet, own, nil).Body.String(); strings.Contains(page, "Sign-off link for your coach") {
		t.Error("no sign-off link when it isn't needed")
	}
}

// upload posts a multipart form with one file.
func upload(t *testing.T, h http.Handler, path string, fields map[string]string, file string, data []byte) *httptest.ResponseRecorder {
	t.Helper()
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	for k, v := range fields {
		mw.WriteField(k, v)
	}
	fw, _ := mw.CreateFormFile(file, "certificate")
	fw.Write(data)
	mw.Close()
	req := httptest.NewRequest(http.MethodPost, path, &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestCoachQualificationsPages(t *testing.T) {
	h := competitionServer(t)
	form := newCompetition()
	form.Set("signoff", "1")
	admin := created(t, h, form)
	clubLink := pathIn(t, do(t, h, http.MethodGet, admin+"/settings", nil).Body.String(), "/competitions/club/")
	club := withoutQuery(redirected(t, h, "/clubs", url.Values{"name": {"UCD"}}))
	redirected(t, h, clubLink, url.Values{"clubAdmin": {club}})
	ann := pathIn(t, do(t, h, http.MethodPost, club+"/coaches", url.Values{"name": {"Ann"}}).Body.String(), "/clubs/coach/")
	join := pathIn(t, do(t, h, http.MethodGet, club+"/members", nil).Body.String(), "/clubs/join/")
	x := withoutQuery(redirected(t, h, join, url.Values{"name": {"X"}}))
	entry := bucsEntry("")
	redirected(t, h, formAction(t, memberCompetitionPage(t, h, x), x+"/competitions/"), entry)

	page := do(t, h, http.MethodGet, club+"/coaches", nil).Body.String()
	coach := regexp.MustCompile(regexp.QuoteMeta(club) + `/coaches/([^/"]+)/signs-off`).FindStringSubmatch(page)
	if coach == nil || !strings.Contains(page, "British Gymnastics Level 2 Trampoline Coach") {
		t.Fatal("each coach can sign off or not, and be given qualifications from the list")
	}
	base := club + "/coaches/" + coach[1]

	// Ann doesn't sign off: she sees X's entry, without the buttons, and
	// signing off is refused.
	redirected(t, h, base+"/signs-off", url.Values{"on": {""}})
	home := do(t, h, http.MethodGet, ann, nil).Body.String()
	if !strings.Contains(home, "hasn't set you to sign off") || strings.Contains(home, "to sign off</span>") {
		t.Error("Ann's page says she doesn't sign off")
	}
	open := regexp.MustCompile(`href="(` + regexp.QuoteMeta(ann) + `/members/[^"]+)"`).FindStringSubmatch(home)
	if open == nil {
		t.Fatal("Ann still sees X's entry")
	}
	action := strings.ReplaceAll(open[1], "&amp;", "&")
	if page := do(t, h, http.MethodGet, action, nil).Body.String(); strings.Contains(page, `value="1">Sign off`) {
		t.Error("no sign-off buttons")
	}
	if location := redirected(t, h, action, url.Values{"signed": {"1"}}); !strings.Contains(location, "nothing+was+changed") {
		t.Errorf("signing off is refused: %s", location)
	}
	redirected(t, h, base+"/signs-off", url.Values{"on": {"1"}})

	// A qualification with its certificate: a PDF is kept and shown to the
	// comp sec; anything else, or anything over 10 MB, is refused.
	pdf := []byte("%PDF-1.4\n% Ann's certificate\n")
	rec := upload(t, h, base+"/qualifications", map[string]string{"qualification": "bg-trampoline-2"}, "certificate", pdf)
	if location := rec.Header().Get("Location"); !strings.Contains(location, "Added+British+Gymnastics+Level+2+Trampoline+Coach+for+Ann") {
		t.Fatalf("added: %d %s", rec.Code, location)
	}
	page = do(t, h, http.MethodGet, club+"/coaches", nil).Body.String()
	cert := regexp.MustCompile(`href="(` + regexp.QuoteMeta(base) + `/qualifications/[^"]+/certificate)"`).FindStringSubmatch(page)
	if cert == nil {
		t.Fatal("the certificate is listed")
	}
	got := do(t, h, http.MethodGet, cert[1], nil)
	if got.Header().Get("Content-Type") != "application/pdf" || got.Header().Get("X-Content-Type-Options") != "nosniff" || got.Body.String() != string(pdf) {
		t.Errorf("the certificate is served as a PDF: %v", got.Header())
	}
	if rec := upload(t, h, base+"/qualifications", map[string]string{"qualification": "bg-trampoline-2"}, "certificate", []byte("<html>not a certificate</html>")); !strings.Contains(rec.Header().Get("Location"), "photo+%28JPEG") {
		t.Errorf("only photos and PDFs: %s", rec.Header().Get("Location"))
	}
	if rec := upload(t, h, base+"/qualifications", map[string]string{"qualification": "nonsense"}, "certificate", pdf); !strings.Contains(rec.Header().Get("Location"), "choose+the+coach") {
		t.Errorf("a qualification from the list: %s", rec.Header().Get("Location"))
	}
	big := append([]byte("%PDF-1.4\n"), make([]byte, 3<<20)...)
	if rec := upload(t, h, base+"/qualifications", map[string]string{"qualification": "bg-trampoline-2"}, "certificate", big); !strings.Contains(rec.Header().Get("Location"), "over+3+MB") {
		t.Errorf("3 MB at most: %d %s", rec.Code, rec.Header().Get("Location"))
	}
	if rec := upload(t, h, base+"/qualifications", map[string]string{"qualification": "bg-trampoline-2"}, "certificate", make([]byte, 11<<20)); !strings.Contains(rec.Header().Get("Location"), "over+3+MB") {
		t.Errorf("a far bigger upload is cut off: %d %s", rec.Code, rec.Header().Get("Location"))
	}
	// Another club's comp sec can't open it.
	other := withoutQuery(redirected(t, h, "/clubs", url.Values{"name": {"DCU"}}))
	if rec := do(t, h, http.MethodGet, strings.Replace(cert[1], club, other, 1), nil); rec.Code == http.StatusOK {
		t.Error("only the club's comp sec")
	}
	remove := regexp.MustCompile(`action="(` + regexp.QuoteMeta(base) + `/qualifications/[^"]+/remove)"`).FindStringSubmatch(page)[1]
	redirected(t, h, remove, url.Values{})
	if rec := do(t, h, http.MethodGet, cert[1], nil); rec.Code == http.StatusOK {
		t.Error("removed with its certificate")
	}
}

// A club's certificates have a total: once they reach it, the comp sec is
// told plainly.
func TestClubCertificatesTotal(t *testing.T) {
	h := competitionServer(t)
	club := withoutQuery(redirected(t, h, "/clubs", url.Values{"name": {"UCD"}}))
	largest := append([]byte("%PDF-1.4\n"), make([]byte, store.MaxCertificateBytes-9)...)
	var base string
	seen := map[string]bool{}
	for i := range store.MaxClubCertificateBytes/store.MaxCertificateBytes + 1 {
		if i%store.MaxQualifications == 0 { // a new coach for the next four
			do(t, h, http.MethodPost, club+"/coaches", url.Values{"name": {fmt.Sprintf("Coach %d", i)}})
			page := do(t, h, http.MethodGet, club+"/coaches", nil).Body.String()
			for _, c := range regexp.MustCompile(regexp.QuoteMeta(club)+`/coaches/([^/"]+)/signs-off`).FindAllStringSubmatch(page, -1) {
				if !seen[c[1]] {
					seen[c[1]], base = true, club+"/coaches/"+c[1]
				}
			}
		}
		location := upload(t, h, base+"/qualifications", map[string]string{"qualification": "bg-trampoline-2"}, "certificate", largest).Header().Get("Location")
		if i < store.MaxClubCertificateBytes/store.MaxCertificateBytes {
			if !strings.Contains(location, "Added") {
				t.Fatalf("certificate %d: %s", i+1, location)
			}
		} else if !strings.Contains(location, "60+MB+a+club+has") {
			t.Errorf("the club's total: %s", location)
		}
	}
}
