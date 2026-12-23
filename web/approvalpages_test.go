package web

import (
	"html"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"testing"

	"tariffCalculator/views"
)

func TestCoachApprovalPages(t *testing.T) {
	h := competitionServer(t)
	form := newCompetition()
	form.Set("signoff", "1")
	admin := created(t, h, form)

	// The organiser asks for approved coaches, trampoline at Level 3.
	if dash := do(t, h, http.MethodGet, admin+"/settings", nil).Body.String(); !strings.Contains(dash, "Coaches must be approved") {
		t.Fatal("the setting is offered where entries need sign-off")
	}
	if location := redirected(t, h, admin+"/approve-coaches", url.Values{"on": {"1"}, "level-trampoline": {"3"}}); !strings.Contains(location, "Only+coaches+you+approve") {
		t.Errorf("saved: %s", location)
	}
	dash := do(t, h, http.MethodGet, admin, nil).Body.String()
	settings := do(t, h, http.MethodGet, admin+"/settings", nil).Body.String()
	if !strings.Contains(dash, `href="`+admin+`/coaches"`) || !strings.Contains(settings, `<option value="3" selected>Level 3</option>`) {
		t.Error("the menu links to the coaches, and the settings keep the level")
	}

	// A club with Ann (Level 3, X's coach) and Bob (who doesn't sign off).
	clubLink := pathIn(t, settings, "/competitions/club/")
	club := withoutQuery(redirected(t, h, "/clubs", url.Values{"name": {"UCD"}}))
	redirected(t, h, clubLink, url.Values{"clubAdmin": {club}})
	ann := pathIn(t, do(t, h, http.MethodPost, club+"/coaches", url.Values{"name": {"Ann"}}).Body.String(), "/clubs/coach/")
	do(t, h, http.MethodPost, club+"/coaches", url.Values{"name": {"Bob"}})
	page := do(t, h, http.MethodGet, club+"/coaches", nil).Body.String()
	ids := regexp.MustCompile(regexp.QuoteMeta(club)+`/coaches/([^/"]+)/signs-off`).FindAllStringSubmatch(page, -1)
	annID, bobID := ids[0][1], ids[1][1]
	redirected(t, h, club+"/coaches/"+bobID+"/signs-off", url.Values{"on": {""}})
	upload(t, h, club+"/coaches/"+annID+"/qualifications", map[string]string{"qualification": "bg-trampoline-3"}, "certificate", []byte("%PDF-1.4 Ann"))
	join := pathIn(t, do(t, h, http.MethodGet, club+"/members", nil).Body.String(), "/clubs/join/")
	x := withoutQuery(redirected(t, h, join, url.Values{"name": {"X"}}))
	redirected(t, h, x+"/coach", url.Values{"coach": {annID}})
	entry := bucsEntry("")
	sendX := formAction(t, memberCompetitionPage(t, h, x), x+"/competitions/")
	redirected(t, h, sendX, entry)

	// Not sent yet: Ann can't sign off.
	home := do(t, h, http.MethodGet, ann, nil).Body.String()
	if !strings.Contains(home, "your club hasn&#39;t sent you yet") && !strings.Contains(home, "your club hasn't sent you yet") {
		t.Error("Ann sees she hasn't been sent")
	}
	open := strings.ReplaceAll(regexp.MustCompile(`href="(` + regexp.QuoteMeta(ann) + `/members/[^"]+)"`).FindStringSubmatch(home)[1], "&amp;", "&")
	if location := redirected(t, h, open, url.Values{"signed": {"1"}}); !strings.Contains(location, "Nothing+was+changed") {
		t.Errorf("refused: %s", location)
	}

	// The club sends Ann (ticked, as X's coach); Bob isn't offered.
	page = clubCompetitionTab(t, h, club, "/coaches")
	comp := regexp.MustCompile(regexp.QuoteMeta(club) + `/competitions/([^/"]+)/coaches`).FindStringSubmatch(page)
	if comp == nil || !regexp.MustCompile(`value="`+annID+`" checked`).MatchString(page) || strings.Contains(page, `name="coach" value="`+bobID+`"`) {
		t.Fatal("the club's coaches to send: Ann ticked, Bob not offered")
	}
	redirected(t, h, club+"/competitions/"+comp[1]+"/coaches", url.Values{"coach": {annID}})
	if page := clubCompetitionTab(t, h, club, "/coaches"); !strings.Contains(page, "Waiting for approval") {
		t.Error("the club sees Ann waiting")
	}

	// The organiser sees Ann, her certificate and that she meets Level 3, and approves her.
	coaches := do(t, h, http.MethodGet, admin+"/coaches", nil).Body.String()
	cert := regexp.MustCompile(`href="(` + regexp.QuoteMeta(admin) + `/coaches/[^"]+/certificates/[^"]+)"`).FindStringSubmatch(coaches)
	if !strings.Contains(coaches, "UCD") || !strings.Contains(coaches, "British Gymnastics Level 3 Trampoline Coach") || !strings.Contains(coaches, "Trampoline Level 3 ✓") || cert == nil {
		t.Fatalf("the coaches page: %s", coaches)
	}
	if got := do(t, h, http.MethodGet, cert[1], nil); got.Body.String() != "%PDF-1.4 Ann" || got.Header().Get("Content-Type") != "application/pdf" {
		t.Error("the organiser opens the certificate")
	}
	if dash := do(t, h, http.MethodGet, admin, nil).Body.String(); !strings.Contains(dash, "1 waiting") {
		t.Error("the dashboard counts her waiting")
	}
	// A section's badge is its number, with the words for wider screens.
	if page := do(t, h, http.MethodGet, admin+"/history", nil).Body.String(); !strings.Contains(page, `1<span class="comp-badge-word">&nbsp;waiting</span>`) {
		t.Error("every page's menu says a coach is waiting")
	}
	// Approving comes back to her, where it shows.
	if to := redirected(t, h, admin+"/coaches/"+annID, url.Values{"action": {"approve"}}); !strings.HasSuffix(to, "#coach-"+annID) || noticeOf(t, to) != "Approved Ann." {
		t.Errorf("back to Ann: %s", to)
	}
	if page := do(t, h, http.MethodGet, admin+"/coaches", nil).Body.String(); !strings.Contains(page, `class="mb-4 comp-target" id="coach-`+annID+`"`) {
		t.Error("each coach has an anchor")
	}

	// Approved, she signs off; sent, it counts.
	redirected(t, h, open, url.Values{"signed": {"1"}})
	send := regexp.MustCompile(`action="(` + regexp.QuoteMeta(club) + `/competitions/[^"]+/send)"`).FindStringSubmatch(clubEntriesPage(t, h, club))[1]
	redirected(t, h, send, url.Values{"which": {"all"}})
	problems := func() string { // the entry, as the organiser sees it
		dash := do(t, h, http.MethodGet, admin, nil).Body.String()
		e := regexp.MustCompile(`href="(` + regexp.QuoteMeta(admin) + `/entries/[^"?]+)`).FindStringSubmatch(dash)
		if e == nil {
			t.Fatal("X's entry on the dashboard")
		}
		return do(t, h, http.MethodGet, e[1], nil).Body.String()
	}
	if p := problems(); strings.Contains(p, "Waiting for sign-off") || strings.Contains(p, "approved them") {
		t.Error("Ann's sign-off counts")
	}

	// Withdrawn: it doesn't, and says why; Ann sees it.
	redirected(t, h, admin+"/coaches/"+annID, url.Values{"action": {"withdraw"}, "note": {"Certificate out of date"}})
	if p := problems(); !strings.Contains(p, "Waiting for sign-off") || !strings.Contains(html.UnescapeString(p), "hasn't approved them as a coach") || strings.Contains(html.UnescapeString(p), "isn't an approved coach") {
		t.Error("an unapproved coach's sign-off is still waited for, and isn't a problem with the card")
	}
	// Her name opens her page, though she isn't approved now: she's someone
	// at the competition. Its asterisk says she isn't approved.
	if link := regexp.MustCompile(`<a href="([^"]+)">Ann</a>\s*<abbr class="comp-unapproved" title="Not approved to sign off here">\*</abbr>`).FindStringSubmatch(problems()); link == nil {
		t.Error("the coach's name links to their page, with an asterisk")
	} else if page := do(t, h, http.MethodGet, link[1], nil); page.Code != http.StatusOK || !strings.Contains(page.Body.String(), "Ann") {
		t.Errorf("their page opens: %d", page.Code)
	}
	if home := do(t, h, http.MethodGet, ann, nil).Body.String(); !strings.Contains(home, "withdrew your approval") || !strings.Contains(home, "Certificate out of date") {
		t.Error("Ann sees her approval withdrawn, and why")
	}
	// Approved from now on: still not counting; approved with her sign-offs: it counts.
	coaches = do(t, h, http.MethodGet, admin+"/coaches", nil).Body.String()
	if !strings.Contains(coaches, "Approve, with their sign-offs before") || !strings.Contains(coaches, "Approve, sign-offs from now on") {
		t.Error("approving again asks about her sign-offs")
	}
	redirected(t, h, admin+"/coaches/"+annID, url.Values{"action": {"afresh"}})
	if p := problems(); !strings.Contains(p, "approved them") {
		t.Error("only sign-offs from now on")
	}
	// Signing off again counts; withdrawn and approved again with her
	// sign-offs, it still counts.
	redirected(t, h, open, url.Values{"signed": {"1"}})
	redirected(t, h, send, url.Values{"which": {"all"}})
	// Withdrawing isn't asked about: it's put back with Undo, in its notice.
	to := redirected(t, h, admin+"/coaches/"+annID, url.Values{"action": {"withdraw"}})
	if !strings.HasSuffix(to, "&undo=coach-"+annID+"#coach-"+annID) {
		t.Errorf("a withdrawal comes back offering Undo: %s", to)
	}
	page = do(t, h, http.MethodGet, strings.Split(to, "#")[0], nil).Body.String()
	undo := regexp.MustCompile(`comp-sticky-notice" role="status">.*?<form method="post" action="([^"]+)" class="is-inline ml-1"><input type="hidden" name="action" value="approve">\s*<input type="hidden" name="anyway" value="1">\s*<button class="button is-small" type="submit">Undo</button>`).FindStringSubmatch(page)
	if undo == nil || undo[1] != admin+"/coaches/"+annID {
		t.Fatalf("the notice has Undo, approving her again: %s", page)
	}
	redirected(t, h, undo[1], url.Values{"action": {"approve"}, "anyway": {"1"}})
	if p := problems(); strings.Contains(p, "approved them") || strings.Contains(p, "Waiting for sign-off") {
		t.Error("approved again with her sign-offs")
	}

	// Cy is sent with no qualifications: Approve asks first, and approving
	// says so.
	do(t, h, http.MethodPost, club+"/coaches", url.Values{"name": {"Cy"}})
	cy := regexp.MustCompile(regexp.QuoteMeta(club)+`/coaches/([^/"]+)/signs-off`).FindAllStringSubmatch(do(t, h, http.MethodGet, club+"/coaches", nil).Body.String(), -1)[2][1]
	redirected(t, h, club+"/competitions/"+comp[1]+"/coaches", url.Values{"coach": {annID, cy}})
	if page := do(t, h, http.MethodGet, admin+"/coaches", nil).Body.String(); !strings.Contains(page, "No qualifications sent.") || !strings.Contains(page, `asked first">Approve`) {
		t.Errorf("Approve says it asks first for Cy: %s", page)
	}
	// Asked on the page, with the note typed; nothing changes until yes.
	rec := do(t, h, http.MethodPost, admin+"/coaches/"+cy, url.Values{"action": {"approve"}, "note": {"Trusted"}})
	if page := rec.Body.String(); rec.Code != http.StatusOK || !strings.Contains(page, "Approve Cy?") || !strings.Contains(page, "hasn&#39;t sent any qualifications") ||
		!strings.Contains(page, `<input type="hidden" name="note" value="Trusted">`) || !strings.Contains(page, `name="anyway" value="1"`) || strings.Contains(page, "confirm(") {
		t.Fatalf("approving Cy asks first, on the page: %s", page)
	}
	if page := do(t, h, http.MethodGet, admin+"/coaches", nil).Body.String(); strings.Count(page, "Withdraw approval</button>") != 1 {
		t.Error("asking approves no one: only Ann can be withdrawn")
	}
	if to := redirected(t, h, admin+"/coaches/"+cy, url.Values{"action": {"approve"}, "anyway": {"1"}}); noticeOf(t, to) != "Approved Cy, though their club hasn't sent any qualifications." || !strings.HasSuffix(to, "#coach-"+cy) {
		t.Errorf("approving Cy says so: %s", to)
	}

	// Sending with none ticked takes back what was sent: a change, so it's
	// recorded. With nothing sent and none ticked, it's refused, not recorded.
	tickNone := club + "/competitions/" + comp[1] + "/coaches"
	if to := redirected(t, h, tickNone, url.Values{}); noticeOf(t, to) != "Coaches taken back: the organiser no longer has them." {
		t.Errorf("taking the coaches back says so: %s", to)
	}
	if !slices.ContainsFunc(clubHistoryOn(t, h, club), func(e [2]string) bool { return strings.HasPrefix(e[1], "Took back the coaches sent to ") }) {
		t.Error("taking the coaches back is in the club's history")
	}
	// A coach posted who doesn't sign off (Bob) isn't sent: nothing was done.
	if to := redirected(t, h, tickNone, url.Values{"coach": {bobID}}); noticeOf(t, to) != "No coaches sent." {
		t.Errorf("only a coach who doesn't sign off ticked: %s", to)
	}
	before := len(clubHistoryOn(t, h, club))
	if to := redirected(t, h, tickNone, url.Values{}); noticeOf(t, to) != "No coaches sent." {
		t.Errorf("nothing sent, none ticked: %s", to)
	}
	if got := len(clubHistoryOn(t, h, club)); got != before {
		t.Errorf("a refused send isn't recorded: %d entries, was %d", got, before)
	}
}

