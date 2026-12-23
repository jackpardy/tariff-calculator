package store

import (
	"context"
	"database/sql"
	"time"
)

// A club its club admin deletes is closed at once and kept DeletedDays, to
// put back (2026-12-23, ADR 0004), as a competition is (deleted.go): whoever
// has the club admin link can't destroy it on their own. Every link of the
// club's (its admin's, those with a role, the join link, its members' and
// coaches') finds it only as a DeletedClubError. What it sent stays in each
// competition meanwhile, untouched, so putting it back loses nobody their
// place; once it goes for good, that's marked removed by the club, from the
// day it was deleted (keepClubs).

// DeletedClubError is a club its club admin has deleted, still kept to put
// back.
type DeletedClubError struct{ Club Club }

func (e *DeletedClubError) Error() string { return "the club admin has deleted this club" }

// Deleted says whether its club admin has deleted it, and it's kept to put
// back.
func (c Club) Deleted() bool { return !c.DeletedAt.IsZero() }

// GoneAt is when a deleted club is deleted for good.
func (c Club) GoneAt() time.Time { return c.DeletedAt.AddDate(0, 0, DeletedDays) }

// clubColumns are a club's columns, as scanClub reads them.
const clubColumns = `clubs.id, clubs.name, clubs.join_token, clubs.coaches_see_all, clubs.skills_open, clubs.created_at, clubs.last_used,
	clubs.member_sends_entries, clubs.member_sends_changes, clubs.member_asks_late_changes, clubs.member_asks_late_entries,
	clubs.deleted_at, clubs.deleted_by, clubs.delete_asked_at, clubs.delete_asked_why, clubs.put_back_at`

func scanClub(row interface{ Scan(...any) error }) (Club, error) {
	var c Club
	var created, used, deleted, asked, back string
	ms := &c.MemberSends
	if err := row.Scan(&c.ID, &c.Name, &c.JoinLink, &c.CoachesSeeAll, &c.SkillsOpen, &created, &used, &ms.Entries, &ms.Changes, &ms.LateChanges, &ms.LateEntries,
		&deleted, &c.DeletedBy, &asked, &c.DeleteAskedWhy, &back); err != nil {
		return Club{}, notFound(err)
	}
	c.CreatedAt, c.LastUsed = parseTime(created), parseTime(used)
	c.DeletedAt, c.DeleteAskedAt, c.PutBackAt = parseTime(deleted), parseTime(asked), parseTime(back)
	return c, nil
}

// clubGone is the DeletedClubError of a deleted club, by its id.
func (s *Store) clubGone(ctx context.Context, id string) error {
	c, err := s.ClubByID(ctx, id)
	if err != nil {
		return err
	}
	return &DeletedClubError{Club: c}
}

// MarkClubDeleted deletes a club as its club admin does: closed at once,
// with everything kept to put back. by says which link did it.
func (s *Store) MarkClubDeleted(ctx context.Context, id, by string) error {
	return affected(s.db.ExecContext(ctx, `UPDATE clubs SET deleted_at = $1, deleted_by = $2, delete_asked_at = '', delete_asked_why = '', put_back_at = ''
		WHERE id = $3 AND deleted_at = '' AND rehearsal_id IS NULL`, s.stamp(), by, id))
}

// PutClubBack puts a deleted club back as it was, which cancels any ask to
// delete it now. It counts as used, so it isn't then deleted as unused.
func (s *Store) PutClubBack(ctx context.Context, id string) error {
	return affected(s.db.ExecContext(ctx, `UPDATE clubs SET deleted_at = '', deleted_by = '', delete_asked_at = '', delete_asked_why = '', put_back_at = $1, last_used = $1
		WHERE id = $2 AND deleted_at <> ''`, s.stamp(), id))
}

// AskDeleteClubNow records that a deleted club's admin asks for it to be
// deleted now, and why: it deletes nothing. ErrNotFound if it isn't deleted,
// or it's been asked already.
func (s *Store) AskDeleteClubNow(ctx context.Context, id, why string) error {
	return affected(s.db.ExecContext(ctx, `UPDATE clubs SET delete_asked_at = $1, delete_asked_why = $2
		WHERE id = $3 AND deleted_at <> '' AND delete_asked_at = ''`, s.stamp(), why, id))
}

// DeletedClub is a deleted club with how many members it has.
type DeletedClub struct {
	Club
	Members int
}

// DeletedClubs are the deleted clubs still kept, for the maintainer: those
// asked to be deleted now first, then the latest deleted.
func (s *Store) DeletedClubs(ctx context.Context) ([]DeletedClub, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+clubColumns+` FROM clubs WHERE deleted_at <> '' ORDER BY delete_asked_at = '', deleted_at DESC, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []DeletedClub
	for rows.Next() {
		c, err := scanClub(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, DeletedClub{Club: c})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rows.Close()
	for i := range out {
		if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM members WHERE club_id = $1`, out[i].ID).Scan(&out[i].Members); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// ClubSentTo are the ids of the competitions that have something a club
// sent and hasn't taken back: entries, coaches, or offers to judge or help.
func (s *Store) ClubSentTo(ctx context.Context, clubID string) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT competition_id FROM entries WHERE club_id = $1 AND NOT individual AND removal = '' AND club_removed_at = ''
		UNION SELECT competition_id FROM competition_coaches WHERE club_id = $1 AND removed_at = ''
		UNION SELECT competition_id FROM officials WHERE club_id = $1 AND NOT added AND taken_back_at = ''`, clubID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// DeleteClub deletes a deleted club (MarkClubDeleted) for good, its members
// and their entries: ErrNotFound for one that isn't, or was put back. Entries
// it already sent stay with each competition, under the competition's
// retention, removed by the club, and so do the coaches it sent (keepClubs).
// The shared links tied to its admin link, or added on its members' and
// coaches' pages, go with it.
func (s *Store) DeleteClub(ctx context.Context, id string) error {
	return s.tx(ctx, func(tx *sql.Tx) error {
		if err := keepClubs(ctx, tx, s.stamp(), ClubAdmin.Who(), `id = $1`, id); err != nil {
			return err
		}
		if err := affected(tx.ExecContext(ctx, `DELETE FROM clubs WHERE id = $1 AND deleted_at <> ''`, id)); err != nil {
			return err
		}
		if err := dropSubscriptions(ctx, tx, s.now()); err != nil {
			return err
		}
		return dropTies(ctx, tx)
	})
}
