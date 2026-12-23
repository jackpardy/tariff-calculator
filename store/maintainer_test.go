package store

import (
	"errors"
	"strings"
	"testing"
	"time"
)

// A rehearsal copy's clubs aren't real ones: find leaves them out and marks
// the copy among the competitions, a new admin link is refused for them, and
// no club, member or coach link opens one, even one made for it by hand.
func TestRehearsalClubsAreNotRealClubs(t *testing.T) {
	now := time.Date(2027, 1, 10, 12, 0, 0, 0, time.UTC)
	s := open(t, &now)
	x := withPeople(t, s)
	c, _, err := s.CopyCompetition(ctx, x.comp.ID, "Student Open (rehearsal)", "2027-01-16", true)
	must(t, err)

	found, err := s.Find(ctx, "ucd")
	must(t, err)
	if len(found) != 1 || found[0].ID != x.club.ID {
		t.Errorf("find ucd lists the real club alone: %+v", found)
	}
	found, err = s.Find(ctx, "student")
	must(t, err)
	var notes []string
	for _, f := range found {
		notes = append(notes, f.Note)
	}
	if len(found) != 2 || !strings.Contains(strings.Join(notes, "|"), "rehearsal copy of "+x.comp.Name) {
		t.Errorf("find marks the rehearsal copy: %+v", found)
	}

	var copyClub, copyMember, copyCoach string
	must(t, s.db.QueryRowContext(ctx, `SELECT id FROM clubs WHERE rehearsal_id = $1`, c.ID).Scan(&copyClub))
	must(t, s.db.QueryRowContext(ctx, `SELECT id FROM members WHERE club_id = $1 LIMIT 1`, copyClub).Scan(&copyMember))
	must(t, s.db.QueryRowContext(ctx, `SELECT id FROM coaches WHERE club_id = $1 LIMIT 1`, copyClub).Scan(&copyCoach))
	if _, err := s.ReplaceClubAdmin(ctx, copyClub, "with the organiser's link"); !errors.Is(err, ErrRehearsalClub) {
		t.Errorf("a new admin link for a rehearsal copy's club: %v", err)
	}
	// Whatever link the copy's club were given, none opens it.
	_, err = s.db.ExecContext(ctx, `UPDATE clubs SET admin_hash = $1, join_hash = $2 WHERE id = $3`, hash("admin-tok"), hash("join-tok"), copyClub)
	must(t, err)
	_, err = s.db.ExecContext(ctx, `UPDATE members SET token_hash = $1 WHERE id = $2`, hash("member-tok"), copyMember)
	must(t, err)
	_, err = s.db.ExecContext(ctx, `UPDATE coaches SET token_hash = $1 WHERE id = $2`, hash("coach-tok"), copyCoach)
	must(t, err)
	if _, _, err := s.ClubByLink(ctx, "admin-tok"); !errors.Is(err, ErrNotFound) {
		t.Errorf("a rehearsal club's admin link opens it: %v", err)
	}
	if _, err := s.ClubByJoinLink(ctx, "join-tok"); !errors.Is(err, ErrNotFound) {
		t.Errorf("a rehearsal club's join link opens it: %v", err)
	}
	if _, err := s.MemberByLink(ctx, "member-tok"); !errors.Is(err, ErrNotFound) {
		t.Errorf("a rehearsal club's member link opens: %v", err)
	}
	if _, err := s.CoachByLink(ctx, "coach-tok"); !errors.Is(err, ErrNotFound) {
		t.Errorf("a rehearsal club's coach link opens: %v", err)
	}
	// The real club's own link still works.
	if _, _, err := s.ClubByLink(ctx, x.clubAdmin); err != nil {
		t.Errorf("the real club's link: %v", err)
	}
}
