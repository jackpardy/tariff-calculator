package store

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"tariffCalculator/competitions"
)

// everyRow is every row of every table, as text, to see that nothing changed:
// but for the tables left out, and the columns of competitions left out.
func everyRow(t *testing.T, s *Store, without ...string) map[string][]string {
	t.Helper()
	tables, err := s.db.QueryContext(ctx, `SELECT name FROM sqlite_master WHERE type = 'table' AND name NOT LIKE 'sqlite%'`)
	must(t, err)
	var names []string
	for tables.Next() {
		var n string
		must(t, tables.Scan(&n))
		if !slices.Contains(without, n) {
			names = append(names, n)
		}
	}
	tables.Close()
	out := map[string][]string{}
	for _, n := range names {
		rows, err := s.db.QueryContext(ctx, `SELECT * FROM `+n)
		must(t, err)
		cols, err := rows.Columns()
		must(t, err)
		for rows.Next() {
			vals := make([]any, len(cols))
			ptrs := make([]any, len(cols))
			for i := range vals {
				ptrs[i] = &vals[i]
			}
			must(t, rows.Scan(ptrs...))
			var b strings.Builder
			for i, c := range cols {
				if !slices.Contains(without, n+"."+c) {
					fmt.Fprintf(&b, "%s=%v|", c, vals[i])
				}
			}
			out[n] = append(out[n], b.String())
		}
		rows.Close()
		slices.Sort(out[n])
	}
	return out
}

// sameRows fails with each table that differs.
func sameRows(t *testing.T, what string, before, after map[string][]string) {
	t.Helper()
	for n := range before {
		if !slices.Equal(before[n], after[n]) {
			t.Errorf("%s: %s changed:\n%v\n%v", what, n, before[n], after[n])
		}
	}
	for n := range after {
		if _, ok := before[n]; !ok {
			t.Errorf("%s: %s is new: %v", what, n, after[n])
		}
	}
}

// aFullCompetition is a competition with a club's entry sent, an
// individual's, a helper's link, and its admin link on a member's page.
type aFullCompetition struct {
	Competition
	admin, helper, member, clubID, memberID, entry string
}

func fullCompetition(t *testing.T, s *Store) aFullCompetition {
	t.Helper()
	c, admin, err := s.CreateCompetition(ctx, competition())
	must(t, err)
	must(t, s.SetLive(ctx, c.ID, s.now()))
	club, _, err := s.CreateClub(ctx, "UCD")
	must(t, err)
	m, member, err := s.Join(ctx, club.ID, "Ann")
	must(t, err)
	must(t, s.AttachClub(ctx, club.ID, c.ID))
	must(t, s.SaveMemberEntry(ctx, m.ID, c.ID, entry("Ann")))
	must2(s.Send(ctx, club.ID, c.ID, nil))
	_, own, err := enter(s, c.ID, entry("Dee"))
	must(t, err)
	_, helper, err := s.AddLink(ctx, c.ID, "Bea", LinkEverything)
	must(t, err)
	_, err = s.Tie(ctx, member, RoleOrganiser, admin)
	must(t, err)
	c, err = s.Competition(ctx, c.ID)
	must(t, err)
	return aFullCompetition{Competition: c, admin: admin, helper: helper, member: member, clubID: club.ID, memberID: m.ID, entry: own}
}

