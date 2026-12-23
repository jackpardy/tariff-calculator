package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"tariffCalculator/competitions"
)

// Club is a stored club. Its join link is shared in the club's chat, so it's
// kept to show again; its admin link is shown once.
type Club struct {
	ID            string
	Name          string
	JoinLink      string
	CoachesSeeAll bool // every coach sees every member, not just their own and those without a coach
	SkillsOpen    bool // every member sees everyone's skills (ADR 0011 Decision 3)
	MemberSends   MemberSends
	CreatedAt     time.Time
	LastUsed      time.Time
}

// MemberSends are what a club's members send to a competition themselves
// (2026-11-11); the comp sec sends the rest. All off until the club turns
// them on.
type MemberSends struct {
	Entries     bool // their new entries
	Changes     bool // changes to entries the competition has
	LateChanges bool // asking for late changes
	LateEntries bool // asking to enter late
}

// SetMemberSends changes what a club's members send themselves.
func (s *Store) SetMemberSends(ctx context.Context, clubID string, ms MemberSends) error {
	return affected(s.db.ExecContext(ctx, `UPDATE clubs SET member_sends_entries = $1, member_sends_changes = $2,
		member_asks_late_changes = $3, member_asks_late_entries = $4 WHERE id = $5`, ms.Entries, ms.Changes, ms.LateChanges, ms.LateEntries, clubID))
}

// CreateClub stores a club and returns it with its admin link. The name must
// already be checked.
func (s *Store) CreateClub(ctx context.Context, name string) (Club, string, error) {
	now := s.stamp()
	c := Club{ID: newID(), Name: name, JoinLink: newToken(), CreatedAt: parseTime(now), LastUsed: parseTime(now)}
	admin := newToken()
	_, err := s.db.ExecContext(ctx, `INSERT INTO clubs (id, admin_hash, join_token, join_hash, name, created_at, last_used)
		VALUES ($1, $2, $3, $4, $5, $6, $6)`, c.ID, hash(admin), c.JoinLink, hash(c.JoinLink), name, now)
	if err != nil {
		return Club{}, "", fmt.Errorf("storing the club: %w", err)
	}
	return c, admin, nil
}

// clubBy finds a club by a condition on its row and marks it used.
func (s *Store) clubBy(ctx context.Context, where string, args ...any) (Club, error) {
	var c Club
	var created, used string
	ms := &c.MemberSends
	err := s.db.QueryRowContext(ctx, `SELECT id, name, join_token, coaches_see_all, skills_open, created_at, last_used,
		member_sends_entries, member_sends_changes, member_asks_late_changes, member_asks_late_entries FROM clubs WHERE rehearsal_id IS NULL AND (`+where+`)`, args...).
		Scan(&c.ID, &c.Name, &c.JoinLink, &c.CoachesSeeAll, &c.SkillsOpen, &created, &used, &ms.Entries, &ms.Changes, &ms.LateChanges, &ms.LateEntries)
	if err != nil {
		return Club{}, notFound(err)
	}
	c.CreatedAt, c.LastUsed = parseTime(created), parseTime(used)
	if marked, err := s.markUsed(ctx, c.ID, used); err != nil {
		return Club{}, err
	} else if marked {
		c.LastUsed = parseTime(formatTime(s.now()))
	}
	return c, nil
}

// ClubRetentionMonths is how long a club is kept after it was last used
// (ADR 0011 Decision 7): long enough for a summer break.
const ClubRetentionMonths = 13

// KeptUntil is when a club last used at lastUsed is deleted, unless it's used
// again before then.
func KeptUntil(lastUsed time.Time) time.Time {
	return lastUsed.AddDate(0, ClubRetentionMonths, 0)
}

// usedEvery is how often opening a club's pages marks it used: a page load
// writes at most once a day (ADR 0011 Decision 7).
const usedEvery = 24 * time.Hour

// markUsed marks a club used by a page being opened, unless it was marked
// in the last day (lastUsed, as stored). It says whether it did. Most page
// loads find it marked and write nothing, so they don't wait for a change
// being saved.
func (s *Store) markUsed(ctx context.Context, clubID, lastUsed string) (bool, error) {
	now := s.now()
	since := formatTime(now.Add(-usedEvery))
	if lastUsed >= since {
		return false, nil
	}
	res, err := s.db.ExecContext(ctx, `UPDATE clubs SET last_used = $1 WHERE id = $2 AND last_used < $3`,
		formatTime(now), clubID, since)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n > 0, err
}

