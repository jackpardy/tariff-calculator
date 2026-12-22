package web

import (
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"
)

// deskBox is the heading of the messages on a recipient's page.
const deskBox = "Messages from the organisers"

// subscribeByEmail asks to hear at a notify page by email, and confirms it
// from the email sent.
func subscribeByEmail(t *testing.T, h http.Handler, mail *fakeMailer, notify, address string) {
	t.Helper()
	mail.sent = nil
	redirected(t, h, notify, url.Values{"email": {address}, "adult": {"1"}, "topic": {"cards"}})
	if len(mail.sent) != 1 {
		t.Fatalf("a link to confirm %s: %+v", address, mail.sent)
	}
	confirm := strings.TrimPrefix(regexp.MustCompile(`https://tariff\.example(/notify/confirm/\S+)`).FindString(mail.sent[0].body), "https://tariff.example")
	do(t, h, http.MethodPost, confirm, nil)
	mail.sent = nil
}

// notifyPageOf is the notify page a page links to, under a path prefix. A
// member's is linked from their page for the competition.
func notifyPageOf(t *testing.T, h http.Handler, page, prefix string) string {
	t.Helper()
	body := ""
	if strings.HasPrefix(page, "/clubs/member/") {
		body = memberCompetitionPage(t, h, page)
	} else if strings.HasPrefix(page, "/clubs/admin/") {
		body = clubEntriesPage(t, h, page)
	} else {
		body = do(t, h, http.MethodGet, page, nil).Body.String()
	}
	found := regexp.MustCompile(regexp.QuoteMeta(prefix) + `/competitions/[^/"]+/notify`).FindString(body)
	if found == "" {
		t.Fatalf("%s links to hearing about changes", page)
	}
	return found
}

// personOnDesk is a person's key in the desk's list of people to pick.
func personOnDesk(t *testing.T, page, name string) string {
	t.Helper()
	m := regexp.MustCompile(`name="person" value="([^"]+)"/?>\s*` + regexp.QuoteMeta(name) + `\s`).FindStringSubmatch(page)
	if m == nil {
		t.Fatalf("%s isn't on the desk's list: %s", name, page)
	}
	return unescape(m[1])
}

// anIndividual enters a gymnast on their own and returns their page.
func anIndividual(t *testing.T, h http.Handler, admin, name string) string {
	t.Helper()
	enter := pathIn(t, do(t, h, http.MethodGet, admin+"/settings", nil).Body.String(), "/competitions/enter/")
	return withoutQuery(redirected(t, h, enter, bucsEntry(name)))
}