// Deleted, a competition is found by none of its links, but says which it is
// to whoever asks; put back, it's exactly as it was.
func TestDeletedAndPutBack(t *testing.T) {
	now := time.Date(2027, 1, 10, 12, 0, 0, 0, time.UTC)
	s := open(t, &now)
	c := fullCompetition(t, s)
	before := everyRow(t, s, "competitions.put_back_at")
	must(t, s.MarkDeleted(ctx, c.ID, "The organiser's link"))
	if err := s.MarkDeleted(ctx, c.ID, "Again"); !errors.Is(err, ErrNotFound) {
		t.Errorf("deleted once: %v", err)
	}

	for name, find := range map[string]func() (Competition, error){
		"id":              func() (Competition, error) { return s.Competition(ctx, c.ID) },
		"admin link":      func() (Competition, error) { return s.CompetitionByAdmin(ctx, c.admin) },
		"club link":       func() (Competition, error) { return s.CompetitionByClubLink(ctx, c.ClubLink) },
		"individual link": func() (Competition, error) { return s.CompetitionByIndividualLink(ctx, c.IndividualLink) },
		"copying": func() (Competition, error) {
			got, _, err := s.CopyCompetition(ctx, c.ID, "X", "2027-05-01", true)
			return got, err
		},
	} {
		got, err := find()
		var gone *DeletedError
		if got.ID != "" || !errors.Is(err, ErrDeleted) || !errors.As(err, &gone) || gone.Competition.Name != c.Name || gone.Competition.DeletedBy != "The organiser's link" ||
			!gone.Competition.GoneAt().Equal(now.AddDate(0, 0, DeletedDays)) {
			t.Errorf("by %s: %+v %v", name, got, err)
		}
	}
	for kind, token := range map[string]string{LinkOrganiser: c.admin, LinkEverything: c.helper, "via": Via(c.member, c.ID)} {
		got, link, err := s.AdminLink(ctx, token)
		if kind == "via" {
			kind = LinkOrganiser
		}
		if got.ID != "" || link.Kind != kind || !errors.Is(err, ErrDeleted) {
			t.Errorf("the %s link: %+v %+v %v", kind, got, link, err)
		}
	}
	if _, roles, err := s.Roles(ctx, c.member); err != nil || len(roles) != 2 || !roles[1].Deleted {
		t.Errorf("the tie stays on the person's page, marked: %+v", roles)
	}

	// Nothing about it can be written by its club, members or individuals.
	during := everyRow(t, s)
	_, sending := s.Send(ctx, c.clubID, c.ID, nil)
	_, _, entering := enter(s, c.ID, entry("Eve"))
	_, _, coaches := s.SendCoaches(ctx, c.clubID, c.ID, nil)
	for name, err := range map[string]error{
		"attaching":    s.AttachClub(ctx, c.clubID, c.ID),
		"entering":     s.SaveMemberEntry(ctx, c.memberID, c.ID, entry("Ann")),
		"withdrawing":  s.WithdrawMemberEntry(ctx, c.memberID, c.ID, ""),
		"sending":      sending,
		"on their own": entering,
		"withdraw own": s.WithdrawIndividualEntry(ctx, c.entry),
		"offering":     s.SaveMemberOffer(ctx, c.memberID, c.ID, competitions.Offer{}),
		"coaches":      coaches,
	} {
		if gone := (*DeletedError)(nil); !errors.As(err, &gone) || gone.Competition.ID != c.ID {
			t.Errorf("%s while deleted: %v", name, err)
		}
	}
	sameRows(t, "trying while deleted", during, everyRow(t, s))
	if in, _ := s.ClubCompetitions(ctx, c.clubID); len(in) != 0 {
		t.Errorf("not among the club's: %+v", in)
	}
	if in, _ := s.ClubDeleted(ctx, c.clubID); len(in) != 1 || in[0].ID != c.ID {
		t.Errorf("but among its deleted: %+v", in)
	}
	if made, _ := s.MadeCompetitions(ctx); len(made) != 0 {
		t.Errorf("not among those made: %+v", made)
	}
	if all, _ := s.DeletedCompetitions(ctx); len(all) != 1 || all[0].Entries != 2 {
		t.Errorf("the maintainer's list: %+v", all)
	}

	// Asked for once; put back, that's gone too.
	must(t, s.AskDeleteNow(ctx, c.ID, "Made by mistake"))
	if err := s.AskDeleteNow(ctx, c.ID, "Another"); !errors.Is(err, ErrNotFound) {
		t.Errorf("asked once: %v", err)
	}
	if got, err := s.CompetitionEvenDeleted(ctx, c.ID); err != nil || got.DeleteAskedWhy != "Made by mistake" || !got.DeleteAskedAt.Equal(now) {
		t.Errorf("asked: %+v %v", got, err)
	}
	must(t, s.PutBack(ctx, c.ID))
	sameRows(t, "putting back", before, everyRow(t, s, "competitions.put_back_at"))
	got, err := s.Competition(ctx, c.ID)
	if err != nil || got.Deleted() || !got.PutBackAt.Equal(now) || !got.DeleteAskedAt.IsZero() {
		t.Errorf("back: %+v %v", got, err)
	}
	if err := s.PutBack(ctx, c.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("put back once: %v", err)
	}
	if err := s.AskDeleteNow(ctx, c.ID, "x"); !errors.Is(err, ErrNotFound) {
		t.Errorf("only a deleted one can be asked about: %v", err)
	}
	must2(s.ReplaceCompetitionAdmin(ctx, c.ID, "with the organiser's link"))
	if got, _ := s.Competition(ctx, c.ID); !got.PutBackAt.IsZero() {
		t.Error("a new admin link ends the notice")
	}
}