// ClubByAdmin is the club a club link opens, the club admin's or one with a
// role (ClubByLink, which says which).
func (s *Store) ClubByAdmin(ctx context.Context, token string) (Club, error) {
	c, _, err := s.ClubByLink(ctx, token)
	return c, err
}

// ClubByJoinLink is the club a join link joins.
func (s *Store) ClubByJoinLink(ctx context.Context, token string) (Club, error) {
	return s.clubBy(ctx, "join_hash = $1", hash(token))
}

// ErrRehearsalClub is a club that belongs to a rehearsal copy of a
// competition: no club link opens it, or is made for it.
var ErrRehearsalClub = errors.New("that club belongs to a rehearsal copy, which no club link opens")

// ReplaceClubAdmin gives a club a new admin link, which ends the old one.
func (s *Store) ReplaceClubAdmin(ctx context.Context, id string) (string, error) {
	var rehearsal sql.NullString
	if err := s.db.QueryRowContext(ctx, `SELECT rehearsal_id FROM clubs WHERE id = $1`, id).Scan(&rehearsal); err != nil {
		return "", notFound(err)
	}
	if rehearsal.Valid {
		return "", ErrRehearsalClub
	}
	admin := newToken()
	return admin, affected(s.db.ExecContext(ctx, `UPDATE clubs SET admin_hash = $1 WHERE id = $2`, hash(admin), id))
}

// DeleteClub deletes a club, by who (the club link's Who), its members and
// their entries. Entries it already sent stay with each competition, under
// the competition's retention, removed by the club, and so do the coaches it
// sent (keepClubs). The shared links tied to its admin link, or added on its
// members' and coaches' pages, go with it.
func (s *Store) DeleteClub(ctx context.Context, id, who string) error {
	return s.tx(ctx, func(tx *sql.Tx) error {
		if err := keepClubs(ctx, tx, s.stamp(), who, `id = $3`, id); err != nil {
			return err
		}
		if err := affected(tx.ExecContext(ctx, `DELETE FROM clubs WHERE id = $1`, id)); err != nil {
			return err
		}
		if err := dropSubscriptions(ctx, tx, s.now()); err != nil {
			return err
		}
		return dropTies(ctx, tx)
	})
}

// Member is one of a club's members.
type Member struct {
	ID        string
	ClubID    string
	Name      string
	CoachID   string // the coach who signs off their routines; "" for none chosen
	CreatedAt time.Time
	PersonID  string // who they are, with their other roles (ADR 0010)
	// AlsoCoach is the club's coach who is the same person (ADR 0010); ""
	// for none. Only Members fills it in.
	AlsoCoach string
}

// Join adds a member to a club and returns them with their personal link. The
// name must already be checked.
func (s *Store) Join(ctx context.Context, clubID, name string) (Member, string, error) {
	now := s.stamp()
	m := Member{ID: newID(), ClubID: clubID, Name: name, CreatedAt: parseTime(now)}
	token := newToken()
	err := s.tx(ctx, func(tx *sql.Tx) error {
		var n int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM members WHERE club_id = $1`, clubID).Scan(&n); err != nil {
			return err
		}
		if n >= MaxMembers {
			return ErrLimit
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO members (id, club_id, token_hash, name, created_at, person_id) VALUES ($1, $2, $3, $4, $5, $1)`,
			m.ID, clubID, hash(token), name, now); err != nil {
			return err
		}
		return touch(ctx, tx, clubID, now)
	})
	if err != nil {
		return Member{}, "", err
	}
	return m, token, nil
}

// touch marks a club used.
func touch(ctx context.Context, tx *sql.Tx, clubID, now string) error {
	return affected(tx.ExecContext(ctx, `UPDATE clubs SET last_used = $1 WHERE id = $2`, now, clubID))
}

// MemberByLink is the member a personal link belongs to, or a personal
// link's Via to them opens (ADR 0010). It marks their club used (markUsed).
func (s *Store) MemberByLink(ctx context.Context, token string) (Member, error) {
	var m Member
	var created, used string
	where, args, err := recordWhere(ctx, s.db, token)
	if err != nil {
		return Member{}, err
	}
	err = s.db.QueryRowContext(ctx, `SELECT id, club_id, name, COALESCE(coach_id, ''), created_at, COALESCE(person_id, id),
		(SELECT last_used FROM clubs WHERE clubs.id = members.club_id) FROM members WHERE (`+where+`)
		AND NOT EXISTS (SELECT 1 FROM clubs WHERE clubs.id = members.club_id AND clubs.rehearsal_id IS NOT NULL)`, args...).
		Scan(&m.ID, &m.ClubID, &m.Name, &m.CoachID, &created, &m.PersonID, &used)
	if err != nil {
		return Member{}, notFound(err)
	}
	m.CreatedAt = parseTime(created)
	if _, err := s.markUsed(ctx, m.ClubID, used); err != nil {
		return Member{}, err
	}
	return m, nil
}

