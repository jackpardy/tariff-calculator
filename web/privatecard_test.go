package web

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
)

// While a competition is private, going live comes first on its entries page,
// saying what private means now; once live it's gone.
func TestPrivateCard(t *testing.T) {
	h := competitionServer(t)
	form := newCompetition()
	form.Set("opens", "later")
	admin := created(t, h, form)
	dashboard := func() string { return unescape(do(t, h, http.MethodGet, admin, nil).Body.String()) }

	page := dashboard()
	card, empty := strings.Index(page, "Private: nobody can enter yet."), strings.Index(page, "Clubs can open their link now, but can only send entries once you're live.")
	if card < 0 || empty < card || strings.Index(page, "Club link") < card {
		t.Errorf("a new competition says it's private first: %d %d", card, empty)
	}

	redirected(t, h, admin+"/live", url.Values{"opens": {"at"}, "liveDate": {"2030-01-05"}, "liveTime": {"09:00"}})
	if page = dashboard(); !strings.Contains(page, "Private: nobody can enter yet.</strong> It goes live Saturday 5 January 2030, 09:00.") {
		t.Error("due to go live, it says when")
	}

	redirected(t, h, admin+"/live", url.Values{"opens": {"now"}})
	if page = dashboard(); strings.Contains(page, "comp-live") || strings.Contains(page, "once you're live") {
		t.Error("live, there's nothing to say")
	}

	enter := pathIn(t, do(t, h, http.MethodGet, admin+"/settings", nil).Body.String(), "/competitions/enter/")
	redirected(t, h, enter, url.Values{
		"gymnast": {"C. Ryan"}, "level": {"BUCS L3"}, "ex1Option": {"builtin:bucs-l3-option-1"},
		"ex2Option": {"builtin:bucs-l3-second"}, "ex2Skills": {voluntary},
	})
	redirected(t, h, admin+"/live", url.Values{"opens": {"private"}})
	if page = dashboard(); !strings.Contains(page, "Paused: nobody can send or change entries.") || strings.Contains(page, "nobody can enter yet") {
		t.Error("with entries made, private is paused")
	}
}
