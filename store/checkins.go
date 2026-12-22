package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// Check-in and scratches on the day (roadmap 2026-10-09): whether each entry's
// gymnast turned up, as marked by the marshal or chair, and who said so.

// Check-in statuses; no row at all means not marked yet.
const (
	CheckedIn = "here"      // the gymnast has arrived
	Scratched = "scratched" // a no-show, or withdrawn on the day
)

// Checkin is an entry's check-in: its status (CheckedIn or Scratched), who
// marked it, and when.
type Checkin struct {
	Status, Who string
	At          time.Time
}

// LaterMarkError is a tap turned down because the mark it would change was
// made after it, at At: two phones may send taps for the same person at once.
type LaterMarkError struct{ At time.Time }

func (e *LaterMarkError) Error() string { return "marked again later" }

// laterMark is a LaterMarkError if the mark row reads, when it was made, is
// later than a tap at at; nil without one, or for a mark made now (at zero).
func laterMark(row *sql.Row, at time.Time) error {
	if at.IsZero() {
		return nil
	}
	var made string
	if err := row.Scan(&made); errors.Is(err, sql.ErrNoRows) {
		return nil
	} else if err != nil {
		return err
	}
	if was := parseTime(made); at.Before(was) {
		return &LaterMarkError{At: was}
	}
	return nil
}

// SetCheckin marks an entry here or scratched, by who; a status of "" takes
// the mark away.
func (s *Store) SetCheckin(ctx context.Context, competitionID, entryID, status, who string) error {
	return s.SetCheckinAt(ctx, competitionID, entryID, status, who, time.Time{})
}

// SetCheckinAt is SetCheckin with when it was tapped: at, for a tap kept on
// a phone without signal and sent later; now if at is zero. One older than
// the entry's mark changes nothing: a LaterMarkError.
func (s *Store) SetCheckinAt(ctx context.Context, competitionID, entryID, status, who string, at time.Time) error {
	if status != "" && status != CheckedIn && status != Scratched {
		return fmt.Errorf("unknown check-in status %q", status)
	}
	return s.tx(ctx, func(tx *sql.Tx) error {
		if err := laterMark(tx.QueryRowContext(ctx, `SELECT at FROM checkins WHERE competition_id = $1 AND entry_id = $2`, competitionID, entryID), at); err != nil {
			return err
		}
		if status == "" {
			_, err := tx.ExecContext(ctx, `DELETE FROM checkins WHERE competition_id = $1 AND entry_id = $2`, competitionID, entryID)
			return err
		}
		_, err := tx.ExecContext(ctx, `INSERT INTO checkins (competition_id, entry_id, status, at, who) VALUES ($1, $2, $3, $4, $5)
			ON CONFLICT (competition_id, entry_id) DO UPDATE SET status = excluded.status, at = excluded.at, who = excluded.who`,
			competitionID, entryID, status, s.stampAt(at), who)
		return err
	})
}

// Checkins are a competition's check-ins, by entry id.
func (s *Store) Checkins(ctx context.Context, competitionID string) (map[string]Checkin, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT entry_id, status, at, who FROM checkins WHERE competition_id = $1`, competitionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]Checkin{}
	for rows.Next() {
		var id, at string
		var c Checkin
		if err := rows.Scan(&id, &c.Status, &at, &c.Who); err != nil {
			return nil, err
		}
		c.At = parseTime(at)
		out[id] = c
	}
	return out, rows.Err()
}

// The kinds of scratch warning that can be cleared: a scratched person who is
// still here to officiate, or to compete in another entry.
const (
	ClearOfficiating = "officiating"
	ClearCompeting   = "competing"
)

// ScratchClear is a scratch warning that's been cleared: who said the person
// is still here, and when.
type ScratchClear struct {
	Who string
	At  time.Time
}

// ClearScratch clears a kind of scratch warning (ClearOfficiating or
// ClearCompeting) for a person, by who, for the whole competition. Clearing
// again replaces who and when.
func (s *Store) ClearScratch(ctx context.Context, competitionID, person, kind, who string) error {
	return s.ClearScratchAt(ctx, competitionID, person, kind, who, time.Time{})
}

// ClearScratchAt is ClearScratch with when it was tapped: at, for a tap kept
// on a phone without signal and sent later; now if at is zero.
func (s *Store) ClearScratchAt(ctx context.Context, competitionID, person, kind, who string, at time.Time) error {
	if kind != ClearOfficiating && kind != ClearCompeting {
		return fmt.Errorf("unknown scratch warning %q", kind)
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO scratch_clears (competition_id, person, kind, who, at) VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (competition_id, person, kind) DO UPDATE SET who = excluded.who, at = excluded.at`,
		competitionID, person, kind, who, s.stampAt(at))
	return err
}