// Members are a club's members, by name.
func (s *Store) Members(ctx context.Context, clubID string) ([]Member, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, club_id, name, COALESCE(coach_id, ''), created_at, COALESCE(person_id, id),
		COALESCE((SELECT c.id FROM coaches c WHERE c.club_id = members.club_id AND c.person_id = members.person_id ORDER BY c.created_at LIMIT 1), '')
		FROM members WHERE club_id = $1 ORDER BY name, created_at`, clubID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Member
	for rows.Next() {
		var m Member
		var created string
		if err := rows.Scan(&m.ID, &m.ClubID, &m.Name, &m.CoachID, &created, &m.PersonID, &m.AlsoCoach); err != nil {
			return nil, err
		}
		m.CreatedAt = parseTime(created)
		out = append(out, m)
	}
	slices.SortStableFunc(out, func(a, b Member) int { return competitions.CompareNames(a.Name, b.Name) })
	return out, rows.Err()
}

// MemberClubInCompetition is the club id of memberID if that club is entered
// in competitionID, or "" otherwise.
func (s *Store) MemberClubInCompetition(ctx context.Context, competitionID, memberID string) (string, error) {
	var clubID string
	err := s.db.QueryRowContext(ctx, `SELECT m.club_id FROM members m
		JOIN club_competitions cc ON cc.club_id = m.club_id
		WHERE m.id = $1 AND cc.competition_id = $2`, memberID, competitionID).Scan(&clubID)
	if err == sql.ErrNoRows {
		return "", nil
	}
	return clubID, err
}

// ReplaceMemberLink gives a club's member a new personal link, which ends the
// old one: for the comp sec to send to a member who lost theirs. Only hashes
// are kept, so the old link can't be shown again. The comp sec holds the new
// link too, so it opens only what the club already has: the member becomes a
// person of their own, with the club's coach who is the same person (made
// with Make a coach too, whose page they open), and without the shared links
// added on either's page (ADR 0010). The member ties their other links again
// by pasting them.
func (s *Store) ReplaceMemberLink(ctx context.Context, clubID, memberID string) (string, error) {
	token := newToken()
	err := s.tx(ctx, func(tx *sql.Tx) error {
		var was string
		if err := tx.QueryRowContext(ctx, `SELECT COALESCE(person_id, id) FROM members WHERE id = $1 AND club_id = $2`, memberID, clubID).Scan(&was); err != nil {
			return notFound(err)
		}
		person := newID()
		if _, err := tx.ExecContext(ctx, `UPDATE members SET token_hash = $1, person_id = $2 WHERE id = $3`, hash(token), person, memberID); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM shared_ties WHERE record_id = $1
			OR record_id IN (SELECT id FROM coaches WHERE club_id = $2 AND person_id = $3)`, memberID, clubID, was); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE coaches SET person_id = $1 WHERE club_id = $2 AND person_id = $3`, person, clubID, was); err != nil {
			return err
		}
		// Their kept requirements go with them, unless another page of the
		// old person is still there (ADR 0013).
		return moveKeptIfLeft(ctx, tx, was, person)
	})
	if err != nil {
		return "", err
	}
	return token, nil
}

// RemoveMember removes a member from their club, by who (the club link's
// Who), with their entries and the shared links added on their page.
// Entries already sent stay with each competition, removed by the club
// (keepEntries), before or after the deadline.
func (s *Store) RemoveMember(ctx context.Context, clubID, memberID, who string) error {
	return s.tx(ctx, func(tx *sql.Tx) error {
		club, err := clubName(ctx, tx, clubID)
		if err != nil {
			return err
		}
		now := s.stamp()
		if err := keepEntries(ctx, tx, now, who, club, false, false, `member_id = $3 AND club_id = $4`,
			`partner_member = $3 AND (member_id IS NULL OR member_id <> $3)`, memberID, clubID); err != nil {
			return err
		}
		if err := keepOffers(ctx, tx, now, who, club, `member_id = $3`, memberID); err != nil {
			return err
		}
		if err := affected(tx.ExecContext(ctx, `DELETE FROM members WHERE id = $1 AND club_id = $2`, memberID, clubID)); err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, `DELETE FROM shared_ties WHERE record_id = $1`, memberID); err != nil {
			return err
		}
		return dropSubscriptions(ctx, tx, s.now())
	})
}

// AttachClub enters a club in a competition, through the competition's club
// link, so its members can enter it and the comp sec can send their entries.
// Attaching again does nothing.
func (s *Store) AttachClub(ctx context.Context, clubID, competitionID string) error {
	return s.tx(ctx, func(tx *sql.Tx) error {
		if err := there(ctx, tx, competitionID); err != nil {
			return err
		}
		now := s.stamp()
		if _, err := tx.ExecContext(ctx, `INSERT INTO club_competitions (club_id, competition_id, attached_at) VALUES ($1, $2, $3)
			ON CONFLICT (club_id, competition_id) DO NOTHING`, clubID, competitionID, now); err != nil {
			return err
		}
		return touch(ctx, tx, clubID, now)
	})
}

// ClubCompetitions are the competitions a club is entered in, soonest
// first, but those their organiser deleted (ClubDeleted).
func (s *Store) ClubCompetitions(ctx context.Context, clubID string) ([]Competition, error) {
	return s.competitionsWhere(ctx, clubCompetitions+` AND c.deleted_at = '' ORDER BY c.date, c.name`, clubID)
}

// ClubDeleted are the competitions a club is entered in that their organiser
// deleted, while they can be put back, soonest first.
func (s *Store) ClubDeleted(ctx context.Context, clubID string) ([]Competition, error) {
	return s.competitionsWhere(ctx, clubCompetitions+` AND c.deleted_at <> '' ORDER BY c.date, c.name`, clubID)
}

const clubCompetitions = `FROM competitions c JOIN club_competitions cc ON cc.competition_id = c.id WHERE cc.club_id = $1`

// competitionsWhere are the competitions a query finds, given from its FROM,
// which calls the table c.
func (s *Store) competitionsWhere(ctx context.Context, from string, args ...any) ([]Competition, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+"c."+strings.ReplaceAll(competitionColumns, ", ", ", c.")+` `+from, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Competition
	for rows.Next() {
		c, err := scanCompetition(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// CompetitionClubs are the clubs entered in a competition, by name.
func (s *Store) CompetitionClubs(ctx context.Context, competitionID string) ([]Club, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT c.id, c.name, c.join_token, c.created_at, c.last_used
		FROM clubs c JOIN club_competitions cc ON cc.club_id = c.id
		WHERE cc.competition_id = $1 ORDER BY c.name`, competitionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Club
	for rows.Next() {
		var c Club
		var created, used string
		if err := rows.Scan(&c.ID, &c.Name, &c.JoinLink, &created, &used); err != nil {
			return nil, err
		}
		c.CreatedAt, c.LastUsed = parseTime(created), parseTime(used)
		out = append(out, c)
	}
	slices.SortStableFunc(out, func(a, b Club) int { return competitions.CompareNames(a.Name, b.Name) })
	return out, rows.Err()
}

