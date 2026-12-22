package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"time"

	"tariffCalculator/competitions"
)

// Coaches sign off their members' routines (ADR 0004 Decision 11). The comp
// sec adds them to the club; each has a personal link, stored as its hash. A
// member's coach is chosen by the member or the comp sec. A coach sees their
// own members and those without a coach, or every member when the club says so.

// Coach is one of a club's coaches.
type Coach struct {
	ID        string
	ClubID    string
	Name      string
	SignsOff  bool // the club lets them sign off routines (ADR 0007 Decision 3)
	CreatedAt time.Time
	PersonID  string // who they are, with their other roles (ADR 0010)
	// Member is the club's member who is the same person, whose link opens
	// the coach's page too (ADR 0010); "" for none. Only Coaches fills it in.
	Member string
}

// CreateCoach adds a coach to a club and returns them with their link. The
// name must already be checked.
func (s *Store) CreateCoach(ctx context.Context, clubID, name string) (Coach, string, error) {
	now := s.stamp()
	c := Coach{ID: newID(), ClubID: clubID, Name: name, SignsOff: true, CreatedAt: parseTime(now)}
	token := newToken()
	err := s.tx(ctx, func(tx *sql.Tx) error {
		var n int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM coaches WHERE club_id = $1`, clubID).Scan(&n); err != nil {
			return err
		}
		if n >= MaxCoaches {
			return ErrLimit
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO coaches (id, club_id, token_hash, name, created_at, person_id) VALUES ($1, $2, $3, $4, $5, $1)`,
			c.ID, clubID, hash(token), name, now); err != nil {
			return err
		}
		return touch(ctx, tx, clubID, now)
	})
	if err != nil {
		return Coach{}, "", err
	}
	return c, token, nil
}

// MaxCoaches is the most coaches a club can have.
const MaxCoaches = 50

// Coaches are a club's coaches, by name.
func (s *Store) Coaches(ctx context.Context, clubID string) ([]Coach, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, club_id, name, signs_off, created_at, COALESCE(person_id, id),
		COALESCE((SELECT m.name FROM members m WHERE m.club_id = coaches.club_id AND m.person_id = coaches.person_id ORDER BY m.created_at LIMIT 1), '')
		FROM coaches WHERE club_id = $1 ORDER BY name, created_at`, clubID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Coach
	for rows.Next() {
		var c Coach
		var created string
		if err := rows.Scan(&c.ID, &c.ClubID, &c.Name, &c.SignsOff, &created, &c.PersonID, &c.Member); err != nil {
			return nil, err
		}
		c.CreatedAt = parseTime(created)
		out = append(out, c)
	}
	slices.SortStableFunc(out, func(a, b Coach) int { return competitions.CompareNames(a.Name, b.Name) })
	return out, rows.Err()
}

// CoachByLink is the coach a link belongs to, or a personal link's Via to
// them opens (ADR 0010). It marks their club used (markUsed).
func (s *Store) CoachByLink(ctx context.Context, token string) (Coach, error) {
	var c Coach
	var created, used string
	where, args, err := recordWhere(ctx, s.db, token)
	if err != nil {
		return Coach{}, err
	}
	err = s.db.QueryRowContext(ctx, `SELECT id, club_id, name, signs_off, created_at, COALESCE(person_id, id),
		(SELECT last_used FROM clubs WHERE clubs.id = coaches.club_id) FROM coaches WHERE (`+where+`)
		AND NOT EXISTS (SELECT 1 FROM clubs WHERE clubs.id = coaches.club_id AND clubs.rehearsal_id IS NOT NULL)`, args...).
		Scan(&c.ID, &c.ClubID, &c.Name, &c.SignsOff, &created, &c.PersonID, &used)
	if err != nil {
		return Coach{}, notFound(err)
	}
	c.CreatedAt = parseTime(created)
	if _, err := s.markUsed(ctx, c.ClubID, used); err != nil {
		return Coach{}, err
	}
	return c, nil
}

// ReplaceCoachLink gives a coach a new link, which ends the old one. The comp
// sec holds the new link too, so it opens only the coach: they become a
// person of their own, without the shared links added on their page (ADR
// 0010). A coach made with Make a coach too leaves the member this way, so
// the member's link no longer opens them. The coach ties their other links
// again by pasting them.
func (s *Store) ReplaceCoachLink(ctx context.Context, clubID, coachID string) (string, error) {
	token := newToken()
	err := s.tx(ctx, func(tx *sql.Tx) error {
		var was string
		if err := tx.QueryRowContext(ctx, `SELECT COALESCE(person_id, id) FROM coaches WHERE id = $1 AND club_id = $2`, coachID, clubID).Scan(&was); err != nil {
			return notFound(err)
		}
		person := newID()
		if err := affected(tx.ExecContext(ctx, `UPDATE coaches SET token_hash = $1, person_id = $2 WHERE id = $3 AND club_id = $4`,
			hash(token), person, coachID, clubID)); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM shared_ties WHERE record_id = $1`, coachID); err != nil {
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

// RemoveCoach removes a coach, by who (the club link's Who), and the shared
// links added on their page. Their members have no coach until one is
// chosen; sign-offs they gave stay, and count where a competition approved
// them: each competition they were sent to keeps them, removed by the club
// (keepCoaches).
func (s *Store) RemoveCoach(ctx context.Context, clubID, coachID, who string) error {
	return s.tx(ctx, func(tx *sql.Tx) error {
		club, err := clubName(ctx, tx, clubID)
		if err != nil {
			return err
		}
		if err := keepCoaches(ctx, tx, s.stamp(), who, club, `cc.coach_id = $3 AND cc.club_id = $4`, coachID, clubID); err != nil {
			return err
		}
		if err := affected(tx.ExecContext(ctx, `DELETE FROM coaches WHERE id = $1 AND club_id = $2`, coachID, clubID)); err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, `DELETE FROM shared_ties WHERE record_id = $1`, coachID); err != nil {
			return err
		}
		return dropSubscriptions(ctx, tx, s.now())
	})
}

