package store

import (
	"cmp"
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

// Competition is a stored competition. Its club and individual links are
// shared, so they're kept to show again; its admin link is shown once, when
// it's made or replaced.
type Competition struct {
	ID string
	competitions.Competition
	ClubLink       string // comp secs attach their club and send its entries
	IndividualLink string // individuals enter directly, if Individuals allows
	CreatedAt      time.Time
	Timetable      *competitions.Schedule // the organiser's draft timetable and its setup; nil until set up
	Published      *competitions.Schedule // the copy attendees see; nil until published
	// NotifyDue is when the changes waiting are told (ADR 0008), zero for
	// none; NoWait sends them at once on the competition's days.
	NotifyDue time.Time
	NoWait    bool
	// Messages lets people at the competition send the organiser messages
	// from their own pages (on unless the organiser turns it off).
	Messages bool
	// ClubsSend is the organiser taking club members' entries and requests
	// only as their club sends them (migration 55): a member's own save or
	// ask waits for the club, whatever the club lets its members send.
	ClubsSend bool
	// MadeAs is how it was made (MadeNew, MadeCopy or MadeRehearsal), and
	// CopiedFrom the name of the competition it was copied from.
	MadeAs, CopiedFrom string
	// SetupKeptAt is when its people were deleted, keeping its set-up to
	// copy (zero while it has them); DeletesAt when it's deleted, or its
	// people are; Extended a rehearsal copy kept 30 days longer.
	SetupKeptAt, DeletesAt time.Time
	Extended               bool
	// DeletedAt is when its organiser deleted it (zero if they haven't) and
	// DeletedBy which link did; DeleteAskedAt when they asked for it to be
	// deleted now, and DeleteAskedWhy why; PutBackAt when it was last put
	// back, until the admin link is replaced (deleted.go).
	DeletedAt      time.Time
	DeletedBy      string
	DeleteAskedAt  time.Time
	DeleteAskedWhy string
	PutBackAt      time.Time
}

// CreateCompetition stores a validated competition and returns it with its
// admin link.
func (s *Store) CreateCompetition(ctx context.Context, c competitions.Competition) (Competition, string, error) {
	levels, err := json.Marshal(c.Levels)
	if err != nil {
		return Competition{}, "", fmt.Errorf("encoding levels: %w", err)
	}
	out := Competition{ID: newID(), Competition: c, ClubLink: newToken(), IndividualLink: newToken(), CreatedAt: parseTime(s.stamp()), Messages: true}
	admin := newToken()
	video, err := json.Marshal(c.Video)
	if err != nil {
		return Competition{}, "", fmt.Errorf("encoding video: %w", err)
	}
	split, err := json.Marshal(c.Split)
	if err != nil {
		return Competition{}, "", fmt.Errorf("encoding split: %w", err)
	}
	events, err := json.Marshal(otherEvents{c.Synchro, c.Tumbling, c.DMT})
	if err != nil {
		return Competition{}, "", fmt.Errorf("encoding events: %w", err)
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO competitions
		(id, admin_hash, club_token, club_hash, individual_token, individual_hash, name, date, deadline, individuals, levels, created_at, delete_after, video, signoff, split, events, live_at, levels_ordered)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, TRUE)`,
		out.ID, hash(admin), out.ClubLink, hash(out.ClubLink), out.IndividualLink, hash(out.IndividualLink),
		c.Name, c.Date, c.Deadline.UTC().Format(timeLayout), c.Individuals, string(levels),
		out.CreatedAt.Format(timeLayout), c.DeleteAfter().Format(timeLayout), string(video), c.Signoff, string(split), string(events), formatTime(c.LiveAt))
	if err != nil {
		return Competition{}, "", fmt.Errorf("storing the competition: %w", err)
	}
	return out, admin, nil
}

// MadeCompetition is a competition as the maintainer's page lists it: its
// name, its (first) day and when it was made. Nothing about who made it.
type MadeCompetition struct {
	ID        string
	Name      string
	Date      string // as competitions.DateLayout
	CreatedAt time.Time
	// MadeAs is how it was made (MadeNew, MadeCopy or MadeRehearsal), and
	// CopiedFrom the name copied; SetupKept a kept set-up.
	MadeAs, CopiedFrom string
	SetupKept          bool
}

// MadeCompetitions are the competitions there are, newest first, for the
// maintainer's page: all but a sandbox copy's, which its seed made, and
// those deleted, which it lists apart (DeletedCompetitions).
func (s *Store) MadeCompetitions(ctx context.Context) ([]MadeCompetition, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, name, date, created_at, made_as, copied_from, setup_kept_at <> '' FROM competitions
		WHERE deleted_at = '' AND id NOT IN (SELECT id FROM sandbox_items WHERE kind = 'competition')
		ORDER BY created_at DESC, rowid DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []MadeCompetition
	for rows.Next() {
		var c MadeCompetition
		var created string
		if err := rows.Scan(&c.ID, &c.Name, &c.Date, &created, &c.MadeAs, &c.CopiedFrom, &c.SetupKept); err != nil {
			return nil, err
		}
		c.CreatedAt = parseTime(created)
		out = append(out, c)
	}
	return out, rows.Err()
}

const competitionColumns = `id,club_token, individual_token, name, date, deadline, individuals, levels, created_at, video, signoff, split, timetable, events, officials, levels_ordered, approve_coaches, coach_levels, published_timetable, live_at, notify_due, notify_no_wait, fees, limits, late, changes_until, signoffs_until, messages, clubs_send, made_as, copied_from, setup_kept_at, delete_after, extended, deleted_at, deleted_by, delete_asked_at, delete_asked_why, put_back_at`

// scanCompetition reads a row of competitionColumns.
func scanCompetition(row interface{ Scan(...any) error }) (Competition, error) {
	var c Competition
	var deadline, levels, created, video, liveAt, notifyDue, fees, limits, late, changesUntil, signoffsUntil, kept, deletes, deleted, asked, putBack string
	var split, timetable, events, officials, coachLevels, publishedTimetable string
	var ordered bool
	if err := row.Scan(&c.ID, &c.ClubLink, &c.IndividualLink, &c.Name, &c.Date, &deadline, &c.Individuals, &levels, &created, &video, &c.Signoff, &split, &timetable, &events, &officials, &ordered, &c.ApproveCoaches, &coachLevels, &publishedTimetable, &liveAt, &notifyDue, &c.NoWait, &fees, &limits, &late, &changesUntil, &signoffsUntil, &c.Messages, &c.ClubsSend, &c.MadeAs, &c.CopiedFrom, &kept, &deletes, &c.Extended, &deleted, &c.DeletedBy, &asked, &c.DeleteAskedWhy, &putBack); err != nil {
		return Competition{}, notFound(err)
	}
	if publishedTimetable != "" {
		c.Published = &competitions.Schedule{}
		if err := json.Unmarshal([]byte(publishedTimetable), c.Published); err != nil {
			return Competition{}, fmt.Errorf("reading competition %s's published timetable: %w", c.ID, err)
		}
	}
	if err := json.Unmarshal([]byte(late), &c.Late); err != nil {
		return Competition{}, fmt.Errorf("reading competition %s's late changes: %w", c.ID, err)
	}
	if err := json.Unmarshal([]byte(limits), &c.Limits); err != nil {
		return Competition{}, fmt.Errorf("reading competition %s's limits: %w", c.ID, err)
	}
	if err := json.Unmarshal([]byte(fees), &c.Fees); err != nil {
		return Competition{}, fmt.Errorf("reading competition %s's fees: %w", c.ID, err)
	}
	if err := json.Unmarshal([]byte(coachLevels), &c.CoachLevels); err != nil {
		return Competition{}, fmt.Errorf("reading competition %s's coach levels: %w", c.ID, err)
	}
	if err := json.Unmarshal([]byte(officials), &c.Officials); err != nil {
		return Competition{}, fmt.Errorf("reading competition %s's officials: %w", c.ID, err)
	}
	var ev otherEvents
	if err := json.Unmarshal([]byte(events), &ev); err != nil {
		return Competition{}, fmt.Errorf("reading competition %s's events: %w", c.ID, err)
	}
	c.Synchro, c.Tumbling, c.DMT = ev.Synchro, ev.Tumbling, ev.DMT
	if err := json.Unmarshal([]byte(split), &c.Split); err != nil {
		return Competition{}, fmt.Errorf("reading competition %s's split: %w", c.ID, err)
	}
	if timetable != "" {
		c.Timetable = &competitions.Schedule{}
		if err := json.Unmarshal([]byte(timetable), c.Timetable); err != nil {
			return Competition{}, fmt.Errorf("reading competition %s's timetable: %w", c.ID, err)
		}
	}
	if err := json.Unmarshal([]byte(video), &c.Video); err != nil {
		return Competition{}, fmt.Errorf("reading competition %s's video: %w", c.ID, err)
	}
	if err := json.Unmarshal([]byte(levels), &c.Levels); err != nil {
		return Competition{}, fmt.Errorf("reading competition %s's levels: %w", c.ID, err)
	}
	if !ordered {
		c.Levels, c.Synchro = competitions.OrderLevels(nil, c.Levels), competitions.OrderLevels(nil, c.Synchro)
	}
	c.Deadline, c.CreatedAt, c.LiveAt, c.NotifyDue = parseTime(deadline), parseTime(created), parseTime(liveAt), parseTime(notifyDue)
	c.ChangesUntil, c.SignoffsUntil = parseTime(changesUntil), parseTime(signoffsUntil)
	c.SetupKeptAt, c.DeletesAt = parseTime(kept), parseTime(deletes)
	c.DeletedAt, c.DeleteAskedAt, c.PutBackAt = parseTime(deleted), parseTime(asked), parseTime(putBack)
	// The timetables leave out what's planned for an event no longer offered.
	for _, t := range []*competitions.Schedule{c.Timetable, c.Published} {
		if t != nil {
			t.SetOffered(c.EventNames())
		}
	}
	return c, nil
}

// competitionBy finds a competition by one of its links' hashes; a
// DeletedError for a deleted one.
func (s *Store) competitionBy(ctx context.Context, column, token string) (Competition, error) {
	return notDeleted(scanCompetition(s.db.QueryRowContext(ctx,
		`SELECT `+competitionColumns+` FROM competitions WHERE `+column+` = $1`, hash(token))))
}

// sharedLink finds a competition by its club or individual link: never a
// rehearsal copy or a kept set-up, which nobody enters, and a DeletedError
// for a deleted one.
func (s *Store) sharedLink(ctx context.Context, column, token string) (Competition, error) {
	return notDeleted(scanCompetition(s.db.QueryRowContext(ctx,
		`SELECT `+competitionColumns+` FROM competitions WHERE `+column+` = $1 AND made_as <> 'rehearsal' AND setup_kept_at = ''`, hash(token))))
}

// CompetitionByAdmin is the competition an admin link opens.
func (s *Store) CompetitionByAdmin(ctx context.Context, token string) (Competition, error) {
	return s.competitionBy(ctx, "admin_hash", token)
}

// CompetitionByClubLink is the competition a club link enters.
func (s *Store) CompetitionByClubLink(ctx context.Context, token string) (Competition, error) {
	return s.sharedLink(ctx, "club_hash", token)
}

// CompetitionByIndividualLink is the competition an individual link enters,
// while it takes individual entries.
func (s *Store) CompetitionByIndividualLink(ctx context.Context, token string) (Competition, error) {
	c, err := s.sharedLink(ctx, "individual_hash", token)
	var gone *DeletedError
	if err == nil && !c.Individuals || errors.As(err, &gone) && !gone.Competition.Individuals {
		return Competition{}, ErrNotFound
	}
	return c, err
}

// Competition is a competition by id; a DeletedError for a deleted one
// (CompetitionEvenDeleted finds those too).
func (s *Store) Competition(ctx context.Context, id string) (Competition, error) {
	return notDeleted(s.CompetitionEvenDeleted(ctx, id))
}

// ReplaceCompetitionAdmin gives a competition a new admin link, which ends
// the old one: after it's put back, what the organiser is asked to do.
func (s *Store) ReplaceCompetitionAdmin(ctx context.Context, id string) (string, error) {
	admin := newToken()
	return admin, affected(s.db.ExecContext(ctx, `UPDATE competitions SET admin_hash = $1, put_back_at = '' WHERE id = $2`, hash(admin), id))
}

// Entry is the competition's copy of an entry, as a club sent it or an
// individual entered it.
type Entry struct {
	ID            string
	CompetitionID string
	ClubID        string // "" for an individual, or once the club is deleted
	ClubName      string // "" for an individual
	MemberID      string // the member it was sent for; "" for an individual
	Individual    bool
	Entry         competitions.Entry
	SentAt        time.Time
	CheckedAt     time.Time // when the organiser marked it checked; zero if not, or changed since
	Note          string    // the organiser's note back to the club or gymnast
	VideoReview   string    // the organiser's review of its videos: "", VideoOK or VideoMore
	VideoNote     string    // what more the organiser needs
	// Withdrawn is a club's entry whose member has since withdrawn it, or left
	// the club. It stays until the club sends everyone's again (ADR 0004
	// Decision 2: the organiser only sees what the club sends), marked so it
	// isn't taken for a live entry.
	Withdrawn bool
	SignedAt  time.Time // when a coach signed it off, as sent (or, for an individual, since); zero if not
	SignedBy  string    // the coach who signed it off, or said not yet
	SignNote  string    // the coach's note
	// SignedCoach is which of the club's coaches signed it off ("" for an
	// individual's coach, or a sign-off from before ADR 0007).
	SignedCoach string
	// Unapproved is a sign-off by a coach the competition hasn't approved, at
	// one that approves coaches (ADR 0007 Decision 7): it doesn't count.
	Unapproved bool
	// Removal is the organiser's: "", Removed or Held, with a note for the
	// club, the member or both (RemovalTo); Resent is a held entry sent again,
	// waiting for the organiser to accept it.
	Removal     string
	RemovalNote string
	RemovalTo   string
	Resent      bool
	// SignoffLink is an individual's link for their coach to sign off the
	// entry (ADR 0004 Decision 11); "" for a club's entry.
	SignoffLink string
	// Coach is the coach the member has chosen or been assigned, now; "" for
	// none, or an individual.
	Coach string
	// PartnerLink is an individual's synchro entry's link for their partner
	// to confirm; PartnerConfirmed says they have (for a club's entry, as sent).
	PartnerLink      string
	PartnerConfirmed bool
	PartnerMemberID  string // the confirmed partner, as a club's member
	PartnerEntryID   string // or as an individual, by their entry
	// EnteredAt is when it first came in, for its place on a waiting list:
	// kept through sending it again, unless its level changes. LetIn is the
	// organiser letting it in over its event's limit; Waiting is its place on
	// the waiting list (1 first), 0 for in (roadmap 2026-10-08).
	EnteredAt time.Time
	LetIn     bool
	Waiting   int
	// IndividualID is the individual who entered it on their own ("" for a
	// club's entry), and PersonKey their person key in this competition
	// (ADR 0010): the same for all their entries here, and kept from before
	// individuals had one link (by name), so saved keys still find them.
	IndividualID string
	PersonKey    string
	// CoachID is the member's coach now, by id ("" for none, or an
	// individual), and PartnerPersonKey the person key of a partner confirmed
	// as an individual: their entry's.
	CoachID          string
	PartnerPersonKey string
	// ClubRemovedAt is when the club removed the entry's member, or the
	// club itself ("" by: the club's record expired), so it's out of the
	// competition, Withdrawn, but the organiser still sees it (migration
	// 56); ClubRemovedLate says it was after entries closed, for fees. Zero
	// for one the club hasn't removed.
	ClubRemovedAt   time.Time
	ClubRemovedBy   string
	ClubRemovedLate bool
	// SignoffAgain is why the organiser asked for another coach to sign
	// the entry off (their coach was removed by the club), until one does.
	SignoffAgain string
	// PartnerGone flags a pair's entry whose partner the club removed, or
	// took out of the competition, until the entrant changes partner; nil
	// for none.
	PartnerGone *PartnerGone
}

// ClubRemoved says whether the club removed the entry (ClubRemovedAt).
func (e Entry) ClubRemoved() bool { return !e.ClubRemovedAt.IsZero() }

// entryKeys are the columns after person_key that scanEntry reads: the
// member's coach, the person key of a partner confirmed as an individual,
// its removal by the club and the organiser's ask to sign it off again.
const entryKeys = `COALESCE((SELECT m.coach_id FROM members m WHERE m.id = entries.member_id), ''),
	COALESCE((SELECT p.person_key FROM entries p WHERE p.id = entries.partner_entry), ''),
	club_removed_at, club_removed_by, club_removed_late, signoff_again, partner_gone`

// withdrawnColumn is whether a row of entries is out of the competition
// though the organiser has it (Entry.Withdrawn): removed by the club, or a
// club's entry its member has withdrawn.
const withdrawnColumn = `(club_removed_at <> '' OR (club_id IS NOT NULL AND NOT EXISTS (SELECT 1 FROM member_entries me
			WHERE me.member_id = entries.member_id AND me.competition_id = entries.competition_id AND me.discipline = entries.discipline)))`

// Key is the gymnast's person key: a member by their member id, an
// individual by their person's key in the competition (ADR 0010).
func (e Entry) Key() string {
	switch {
	case e.MemberID != "":
		return MemberKey(e.MemberID)
	case e.PersonKey != "":
		return e.PersonKey
	}
	return IndividualNameKey(e.Entry.Gymnast)
}

// People are the entry's people, by a key that's the same wherever the same
// person appears (ADR 0005 Decision 4): the gymnast (Key), and a confirmed
// synchro partner as whichever they confirmed as. An unconfirmed partner is
// known only by this entry.
func (e Entry) People() []string {
	out := []string{e.Key()}
	if e.Entry.Partner != nil {
		switch {
		case e.PartnerMemberID != "":
			out = append(out, MemberKey(e.PartnerMemberID))
		case e.PartnerEntryID != "" && e.PartnerPersonKey != "":
			out = append(out, e.PartnerPersonKey)
		default:
			out = append(out, PartnerKey(e.ID))
		}
	}
	return out
}

// CoachKey is the person key of who coaches the gymnast, as CoachName names
// them, "" for no one: a club's coach by their record (the one who signed it
// off, or else the member's coach), an individual's by name. A club's
// sign-off from before coaches were recorded keeps its club and name.
func (e Entry) CoachKey() string {
	switch {
	case e.Individual:
		return NamedCoachKey(e.CoachName())
	case e.SignedOff() && e.SignedCoach != "":
		return CoachKey(e.SignedCoach)
	case e.SignedOff():
		return clubCoachNameKey(e.ClubID, e.SignedBy)
	case e.CoachID != "":
		return CoachKey(e.CoachID)
	}
	return ""
}

// SignerKey is the person key of the coach who signed the entry off, whether
// or not the competition approved them; "" if no one has.
func (e Entry) SignerKey() string {
	if e.SignedAt.IsZero() || e.SignedBy == "" {
		return ""
	}
	if e.Individual {
		return NamedCoachKey(e.SignedBy)
	}
	e.Unapproved = false
	return e.CoachKey()
}

// CoachName is who coaches the gymnast, for their card: the coach who signed
// the entry off, or else the member's coach.
func (e Entry) CoachName() string {
	if e.SignedOff() {
		return e.SignedBy
	}
	return e.Coach
}

// SignedOff says whether a coach has signed off the entry, one the
// competition approved where it approves coaches.
func (e Entry) SignedOff() bool { return !e.SignedAt.IsZero() && !e.Unapproved }

// signoffCounts is the condition, on a row of entries, for its sign-off to
// count (ADR 0007 Decisions 7 and 8): the competition doesn't approve
// coaches, or the coach who signed is approved there (and signed since, if
// the organiser started their sign-offs afresh): a club's coach, or the
// coach an individual named.
const signoffCounts = `(NOT (SELECT approve_coaches FROM competitions WHERE id = entries.competition_id) OR ` + signoffApproved + `)`

// signoffApproved is the condition for a sign-off to count where the
// competition approves coaches.
const signoffApproved = `(EXISTS (SELECT 1 FROM competition_coaches cc WHERE NOT entries.individual AND cc.competition_id = entries.competition_id
		AND cc.coach_id = entries.signed_coach AND cc.status = 'approved' AND entries.signed_at >= cc.counts_from)
	OR EXISTS (SELECT 1 FROM entry_coaches ec WHERE entries.individual AND ec.entry_id = entries.id
		AND ec.status = 'approved' AND entries.signed_at >= ec.counts_from))`

// UnapprovedSignoffs are a competition's entries (by id) signed off by a
// coach it hasn't approved: those whose sign-off stops counting once it
// approves coaches, or doesn't count now if it does.
func (s *Store) UnapprovedSignoffs(ctx context.Context, competitionID string) (map[string]bool, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id FROM entries
		WHERE competition_id = $1 AND COALESCE(signed_at, '') != '' AND NOT `+signoffApproved, competitionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]bool{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out[id] = true
	}
	return out, rows.Err()
}