// MemberEntry is a member's entry for a competition, as kept with their club,
// and whether the club has sent it.
type MemberEntry struct {
	MemberID         string
	MemberName       string
	CompetitionID    string
	Discipline       string // "" for individual trampoline
	PartnerLink      string // a synchro entry's link for the partner to confirm
	PartnerConfirmed bool
	Entry            competitions.Entry
	UpdatedAt        time.Time
	SentAt           time.Time // zero if never sent
	Checked          bool      // the organiser checked it as sent
	Note             string    // the organiser's note on it
	VideoReview      string    // the organiser's review of its videos, as sent
	VideoNote        string
	SignedAt         time.Time // when a coach signed it off; zero if not, or changed since
	SignedBy         string    // the coach who signed it off, or said not yet
	SignNote         string    // the coach's note
	// Unapproved is a sign-off by a coach the competition hasn't approved, at
	// one that approves coaches: it doesn't count, as on Entry.
	Unapproved bool
	// LateAccepted says the organiser accepted a late request for the entry,
	// so a coach can sign it off after sign-offs close.
	LateAccepted bool
	// SignoffAgain is why the organiser asked for another coach to sign it
	// off, until one does: the coach who did was removed by the club.
	SignoffAgain string
	// PartnerGone flags a synchro entry whose partner their club removed,
	// or took out of the competition, until the partner is changed.
	PartnerGone *PartnerGone
}

