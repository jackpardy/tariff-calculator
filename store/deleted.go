package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// A competition its organiser deletes is closed at once and kept
// DeletedDays, to put back (2026-12-22, ADR 0004): whoever has the admin
// link can't destroy it on their own. Every link finds it only as a
// DeletedError (Store.Competition, AdminLink, the shared links'
// lookups), so a page that forgets it could be deleted refuses rather than
// shows it; CompetitionEvenDeleted is for the few that mean to. A
// rehearsal copy and a kept set-up are deleted at once (DeleteCompetition).

const (
	// DeletedDays is how long a deleted competition is kept, to put back,
	// before it's deleted for good, whole; sooner if its people would have
	// been deleted sooner (GoneAt).
	DeletedDays = 14
	// lateToSend is how long what was waiting to be sent when a competition
	// was deleted can still go once it's put back: later, it's out of date.
	lateToSend = time.Hour
)

// ErrDeleted is a competition its organiser has deleted, still kept to put
// back: as a DeletedError, which has the competition.
var ErrDeleted = errors.New("the organiser has deleted this competition")

// DeletedError is ErrDeleted with the competition, to say which and until
// when it can be put back.
type DeletedError struct{ Competition Competition }

func (e *DeletedError) Error() string { return ErrDeleted.Error() }

// Is makes it an ErrDeleted.
func (e *DeletedError) Is(target error) bool { return target == ErrDeleted }

// Deleted says whether its organiser has deleted it, and it's kept to put
// back.
func (c Competition) Deleted() bool { return !c.DeletedAt.IsZero() }

// GoneAt is when a deleted competition is deleted for good.
func (c Competition) GoneAt() time.Time { return c.GoneIfDeleted(c.DeletedAt) }

// GoneIfDeleted is when it would be deleted for good, if deleted at a time.
func (c Competition) GoneIfDeleted(at time.Time) time.Time {
	gone := at.AddDate(0, 0, DeletedDays)
	if !c.DeletesAt.IsZero() && c.DeletesAt.Before(gone) {
		return c.DeletesAt
	}
	return gone
}

// notDeleted turns a competition found into a DeletedError if it's deleted.
func notDeleted(c Competition, err error) (Competition, error) {
	if err == nil && c.Deleted() {
		return Competition{}, &DeletedError{Competition: c}
	}
	return c, err
}

// there fails, in a transaction, unless a competition is there and not
// deleted, for changes that don't read it otherwise.
func there(ctx context.Context, tx *sql.Tx, id string) error {
	var deleted string
	if err := tx.QueryRowContext(ctx, `SELECT deleted_at FROM competitions WHERE id = $1`, id).Scan(&deleted); err != nil {
		return notFound(err)
	}
	if deleted == "" {
		return nil
	}
	_, err := notDeleted(scanCompetition(tx.QueryRowContext(ctx, `SELECT `+competitionColumns+` FROM competitions WHERE id = $1`, id)))
	return err
}

// CompetitionEvenDeleted is a competition by id, deleted or not.
func (s *Store) CompetitionEvenDeleted(ctx context.Context, id string) (Competition, error) {
	return scanCompetition(s.db.QueryRowContext(ctx,
		`SELECT `+competitionColumns+` FROM competitions WHERE id = $1`, id))
}

// MarkDeleted deletes a competition as its organiser does: closed at once,
// with everything kept to put back. by says which link did it.
func (s *Store) MarkDeleted(ctx context.Context, id, by string) error {
	return affected(s.db.ExecContext(ctx, `UPDATE competitions SET deleted_at = $1, deleted_by = $2, delete_asked_at = '', delete_asked_why = '', put_back_at = ''
		WHERE id = $3 AND deleted_at = '' AND made_as <> 'rehearsal' AND setup_kept_at = ''`, s.stamp(), by, id))
}

// PutBack puts a deleted competition back as it was, which cancels any ask
// to delete it now. What had been waiting to be sent for over an hour is
// out of date, so it's counted as not sent, for the organiser to see.
func (s *Store) PutBack(ctx context.Context, id string) error {
	return s.tx(ctx, func(tx *sql.Tx) error {
		now := s.stamp()
		if err := affected(tx.ExecContext(ctx, `UPDATE competitions SET deleted_at = '', deleted_by = '', delete_asked_at = '', delete_asked_why = '', put_back_at = $1
			WHERE id = $2 AND deleted_at <> ''`, now, id)); err != nil {
			return err
		}
		old := formatTime(s.now().Add(-lateToSend))
		if _, err := tx.ExecContext(ctx, `UPDATE delivery_rounds SET failed = failed + (SELECT COUNT(*) FROM deliveries d
				WHERE d.round_id = delivery_rounds.id AND d.state = $3 AND d.made_at <= $2) WHERE competition_id = $1`, id, old, deliveryWaiting); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `UPDATE deliveries SET state = $4, next_at = $5, why = 'the competition was deleted when it was due to go', body = '', keys = '', headers = '{}'
			WHERE competition_id = $1 AND state = $3 AND made_at <= $2`, id, old, deliveryWaiting, deliveryFailed, now)
		return err
	})
}

// AskDeleteNow records that a deleted competition's organiser asks for it
// to be deleted now, and why: it deletes nothing. ErrNotFound if it isn't
// deleted, or it's been asked already.
func (s *Store) AskDeleteNow(ctx context.Context, id, why string) error {
	return affected(s.db.ExecContext(ctx, `UPDATE competitions SET delete_asked_at = $1, delete_asked_why = $2
		WHERE id = $3 AND deleted_at <> '' AND delete_asked_at = ''`, s.stamp(), why, id))
}

// DeleteAsked deletes a deleted competition for good, now: only one its
// organiser has asked for (AskDeleteNow), ErrNotFound otherwise.
func (s *Store) DeleteAsked(ctx context.Context, id string) error {
	return s.deleteForGood(ctx, id, ` AND deleted_at <> '' AND delete_asked_at <> ''`)
}

// DeleteCompetition deletes a competition for good and everything entered
// for it, with the ties to its admin and helper links on people's pages.
func (s *Store) DeleteCompetition(ctx context.Context, id string) error {
	return s.deleteForGood(ctx, id, "")
}

// deleteForGood deletes a competition where cond holds too, and tidies
// after it.
func (s *Store) deleteForGood(ctx context.Context, id, cond string) error {
	err := s.tx(ctx, func(tx *sql.Tx) error {
		if err := affected(tx.ExecContext(ctx, `DELETE FROM competitions WHERE id = $1`+cond, id)); err != nil {
			return err
		}
		return dropTies(ctx, tx)
	})
	if err == nil {
		s.db.forget(id)
	}
	return err
}

// DeletedCompetition is a deleted competition with how many entries it has.
type DeletedCompetition struct {
	Competition
	Entries int
}

// DeletedCompetitions are the deleted competitions still kept, for the
// maintainer: those asked to be deleted now first, then the latest deleted.
func (s *Store) DeletedCompetitions(ctx context.Context) ([]DeletedCompetition, error) {
	all, err := s.competitionsWhere(ctx, `FROM competitions c WHERE c.deleted_at <> '' ORDER BY c.delete_asked_at = '', c.deleted_at DESC, c.id`)
	if err != nil {
		return nil, err
	}
	out := make([]DeletedCompetition, len(all))
	for i, c := range all {
		out[i].Competition = c
		if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM entries WHERE competition_id = $1 AND removal = ''`, c.ID).Scan(&out[i].Entries); err != nil {
			return nil, fmt.Errorf("counting competition %s's entries: %w", c.ID, err)
		}
	}
	return out, nil
}