// SetCoachesSeeAll says whether every coach sees every member of the club.
func (s *Store) SetCoachesSeeAll(ctx context.Context, clubID string, on bool) error {
	return affected(s.db.ExecContext(ctx, `UPDATE clubs SET coaches_see_all = $1 WHERE id = $2`, on, clubID))
}

// SetMemberCoach chooses a member's coach, one of their club's ("" for none).
func (s *Store) SetMemberCoach(ctx context.Context, clubID, memberID, coachID string) error {
	if coachID == "" {
		return affected(s.db.ExecContext(ctx, `UPDATE members SET coach_id = NULL WHERE id = $1 AND club_id = $2`, memberID, clubID))
	}
	return affected(s.db.ExecContext(ctx, `UPDATE members SET coach_id = $1
		WHERE id = $2 AND club_id = $3 AND EXISTS (SELECT 1 FROM coaches WHERE id = $1 AND club_id = $3)`, coachID, memberID, clubID))
}

// coachSees is the condition, on members m and their club, for the members a
// coach ($1, of club $2) sees.
const coachSees = `m.club_id = $2 AND (m.coach_id = $1 OR m.coach_id IS NULL
	OR (SELECT coaches_see_all FROM clubs WHERE id = $2))`

// CoachEntries are the entries a coach sees: their members', those of members
// without a coach, or every member's if the club says so.
func (s *Store) CoachEntries(ctx context.Context, c Coach) ([]MemberEntry, error) {
	return s.memberEntries(ctx, coachSees, c.ID, c.ClubID)
}

// CoachOwn are a coach's own entries, for those they can't sign off: the
// members of their club who are them (ADR 0010), and the pairs they're the
// confirmed partner in.
func (s *Store) CoachOwn(ctx context.Context, c Coach) (members []string, pairs []PairEntry, err error) {
	if c.PersonID == "" {
		return nil, nil, nil
	}
	rows, err := s.db.QueryContext(ctx, `SELECT id FROM members WHERE club_id = $1 AND person_id = $2`, c.ClubID, c.PersonID)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, nil, err
		}
		members = append(members, id)
	}
	if err := rows.Err(); err != nil || len(members) == 0 {
		return members, nil, err
	}
	pairs, err = s.pairEntries(ctx, `%s.partner_member IN (SELECT id FROM members WHERE club_id = $1 AND person_id = $2)`, c.ClubID, c.PersonID)
	return members, pairs, err
}