// SignedOff says whether a coach has signed off the entry as it is now, one
// the competition approved where it approves coaches.
func (e MemberEntry) SignedOff() bool { return !e.SignedAt.IsZero() && !e.Unapproved }

// Unanswered says whether an entry waits for a coach: none has said yes or
// not yet, or the one who signed it off isn't approved.
func (e MemberEntry) Unanswered() bool { return e.SignedBy == "" || e.Unapproved }

// Sent says whether the club has sent this entry to the competition.
func (e MemberEntry) Sent() bool { return !e.SentAt.IsZero() }

// ChangedSinceSent says whether the member changed it after it was sent.
func (e MemberEntry) ChangedSinceSent() bool { return e.Sent() && e.UpdatedAt.After(e.SentAt) }

// SaveMemberEntry keeps a member's validated entry for a competition their
// club is entered in, replacing any they had, until the deadline. The entry
// is under the member's name.
func (s *Store) SaveMemberEntry(ctx context.Context, memberID, competitionID string, e competitions.Entry) error {
	return s.tx(ctx, func(tx *sql.Tx) error {
		var clubID string
		err := tx.QueryRowContext(ctx, `SELECT m.club_id, m.name FROM members m
			JOIN club_competitions cc ON cc.club_id = m.club_id AND cc.competition_id = $2
			WHERE m.id = $1`, memberID, competitionID).Scan(&clubID, &e.Gymnast)
		if err != nil {
			if err == sql.ErrNoRows {
				return ErrNotAttached
			}
			return err
		}
		data, err := json.Marshal(e)
		if err != nil {
			return err
		}
		if err := s.open(ctx, tx, competitionID, changing); err != nil {
			return err
		}
		// After the deadline, with changes open later, only an entry the
		// competition already holds can be changed: a new one can't be sent.
		if s.open(ctx, tx, competitionID, entering) != nil {
			var held int
			if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM entries WHERE competition_id = $1 AND member_id = $2 AND discipline = $3`,
				competitionID, memberID, e.Discipline).Scan(&held); err != nil {
				return err
			}
			if held == 0 {
				return ErrClosed
			}
		}
		now := s.stamp()
		if err := upsertMemberEntry(ctx, tx, memberID, competitionID, e, data, now); err != nil {
			return err
		}
		return touch(ctx, tx, clubID, now)
	})
}

// upsertMemberEntry keeps a member's entry (e, as data), replacing any they
// had: a synchro entry gets a partner link, and naming a different partner
// makes a new one, unconfirmed.
func upsertMemberEntry(ctx context.Context, tx *sql.Tx, memberID, competitionID string, e competitions.Entry, data []byte, now string) error {
	token, err := partnerToken(ctx, tx, `SELECT entry, partner_token FROM member_entries
			WHERE member_id = $1 AND competition_id = $2 AND discipline = $3`, e, memberID, competitionID, e.Discipline)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO member_entries (member_id, competition_id, discipline, entry, updated_at, partner_token, partner_hash)
			VALUES ($1, $2, $3, $4, $5, $6, $7)
			ON CONFLICT (member_id, competition_id, discipline) DO UPDATE SET entry = excluded.entry,
				updated_at = CASE WHEN member_entries.entry = excluded.entry AND member_entries.partner_token = excluded.partner_token
					THEN member_entries.updated_at ELSE excluded.updated_at END, -- saved as it was: not "changed since sent"
				signed_at = CASE WHEN member_entries.entry = excluded.entry THEN member_entries.signed_at ELSE NULL END,
				signed_by = CASE WHEN member_entries.entry = excluded.entry THEN member_entries.signed_by ELSE '' END,
				sign_note = CASE WHEN member_entries.entry = excluded.entry THEN member_entries.sign_note ELSE '' END,
				partner_confirmed = CASE WHEN member_entries.partner_token = excluded.partner_token THEN member_entries.partner_confirmed ELSE FALSE END,
				partner_member = CASE WHEN member_entries.partner_token = excluded.partner_token THEN member_entries.partner_member ELSE NULL END,
				partner_entry = CASE WHEN member_entries.partner_token = excluded.partner_token THEN member_entries.partner_entry ELSE NULL END,
				partner_gone = CASE WHEN member_entries.partner_token = excluded.partner_token
					AND json_extract(member_entries.entry, '$.partner.name') IS json_extract(excluded.entry, '$.partner.name') THEN member_entries.partner_gone ELSE '' END,
				partner_token = excluded.partner_token, partner_hash = excluded.partner_hash`,
		memberID, competitionID, e.Discipline, string(data), now, token, nullHash(token))
	return err
}

// WithdrawMemberEntry removes a member's entry for a competition's
// discipline, until the deadline. A copy already sent stays until the club
// sends again.
func (s *Store) WithdrawMemberEntry(ctx context.Context, memberID, competitionID, discipline string) error {
	return s.tx(ctx, func(tx *sql.Tx) error {
		if err := s.open(ctx, tx, competitionID, changing); err != nil {
			return err
		}
		return affected(tx.ExecContext(ctx, `DELETE FROM member_entries WHERE member_id = $1 AND competition_id = $2 AND discipline = $3`,
			memberID, competitionID, discipline))
	})
}

// memberSignoffCounts is signoffCounts on a member's own copy of an entry,
// a row of member_entries as me, so their club's pages say what the
// organiser's do.
const memberSignoffCounts = `(NOT (SELECT approve_coaches FROM competitions WHERE id = me.competition_id)
	OR EXISTS (SELECT 1 FROM competition_coaches cc WHERE cc.competition_id = me.competition_id
		AND cc.coach_id = me.signed_coach AND cc.status = 'approved' AND me.signed_at >= cc.counts_from))`

const memberEntrySelect = `SELECT me.member_id, m.name, me.competition_id, me.discipline, me.entry, me.updated_at, COALESCE(e.sent_at, ''),
		e.checked_at IS NOT NULL, COALESCE(e.note, ''), COALESCE(e.video_review, ''), COALESCE(e.video_note, ''),
		COALESCE(me.signed_at, ''), me.signed_by, me.sign_note, me.partner_token, me.partner_confirmed, me.signoff_again, me.partner_gone,
		COALESCE(me.signed_at, '') <> '' AND NOT ` + memberSignoffCounts + `,
		COALESCE(e.removal, '') = '' AND EXISTS (SELECT 1 FROM late_requests l WHERE l.competition_id = me.competition_id AND l.entry_id = e.id AND l.status = 'accepted')
	FROM member_entries me
	JOIN members m ON m.id = me.member_id
	LEFT JOIN entries e ON e.member_id = me.member_id AND e.competition_id = me.competition_id AND e.discipline = me.discipline`

// memberEntries runs memberEntrySelect with a condition.
func (s *Store) memberEntries(ctx context.Context, where string, args ...any) ([]MemberEntry, error) {
	rows, err := s.db.QueryContext(ctx, memberEntrySelect+" WHERE "+where+" ORDER BY m.name, me.competition_id, me.discipline", args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []MemberEntry
	for rows.Next() {
		var e MemberEntry
		var entry, updated, sent, signed, partnerGone string
		if err := rows.Scan(&e.MemberID, &e.MemberName, &e.CompetitionID, &e.Discipline, &entry, &updated, &sent, &e.Checked, &e.Note, &e.VideoReview, &e.VideoNote, &signed, &e.SignedBy, &e.SignNote, &e.PartnerLink, &e.PartnerConfirmed, &e.SignoffAgain, &partnerGone, &e.Unapproved, &e.LateAccepted); err != nil {
			return nil, err
		}
		var err error
		if e.PartnerGone, err = readPartnerGone(partnerGone); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(entry), &e.Entry); err != nil {
			return nil, fmt.Errorf("reading %s's entry: %w", e.MemberName, err)
		}
		e.UpdatedAt, e.SentAt, e.SignedAt = parseTime(updated), parseTime(sent), parseTime(signed)
		out = append(out, e)
	}
	slices.SortStableFunc(out, func(a, b MemberEntry) int { return competitions.CompareNames(a.MemberName, b.MemberName) })
	return out, rows.Err()
}

// MemberEntries are a member's entries, one per competition.
func (s *Store) MemberEntries(ctx context.Context, memberID string) ([]MemberEntry, error) {
	return s.memberEntries(ctx, "me.member_id = $1", memberID)
}

// ClubEntries are a club's members' entries for a competition, by member.
func (s *Store) ClubEntries(ctx context.Context, clubID, competitionID string) ([]MemberEntry, error) {
	return s.memberEntries(ctx, "m.club_id = $1 AND me.competition_id = $2", clubID, competitionID)
}

// Send sends a club's members' entries to a competition, until its deadline:
// the competition keeps a copy of each as it is now. memberIDs chooses whose
// (nil for everyone's); sending everyone's also takes back entries the club
// sent for members who have since withdrawn or been removed. It says which
// entries it sent and which it left out, and why.
func (s *Store) Send(ctx context.Context, clubID, competitionID string, memberIDs []string) (SendResult, error) {
	return s.send(ctx, clubID, competitionID, memberIDs, "", false)
}

// SendOwn is a member sending what they just saved themselves: their entry
// for one discipline, and their own offer to judge or help, if any, and
// nothing of anyone else's, or of their other disciplines.
func (s *Store) SendOwn(ctx context.Context, clubID, competitionID, memberID, discipline string) (SendResult, error) {
	return s.send(ctx, clubID, competitionID, []string{memberID}, discipline, true)
}

// send is Send; with discipline, only that discipline's entries of those
// members; with own, only those members' offers go with them.
func (s *Store) send(ctx context.Context, clubID, competitionID string, memberIDs []string, discipline string, own bool) (SendResult, error) {
	var result SendResult
	err := s.tx(ctx, func(tx *sql.Tx) error {
		var name string
		err := tx.QueryRowContext(ctx, `SELECT c.name FROM clubs c
			JOIN club_competitions cc ON cc.club_id = c.id AND cc.competition_id = $2
			WHERE c.id = $1`, clubID, competitionID).Scan(&name)
		if err != nil {
			if err == sql.ErrNoRows {
				return ErrNotAttached
			}
			return err
		}
		if err := s.open(ctx, tx, competitionID, changing); err != nil {
			return err
		}

		type pending struct {
			member, name, discipline, entry string
			signedAt                        sql.NullString
			signedBy, signNote, signedCoach string
			signoffAgain, partnerGone       string
			partnerConfirmed                bool
			partnerMember, partnerEntry     sql.NullString
		}
		rows, err := tx.QueryContext(ctx, `SELECT me.member_id, m.name, me.discipline, me.entry, me.signed_at, me.signed_by, me.sign_note, me.signed_coach,
			me.partner_confirmed, me.partner_member, me.partner_entry, me.signoff_again, me.partner_gone FROM member_entries me
			JOIN members m ON m.id = me.member_id
			WHERE m.club_id = $1 AND me.competition_id = $2`, clubID, competitionID)
		if err != nil {
			return err
		}
		var all []pending
		for rows.Next() {
			var p pending
			if err := rows.Scan(&p.member, &p.name, &p.discipline, &p.entry, &p.signedAt, &p.signedBy, &p.signNote, &p.signedCoach,
				&p.partnerConfirmed, &p.partnerMember, &p.partnerEntry, &p.signoffAgain, &p.partnerGone); err != nil {
				rows.Close()
				return err
			}
			all = append(all, p)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return err
		}
		chosen := all
		if memberIDs != nil {
			want := map[string]bool{}
			for _, id := range memberIDs {
				want[id] = true
			}
			chosen = nil
			for _, p := range all {
				if want[p.member] && (discipline == "" || p.discipline == discipline) {
					chosen = append(chosen, p)
				}
			}
		} else {
			// Everyone's: what the competition has from this club becomes
			// exactly this, but for what the club removed, which the
			// organiser keeps.
			if _, err := tx.ExecContext(ctx, `DELETE FROM entries WHERE competition_id = $1 AND club_id = $2 AND club_removed_at = ''
				AND NOT EXISTS (SELECT 1 FROM member_entries me JOIN members m ON m.id = me.member_id
					WHERE m.club_id = $2 AND me.competition_id = $1
					AND me.member_id = entries.member_id AND me.discipline = entries.discipline)`, competitionID, clubID); err != nil {
				return err
			}
			if err := dropEntryRows(ctx, tx, competitionID); err != nil {
				return err
			}
		}

		now := s.stamp()
		newOpen := s.open(ctx, tx, competitionID, entering) == nil // after the deadline, only entries already made
		result = SendResult{}
		kept := chosen[:0]
		for _, p := range chosen {
			key := SentEntry{MemberID: p.member, Discipline: p.discipline}
			// An entry the organiser removed isn't sent again.
			if removal, err := removalOf(ctx, tx, competitionID, p.member, p.discipline); err != nil {
				return err
			} else if removal == Removed {
				result.Removed = append(result.Removed, key)
				continue
			}
			if !newOpen {
				var n int
				if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM entries WHERE competition_id = $1 AND member_id = $2 AND discipline = $3`,
					competitionID, p.member, p.discipline).Scan(&n); err != nil {
					return err
				}
				if n == 0 {
					result.Closed = append(result.Closed, key)
					continue
				}
			}
			kept = append(kept, p)
		}
		chosen = kept
		for _, p := range chosen {
			result.Sent = append(result.Sent, SentEntry{MemberID: p.member, Discipline: p.discipline})
			if _, err := tx.ExecContext(ctx, `INSERT INTO entries (id, competition_id, club_id, member_id, discipline, club_name, individual, gymnast, entry, sent_at,
				signed_at, signed_by, sign_note, partner_confirmed, partner_member, partner_entry, signed_coach, entered_at, signoff_again, partner_gone)
				VALUES ($1, $2, $3, $4, $12, $5, FALSE, $6, $7, $8, $9, $10, $11, $13, $14, $15, $16, $8, $17, $18)
				ON CONFLICT (competition_id, member_id, discipline) DO UPDATE
				SET entry = excluded.entry, gymnast = excluded.gymnast, club_name = excluded.club_name, sent_at = excluded.sent_at,
					entered_at = CASE WHEN json_extract(entries.entry, '$.level') = json_extract(excluded.entry, '$.level') THEN entries.entered_at ELSE excluded.entered_at END,
					let_in = CASE WHEN json_extract(entries.entry, '$.level') = json_extract(excluded.entry, '$.level') THEN entries.let_in ELSE FALSE END,
					signed_at = excluded.signed_at, signed_by = excluded.signed_by, sign_note = excluded.sign_note, signed_coach = excluded.signed_coach,
					signoff_again = excluded.signoff_again, partner_gone = excluded.partner_gone,
					resent = entries.resent OR (entries.removal = 'held' AND entries.entry <> excluded.entry),
					partner_confirmed = excluded.partner_confirmed, partner_member = excluded.partner_member, partner_entry = excluded.partner_entry,
					checked_at = CASE WHEN entries.entry = excluded.entry THEN entries.checked_at ELSE NULL END,
					video_review = CASE WHEN entries.entry = excluded.entry THEN entries.video_review ELSE '' END`,
				newID(), competitionID, clubID, p.member, name, p.name, p.entry, now, p.signedAt, p.signedBy, p.signNote,
				p.discipline, p.partnerConfirmed, p.partnerMember, p.partnerEntry, p.signedCoach, p.signoffAgain, p.partnerGone); err != nil {
				return err
			}
		}
		if err := full(ctx, tx, competitionID); err != nil {
			return err
		}
		// What members offer to judge and help goes with the club's entries.
		offersOf := ""
		if own {
			offersOf = memberIDs[0]
		}
		if err := sendOffers(ctx, tx, clubID, name, competitionID, now, offersOf); err != nil {
			return err
		}
		return touch(ctx, tx, clubID, now)
	})
	if err != nil {
		return SendResult{}, err
	}
	return result, nil
}

// SentEntry names a member's entry for a competition, by member and
// discipline.
type SentEntry struct{ MemberID, Discipline string }

// SendResult is what sending did: the entries it sent, and those it left out
// because the organiser removed them (Removed) or new entries have closed and
// the competition holds no copy (Closed).
type SendResult struct {
	Sent, Closed, Removed []SentEntry
}

// Member is one of a club's members, by id.
func (s *Store) Member(ctx context.Context, clubID, memberID string) (Member, error) {
	var m Member
	var created string
	err := s.db.QueryRowContext(ctx, `SELECT id, club_id, name, COALESCE(coach_id, ''), created_at, COALESCE(person_id, id) FROM members WHERE id = $1 AND club_id = $2`, memberID, clubID).
		Scan(&m.ID, &m.ClubID, &m.Name, &m.CoachID, &created, &m.PersonID)
	m.CreatedAt = parseTime(created)
	return m, notFound(err)
}

// ClubEntered says whether a club is entered in a competition.
func (s *Store) ClubEntered(ctx context.Context, clubID, competitionID string) (bool, error) {
	var n int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM club_competitions WHERE club_id = $1 AND competition_id = $2`, clubID, competitionID).Scan(&n)
	return n > 0, err
}

// ClubName is a club's name, by id.
func (s *Store) ClubName(ctx context.Context, id string) (string, error) {
	var name string
	err := s.db.QueryRowContext(ctx, `SELECT name FROM clubs WHERE id = $1`, id).Scan(&name)
	return name, notFound(err)
}
