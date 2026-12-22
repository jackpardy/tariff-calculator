package store

import (
	"errors"
	"strings"
	"testing"
	"time"

	"tariffCalculator/competitions"
)

// Asking again to enter late is ErrEntered only when the entry is no longer
// one asked for; a database that can't be written is its own error, to be
// reported.
func TestAskAgainOnOwnKeepsADatabaseError(t *testing.T) {
	now := time.Date(2027, 1, 10, 12, 0, 0, 0, time.UTC)
	s := open(t, &now)
	c, _, err := s.CreateCompetition(ctx, competition())
	must(t, err)
	must(t, s.SetLate(ctx, c.ID, competitions.LateChanges{Rules: map[string]competitions.LateRule{competitions.LateNew: {On: true}}}))
	must(t, s.SetIndividuals(ctx, c.ID, true))
	now = c.Deadline.Add(time.Hour)
	bo, _, _, err := s.AskToEnterLateOnOwn(ctx, c.ID, "", entry("Bo"), "")
	must(t, err)
	from := Sender{Role: RoleIndividual, Name: "Bo", ID: "individual:" + bo.Key()}

	_, err = s.db.ExecContext(ctx, `CREATE TRIGGER full BEFORE UPDATE ON entries BEGIN SELECT RAISE(ABORT, 'database or disk is full'); END`)
	must(t, err)
	_, err = s.AskAgainOnOwn(ctx, c.ID, bo.ID, entry("Bo"), "", from)
	if errors.Is(err, ErrEntered) || err == nil || !strings.Contains(err.Error(), "database or disk is full") {
		t.Errorf("a database error: %v", err)
	}
	_, err = s.db.ExecContext(ctx, `DROP TRIGGER full`)
	must(t, err)

	if _, err := s.AskAgainOnOwn(ctx, c.ID, "no-such-entry", entry("Bo"), "", from); !errors.Is(err, ErrEntered) {
		t.Errorf("an entry that isn't asked for: %v", err)
	}
}