// A rehearsal copy isn't marked: it's deleted at once.
func TestRehearsalNotMarkedDeleted(t *testing.T) {
	now := time.Date(2027, 1, 10, 12, 0, 0, 0, time.UTC)
	s := open(t, &now)
	c := fullCompetition(t, s)
	copied, _, err := s.CopyCompetition(ctx, c.ID, "Practice", "2027-02-01", true)
	must(t, err)
	if err := s.MarkDeleted(ctx, copied.ID, "x"); !errors.Is(err, ErrNotFound) {
		t.Errorf("a rehearsal copy: %v", err)
	}
	must(t, s.DeleteCompetition(ctx, copied.ID))
	if _, err := s.CompetitionEvenDeleted(ctx, copied.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("gone at once: %v", err)
	}
}

// Only one asked for is deleted for good before its time, with everything.
func TestDeleteAsked(t *testing.T) {
	now := time.Date(2027, 1, 10, 12, 0, 0, 0, time.UTC)
	s := open(t, &now)
	c := fullCompetition(t, s)
	if err := s.DeleteAsked(ctx, c.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("not deleted: %v", err)
	}
	must(t, s.MarkDeleted(ctx, c.ID, "x"))
	if err := s.DeleteAsked(ctx, c.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("not asked for: %v", err)
	}
	must(t, s.AskDeleteNow(ctx, c.ID, "why"))
	must(t, s.DeleteAsked(ctx, c.ID))
	if _, err := s.CompetitionEvenDeleted(ctx, c.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("gone: %v", err)
	}
	noLeftovers(t, s, "deleting for good")
}

// Deleted for good 14 days after, not before, and whole; sooner if its
// people would have gone sooner.
func TestDeletedExpires(t *testing.T) {
	start := time.Date(2027, 1, 10, 12, 0, 0, 0, time.UTC)
	now := start
	s := open(t, &now)
	c := fullCompetition(t, s)
	other := fullCompetition(t, s)
	must(t, s.MarkDeleted(ctx, c.ID, "x"))
	now = start.AddDate(0, 0, DeletedDays).Add(-time.Second)
	expire(t, s)
	if _, err := s.CompetitionEvenDeleted(ctx, c.ID); err != nil {
		t.Errorf("kept until the 14 days are over: %v", err)
	}
	now = start.AddDate(0, 0, DeletedDays)
	if n, _, err := s.DeleteExpired(ctx); err != nil || n != 1 {
		t.Errorf("one goes: %d %v", n, err)
	}
	if _, err := s.CompetitionEvenDeleted(ctx, c.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("then gone: %v", err)
	}
	if es, err := s.Entries(ctx, other.ID); err != nil || len(es) != 2 {
		t.Errorf("the other stays: %v %v", es, err)
	}
	noLeftovers(t, s, "14 days")

	// Its people go 120 days after 13 March: deleted 5 days before that, it
	// goes with them, and no set-up is kept.
	due := other.DeletesAt
	now = due.AddDate(0, 0, -5)
	must(t, s.MarkDeleted(ctx, other.ID, "x"))
	if got, _ := s.CompetitionEvenDeleted(ctx, other.ID); !got.GoneAt().Equal(due) {
		t.Errorf("goes %v, want %v", got.GoneAt(), due)
	}
	now = due.Add(-time.Second)
	expire(t, s)
	if _, err := s.CompetitionEvenDeleted(ctx, other.ID); err != nil {
		t.Errorf("not before: %v", err)
	}
	now = due
	expire(t, s)
	if _, err := s.CompetitionEvenDeleted(ctx, other.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("whole: %v", err)
	}
}