const (
	// VideoOK and VideoMore are the organiser's review of an entry's videos:
	// they show what's needed, or more is needed (VideoNote says what).
	VideoOK   = "ok"
	VideoMore = "more"
)

// Checked says whether the organiser has checked the entry as it is now.
func (e Entry) Checked() bool { return !e.CheckedAt.IsZero() }

// Entries are everything entered for a competition, but those the organiser
// has removed or holds: clubs' entries by club, then individuals', each by
// gymnast.
// Each says whether it's waiting (Waiting), where the competition limits
// its event.
func (s *Store) Entries(ctx context.Context, competitionID string) ([]Entry, error) {
	entries, err := s.entriesWhere(ctx, `competition_id = $1 AND removal = ''`, competitionID)
	if err != nil {
		return nil, err
	}
	var limits string
	if err := s.db.QueryRowContext(ctx, `SELECT limits FROM competitions WHERE id = $1`, competitionID).Scan(&limits); err != nil {
		return nil, notFound(err)
	}
	var byEvent map[string]int
	if err := json.Unmarshal([]byte(limits), &byEvent); err != nil {
		return nil, fmt.Errorf("reading competition %s's limits: %w", competitionID, err)
	}
	markWaiting(byEvent, entries)
	return entries, nil
}

// markWaiting sets each entry's place on its event's waiting list: where an
// event has a limit, its entries (not withdrawn) by when they first came in,
// up to the limit, are in, and the others wait, in that order; those the
// organiser lets in are in over the limit.
func markWaiting(limits map[string]int, entries []Entry) {
	if len(limits) == 0 {
		return
	}
	byEvent := map[string][]int{}
	for i, e := range entries {
		if limit := limits[e.Entry.Event()]; limit > 0 && !e.Withdrawn {
			byEvent[e.Entry.Event()] = append(byEvent[e.Entry.Event()], i)
		}
	}
	for event, idx := range byEvent {
		places := limits[event]
		var queue []int // those let in are over the limit, so take no place
		for _, i := range idx {
			if !entries[i].LetIn {
				queue = append(queue, i)
			}
		}
		slices.SortStableFunc(queue, func(a, b int) int {
			if c := entries[a].EnteredAt.Compare(entries[b].EnteredAt); c != 0 {
				return c
			}
			return strings.Compare(entries[a].ID, entries[b].ID)
		})
		for n, i := range queue {
			if n >= places {
				entries[i].Waiting = n - places + 1
			}
		}
	}
}

