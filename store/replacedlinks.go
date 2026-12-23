package store

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// An admin link replaced, a competition's or a club's, is kept by its hash
// (2026-12-23), so whoever opens it is told when it was replaced and what to
// do if they're locked out, and the maintainer sees that it was. It opens
// nothing. It goes with its competition or club.

// ReplacedLink is an admin link that was replaced.
type ReplacedLink struct {
	Kind string // RoleOrganiser for a competition's, RoleClub for a club's
	ID   string // the competition's or club's
	Name string
	At   time.Time
	By   string // which link replaced it, or who, as a page says it: "with the organiser's link"
}

const replacedColumns = `CASE WHEN r.club_id IS NULL THEN '` + RoleOrganiser + `' ELSE '` + RoleClub + `' END,
	COALESCE(r.competition_id, r.club_id), COALESCE(c.name, cl.name), r.replaced_at, r.replaced_by
	FROM replaced_links r LEFT JOIN competitions c ON c.id = r.competition_id LEFT JOIN clubs cl ON cl.id = r.club_id`

func scanReplaced(row interface{ Scan(...any) error }) (ReplacedLink, error) {
	var l ReplacedLink
	var at string
	err := row.Scan(&l.Kind, &l.ID, &l.Name, &at, &l.By)
	l.At = parseTime(at)
	return l, notFound(err)
}

// ReplacedLink is the replaced admin link a token was, itself or as it was
// added on someone's page (a Via); ErrNotFound for any other.
func (s *Store) ReplacedLink(ctx context.Context, token string) (ReplacedLink, error) {
	personal, id, ok := splitVia(token)
	if !ok {
		return scanReplaced(s.db.QueryRowContext(ctx, `SELECT `+replacedColumns+` WHERE r.link_hash = $1`, hash(token)))
	}
	h, err := holderOf(ctx, s.db, personal)
	if err != nil {
		return ReplacedLink{}, err
	}
	return scanReplaced(s.db.QueryRowContext(ctx, `SELECT `+replacedColumns+` WHERE $1 IN (r.competition_id, r.club_id)
		AND r.link_hash IN (SELECT t.link_hash FROM shared_ties t WHERE t.target_id = $1 AND t.record_id IN (`+personRecords("2")+`))
		ORDER BY r.replaced_at DESC LIMIT 1`, id, h.PersonID))
}

// ReplacedLinks are the admin links replaced since a time, the latest
// first, for the maintainer: not a rehearsal's.
func (s *Store) ReplacedLinks(ctx context.Context, since time.Time) ([]ReplacedLink, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+replacedColumns+` WHERE r.replaced_at >= $1 AND COALESCE(c.made_as, '') <> '`+MadeRehearsal+`'
		ORDER BY r.replaced_at DESC, r.link_hash`, formatTime(since))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ReplacedLink
	for rows.Next() {
		l, err := scanReplaced(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

// ReplaceCompetitionAdmin gives a competition a new admin link, which ends
// the old one, and keeps that it was replaced, by whom (ReplacedLink). After
// it's put back, it's what the organiser is asked to do.
func (s *Store) ReplaceCompetitionAdmin(ctx context.Context, id, by string) (string, error) {
	return s.replaceAdmin(ctx, "competitions", "competition_id", id, by)
}

// CompetitionAdminBack has an admin link a competition had before open it
// again, in place of the one it has now, which is kept as replaced.
func (s *Store) CompetitionAdminBack(ctx context.Context, id, token, by string) error {
	return s.tx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `DELETE FROM replaced_links WHERE link_hash = $1 AND competition_id = $2`, hash(token), id); err != nil {
			return err
		}
		return s.changeAdmin(ctx, tx, "competitions", "competition_id", id, token, by)
	})
}

// ReplaceClubAdmin gives a club a new admin link, as ReplaceCompetitionAdmin
// does a competition.
func (s *Store) ReplaceClubAdmin(ctx context.Context, id, by string) (string, error) {
	var rehearsal sql.NullString
	if err := s.db.QueryRowContext(ctx, `SELECT rehearsal_id FROM clubs WHERE id = $1`, id).Scan(&rehearsal); err != nil {
		return "", notFound(err)
	}
	if rehearsal.Valid {
		return "", ErrRehearsalClub
	}
	return s.replaceAdmin(ctx, "clubs", "club_id", id, by)
}

func (s *Store) replaceAdmin(ctx context.Context, table, column, id, by string) (string, error) {
	admin := newToken()
	return admin, s.tx(ctx, func(tx *sql.Tx) error {
		return s.changeAdmin(ctx, tx, table, column, id, admin, by)
	})
}

// changeAdmin makes admin the admin link, keeping the one it was as replaced.
func (s *Store) changeAdmin(ctx context.Context, tx *sql.Tx, table, column, id, admin, by string) error {
	if _, err := tx.ExecContext(ctx, `INSERT INTO replaced_links (link_hash, `+column+`, replaced_at, replaced_by)
		SELECT admin_hash, id, $1, $2 FROM `+table+` WHERE id = $3`, s.stamp(), by, id); err != nil {
		return fmt.Errorf("keeping that the link was replaced: %w", err)
	}
	return affected(tx.ExecContext(ctx, `UPDATE `+table+` SET admin_hash = $1, put_back_at = '' WHERE id = $2`, hash(admin), id))
}