// SignOff records a coach's sign-off of a member's entry for a competition
// (signed false: not yet), under the coach's name, with a note for the member
// and comp sec. The coach must see the member and be one the club lets sign
// off. Changing the entry clears it; sending it takes the sign-off to the
// competition with it.
func (s *Store) SignOff(ctx context.Context, c Coach, memberID, competitionID, discipline string, signed bool, note string) error {
	var at any
	if signed {
		at = s.stamp()
	}
	return s.tx(ctx, func(tx *sql.Tx) error {
		if err := affected(tx.ExecContext(ctx, fmt.Sprintf(`UPDATE member_entries SET signed_at = $3, signed_by = $4, sign_note = $5, signed_coach = $1,
			signoff_again = CASE WHEN $3 IS NULL THEN signoff_again ELSE '' END
			WHERE member_id = $6 AND competition_id = $7 AND discipline = $8 AND member_id IN (SELECT m.id FROM members m WHERE %s)
			AND (SELECT signs_off FROM coaches WHERE id = $1)`, coachSees),
			c.ID, c.ClubID, at, c.Name, note, memberID, competitionID, discipline)); err != nil {
			return err
		}
		// The competition's copy, if it's the entry the coach signed: so a
		// sign-off reaches it without sending again, after changes close too.
		_, err := tx.ExecContext(ctx, `UPDATE entries SET signed_at = $1, signed_by = $2, sign_note = $3, signed_coach = $4,
			signoff_again = CASE WHEN $1 IS NULL THEN signoff_again ELSE '' END
			WHERE member_id = $5 AND competition_id = $6 AND discipline = $7
			AND entry = (SELECT entry FROM member_entries WHERE member_id = $5 AND competition_id = $6 AND discipline = $7)`,
			at, c.Name, note, c.ID, memberID, competitionID, discipline)
		return err
	})
}

// SignOffHeld records a coach's sign-off on the competition's copy of a
// member's entry, when the member's own version can't be sent any more: the
// copy is what the coach saw. seen is its Entry.ID as shown; if the copy has
// since been replaced, nothing is signed and it returns ErrNotFound.
func (s *Store) SignOffHeld(ctx context.Context, c Coach, memberID, competitionID, discipline, seen string, signed bool, note string) error {
	var at any
	if signed {
		at = s.stamp()
	}
	return affected(s.db.ExecContext(ctx, `UPDATE entries SET signed_at = $1, signed_by = $2, sign_note = $3, signed_coach = $4,
		signoff_again = CASE WHEN $1 IS NULL THEN signoff_again ELSE '' END
		WHERE id = $5 AND club_id = $6 AND member_id = $7 AND competition_id = $8 AND discipline = $9
		AND (SELECT signs_off FROM coaches WHERE id = $4)`,
		at, c.Name, note, c.ID, seen, c.ClubID, memberID, competitionID, discipline))
}

// SetCoachSignsOff says whether one of a club's coaches signs off routines.
func (s *Store) SetCoachSignsOff(ctx context.Context, clubID, coachID string, on bool) error {
	return affected(s.db.ExecContext(ctx, `UPDATE coaches SET signs_off = $1 WHERE id = $2 AND club_id = $3`, on, coachID, clubID))
}

// CoachQualification is one of a coach's qualifications, with its
// certificate (ADR 0007 Decision 4), kept until the comp sec removes it, or
// the coach or club goes.
type CoachQualification struct {
	ID            string
	CoachID       string
	Qualification string // its key in competitions.Qualifications
	CertType      string // the certificate's media type, e.g. "application/pdf"
	UploadedAt    time.Time
}

// MaxQualifications is the most qualifications a coach can have.
const MaxQualifications = 4

// Certificates are kept in the database, so the room they take is limited
// (ADR 0007 Decision 9): each one, each club's, and each competition's
// individuals' coaches', and none is taken when the disk is nearly full.
const (
	// MaxCertificateBytes is the largest certificate.
	MaxCertificateBytes = 3 << 20
	// MaxClubCertificateBytes is the most a club's coaches' certificates
	// take together.
	MaxClubCertificateBytes = 60 << 20
	// MaxCompetitionCertificateBytes is the most the certificates of the
	// coaches a competition's individuals name take together.
	MaxCompetitionCertificateBytes = 60 << 20
	// minFreeBytes is the space the data directory's disk keeps free: below
	// it, no certificate is taken.
	minFreeBytes = 1 << 30
)