// WithLimits are entries, as Entries reads them, with their places on the
// waiting lists as other limits would make them: what changing the limits
// would do.
func WithLimits(limits map[string]int, entries []Entry) []Entry {
	out := slices.Clone(entries)
	for i := range out {
		out[i].Waiting = 0
	}
	markWaiting(limits, out)
	return out
}

// SetLimits changes the competition's limits, by event (0 or missing: no
// limit).
func (s *Store) SetLimits(ctx context.Context, competitionID string, limits map[string]int) error {
	data, err := json.Marshal(limits)
	if err != nil {
		return err
	}
	return affected(s.db.ExecContext(ctx, `UPDATE competitions SET limits = $1 WHERE id = $2`, string(data), competitionID))
}

// LetIn lets an entry in over its event's limit, or takes that back.
func (s *Store) LetIn(ctx context.Context, competitionID, id string, on bool) error {
	return affected(s.db.ExecContext(ctx, `UPDATE entries SET let_in = $1 WHERE competition_id = $2 AND id = $3`, on, competitionID, id))
}

// WaitingListWho is who the history says an entry came off a waiting list
// (CameOffWaitingList), for the pages to tell its people for a week after.
const WaitingListWho = "Waiting list"

// CameOffWaitingList reads the history's lines of entries let in from a
// waiting list since a time, latest first: each What is "Ann Ryan · BUCS L3:
// in off the waiting list, " and why.
func (s *Store) CameOffWaitingList(ctx context.Context, competitionID string, since time.Time) ([]Change, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT at, what FROM competition_log WHERE competition_id = $1 AND who = $2 ORDER BY id DESC LIMIT 500`,
		competitionID, WaitingListWho)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Change
	for rows.Next() {
		var c Change
		var at string
		if err := rows.Scan(&at, &c.What); err != nil {
			return nil, err
		}
		if c.At = parseTime(at); !c.At.Before(since) {
			c.Who = WaitingListWho
			out = append(out, c)
		}
	}
	return out, rows.Err()
}

// entryTail are the columns from signed_at onwards shared by entryColumns and
// individualColumns, in the order scanEntry reads them.
const entryTail = `COALESCE(signed_at, ''), signed_by, sign_note, signoff_token`

const entryAfterCoach = `partner_token, partner_confirmed, COALESCE(partner_member, ''), COALESCE(partner_entry, ''), signed_coach, ` + signoffCounts + `, removal, removal_note, removal_to, resent, entered_at, let_in, COALESCE(individual_id, ''), person_key, ` + entryKeys

// entryColumns are a row of entries as scanEntry reads it for competition queries.
const entryColumns = `id, competition_id, COALESCE(club_id, ''), club_name, COALESCE(member_id, ''), individual, entry, sent_at, COALESCE(checked_at, ''), note, video_review, video_note, ` +
	withdrawnColumn + `, ` + entryTail + `, COALESCE((SELECT c.name FROM members m JOIN coaches c ON c.id = m.coach_id WHERE m.id = entries.member_id), ''), ` + entryAfterCoach

// entriesWhere are the entries meeting a condition, by club then gymnast.
func (s *Store) entriesWhere(ctx context.Context, where string, args ...any) ([]Entry, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+entryColumns+`
		FROM entries WHERE `+where+`
		ORDER BY individual, club_name, gymnast, id`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Entry
	for rows.Next() {
		e, err := scanEntry(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	slices.SortStableFunc(out, func(a, b Entry) int {
		if a.Individual != b.Individual {
			if a.Individual {
				return 1
			}
			return -1
		}
		return cmp.Or(competitions.CompareNames(a.ClubName, b.ClubName), competitions.CompareNames(a.Entry.Gymnast, b.Entry.Gymnast))
	})
	return out, rows.Err()
}

// scanEntry reads a row of entries, as Entries selects it.
func scanEntry(row interface{ Scan(...any) error }) (Entry, error) {
	var e Entry
	var entry, sent, checked, signed, entered, removedAt, partnerGone string
	var counts bool
	var err error
	if err = row.Scan(&e.ID, &e.CompetitionID, &e.ClubID, &e.ClubName, &e.MemberID, &e.Individual, &entry, &sent, &checked, &e.Note, &e.VideoReview, &e.VideoNote, &e.Withdrawn, &signed, &e.SignedBy, &e.SignNote, &e.SignoffLink, &e.Coach, &e.PartnerLink, &e.PartnerConfirmed, &e.PartnerMemberID, &e.PartnerEntryID, &e.SignedCoach, &counts, &e.Removal, &e.RemovalNote, &e.RemovalTo, &e.Resent, &entered, &e.LetIn, &e.IndividualID, &e.PersonKey, &e.CoachID, &e.PartnerPersonKey, &removedAt, &e.ClubRemovedBy, &e.ClubRemovedLate, &e.SignoffAgain, &partnerGone); err != nil {
		return Entry{}, notFound(err)
	}
	if e.PartnerGone, err = readPartnerGone(partnerGone); err != nil {
		return Entry{}, err
	}
	e.ClubRemovedAt = parseTime(removedAt)
	e.Unapproved = signed != "" && !counts
	if err := json.Unmarshal([]byte(entry), &e.Entry); err != nil {
		return Entry{}, fmt.Errorf("reading entry %s: %w", e.ID, err)
	}
	e.SentAt, e.CheckedAt, e.SignedAt, e.EnteredAt = parseTime(sent), parseTime(checked), parseTime(signed), parseTime(entered)
	return e, nil
}

// What a change to a competition's entries is, for when it closes.
const (
	entering = iota // a new entry
	changing        // changing, withdrawing or sending again one already made
	signing         // a coach's sign-off, or naming a coach
)

// open reads when a competition's entries open and close in a transaction,
// failing with a DeletedError while it's deleted, ErrNotOpen before it goes live
// (or while it's paused) and
// ErrClosed once what's asked for has closed: new entries at the deadline,
// changes and sign-offs at theirs, if later.
func (s *Store) open(ctx context.Context, tx *sql.Tx, competitionID string, what int) error {
	if err := there(ctx, tx, competitionID); err != nil {
		return err
	}
	var deadline, liveAt, changesUntil, signoffsUntil string
	if err := tx.QueryRowContext(ctx, `SELECT deadline, live_at, changes_until, signoffs_until FROM competitions WHERE id = $1`, competitionID).
		Scan(&deadline, &liveAt, &changesUntil, &signoffsUntil); err != nil {
		return notFound(err)
	}
	closes := parseTime(deadline)
	var later string
	switch what {
	case changing:
		later = changesUntil
	case signing:
		later = signoffsUntil
	}
	if later != "" {
		if t := parseTime(later); t.After(closes) {
			closes = t
		}
	}
	now := s.now()
	if !now.Before(closes) {
		return ErrClosed
	}
	if liveAt == "" || now.Before(parseTime(liveAt)) {
		return ErrNotOpen
	}
	return nil
}

// SetChangesAndSignoffs sets when changes to entries, and coaches'
// sign-offs, close (zero: with the deadline).
func (s *Store) SetChangesAndSignoffs(ctx context.Context, id string, changes, signoffs time.Time) error {
	return affected(s.db.ExecContext(ctx, `UPDATE competitions SET changes_until = $1, signoffs_until = $2 WHERE id = $3`, formatTime(changes), formatTime(signoffs), id))
}

// full fails with ErrLimit when a competition holds more than MaxEntries, so
// the transaction adding them rolls back.
func full(ctx context.Context, tx *sql.Tx, competitionID string) error {
	var n int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM entries WHERE competition_id = $1`, competitionID).Scan(&n); err != nil {
		return err
	}
	if n > MaxEntries {
		return ErrLimit
	}
	return nil
}