// A message to a club reaches its comp sec and members who asked, by email
// at once, and shows on every page of the club, subscribed or not.
func TestDeskMessageToAClub(t *testing.T) {
	h, _, mail := notifyServer(t)
	admin := created(t, h, newCompetition())
	ucd := aClub(t, h, admin, "UCD", true, "Ann", "Bea")
	club, members := ucd.page, ucd.members
	subscribeByEmail(t, h, mail, notifyPageOf(t, h, members["Ann"], members["Ann"]), "ann@example.com")
	subscribeByEmail(t, h, mail, notifyPageOf(t, h, club, club), "ucd@example.com")

	desk := admin + "/desk"
	page := do(t, h, http.MethodGet, desk, nil).Body.String()
	clubID := regexp.MustCompile(`<option value="([^"]+)"[^>]*>UCD</option>`).FindStringSubmatch(page)
	if clubID == nil || !strings.Contains(page, "Nothing sent yet") {
		t.Fatalf("the desk lists the club: %s", page)
	}
	if section, item := menuCurrent(page); section != "On the day" || item != "Desk messages" {
		t.Errorf("the desk's menu shows it as the current page: %q, %q", section, item)
	}

	// Nothing to say, or no one to say it to: nothing is sent.
	for _, form := range []url.Values{
		{"to": {"club"}, "club": {clubID[1]}, "text": {"  "}},
		{"to": {"club"}, "club": {"nonsense"}, "text": {"Hello"}},
		{"to": {"people"}, "text": {"Hello"}},
		{"to": {"officials"}, "text": {"Hello"}},
		{"to": {"flight"}, "flight": {"0|Panel 1|BUCS L3||0"}, "text": {"Hello"}},
		{"to": {"panel"}, "panel": {"0|Panel 1"}, "text": {"Hello"}},
		{"text": {"Hello"}},
		{"to": {"club"}, "club": {clubID[1]}, "text": {strings.Repeat("a", 501)}},
	} {
		if to := redirected(t, h, desk, form); !strings.Contains(to, "Nothing+was+sent") {
			t.Errorf("%v: %s", form, to)
		}
	}
	if len(mail.sent) != 0 {
		t.Fatalf("nothing was sent: %+v", mail.sent)
	}

	to := redirected(t, h, desk, url.Values{"to": {"club"}, "club": {clubID[1]}, "text": {"Warm-up is moved to hall 2"}})
	if !strings.Contains(to, "Sent+to+UCD") || !strings.Contains(to, "2+by+email") {
		t.Errorf("the notice: %s", to)
	}
	// At once, with no wait and no Notify now.
	if len(mail.sent) != 2 {
		t.Fatalf("both addresses are emailed at once: %+v", mail.sent)
	}
	got := map[string]sentEmail{}
	for _, e := range mail.sent {
		got[e.to] = e
	}
	ann := got["ann@example.com"]
	if ann.subject != "Message from the organisers of Student Open" || !strings.HasPrefix(ann.body, "Warm-up is moved to hall 2\n") ||
		!strings.Contains(ann.body, "https://tariff.example/competitions") || strings.Contains(ann.body, members["Ann"]) || !strings.Contains(ann.body, "/notify/off/") || !strings.Contains(ann.headers["List-Unsubscribe"], "/notify/off/") {
		t.Errorf("Ann's email: %+v", ann)
	}
	if body := got["ucd@example.com"].body; !strings.Contains(body, "https://tariff.example/competitions") || strings.Contains(body, club) {
		t.Errorf("the comp sec's email: %+v", got["ucd@example.com"])
	}

	// Every member and the club see it on their pages, subscribed or not.
	for name, m := range members {
		day := regexp.MustCompile(`/competitions/[^/"]+/day`).FindString(memberCompetitionPage(t, h, m))
		if list := do(t, h, http.MethodGet, m, nil).Body.String(); !strings.Contains(list, "Message from the organisers") {
			t.Errorf("%s's list of competitions says there is a message", name)
		}
		for _, p := range []string{m + strings.TrimSuffix(day, "/day"), m + day} {
			if body := do(t, h, http.MethodGet, p, nil).Body.String(); !strings.Contains(body, deskBox) || !strings.Contains(body, "Warm-up is moved to hall 2") {
				t.Errorf("%s's page %s shows the message: %s", name, p, body)
			}
		}
	}
	if body := clubEntriesPage(t, h, club); !strings.Contains(body, deskBox) || !strings.Contains(body, "Warm-up is moved to hall 2") {
		t.Error("the club's page shows the message")
	}

	// The desk lists it, with how many were told, and the history has it.
	page = do(t, h, http.MethodGet, desk, nil).Body.String()
	if !strings.Contains(page, "Warm-up is moved to hall 2") || !strings.Contains(page, "to UCD") || !strings.Contains(page, "told 0 by push, 2 by email") {
		t.Errorf("the desk lists what was sent: %s", page)
	}
	if history := do(t, h, http.MethodGet, admin+"/history", nil).Body.String(); !strings.Contains(history, "Sent a message to UCD") {
		t.Errorf("the history: %s", history)
	}

	// A message to one member reaches them and the comp sec (once each), not the other member.
	mail.sent = nil
	redirected(t, h, desk, url.Values{"to": {"people"}, "person": {personOnDesk(t, page, "Ann")}, "text": {"Your coach is looking for you"}})
	if len(mail.sent) != 2 {
		t.Errorf("Ann and the comp sec: %+v", mail.sent)
	}
	if body := memberCompetitionPage(t, h, members["Bea"]); strings.Contains(body, "Your coach is looking for you") {
		t.Error("Bea isn't shown what is for Ann")
	}
	if body := clubEntriesPage(t, h, club); !strings.Contains(body, "Your coach is looking for you") {
		t.Error("the club is shown what is for its member")
	}
}