// ScratchClears are a competition's cleared scratch warnings, by person and
// then kind.
func (s *Store) ScratchClears(ctx context.Context, competitionID string) (map[string]map[string]ScratchClear, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT person, kind, who, at FROM scratch_clears WHERE competition_id = $1`, competitionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]map[string]ScratchClear{}
	for rows.Next() {
		var person, kind, at string
		var c ScratchClear
		if err := rows.Scan(&person, &kind, &c.Who, &at); err != nil {
			return nil, err
		}
		c.At = parseTime(at)
		if out[person] == nil {
			out[person] = map[string]ScratchClear{}
		}
		out[person][kind] = c
	}
	return out, rows.Err()
}

// Official check-in statuses on a panel; no row at all means not marked yet.
const (
	OfficialHere    = "here"    // the official has arrived for the panel
	OfficialMissing = "missing" // the official hasn't turned up
)

// SetOfficialCheckin marks a person here or missing for each of these
// flights (by key), by who, in one go; a status of "" takes the mark away.
func (s *Store) SetOfficialCheckin(ctx context.Context, competitionID, person string, flights []string, status, who string) error {
	return s.SetOfficialCheckinAt(ctx, competitionID, person, flights, status, who, time.Time{})
}

// SetOfficialCheckinAt is SetOfficialCheckin with when it was tapped: at,
// for a tap kept on a phone without signal and sent later; now if at is zero.
// A flight marked later than it keeps its mark; with every one of them so,
// nothing changes: a LaterMarkError.
func (s *Store) SetOfficialCheckinAt(ctx context.Context, competitionID, person string, flights []string, status, who string, at time.Time) error {
	if status != "" && status != OfficialHere && status != OfficialMissing {
		return fmt.Errorf("unknown official check-in status %q", status)
	}
	return s.tx(ctx, func(tx *sql.Tx) error {
		var refused error
		changed := false
		for _, f := range flights {
			err := laterMark(tx.QueryRowContext(ctx, `SELECT at FROM official_checkins WHERE competition_id = $1 AND person = $2 AND flight = $3`, competitionID, person, f), at)
			var later *LaterMarkError
			if errors.As(err, &later) {
				refused = err
				continue
			} else if err != nil {
				return err
			}
			changed = true
			if status == "" {
				if _, err := tx.ExecContext(ctx, `DELETE FROM official_checkins WHERE competition_id = $1 AND person = $2 AND flight = $3`, competitionID, person, f); err != nil {
					return err
				}
				continue
			}
			if _, err := tx.ExecContext(ctx, `INSERT INTO official_checkins (competition_id, person, flight, status, who, at) VALUES ($1, $2, $3, $4, $5, $6)
				ON CONFLICT (competition_id, person, flight) DO UPDATE SET status = excluded.status, who = excluded.who, at = excluded.at`,
				competitionID, person, f, status, who, s.stampAt(at)); err != nil {
				return err
			}
		}
		if !changed {
			return refused
		}
		return nil
	})
}

// OfficialCheckins are a competition's panel check-ins, by flight key and
// then person.
func (s *Store) OfficialCheckins(ctx context.Context, competitionID string) (map[string]map[string]Checkin, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT flight, person, status, at, who FROM official_checkins WHERE competition_id = $1`, competitionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]map[string]Checkin{}
	for rows.Next() {
		var flight, person, at string
		var c Checkin
		if err := rows.Scan(&flight, &person, &c.Status, &at, &c.Who); err != nil {
			return nil, err
		}
		c.At = parseTime(at)
		if out[flight] == nil {
			out[flight] = map[string]Checkin{}
		}
		out[flight][person] = c
	}
	return out, rows.Err()
}