func TestIndividualCoachPages(t *testing.T) {
	h := competitionServer(t)
	form := newCompetition()
	form.Set("signoff", "1")
	admin := created(t, h, form)
	redirected(t, h, admin+"/approve-coaches", url.Values{"on": {"1"}})
	enter := pathIn(t, do(t, h, http.MethodGet, admin+"/settings", nil).Body.String(), "/competitions/enter/")
	own := withoutQuery(redirected(t, h, enter, bucsEntry("Mary")))

	// Mary's page asks for her coach; until she names one, the sign-off link
	// can't be used.
	page := do(t, h, http.MethodGet, own, nil).Body.String()
	if !strings.Contains(page, "Your coach") || !strings.Contains(page, "Trampoline Level 2") {
		t.Fatal("Mary is asked to name her coach")
	}
	signoff := pathIn(t, page, "/competitions/signoff/")
	if page := do(t, h, http.MethodGet, signoff, nil).Body.String(); !strings.Contains(page, "Mary hasn") || strings.Contains(page, `value="1">Sign off`) {
		t.Error("no sign-off until a coach is named and approved")
	}
	if rec := do(t, h, http.MethodPost, signoff, url.Values{"coach": {"Ann"}, "signed": {"1"}}); rec.Code != http.StatusUnprocessableEntity {
		t.Errorf("refused: %d", rec.Code)
	}

	// She names Ann, with her certificate: waiting.
	rec := upload(t, h, own+"/coach", map[string]string{"name": "Ann", "qualification": "gi-trampoline-2"}, "certificate", []byte("%PDF-1.4 Ann"))
	if location := rec.Header().Get("Location"); !strings.Contains(location, "Sent+Ann+to+the+organiser") {
		t.Fatalf("named: %d %s", rec.Code, location)
	}
	if page := do(t, h, http.MethodGet, own, nil).Body.String(); !strings.Contains(page, "Gymnastics Ireland Level 2 Trampoline Coach") || !strings.Contains(page, "Waiting for approval") {
		t.Error("Mary sees Ann waiting")
	}
	if page := do(t, h, http.MethodGet, signoff, nil).Body.String(); !strings.Contains(page, "Waiting for the organiser to approve Ann") {
		t.Error("the sign-off link says it's waiting")
	}

	// The organiser sees her under Individuals, opens the certificate and approves.
	coaches := do(t, h, http.MethodGet, admin+"/coaches", nil).Body.String()
	cert := regexp.MustCompile(`href="(` + regexp.QuoteMeta(admin) + `/entry-coaches/[^"]+/certificate)"`).FindStringSubmatch(coaches)
	action := regexp.MustCompile(`action="(` + regexp.QuoteMeta(admin) + `/entry-coaches/[^"]+)"`).FindStringSubmatch(coaches)
	if !strings.Contains(coaches, "Gymnasts on their own") || !strings.Contains(coaches, "Ann, coach of Mary") || !strings.Contains(coaches, "Trampoline Level 2 ✓") || cert == nil || action == nil {
		t.Fatalf("the coaches page: %s", coaches)
	}
	if got := do(t, h, http.MethodGet, cert[1], nil); got.Body.String() != "%PDF-1.4 Ann" {
		t.Error("the organiser opens the certificate")
	}
	if dash := do(t, h, http.MethodGet, admin, nil).Body.String(); !strings.Contains(dash, "1 waiting") {
		t.Error("counted waiting")
	}
	redirected(t, h, action[1], url.Values{"action": {"approve"}})

	// Approved: Ann signs off under her own name, and it counts.
	if page := do(t, h, http.MethodGet, signoff, nil).Body.String(); !strings.Contains(page, `value="1">Sign off`) || strings.Contains(page, `name="coach"`) {
		t.Error("Ann signs off, as herself")
	}
	redirected(t, h, signoff, url.Values{"signed": {"1"}})
	entryPage := func() string {
		dash := do(t, h, http.MethodGet, admin, nil).Body.String()
		e := regexp.MustCompile(`href="(` + regexp.QuoteMeta(admin) + `/entries/[^"?]+)`).FindStringSubmatch(dash)
		return do(t, h, http.MethodGet, e[1], nil).Body.String()
	}
	if p := entryPage(); strings.Contains(p, "Waiting for sign-off") || strings.Contains(p, "approved them") || !signedOffBy(t, p, "Ann") {
		t.Error("Ann's sign-off counts")
	}
	// Withdrawn: it doesn't.
	redirected(t, h, action[1], url.Values{"action": {"withdraw"}, "note": {"Wrong certificate"}})
	if p := entryPage(); !strings.Contains(p, "approved them") {
		t.Error("withdrawn: not counted")
	}
	if page := do(t, h, http.MethodGet, own, nil).Body.String(); !strings.Contains(page, "Wrong certificate") {
		t.Error("Mary sees why")
	}
}