// A message to everyone asks first, saying how many, reaches each club, each
// gymnast on their own and each official once, and can go up on the venue
// screen too.
func TestDeskMessageToEveryone(t *testing.T) {
	h, _, mail := notifyServer(t)
	admin := created(t, h, newCompetition())
	desk := admin + "/desk"
	everyone := regexp.MustCompile(`name="to" value="everyone"[^>]*>`)
	club := regexp.MustCompile(`name="to" value="club"[^>]*>`)
	if page := do(t, h, http.MethodGet, desk, nil).Body.String(); !strings.Contains(everyone.FindString(page), "disabled") {
		t.Errorf("no one to send to yet: %s", everyone.FindString(page))
	}
	if to := redirected(t, h, desk, url.Values{"to": {"everyone"}, "text": {"Hello"}}); !strings.Contains(to, "Nothing+was+sent") {
		t.Errorf("sending to no one: %s", to)
	}
	ucd := aClub(t, h, admin, "UCD", true, "Ann", "Bea")
	trinity := aClub(t, h, admin, "Trinity", true, "Cal")
	dee := anIndividual(t, h, admin, "Dee Ryan")
	redirected(t, h, admin+"/officials/add", url.Values{"name": {"Grace"}, "judge-trampoline": {"1"}})
	subscribeByEmail(t, h, mail, notifyPageOf(t, h, ucd.members["Ann"], ucd.members["Ann"]), "ann@example.com")
	subscribeByEmail(t, h, mail, notifyPageOf(t, h, ucd.page, ucd.page), "ucd@example.com")
	subscribeByEmail(t, h, mail, notifyPageOf(t, h, trinity.page, trinity.page), "trinity@example.com")
	subscribeByEmail(t, h, mail, dee+"/notify", "dee@example.com")

	// Offered first, but not the one chosen to start with, and says how many.
	page := do(t, h, http.MethodGet, desk, nil).Body.String()
	if a, b := strings.Index(page, "Everyone: every club, coach, gymnast and official"), strings.Index(page, "A club: its competition secretary"); a < 0 || b < a {
		t.Errorf("Everyone comes first")
	}
	if strings.Contains(everyone.FindString(page), "checked") || !strings.Contains(club.FindString(page), "checked") {
		t.Errorf("A club is chosen to start with: %s %s", everyone.FindString(page), club.FindString(page))
	}
	const howMany = "it goes to 2 clubs and 1 gymnast on their own."
	if !strings.Contains(page, "You&#39;ll be asked first: "+howMany) && !strings.Contains(page, "You'll be asked first: "+howMany) {
		t.Errorf("the button says how many: %s", page)
	}

	// Too long for the screen: said before anything is sent, keeping what was typed.
	long := strings.Repeat("Lunch is later. ", 12)
	for _, anyway := range []string{"", "1"} {
		rec := do(t, h, http.MethodPost, desk, url.Values{"to": {"everyone"}, "text": {long}, "screen": {"1"}, "anyway": {anyway}})
		body := unescape(rec.Body.String())
		if rec.Code != http.StatusOK || !strings.Contains(body, "The venue screen takes up to 160 characters and this is 191") || !strings.Contains(body, "Nothing was sent.") || !strings.Contains(body, strings.TrimSpace(long)+"</textarea>") {
			t.Fatalf("too long for the screen: %d %s", rec.Code, body)
		}
	}
	// Without the screen it isn't too long: it asks, and sends nothing yet.
	rec := do(t, h, http.MethodPost, desk, url.Values{"to": {"everyone"}, "text": {long}})
	if body := unescape(rec.Body.String()); rec.Code != http.StatusOK || !strings.Contains(body, "Send to everyone?") || !strings.Contains(body, "It goes to 2 clubs and 1 gymnast on their own.") || strings.Contains(body, "venue screen for") {
		t.Fatalf("asks first: %d %s", rec.Code, body)
	}
	form := url.Values{"to": {"everyone"}, "text": {"Lunch is extended by 15 minutes."}, "screen": {"1"}}
	body := unescape(do(t, h, http.MethodPost, desk, form).Body.String())
	if !strings.Contains(body, "It also shows on the venue screen for 15 minutes.") || !strings.Contains(body, `name="anyway" value="1"`) || !strings.Contains(body, `name="screen" value="1"`) {
		t.Fatalf("asks first, with the screen: %s", body)
	}
	page = do(t, h, http.MethodGet, desk, nil).Body.String()
	if len(mail.sent) != 0 || !strings.Contains(page, "Nothing sent yet") || strings.Contains(page, "Up since") {
		t.Fatalf("nothing is sent or shown by asking: %+v", mail.sent)
	}
	if history := do(t, h, http.MethodGet, admin+"/history", nil).Body.String(); strings.Contains(history, "Everyone") {
		t.Errorf("asking isn't recorded: %s", history)
	}

	form.Set("anyway", "1")
	to := redirected(t, h, desk, form)
	if !strings.Contains(to, "Sent+to+Everyone") || !strings.Contains(to, "venue+screen") {
		t.Errorf("the notice: %s", to)
	}
	var told []string
	for _, e := range mail.sent {
		told = append(told, e.to)
	}
	slices.Sort(told)
	if want := []string{"ann@example.com", "dee@example.com", "trinity@example.com", "ucd@example.com"}; !slices.Equal(told, want) {
		t.Errorf("each once: %v", told)
	}
	for _, p := range []string{dee, ucd.members["Bea"], trinity.members["Cal"]} {
		body := do(t, h, http.MethodGet, p, nil).Body.String()
		if strings.HasPrefix(p, "/clubs/member/") {
			body = memberCompetitionPage(t, h, p)
		}
		if !strings.Contains(body, "Lunch is extended by 15 minutes.") {
			t.Errorf("%s shows it: %s", p, body)
		}
	}
	page = do(t, h, http.MethodGet, desk, nil).Body.String()
	if !strings.Contains(page, "to Everyone") || !strings.Contains(page, "Up since") || strings.Count(page, "Lunch is extended by 15 minutes.") != 2 {
		t.Errorf("sent, and on the screen: %s", page)
	}
	if history := do(t, h, http.MethodGet, admin+"/history", nil).Body.String(); !strings.Contains(history, "Sent a message to Everyone, and put it up on the venue screen") {
		t.Errorf("the history: %s", history)
	}

	// Only a message to everyone goes on the screen: others may be about one person.
	clubID := regexp.MustCompile(`<option value="([^"]+)"[^>]*>UCD</option>`).FindStringSubmatch(page)
	redirected(t, h, desk, url.Values{"to": {"club"}, "club": {clubID[1]}, "text": {"Ann, come here"}, "screen": {"1"}})
	if page := do(t, h, http.MethodGet, desk, nil).Body.String(); strings.Count(page, "Ann, come here") != 1 {
		t.Errorf("a club's message isn't on the screen: %s", page)
	}
}

