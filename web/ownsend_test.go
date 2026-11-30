package web

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
)

// A member's own send (the club lets members send entries) sends their entry,
// and their own offer, but not other members' offers to judge or help.
func TestOwnSendLeavesOthersOffers(t *testing.T) {
	s := newUnsentShop(t)
	h := s.h
	zoeOffer := formAction(t, memberCompetitionPage(t, h, s.zoe), s.zoe+"/competitions/") + "/offer"
	redirected(t, h, zoeOffer, url.Values{"judge-trampoline": {"1"}})
	redirected(t, h, s.club+"/member-sends", url.Values{"entries": {"1"}})
	notice := noticeOf(t, redirected(t, h, formAction(t, memberCompetitionPage(t, h, s.hal), s.hal+"/competitions/"), bucsEntry("")))
	if !strings.Contains(notice, "Entry saved and sent") {
		t.Fatalf("Hal's save: %q", notice)
	}
	if off := do(t, h, http.MethodGet, s.admin+"/officials", nil).Body.String(); strings.Contains(off, "Zoe") {
		t.Error("Hal sending his own entry sent Zoe's offer to the organiser")
	}
}