// What was waiting to be sent isn't, while its competition is deleted; put
// back soon after, it goes, and put back later it counts as not sent.
func TestDeletedSendsNothing(t *testing.T) {
	now := time.Date(2027, 3, 13, 9, 0, 0, 0, time.UTC)
	s := open(t, &now)
	c, _, _ := s.CreateCompetition(ctx, competition())
	send := func() {
		must(t, s.AddDeliveries(ctx, Round{CompetitionID: c.ID, Kind: RoundChanges}, []Delivery{{Kind: DeliverEmail, CompetitionID: c.ID, Address: "ann@example.com", Body: "Hi"}}))
	}
	send()
	must(t, s.MarkChanged(ctx, c.ID, []byte("{}"), now))
	must(t, s.MarkDeleted(ctx, c.ID, "x"))
	quiet := func() {
		t.Helper()
		if _, ok, _ := s.TakeDelivery(ctx); ok {
			t.Error("taken while deleted")
		}
		if _, ok, _ := s.NextDelivery(ctx); ok {
			t.Error("waited for while deleted")
		}
		if n, _ := s.DeliveriesDue(ctx); n != 0 {
			t.Errorf("due while deleted: %d", n)
		}
		if due, _ := s.DueChanges(ctx); len(due) != 0 {
			t.Errorf("changes told while deleted: %+v", due)
		}
	}
	quiet()
	now = now.Add(30 * time.Minute)
	must(t, s.PutBack(ctx, c.ID))
	if due, _ := s.DueChanges(ctx); len(due) != 1 {
		t.Errorf("the changes are told once it's back: %+v", due)
	}
	d, ok, _ := s.TakeDelivery(ctx)
	if !ok {
		t.Fatal("back within the hour, it goes")
	}
	must(t, s.Delivered(ctx, d))

	send()
	must(t, s.MarkDeleted(ctx, c.ID, "x"))
	now = now.Add(3 * time.Hour)
	quiet()
	must(t, s.PutBack(ctx, c.ID))
	if _, ok, _ := s.TakeDelivery(ctx); ok {
		t.Error("hours late, it isn't sent")
	}
	r, _, _ := s.LatestRound(ctx, c.ID, RoundChanges)
	if r.Failed != 1 || r.Sending != 0 {
		t.Errorf("it counts as not sent: %+v", r)
	}
	if f, _ := s.FailedDeliveries(ctx, r.ID); len(f) != 1 || f[0].Body != "" || !strings.Contains(f[0].Why, "deleted") {
		t.Errorf("and says why: %+v", f)
	}

	// About no competition, as the maintainer's emails are: always.
	must(t, s.AddDeliveries(ctx, Round{}, []Delivery{{Kind: DeliverEmail, Address: "x@example.com", Body: "b"}}))
	if _, ok, _ := s.TakeDelivery(ctx); !ok {
		t.Error("an email about no competition goes")
	}
}

// find says a competition is deleted, and until when.
func TestFindDeleted(t *testing.T) {
	now := time.Date(2027, 3, 3, 12, 0, 0, 0, time.UTC)
	s := open(t, &now)
	c, _, _ := s.CreateCompetition(ctx, competition())
	must(t, s.MarkDeleted(ctx, c.ID, "x"))
	found, err := s.Find(ctx, "open")
	must(t, err)
	if len(found) != 1 || !found[0].DeletedAt.Equal(now) || !found[0].GoneAt.Equal(now.AddDate(0, 0, DeletedDays)) {
		t.Errorf("%+v", found)
	}
}

// The day starting again in the sandbox brings back what someone deleted.
func TestRestartDayDeleted(t *testing.T) {
	now := time.Date(2027, 3, 3, 12, 0, 0, 0, time.UTC)
	s := open(t, &now)
	c, _, _ := s.CreateCompetition(ctx, competition())
	must(t, s.MarkDeleted(ctx, c.ID, "x"))
	must(t, s.RestartDay(ctx, c.ID, now))
	if _, err := s.Competition(ctx, c.ID); err != nil {
		t.Errorf("back: %v", err)
	}
}

// Migration 60 leaves a competition there as it was: not deleted.
func TestDeletedMigration(t *testing.T) {
	dir := t.TempDir()
	all := migrations
	t.Cleanup(func() { migrations = all })
	migrations = all[:60-1]
	old, err := Open(ctx, dir)
	must(t, err)
	c, admin, err := old.CreateCompetition(ctx, competition())
	must(t, err)
	migrations = all
	s := reopen(t, old, dir)
	got, err := s.CompetitionByAdmin(ctx, admin)
	if err != nil || got.ID != c.ID || got.Deleted() || !got.PutBackAt.IsZero() {
		t.Errorf("as it was: %+v %v", got, err)
	}
}