var (
	// ErrCertificateTooBig is a certificate over MaxCertificateBytes.
	ErrCertificateTooBig = errors.New("the certificate is too big")
	// ErrCertificatesFull is a certificate that would take a club's or a
	// competition's certificates over their total.
	ErrCertificatesFull = errors.New("no room for more certificates")
	// ErrDiskFull is a certificate refused because the disk is nearly full.
	ErrDiskFull = errors.New("the server is short of space")
)

// roomFor checks a certificate fits: no bigger than one can be, within the
// total with used bytes already kept, and with the disk not nearly full. The
// free space is only checked where it can be told.
func (s *Store) roomFor(certificate []byte, used, total int64) error {
	n := int64(len(certificate))
	switch {
	case n > MaxCertificateBytes:
		return ErrCertificateTooBig
	case used+n > total:
		return ErrCertificatesFull
	}
	if free, err := s.free(); err == nil && free < minFreeBytes {
		return ErrDiskFull
	}
	return nil
}

// AddQualification gives one of a club's coaches a qualification, with its
// certificate, already checked, of a type certType.
func (s *Store) AddQualification(ctx context.Context, clubID, coachID, qualification, certType string, certificate []byte) (CoachQualification, error) {
	now := s.stamp()
	q := CoachQualification{ID: newID(), CoachID: coachID, Qualification: qualification, CertType: certType, UploadedAt: parseTime(now)}
	err := s.tx(ctx, func(tx *sql.Tx) error {
		var n int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM coach_qualifications q JOIN coaches c ON c.id = q.coach_id WHERE c.id = $1 AND c.club_id = $2`, coachID, clubID).Scan(&n); err != nil {
			return err
		}
		if n >= MaxQualifications {
			return ErrLimit
		}
		used, err := clubCertificateBytes(ctx, tx, clubID)
		if err != nil {
			return err
		}
		if err := s.roomFor(certificate, used, MaxClubCertificateBytes); err != nil {
			return err
		}
		res, err := tx.ExecContext(ctx, `INSERT INTO coach_qualifications (id, coach_id, qualification, cert_type, certificate, uploaded_at)
			SELECT $1, id, $3, $4, $5, $6 FROM coaches WHERE id = $2 AND club_id = $7`, q.ID, coachID, qualification, certType, certificate, now, clubID)
		if err := affected(res, err); err != nil {
			return err
		}
		return touch(ctx, tx, clubID, now)
	})
	return q, err
}

// Qualifications are a club's coaches' qualifications, by coach id, in the
// order they were added.
func (s *Store) Qualifications(ctx context.Context, clubID string) (map[string][]CoachQualification, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT q.id, q.coach_id, q.qualification, q.cert_type, q.uploaded_at
		FROM coach_qualifications q JOIN coaches c ON c.id = q.coach_id WHERE c.club_id = $1 ORDER BY q.uploaded_at, q.rowid`, clubID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string][]CoachQualification{}
	for rows.Next() {
		var q CoachQualification
		var at string
		if err := rows.Scan(&q.ID, &q.CoachID, &q.Qualification, &q.CertType, &at); err != nil {
			return nil, err
		}
		q.UploadedAt = parseTime(at)
		out[q.CoachID] = append(out[q.CoachID], q)
	}
	return out, rows.Err()
}

// RemoveQualification removes one of a club's coaches' qualifications, and
// its certificate.
func (s *Store) RemoveQualification(ctx context.Context, clubID, id string) error {
	return affected(s.db.ExecContext(ctx, `DELETE FROM coach_qualifications
		WHERE id = $1 AND coach_id IN (SELECT id FROM coaches WHERE club_id = $2)`, id, clubID))
}

// Certificate is the certificate of one of a club's coaches' qualifications:
// its media type and bytes.
func (s *Store) Certificate(ctx context.Context, clubID, id string) (string, []byte, error) {
	var certType string
	var data []byte
	err := s.db.QueryRowContext(ctx, `SELECT q.cert_type, q.certificate FROM coach_qualifications q JOIN coaches c ON c.id = q.coach_id
		WHERE q.id = $1 AND c.club_id = $2`, id, clubID).Scan(&certType, &data)
	return certType, data, notFound(err)
}

// CoachesSeeAll says whether every coach of a club sees every member.
func (s *Store) CoachesSeeAll(ctx context.Context, clubID string) (bool, error) {
	var on bool
	err := s.db.QueryRowContext(ctx, `SELECT coaches_see_all FROM clubs WHERE id = $1`, clubID).Scan(&on)
	return on, notFound(err)
}