// Everyone in a flight is told by push, and sees it on their entry page.
func TestDeskMessageToAFlight(t *testing.T) {
	h, p, _ := notifyServer(t)
	service := &fakePushService{status: http.StatusCreated}
	p.notify.http = &http.Client{Transport: service}
	admin := created(t, h, newCompetition())
	ann, bea := anIndividual(t, h, admin, "Ann Ryan"), anIndividual(t, h, admin, "Bea Walsh")

	// Ann's phone.
	ua, _ := ecdh.P256().GenerateKey(rand.Reader)
	auth := make([]byte, 16)
	rand.Read(auth)
	redirected(t, h, ann+"/notify", url.Values{"action": {"push"}, "endpoint": {"https://fcm.googleapis.com/fcm/send/ann"},
		"p256dh": {base64.RawURLEncoding.EncodeToString(ua.PublicKey().Bytes())}, "auth": {base64.RawURLEncoding.EncodeToString(auth)}, "topic": {"duties"}})

	desk := admin + "/desk"
	if page := do(t, h, http.MethodGet, desk, nil).Body.String(); !strings.Contains(page, "publish the timetable first") {
		t.Error("flights wait for the timetable")
	}
	redirected(t, h, admin+"/timetable/plan", url.Values{})
	redirected(t, h, admin+"/timetable/publish", url.Values{"action": {"publish"}})
	page := do(t, h, http.MethodGet, desk, nil).Body.String()
	// The first flight not finished is chosen to start with.
	flight := regexp.MustCompile(`<option value="([0-9a-f]{16})" selected>`).FindStringSubmatch(page)
	if flight == nil || !strings.Contains(page, "<optgroup") {
		t.Fatalf("the published flights, by day and area, the first chosen: %s", page)
	}

	to := redirected(t, h, desk, url.Values{"to": {"flight"}, "flight": {unescape(flight[1])}, "text": {"Your flight starts in 10 minutes"}})
	if !strings.Contains(to, "1+by+push") {
		t.Errorf("the notice: %s", to)
	}
	if len(service.got) != 1 {
		t.Fatalf("one push, at once: %d", len(service.got))
	}
	var m pushMessage
	if err := json.Unmarshal(openPush(t, ua, auth, service.bodies[0]), &m); err != nil {
		t.Fatal(err)
	}
	if m.Title != "Student Open" || m.Body != "Your flight starts in 10 minutes" || m.URL != "https://tariff.example/competitions" {
		t.Errorf("the push: %+v", m)
	}
	// Bea hasn't asked to hear, but is in the flight: she sees it.
	for _, own := range []string{ann, bea, ann + "/day", bea + "/day"} {
		if body := do(t, h, http.MethodGet, own, nil).Body.String(); !strings.Contains(body, deskBox) || !strings.Contains(body, "Your flight starts in 10 minutes") {
			t.Errorf("%s shows the message: %s", own, body)
		}
	}
	if page := do(t, h, http.MethodGet, desk, nil).Body.String(); !strings.Contains(page, "told 1 by push, 0 by email") {
		t.Errorf("the desk says how many were told: %s", page)
	}

	// A phone that's gone is dropped.
	service.status = http.StatusGone
	redirected(t, h, desk, url.Values{"to": {"flight"}, "flight": {unescape(flight[1])}, "text": {"Again"}})
	if page := do(t, h, http.MethodGet, ann+"/notify", nil).Body.String(); strings.Contains(page, "A phone or browser added") {
		t.Error("a gone phone is dropped")
	}
}