// Once the organiser withdraws a coach's approval, the gymnast's, the comp
// sec's and the coaches' pages say what the organiser's do: the sign-off
// doesn't count, and it's another approved coach's to give.
func TestWithdrawnApprovalShowsToTheClub(t *testing.T) {
	h := competitionServer(t)
	form := newCompetition()
	form.Set("signoff", "1")
	admin := created(t, h, form)
	redirected(t, h, admin+"/approve-coaches", url.Values{"on": {"1"}, "level-trampoline": {"2"}})
	ucd := aClub(t, h, admin, "UCD", true, "Xan")
	coach := map[string]string{}
	for _, name := range []string{"Ann", "Bob"} {
		coach[name] = pathIn(t, do(t, h, http.MethodPost, ucd.page+"/coaches", url.Values{"name": {name}}).Body.String(), "/clubs/coach/")
	}
	ids := regexp.MustCompile(regexp.QuoteMeta(ucd.page)+`/coaches/([^/"]+)/signs-off`).FindAllStringSubmatch(do(t, h, http.MethodGet, ucd.page+"/coaches", nil).Body.String(), -1)
	ann, bob := ids[0][1], ids[1][1]
	comp := regexp.MustCompile(regexp.QuoteMeta(ucd.page) + `/competitions/([^/"]+)/coaches`).FindStringSubmatch(clubCompetitionTab(t, h, ucd.page, "/coaches"))[1]
	redirected(t, h, ucd.page+"/competitions/"+comp+"/coaches", url.Values{"coach": {ann, bob}})
	for _, id := range []string{ann, bob} {
		redirected(t, h, admin+"/coaches/"+id, url.Values{"action": {"approve"}, "anyway": {"1"}})
	}
	open := func(name string) string {
		return unescape(regexp.MustCompile(`href="(` + regexp.QuoteMeta(coach[name]) + `/members/[^"]+)"`).FindStringSubmatch(do(t, h, http.MethodGet, coach[name], nil).Body.String())[1])
	}
	redirected(t, h, open("Ann"), url.Values{"signed": {"1"}})

	xan := func() string { return memberCompetitionPage(t, h, ucd.members["Xan"]) }
	pages := func() map[string]string {
		return map[string]string{
			"Xan's page": xan(), "the comp sec's": clubEntriesPage(t, h, ucd.page), "Bob's": do(t, h, http.MethodGet, coach["Bob"], nil).Body.String(),
			"the entry, for Bob": do(t, h, http.MethodGet, open("Bob"), nil).Body.String(),
		}
	}
	for where, page := range pages() {
		if !signedOffBy(t, page, "Ann") {
			t.Errorf("approved, %s says it's signed off", where)
		}
	}

	redirected(t, h, admin+"/coaches/"+ann, url.Values{"action": {"withdraw"}})
	for where, page := range pages() {
		if signedOffBy(t, page, "Ann") || !strings.Contains(page, `<abbr class="comp-unapproved"`) || !said(page, "so it doesn't count") && !said(page, "so their sign-off doesn't count") {
			t.Errorf("withdrawn, %s says it doesn't count: %s", where, page)
		}
	}
	if !said(xan(), "Signed off by Ann, who isn't an approved coach") {
		t.Error("it's among Xan's problems, as when no one has signed")
	}
	if page := do(t, h, http.MethodGet, coach["Ann"], nil).Body.String(); strings.Contains(page, chip(t, views.Done, "Signed off")) || strings.Contains(page, "waiting →") {
		t.Error("Ann sees hers doesn't count, and isn't asked to sign")
	}
	if page := do(t, h, http.MethodGet, coach["Bob"], nil).Body.String(); !said(page, "Sign off the 1 waiting →") {
		t.Error("it's Bob's to sign off now")
	}
	redirected(t, h, open("Bob"), url.Values{"signed": {"1"}})
	for where, page := range pages() {
		// His own list leaves out that it was him.
		if !signedOffBy(t, page, "Bob") && !(where == "Bob's" && strings.Contains(page, chip(t, views.Done, "Signed off"))) {
			t.Errorf("signed off by Bob, %s says so", where)
		}
	}
}