// AddIndividualEntry enters a validated entry as an individual (ADR 0010):
// as the person whose personal link "as" is (a member, coach or individual's
// link, or an entry link), or as a new individual when "as" is "". It
// returns the entry, and the new individual's personal link if one was made.
func (s *Store) AddIndividualEntry(ctx context.Context, competitionID, as string, e competitions.Entry) (Entry, string, error) {
	return s.addIndividualEntry(ctx, competitionID, as, e, nil)
}

// addIndividualEntry is AddIndividualEntry; with late, once new entries
// have closed, the entry is asked for (Asked) and late runs in the same
// transaction, to make the request.
func (s *Store) addIndividualEntry(ctx context.Context, competitionID, as string, e competitions.Entry, late func(*sql.Tx, Entry) error) (Entry, string, error) {
	data, err := json.Marshal(e)
	if err != nil {
		return Entry{}, "", err
	}
	out := Entry{ID: newID(), CompetitionID: competitionID, Individual: true, Entry: e, SentAt: parseTime(s.stamp()), SignoffLink: newToken()}
	if e.Discipline == competitions.Synchro {
		out.PartnerLink = newToken()
	}
	if late != nil {
		out.Removal = Asked
	}
	var token string
	err = s.tx(ctx, func(tx *sql.Tx) error {
		if late == nil {
			if err := s.open(ctx, tx, competitionID, entering); err != nil {
				return err
			}
		}
		var err error
		if out.IndividualID, token, err = s.individualFor(ctx, tx, as, e.Gymnast); err != nil {
			return err
		}
		if out.PersonKey, err = personKeyFor(ctx, tx, competitionID, out.IndividualID); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO entries (id, competition_id, club_name, individual, gymnast, entry, sent_at, signoff_token, signoff_hash,
			discipline, partner_token, partner_hash, entered_at, individual_id, person_key, removal)
			VALUES ($1, $2, '', TRUE, $3, $4, $5, $6, $7, $8, $9, $10, $5, $11, $12, $13)`, out.ID, competitionID, e.Gymnast, string(data), out.SentAt.Format(timeLayout),
			out.SignoffLink, hash(out.SignoffLink), e.Discipline, out.PartnerLink, nullHash(out.PartnerLink), out.IndividualID, out.PersonKey, out.Removal); err != nil {
			return err
		}
		if late != nil {
			if err := late(tx, out); err != nil {
				return err
			}
		}
		return full(ctx, tx, competitionID)
	})
	if err != nil {
		return Entry{}, "", err
	}
	return out, token, nil
}

// individualColumns are a row of entries as scanEntry reads it, for an
// individual's own pages: no club, and never withdrawn.
const individualColumns = `id, competition_id, '', club_name, '', individual, entry, sent_at, COALESCE(checked_at, ''), note, video_review, video_note, FALSE, ` + entryTail + `, '', ` + entryAfterCoach

// IndividualEntry is the entry an individual's link opens: an entry link
// from before one link a person, or a personal link's way to one of the
// person's entries (ADR 0010).
func (s *Store) IndividualEntry(ctx context.Context, token string) (Entry, error) {
	id, err := individualEntryID(ctx, s.db, token)
	if err != nil {
		return Entry{}, err
	}
	return scanEntry(s.db.QueryRowContext(ctx, `SELECT `+individualColumns+` FROM entries WHERE id = $1`, id))
}

// IndividualEntries are the entries a person made on their own, in every
// competition, by competition date and then gymnast.
func (s *Store) IndividualEntries(ctx context.Context, personID string) ([]Entry, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+individualColumns+` FROM entries
		WHERE individual AND individual_id IN (SELECT id FROM individuals WHERE person_id = $1)
		ORDER BY (SELECT date FROM competitions WHERE id = entries.competition_id), competition_id, discipline, id`, personID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Entry
	for rows.Next() {
		e, err := scanEntry(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// ReplaceIndividualEntry replaces an individual's entry, until the deadline.
func (s *Store) ReplaceIndividualEntry(ctx context.Context, token string, e competitions.Entry) error {
	data, err := json.Marshal(e)
	if err != nil {
		return err
	}
	return s.tx(ctx, func(tx *sql.Tx) error {
		id, err := individualEntryID(ctx, tx, token)
		if err != nil {
			return err
		}
		var competitionID, removal string
		if err := tx.QueryRowContext(ctx, `SELECT competition_id, removal FROM entries WHERE id = $1`, id).Scan(&competitionID, &removal); err != nil {
			return notFound(err)
		}
		if err := s.open(ctx, tx, competitionID, changing); err != nil {
			return err
		}
		if removal == Removed || removal == Withdrew || removal == Asked {
			return ErrRemoved
		}
		partner, err := partnerToken(ctx, tx, `SELECT entry, partner_token FROM entries WHERE id = $1`, e, id)
		if err != nil {
			return err
		}
		return affected(tx.ExecContext(ctx, `UPDATE entries SET entry = $1, gymnast = $2, sent_at = $3, discipline = $5,
			entered_at = CASE WHEN discipline = $5 AND json_extract(entry, '$.level') = json_extract($1, '$.level') THEN entered_at ELSE $3 END,
			let_in = CASE WHEN discipline = $5 AND json_extract(entry, '$.level') = json_extract($1, '$.level') THEN let_in ELSE FALSE END,
			resent = resent OR (removal = 'held' AND entry <> $1),
			checked_at = CASE WHEN entry = $1 THEN checked_at ELSE NULL END,
			video_review = CASE WHEN entry = $1 THEN video_review ELSE '' END,
			signed_at = CASE WHEN entry = $1 THEN signed_at ELSE NULL END,
			signed_by = CASE WHEN entry = $1 THEN signed_by ELSE '' END,
			sign_note = CASE WHEN entry = $1 THEN sign_note ELSE '' END,
			partner_confirmed = CASE WHEN partner_token = $6 THEN partner_confirmed ELSE FALSE END,
			partner_member = CASE WHEN partner_token = $6 THEN partner_member ELSE NULL END,
			partner_entry = CASE WHEN partner_token = $6 THEN partner_entry ELSE NULL END,
			partner_token = $6, partner_hash = $7 WHERE id = $4`,
			string(data), e.Gymnast, s.stamp(), id, e.Discipline, partner, nullHash(partner)))
	})
}

// WithdrawIndividualEntry withdraws an individual's entry (Withdrew), until
// the deadline. Their offer to judge or help moves to another of their
// entries there, or goes with the last.
func (s *Store) WithdrawIndividualEntry(ctx context.Context, token string) error {
	return s.tx(ctx, func(tx *sql.Tx) error {
		id, err := individualEntryID(ctx, tx, token)
		if err != nil {
			return err
		}
		var competitionID, removal string
		if err := tx.QueryRowContext(ctx, `SELECT competition_id, removal FROM entries WHERE id = $1`, id).Scan(&competitionID, &removal); err != nil {
			return notFound(err)
		}
		if err := s.open(ctx, tx, competitionID, changing); err != nil {
			return err
		}
		if removal == Removed || removal == Asked {
			return ErrRemoved
		}
		if err := affected(tx.ExecContext(ctx, `UPDATE entries SET removal = $2, removal_note = '', removal_to = '', resent = FALSE WHERE id = $1`, id, Withdrew)); err != nil {
			return err
		}
		// The coach they named goes, with its certificate: it was only for this entry.
		if _, err := tx.ExecContext(ctx, `DELETE FROM entry_coaches WHERE entry_id = $1`, id); err != nil {
			return err
		}
		var other string
		err = tx.QueryRowContext(ctx, `SELECT id FROM entries WHERE id IN (`+sameGymnast+`) AND id <> $1 AND removal <> $2 ORDER BY id LIMIT 1`, id, Withdrew).Scan(&other)
		switch {
		case errors.Is(err, sql.ErrNoRows):
			_, err = tx.ExecContext(ctx, `DELETE FROM officials WHERE entry_id = $1`, id)
		case err == nil:
			_, err = tx.ExecContext(ctx, `UPDATE officials SET entry_id = $2 WHERE entry_id = $1`, id, other)
		}
		return err
	})
}

// RestoreIndividualEntry puts back an entry its gymnast withdrew, until the
// deadline.
func (s *Store) RestoreIndividualEntry(ctx context.Context, token string) error {
	return s.tx(ctx, func(tx *sql.Tx) error {
		id, err := individualEntryID(ctx, tx, token)
		if err != nil {
			return err
		}
		var competitionID string
		if err := tx.QueryRowContext(ctx, `SELECT competition_id FROM entries WHERE id = $1`, id).Scan(&competitionID); err != nil {
			return notFound(err)
		}
		if err := s.open(ctx, tx, competitionID, changing); err != nil {
			return err
		}
		return affected(tx.ExecContext(ctx, `UPDATE entries SET removal = '', sent_at = $2, entered_at = $2 WHERE id = $1 AND removal = $3`, id, s.stamp(), Withdrew))
	})
}

// deleteIDs runs a DELETE ... RETURNING id statement inside tx and returns the
// deleted ids.
func deleteIDs(ctx context.Context, tx *sql.Tx, query string, args ...any) ([]string, error) {
	rows, err := tx.QueryContext(ctx, query, args...)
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

// DeleteExpired deletes the people of competitions past their retention
// date, keeping their set-up (keepSetups), and deletes rehearsal copies and
// kept set-ups past theirs, competitions their organiser deleted (GoneAt),
// clubs unused
// for ClubRetentionMonths (ADR 0011 Decision 7), with everything they hold,
// and individuals with no entries left who were made
// competitions.RetentionDays ago. It returns how many competitions (or
// their people) and clubs it deleted.
func (s *Store) DeleteExpired(ctx context.Context) (comps, clubs int64, err error) {
	now := s.now()
	var deleted []string
	err = s.tx(ctx, func(tx *sql.Tx) error {
		// A rehearsal copy, a kept set-up, one its organiser deleted and the
		// sandbox's competitions go whole; any other keeps its set-up, its
		// people deleted.
		var err error
		deleted, err = deleteIDs(ctx, tx, `DELETE FROM competitions WHERE (deleted_at <> '' AND deleted_at <= $2) OR (delete_after <= $1
			AND (made_as = 'rehearsal' OR setup_kept_at <> '' OR deleted_at <> '' OR id IN (SELECT id FROM sandbox_items WHERE kind = 'competition')))
			RETURNING id`, now.Format(timeLayout), now.AddDate(0, 0, -DeletedDays).Format(timeLayout))
		if err != nil {
			return err
		}
		comps = int64(len(deleted))
		kept, err := s.keepSetups(ctx, tx, `delete_after <= $1 AND setup_kept_at = ''`, now.Format(timeLayout))
		if err != nil {
			return err
		}
		comps += kept
		unusedClubs := now.AddDate(0, -ClubRetentionMonths, 0).Format(timeLayout)
		if err := keepClubs(ctx, tx, s.stamp(), "", `last_used <= $3`, unusedClubs); err != nil {
			return err
		}
		res, err := tx.ExecContext(ctx, `DELETE FROM clubs WHERE last_used <= $1`, unusedClubs)
		if err != nil {
			return err
		}
		if clubs, err = res.RowsAffected(); err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, `DELETE FROM individuals WHERE created_at <= $1
			AND NOT EXISTS (SELECT 1 FROM entries WHERE individual_id = individuals.id)`, now.AddDate(0, 0, -competitions.RetentionDays).Format(timeLayout)); err != nil {
			return err
		}
		if err := dropOldDeliveries(ctx, tx, now); err != nil {
			return err
		}
		return dropLeftovers(ctx, tx, now)
	})
	if err == nil {
		for _, id := range deleted {
			s.db.forget(id)
		}
	}
	return comps, clubs, err
}

// dropLeftovers deletes what deleting competitions, clubs or individuals
// leaves behind: the rows that refer to them without a foreign key, and the
// requirements of people who are gone (DeleteExpired, DeleteCopy).
func dropLeftovers(ctx context.Context, tx *sql.Tx, now time.Time) error {
	if err := dropSubscriptions(ctx, tx, now); err != nil {
		return err
	}
	if err := dropTies(ctx, tx); err != nil {
		return err
	}
	if err := dropOrphanedKept(ctx, tx); err != nil {
		return err
	}
	return dropEntryRows(ctx, tx, "")
}

// SetApproveCoaches says whether only coaches the organiser approves can sign
// off, and the lowest qualification level accepted in each discipline (ADR
// 0007 Decision 2).
func (s *Store) SetApproveCoaches(ctx context.Context, id string, on bool, levels map[string]int) error {
	b, err := json.Marshal(levels)
	if err != nil {
		return err
	}
	return affected(s.db.ExecContext(ctx, `UPDATE competitions SET approve_coaches = $1, coach_levels = $2 WHERE id = $3`, on, string(b), id))
}

// SetIndividuals turns a competition's individual entry on or off.
func (s *Store) SetIndividuals(ctx context.Context, id string, on bool) error {
	return affected(s.db.ExecContext(ctx, `UPDATE competitions SET individuals = $1 WHERE id = $2`, on, id))
}

// CompetitionEntry is one of a competition's entries, by id.
func (s *Store) CompetitionEntry(ctx context.Context, competitionID, id string) (Entry, error) {
	return scanEntry(s.db.QueryRowContext(ctx, `SELECT `+entryColumns+` FROM entries WHERE competition_id = $1 AND id = $2`, competitionID, id))
}

// MarkChecked marks an entry checked (or not) with a note for the club or
// gymnast. Changing the entry afterwards unchecks it; the note stays.
func (s *Store) MarkChecked(ctx context.Context, competitionID, id string, checked bool, note string) error {
	var at any
	if checked {
		at = s.stamp()
	}
	return affected(s.db.ExecContext(ctx, `UPDATE entries SET checked_at = $1, note = $2 WHERE competition_id = $3 AND id = $4`,
		at, note, competitionID, id))
}

// SetLive sets when a competition's entries open: now to go live, later to
// go live then, or zero to make it private (pausing entries, keeping those
// made).
func (s *Store) SetLive(ctx context.Context, id string, at time.Time) error {
	return affected(s.db.ExecContext(ctx, `UPDATE competitions SET live_at = $1 WHERE id = $2`, formatTime(at), id))
}

// SetDeadline changes when a competition's entries close: now to close them,
// later to reopen or extend them.
func (s *Store) SetDeadline(ctx context.Context, id string, deadline time.Time) error {
	return affected(s.db.ExecContext(ctx, `UPDATE competitions SET deadline = $1 WHERE id = $2`, deadline.UTC().Format(timeLayout), id))
}

// ReviewVideo records the organiser's review of an entry's videos: VideoOK,
// VideoMore with a note of what's needed, or "" to clear it. Changing the
// entry afterwards clears the review; the note stays.
func (s *Store) ReviewVideo(ctx context.Context, competitionID, id, review, note string) error {
	if review != "" && review != VideoOK && review != VideoMore {
		return fmt.Errorf("unknown video review %q", review)
	}
	return affected(s.db.ExecContext(ctx, `UPDATE entries SET video_review = $1, video_note = $2 WHERE competition_id = $3 AND id = $4`,
		review, note, competitionID, id))
}

// SetVideo changes what video proof a competition asks for.
func (s *Store) SetVideo(ctx context.Context, id string, v competitions.Video) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return affected(s.db.ExecContext(ctx, `UPDATE competitions SET video = $1 WHERE id = $2`, string(data), id))
}

// SetSignoff turns on or off whether a competition's entries need a coach's sign-off.
func (s *Store) SetSignoff(ctx context.Context, id string, on bool) error {
	return affected(s.db.ExecContext(ctx, `UPDATE competitions SET signoff = $1 WHERE id = $2`, on, id))
}

// EntryBySignoffLink is the individual's entry a coach's sign-off link opens.
func (s *Store) EntryBySignoffLink(ctx context.Context, token string) (Entry, error) {
	return scanEntry(s.db.QueryRowContext(ctx, `SELECT `+individualColumns+` FROM entries WHERE signoff_hash = $1`, hash(token)))
}

// SignOffIndividual records a coach's sign-off of an individual's entry
// (signed false: not yet), under the coach's name, with a note. Changing the
// entry afterwards clears it.
func (s *Store) SignOffIndividual(ctx context.Context, token, coach string, signed bool, note string) error {
	var at any
	if signed {
		at = s.stamp()
	}
	return affected(s.db.ExecContext(ctx, `UPDATE entries SET signed_at = $1, signed_by = $2, sign_note = $3 WHERE signoff_hash = $4`,
		at, coach, note, hash(token)))
}

// SetSplit changes which levels split men and women.
func (s *Store) SetSplit(ctx context.Context, id string, split competitions.Split) error {
	data, err := json.Marshal(split)
	if err != nil {
		return err
	}
	return affected(s.db.ExecContext(ctx, `UPDATE competitions SET split = $1 WHERE id = $2`, string(data), id))
}

// PublishTimetable makes a timetable the copy attendees see (nil to take it
// down), leaving the organiser's draft as it is.
func (s *Store) PublishTimetable(ctx context.Context, id string, t *competitions.Schedule) error {
	data := ""
	if t != nil {
		published := *t
		published.Published = true
		b, err := json.Marshal(published)
		if err != nil {
			return err
		}
		data = string(b)
	}
	return affected(s.db.ExecContext(ctx, `UPDATE competitions SET published_timetable = $1 WHERE id = $2`, data, id))
}

// SetTimetable saves the organiser's draft timetable and its setup (nil to
// remove it), whatever the draft was; attendees see it only once it's
// published. A change to the draft goes through UpdateTimetable.
func (s *Store) SetTimetable(ctx context.Context, id string, t *competitions.Schedule) error {
	data := ""
	if t != nil {
		t.Identify() // new flights get IDs of their own
		b, err := json.Marshal(t)
		if err != nil {
			return err
		}
		data = string(b)
	}
	return affected(s.db.ExecContext(ctx, `UPDATE competitions SET timetable = $1 WHERE id = $2`, data, id))
}

// UpdateTimetable changes the organiser's draft timetable: it reads the
// draft (or, before there is one, a new one with the default setup), changes
// it with change and saves it, in one transaction, so two changes at once
// (the organiser's, a helper's, an accepted late change) each build on the
// other rather than one undoing the other. An error from change saves
// nothing, and is returned.
func (s *Store) UpdateTimetable(ctx context.Context, id string, change func(*competitions.Schedule) error) error {
	return s.tx(ctx, func(tx *sql.Tx) error {
		c, err := scanCompetition(tx.QueryRowContext(ctx, `SELECT `+competitionColumns+` FROM competitions WHERE id = $1`, id))
		if err != nil {
			return err
		}
		t := competitions.Schedule{Setup: competitions.DefaultSetup(c.Disciplines())}
		if c.Timetable != nil {
			t = *c.Timetable
		}
		if err := change(&t); err != nil {
			return err
		}
		t.Identify() // new flights get IDs of their own
		b, err := json.Marshal(t)
		if err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `UPDATE competitions SET timetable = $1 WHERE id = $2`, string(b), id)
		return err
	})
}

// SetLevels changes a competition's trampoline levels, in order, with the
// split and limits that follow them (competitions.Competition.WithLevels),
// and moves the entries at each renamed level ({was, now}) to its new name,
// in one go: the competition's copies, members' own and late changes still
// to decide. Nothing else about an entry changes: sign-offs and checks are
// kept. The other entries stay as they are, checked against the levels as
// they now are.
func (s *Store) SetLevels(ctx context.Context, id string, c competitions.Competition, renames [][2]string) error {
	levels, err := json.Marshal(c.Levels)
	if err != nil {
		return err
	}
	split, err := json.Marshal(c.Split)
	if err != nil {
		return err
	}
	limits, err := json.Marshal(c.Limits)
	if err != nil {
		return err
	}
	return s.tx(ctx, func(tx *sql.Tx) error {
		if err := affected(tx.ExecContext(ctx, `UPDATE competitions SET levels = $1, split = $2, limits = $3 WHERE id = $4`,
			string(levels), string(split), string(limits), id)); err != nil {
			return err
		}
		var moves []competitions.LevelRename
		for _, r := range renames {
			moves = append(moves, competitions.LevelRename{Discipline: competitions.Trampoline, From: r[0], To: r[1]})
		}
		return renameEntries(ctx, tx, id, moves)
	})
}

// FollowLevels renames the events of a competition's timetable, the draft's
// and the published copy's, and its simulated timetables, after a change to
// its levels (Schedule.FollowLevels): a level renamed is the same
// level, so it needn't wait for a publish. Flights are known on the day by
// ID, so what's happened to them stays. Without a timetable, nothing changes.
func (s *Store) FollowLevels(ctx context.Context, id string, ch competitions.LevelChange) error {
	return s.tx(ctx, func(tx *sql.Tx) error {
		var draft, published, scenarios string
		if err := tx.QueryRowContext(ctx, `SELECT timetable, published_timetable, scenarios FROM competitions WHERE id = $1`, id).
			Scan(&draft, &published, &scenarios); err != nil {
			return notFound(err)
		}
		for column, data := range map[string]string{"timetable": draft, "published_timetable": published} {
			if data == "" {
				continue
			}
			var t competitions.Schedule
			if err := json.Unmarshal([]byte(data), &t); err != nil {
				return fmt.Errorf("reading competition %s's %s: %w", id, column, err)
			}
			t.FollowLevels(ch)
			b, err := json.Marshal(t)
			if err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, `UPDATE competitions SET `+column+` = $1 WHERE id = $2`, string(b), id); err != nil {
				return err
			}
		}
		if len(ch.Renamed) == 0 {
			return nil
		}
		var all []competitions.Scenario
		if err := json.Unmarshal([]byte(scenarios), &all); err != nil {
			return fmt.Errorf("reading competition %s's scenarios: %w", id, err)
		}
		for i, sc := range all {
			moved := map[string]int{}
			for ev, n := range sc.Entries {
				moved[ch.Name(ev)] += n
			}
			all[i].Entries = moved
		}
		b, err := json.Marshal(all)
		if err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `UPDATE competitions SET scenarios = $1 WHERE id = $2`, string(b), id)
		return err
	})
}

// renameEntries moves a competition's entries at each renamed level to its
// new name: the competition's copies, members' own and late changes still to
// decide. Nothing else about an entry changes, so sign-offs and checks are
// kept, and a member's copy stays the same as the one sent.
func renameEntries(ctx context.Context, tx *sql.Tx, competitionID string, renames []competitions.LevelRename) error {
	if len(renames) == 0 {
		return nil
	}
	for _, t := range []struct{ query, update string }{
		{`SELECT id, entry FROM entries WHERE competition_id = $1`, `UPDATE entries SET entry = $2 WHERE id = $1 AND competition_id = $3`},
		{`SELECT rowid, entry FROM member_entries WHERE competition_id = $1`,
			`UPDATE member_entries SET entry = $2 WHERE rowid = $1 AND competition_id = $3`},
		{`SELECT id, entry FROM late_requests WHERE competition_id = $1 AND status = ''`, `UPDATE late_requests SET entry = $2 WHERE id = $1 AND competition_id = $3`},
	} {
		if err := renameIn(ctx, tx, competitionID, t.query, t.update, renames); err != nil {
			return err
		}
	}
	return nil
}

// renameIn moves the entries a query finds (key, entry) at a renamed level
// to its new name, with update (key, entry, competition).
func renameIn(ctx context.Context, tx *sql.Tx, competitionID, query, update string, renames []competitions.LevelRename) error {
	rows, err := tx.QueryContext(ctx, query, competitionID)
	if err != nil {
		return err
	}
	moved := map[string]string{}
	for rows.Next() {
		var key, data string
		if err := rows.Scan(&key, &data); err != nil {
			rows.Close()
			return err
		}
		var e competitions.Entry
		if err := json.Unmarshal([]byte(data), &e); err != nil {
			rows.Close()
			return err
		}
		for _, r := range renames {
			if e.Discipline == r.Discipline && e.Level == r.From {
				e.Level = r.To
				out, err := json.Marshal(e)
				if err != nil {
					rows.Close()
					return err
				}
				moved[key] = string(out)
				break
			}
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	for key, data := range moved {
		if _, err := tx.ExecContext(ctx, update, key, data, competitionID); err != nil {
			return err
		}
	}
	return nil
}

// SetLevelOrder stores the order of a competition's levels, every discipline's,
// as the organiser left it.
func (s *Store) SetLevelOrder(ctx context.Context, id string, c competitions.Competition) error {
	levels, err := json.Marshal(c.Levels)
	if err != nil {
		return err
	}
	events, err := json.Marshal(otherEvents{c.Synchro, c.Tumbling, c.DMT})
	if err != nil {
		return err
	}
	return affected(s.db.ExecContext(ctx, `UPDATE competitions SET levels = $1, events = $2, levels_ordered = TRUE WHERE id = $3`,
		string(levels), string(events), id))
}

// Scenarios are a competition's simulated timetables, oldest first.
func (s *Store) Scenarios(ctx context.Context, id string) ([]competitions.Scenario, error) {
	var data string
	if err := s.db.QueryRowContext(ctx, `SELECT scenarios FROM competitions WHERE id = $1`, id).Scan(&data); err != nil {
		return nil, notFound(err)
	}
	var out []competitions.Scenario
	if err := json.Unmarshal([]byte(data), &out); err != nil {
		return nil, fmt.Errorf("reading competition %s's scenarios: %w", id, err)
	}
	return out, nil
}

// SetScenarios replaces a competition's simulated timetables.
func (s *Store) SetScenarios(ctx context.Context, id string, scenarios []competitions.Scenario) error {
	if scenarios == nil {
		scenarios = []competitions.Scenario{}
	}
	data, err := json.Marshal(scenarios)
	if err != nil {
		return err
	}
	return affected(s.db.ExecContext(ctx, `UPDATE competitions SET scenarios = $1 WHERE id = $2`, string(data), id))
}

// otherEvents are a competition's events beyond individual trampoline, as stored.
type otherEvents struct {
	Synchro  []competitions.Level `json:"synchro,omitempty"`
	Tumbling []string             `json:"tumbling,omitempty"`
	DMT      []string             `json:"dmt,omitempty"`
}

// SetEvents changes a competition's synchro, tumbling and DMT levels, with
// the split and limits that follow them (competitions.Competition.FollowEvents),
// and moves the entries at each renamed level to its new name, in one go
// (renameEntries).
func (s *Store) SetEvents(ctx context.Context, id string, c competitions.Competition, renames []competitions.LevelRename) error {
	data, err := json.Marshal(otherEvents{c.Synchro, c.Tumbling, c.DMT})
	if err != nil {
		return err
	}
	split, err := json.Marshal(c.Split)
	if err != nil {
		return err
	}
	limits, err := json.Marshal(c.Limits)
	if err != nil {
		return err
	}
	return s.tx(ctx, func(tx *sql.Tx) error {
		if err := affected(tx.ExecContext(ctx, `UPDATE competitions SET events = $1, split = $2, limits = $3 WHERE id = $4`,
			string(data), string(split), string(limits), id)); err != nil {
			return err
		}
		return renameEntries(ctx, tx, id, renames)
	})
}