// Asking someone to come to the desk says so in the subject, and is in the history.
func TestDeskCome(t *testing.T) {
	h, _, mail := notifyServer(t)
	admin := created(t, h, newCompetition())
	ann, bea := anIndividual(t, h, admin, "Ann Ryan"), anIndividual(t, h, admin, "Bea Walsh")
	subscribeByEmail(t, h, mail, ann+"/notify", "ann@example.com")
	subscribeByEmail(t, h, mail, bea+"/notify", "bea@example.com")

	desk := admin + "/desk"
	page := do(t, h, http.MethodGet, desk, nil).Body.String()
	key := personOnDesk(t, page, "Ann Ryan")
	if !strings.HasPrefix(key, "i:") || key == personOnDesk(t, page, "Bea Walsh") {
		t.Errorf("an individual is picked as a person: %s", key)
	}
	redirected(t, h, desk, url.Values{"to": {"people"}, "person": {key}, "come": {"1"}})
	if len(mail.sent) != 1 || mail.sent[0].to != "ann@example.com" {
		t.Fatalf("only Ann: %+v", mail.sent)
	}
	e := mail.sent[0]
	if e.subject != "Please come to the organisers' desk · Student Open" || !strings.HasPrefix(e.body, "Please come to the organisers' desk.\n") {
		t.Errorf("the email: %+v", e)
	}
	mail.sent = nil
	redirected(t, h, desk, url.Values{"to": {"people"}, "person": {key}, "come": {"1"}, "text": {"Your coach is waiting"}})
	if len(mail.sent) != 1 || !strings.HasPrefix(mail.sent[0].body, "Please come to the organisers' desk. Your coach is waiting\n") {
		t.Errorf("the request, then the text: %+v", mail.sent)
	}

	if body := do(t, h, http.MethodGet, ann, nil).Body.String(); !strings.Contains(body, "Please come to the organisers&#39; desk. Your coach is waiting") {
		t.Errorf("Ann sees it: %s", body)
	}
	if body := do(t, h, http.MethodGet, bea, nil).Body.String(); strings.Contains(body, deskBox) {
		t.Error("Bea doesn't")
	}
	if history := do(t, h, http.MethodGet, admin+"/history", nil).Body.String(); !strings.Contains(history, "Called Ann Ryan to the desk") {
		t.Errorf("the history: %s", history)
	}

	// Several people are counted in the history.
	redirected(t, h, desk, url.Values{"to": {"people"}, "person": {key, personOnDesk(t, page, "Bea Walsh")}, "text": {"Both of you"}})
	if history := do(t, h, http.MethodGet, admin+"/history", nil).Body.String(); !strings.Contains(history, "Sent a message to 2 people") {
		t.Errorf("the history: %s", history)
	}
}

// Who can use the desk: chairs and timetable links, not cards links.
func TestDeskLinks(t *testing.T) {
	h, _, _ := notifyServer(t)
	admin := created(t, h, newCompetition())
	anIndividual(t, h, admin, "Ann Ryan")
	cards := madeLink(t, h, admin, "Difficulty judges", "cards")
	chair := madeLink(t, h, admin, "Chairs", "chair")
	table := madeLink(t, h, admin, "Timetable", "timetable")
	co := madeLink(t, h, admin, "Co-organiser", "everything")

	form := url.Values{"to": {"people"}, "person": {personOnDesk(t, do(t, h, http.MethodGet, admin+"/desk", nil).Body.String(), "Ann Ryan")}, "come": {"1"}}
	if rec := do(t, h, http.MethodGet, cards+"/desk", nil); rec.Code != http.StatusForbidden {
		t.Errorf("a cards link can't see the desk: %d", rec.Code)
	}
	if rec := do(t, h, http.MethodPost, cards+"/desk", form); rec.Code != http.StatusForbidden {
		t.Errorf("a cards link can't send: %d", rec.Code)
	}
	if page := do(t, h, http.MethodGet, cards, nil).Body.String(); strings.Contains(page, ">Desk messages<") {
		t.Error("a cards link isn't offered the desk")
	}
	for _, link := range []string{chair, table, co, admin} {
		if rec := do(t, h, http.MethodGet, link+"/desk", nil); rec.Code != http.StatusOK {
			t.Errorf("%s sees the desk: %d", link, rec.Code)
		}
		if page := do(t, h, http.MethodGet, link+"/desk", nil).Body.String(); !strings.Contains(page, ">Desk messages") {
			t.Errorf("%s is offered the desk", link)
		}
	}
	redirected(t, h, chair+"/desk", form)
	if !historyHas(t, h, admin, "Chairs", "Called Ann Ryan to the desk") {
		t.Error("the chair is in the history")
	}
	// A message that wasn't sent isn't in the history.
	redirected(t, h, table+"/desk", url.Values{"to": {"people"}, "text": {"Nobody"}})
	if strings.Contains(do(t, h, http.MethodGet, admin+"/history", nil).Body.String(), "Sent a message to") {
		t.Error("nothing sent, nothing recorded")
	}

	// The On the day page links to the desk once the timetable is published.
	redirected(t, h, admin+"/timetable/plan", url.Values{})
	redirected(t, h, admin+"/timetable/publish", url.Values{"action": {"publish"}})
	if page := dayAll(t, h, chair+"/day"); !strings.Contains(page, `href="`+chair+`/desk"`) {
		t.Error("the day page links to the desk")
	}
	if page := dayAll(t, h, cards+"/day"); strings.Contains(page, "/desk") {
		t.Error("a cards link has no desk")
	}
}

// A coach hears about the members they coach, and about their club.
func TestDeskToACoach(t *testing.T) {
	h, _, mail := notifyServer(t)
	admin := created(t, h, newCompetition())
	ucd := aClub(t, h, admin, "UCD", true, "Ann", "Bea")
	club, members := ucd.page, ucd.members
	bob := pathIn(t, do(t, h, http.MethodPost, club+"/coaches", url.Values{"name": {"Bob"}}).Body.String(), "/clubs/coach/")
	bobID := regexp.MustCompile(`<option value="([^"]+)"[^>]*>Bob</option>`).FindStringSubmatch(do(t, h, http.MethodGet, members["Ann"]+"/details", nil).Body.String())[1]
	redirected(t, h, members["Ann"]+"/coach", url.Values{"coach": {bobID}})
	subscribeByEmail(t, h, mail, notifyPageOf(t, h, bob, bob), "bob@example.com")

	desk := admin + "/desk"
	page := do(t, h, http.MethodGet, desk, nil).Body.String()
	redirected(t, h, desk, url.Values{"to": {"people"}, "person": {personOnDesk(t, page, "Bea")}, "text": {"For Bea"}})
	if len(mail.sent) != 0 {
		t.Errorf("Bea isn't Bob's: %+v", mail.sent)
	}
	if strings.Contains(do(t, h, http.MethodGet, bob, nil).Body.String(), "For Bea") {
		t.Error("Bob isn't shown what is for Bea")
	}
	redirected(t, h, desk, url.Values{"to": {"people"}, "person": {personOnDesk(t, page, "Ann")}, "text": {"For Ann"}})
	if len(mail.sent) != 1 || mail.sent[0].to != "bob@example.com" || strings.Contains(mail.sent[0].body, bob) {
		t.Errorf("Ann is Bob's: %+v", mail.sent)
	}
	if body := do(t, h, http.MethodGet, bob, nil).Body.String(); !strings.Contains(body, deskBox) || !strings.Contains(body, "<strong>For Ann:</strong>") {
		t.Errorf("Bob is shown what is for Ann: %s", body)
	}
	if !strings.HasPrefix(mail.sent[0].body, "For Ann: For Ann\n") {
		t.Errorf("Bob's email says who it's for: %q", mail.sent[0].body)
	}
	// On the club's page, and not on Ann's own.
	if body := clubCompetitionTab(t, h, club, ""); !strings.Contains(body, "<strong>For Bea:</strong>") || !strings.Contains(body, "<strong>For Ann:</strong>") {
		t.Errorf("the club sees who each is for: %s", body)
	}
	if body := memberCompetitionPage(t, h, members["Ann"]); !strings.Contains(body, "For Ann") || strings.Contains(body, "<strong>For Ann:</strong>") {
		t.Errorf("Ann isn't told it's for her: %s", body)
	}
	mail.sent = nil
	clubID := regexp.MustCompile(`<option value="([^"]+)"[^>]*>UCD</option>`).FindStringSubmatch(page)[1]
	redirected(t, h, desk, url.Values{"to": {"club"}, "club": {clubID}, "text": {"For the club"}})
	if len(mail.sent) != 1 || mail.sent[0].to != "bob@example.com" || !strings.HasPrefix(mail.sent[0].body, "For the club\n") {
		t.Errorf("a club's coaches hear what is sent to it, for all of it: %+v", mail.sent)
	}
}

// Officials, all or one panel's, are told, and see it on their page.
func TestDeskToOfficials(t *testing.T) {
	h, _, mail := notifyServer(t)
	form := newCompetition()
	form.Set("tumbling", "Novice")
	admin := created(t, h, form)
	officials := admin + "/officials"
	redirected(t, h, officials+"/settings", url.Values{
		"panel-trampoline-chair": {"1"}, "panel-trampoline-execution": {"2"}, "panel-trampoline-difficulty": {"0"}, "panel-trampoline-recorder": {"0"}, "panel-trampoline-marshal": {"0"},
		"panel-tumbling-chair": {"1"}, "panel-tumbling-execution": {"1"}, "panel-tumbling-difficulty": {"0"}, "panel-tumbling-recorder": {"0"}, "panel-tumbling-marshal": {"0"}})
	redirected(t, h, officials+"/add", url.Values{"name": {"Mary"}, "judge-trampoline": {"1"}, "chair-trampoline": {""}})
	redirected(t, h, officials+"/add", url.Values{"name": {"Tom"}, "judge-trampoline": {"1"}})
	eve := anIndividual(t, h, admin, "Eve")
	enter := pathIn(t, do(t, h, http.MethodGet, admin+"/settings", nil).Body.String(), "/competitions/enter/")
	// Dara competes in tumbling and judges trampoline.
	dara := withoutQuery(redirected(t, h, enter, url.Values{"gymnast": {"Dara"}, "discipline": {"tumbling"}, "level": {"Novice"}}))
	redirected(t, h, dara+"/offer", url.Values{"judge-trampoline": {"1"}})
	subscribeByEmail(t, h, mail, dara+"/notify", "dara@example.com")
	subscribeByEmail(t, h, mail, eve+"/notify", "eve@example.com")

	desk := admin + "/desk"
	page := do(t, h, http.MethodGet, desk, nil).Body.String()
	if strings.Contains(page, `name="panel"`) {
		t.Error("no panels before the timetable")
	}
	for _, name := range []string{"Mary", "Tom", "Dara", "Eve"} {
		personOnDesk(t, page, name)
	}
	if got := deskPeople(t, page); got["Mary"] != "official" || got["Tom"] != "official" || got["Eve"] != "gymnast" || got["Dara"] != "gymnast · official" {
		t.Errorf("each person says what they are: %q", got)
	}

	tt := admin + "/timetable"
	redirected(t, h, tt+"/setup/rules", url.Values{"add": {"1"}, "kind": {"before"}, "must": {"1"}, "event": {"Tumbling Novice"}, "event2": {"BUCS L3"}})
	redirected(t, h, tt+"/plan", url.Values{})
	redirected(t, h, tt+"/publish", url.Values{"action": {"publish"}})

	// All officials: Dara is told; Eve, who only competes, is not.
	to := redirected(t, h, desk, url.Values{"to": {"officials"}, "text": {"Judges' briefing at 9"}})
	if !strings.Contains(to, "Sent+to+All+officials") || len(mail.sent) != 1 || mail.sent[0].to != "dara@example.com" {
		t.Errorf("all officials: %s %+v", to, mail.sent)
	}
	if body := do(t, h, http.MethodGet, dara, nil).Body.String(); !strings.Contains(body, "Judges&#39; briefing at 9") {
		t.Errorf("Dara sees it: %s", body)
	}
	if body := do(t, h, http.MethodGet, eve, nil).Body.String(); strings.Contains(body, "briefing") {
		t.Error("Eve isn't an official")
	}

	// One panel's officials, on a day.
	mail.sent = nil
	page = do(t, h, http.MethodGet, desk, nil).Body.String()
	panel := regexp.MustCompile(`<select name="panel"[^>]*>\s*<option value="([^"]+)">([^<]+)</option>`).FindStringSubmatch(page)
	if panel == nil {
		t.Fatalf("a panel with officials is offered: %s", page)
	}
	redirected(t, h, desk, url.Values{"to": {"panel"}, "panel": {unescape(panel[1])}, "text": {"Panel check"}, "come": {"1"}})
	if len(mail.sent) != 1 || mail.sent[0].to != "dara@example.com" || !strings.HasPrefix(mail.sent[0].subject, "Please come to the organisers' desk") {
		t.Errorf("Dara is on the panel: %+v", mail.sent)
	}
	if history := unescape(do(t, h, http.MethodGet, admin+"/history", nil).Body.String()); !strings.Contains(history, "Called "+unescape(panel[2])+" to the desk") {
		t.Errorf("the history names the panel: %s", history)
	}

	// A flight: its gymnasts, its officials, or both. Eve competes in BUCS
	// L3; Dara judges it.
	page = do(t, h, http.MethodGet, desk, nil).Body.String()
	flight := regexp.MustCompile(`<option value="([^"]+)"[^>]*>[^<]*BUCS L3[^<]*</option>`).FindStringSubmatch(page)
	if flight == nil {
		t.Fatalf("BUCS L3's flight is offered: %s", page)
	}
	key := unescape(flight[1])
	send := func(extra url.Values) (string, []string) {
		t.Helper()
		mail.sent = nil
		form := url.Values{"to": {"flight"}, "flight": {key}, "flightChoice": {"1"}, "text": {"Flight news"}}
		for k, v := range extra {
			form[k] = v
		}
		to := redirected(t, h, desk, form)
		var told []string
		for _, m := range mail.sent {
			told = append(told, m.to)
		}
		slices.Sort(told)
		return to, told
	}
	if to, told := send(url.Values{"flightOfficials": {"1"}}); !strings.Contains(to, "officials") || strings.Join(told, " ") != "dara@example.com" {
		t.Errorf("its officials: %s %v", to, told)
	}
	if _, told := send(url.Values{"flightGymnasts": {"1"}}); strings.Join(told, " ") != "eve@example.com" {
		t.Errorf("its gymnasts: %v", told)
	}
	if _, told := send(url.Values{"flightGymnasts": {"1"}, "flightOfficials": {"1"}}); strings.Join(told, " ") != "dara@example.com eve@example.com" {
		t.Errorf("both: %v", told)
	}
	if to, _ := send(nil); !strings.Contains(to, "Nothing+was+sent") {
		t.Errorf("neither ticked: %s", to)
	}
}

func TestDeskWhen(t *testing.T) {
	at := time.Date(2027, 2, 27, 10, 42, 0, 0, local)
	for ago, want := range map[time.Duration]string{
		30 * time.Second: "Sat 27 Feb, 10:42 · just now",
		12 * time.Minute: "Sat 27 Feb, 10:42 · 12 min ago",
		90 * time.Minute: "Sat 27 Feb, 10:42 · 1 hour ago",
		5 * time.Hour:    "Sat 27 Feb, 10:42 · 5 hours ago",
		48 * time.Hour:   "Sat 27 Feb, 10:42",
	} {
		if got := deskWhen(at, at.Add(ago)); got != want {
			t.Errorf("%v later: %q, want %q", ago, got, want)
		}
	}
}
