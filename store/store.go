// Package store keeps competitions, clubs, members and their entries in one
// SQLite file (ADR 0004). Access is by secret links, not accounts: each role's
// token is 128 random bits, and a link is found by its SHA-256 hash. The
// links an organiser, comp sec, member, coach or helper holds are kept as
// hashes only; the shared ones (the club and individual entry links, a join
// link, sign-off and synchro partner links, a person's stop-emails link) are
// kept in plain text too, so a copy of the database or a backup lets someone
// use those. Queries are plain database/sql, in SQL that Postgres also
// accepts.
package store

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

var (
	// ErrNotFound is a link that doesn't lead anywhere: wrong, replaced or
	// deleted. A wrong token and a missing one look the same.
	ErrNotFound = errors.New("not found")
	// ErrClosed is a change after the competition's deadline.
	ErrClosed = errors.New("entries for this competition have closed")
	// ErrNotOpen is a change before the competition goes live, or while
	// the organiser has paused it.
	ErrNotOpen = errors.New("entries for this competition aren't open")
	// ErrLimit is a club or competition that's full.
	ErrLimit = errors.New("limit reached")
	// ErrRemoved is an entry the organiser has removed: it can't be sent or
	// changed until they restore it.
	ErrRemoved = errors.New("the organiser has removed this entry")
	// ErrNotAttached is an entry for a competition the member's club hasn't joined.
	ErrNotAttached = errors.New("the club isn't entered in this competition")
)

const (
	// MaxMembers is the most members a club can have.
	MaxMembers = 300
	// MaxEntries is the most entries a competition can hold.
	MaxEntries = 2000
	// maxConns is the most connections to the database open at once.
	maxConns = 4
	// timeLayout keeps times in UTC with a fixed width, so they sort as text.
	timeLayout = "2006-01-02T15:04:05.000000Z"
)

// Store is the database.
type Store struct {
	db  *database
	dir string // the data directory, "" where there's none to put copies in
	now func() time.Time
	// free is the space free on the data directory's disk, to refuse
	// certificates when it's nearly full.
	free func() (uint64, error)
}

// Open opens (creating if needed) the database in dir and brings its schema up
// to date.
func Open(ctx context.Context, dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return nil, fmt.Errorf("creating the data directory: %w", err)
	}
	dsn := "file:" + filepath.Join(dir, "tariff.db") +
		"?_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=synchronous(NORMAL)&_txlock=immediate"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("opening the database: %w", err)
	}
	// A few connections, each kept open, serve every request (faster pages,
	// for the dry run): SQLite runs one write at a time anyway, and with a
	// connection to each request in a burst of 400 the server held hundreds,
	// opening new ones all the time, and slowed down. No change holds a
	// connection while it asks for another, so a request waits its turn
	// rather than for itself.
	db.SetMaxOpenConns(maxConns)
	db.SetMaxIdleConns(maxConns)
	s := &Store{db: &database{DB: db}, dir: dir, now: func() time.Time { return time.Now().UTC() }, free: func() (uint64, error) { return freeSpace(dir) }}
	if err := s.migrate(ctx); err != nil {
		db.Close()
		return nil, err
	}
	if err := s.db.readColumns(ctx); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

// Close closes the database.
func (s *Store) Close() error {
	return s.db.Close()
}

// migrations upgrade the schema, in order. Each runs once, in a transaction;
// never edit one that has shipped, add another.
//
// They run with foreign keys on, and SQLite ignores PRAGMA foreign_keys
// inside a transaction. A migration that rebuilds a table (create the new
// one, copy the rows, drop the old, rename the new) needs them off: with
// them on, dropping the old table deletes, or fails on, the rows that refer
// to it. Give its version in rebuilds: it then runs on a connection of its
// own with foreign keys off, and commits only if PRAGMA foreign_key_check
// finds every reference still holds.
//
// A database migrated further than the app knows isn't opened (migrate):
// after a rollback, an older app would write rows without the newer
// columns.
var migrations = []string{
	`CREATE TABLE competitions (
		id               TEXT PRIMARY KEY,
		admin_hash       TEXT NOT NULL UNIQUE,
		club_token       TEXT NOT NULL,
		club_hash        TEXT NOT NULL UNIQUE,
		individual_token TEXT NOT NULL,
		individual_hash  TEXT NOT NULL UNIQUE,
		name             TEXT NOT NULL,
		date             TEXT NOT NULL,
		deadline         TEXT NOT NULL,
		individuals      BOOLEAN NOT NULL,
		levels           TEXT NOT NULL,
		created_at       TEXT NOT NULL,
		delete_after     TEXT NOT NULL
	);
	CREATE TABLE clubs (
		id         TEXT PRIMARY KEY,
		admin_hash TEXT NOT NULL UNIQUE,
		join_token TEXT NOT NULL,
		join_hash  TEXT NOT NULL UNIQUE,
		name       TEXT NOT NULL,
		created_at TEXT NOT NULL,
		last_used  TEXT NOT NULL
	);
	CREATE TABLE members (
		id         TEXT PRIMARY KEY,
		club_id    TEXT NOT NULL REFERENCES clubs (id) ON DELETE CASCADE,
		token_hash TEXT NOT NULL UNIQUE,
		name       TEXT NOT NULL,
		created_at TEXT NOT NULL
	);
	CREATE INDEX members_club ON members (club_id);
	CREATE TABLE club_competitions (
		club_id        TEXT NOT NULL REFERENCES clubs (id) ON DELETE CASCADE,
		competition_id TEXT NOT NULL REFERENCES competitions (id) ON DELETE CASCADE,
		attached_at    TEXT NOT NULL,
		PRIMARY KEY (club_id, competition_id)
	);
	CREATE INDEX club_competitions_competition ON club_competitions (competition_id);
	CREATE TABLE member_entries (
		member_id      TEXT NOT NULL REFERENCES members (id) ON DELETE CASCADE,
		competition_id TEXT NOT NULL REFERENCES competitions (id) ON DELETE CASCADE,
		entry          TEXT NOT NULL,
		updated_at     TEXT NOT NULL,
		PRIMARY KEY (member_id, competition_id)
	);
	CREATE INDEX member_entries_competition ON member_entries (competition_id);
	CREATE TABLE entries (
		id             TEXT PRIMARY KEY,
		competition_id TEXT NOT NULL REFERENCES competitions (id) ON DELETE CASCADE,
		club_id        TEXT REFERENCES clubs (id) ON DELETE SET NULL,
		member_id      TEXT REFERENCES members (id) ON DELETE SET NULL,
		club_name      TEXT NOT NULL,
		individual     BOOLEAN NOT NULL,
		gymnast        TEXT NOT NULL,
		token_hash     TEXT UNIQUE,
		entry          TEXT NOT NULL,
		sent_at        TEXT NOT NULL,
		UNIQUE (competition_id, member_id)
	);
	CREATE INDEX entries_club ON entries (club_id);`,

	// 2: the organiser marks entries checked, with a note back to the club or gymnast.
	`ALTER TABLE entries ADD COLUMN checked_at TEXT;
	ALTER TABLE entries ADD COLUMN note TEXT NOT NULL DEFAULT '';`,

	// 3: video proof (ADR 0004 Decision 10): what each competition asks for, and
	// the organiser's review of each entry's videos.
	`ALTER TABLE competitions ADD COLUMN video TEXT NOT NULL DEFAULT '{}';
	ALTER TABLE entries ADD COLUMN video_review TEXT NOT NULL DEFAULT '';
	ALTER TABLE entries ADD COLUMN video_note TEXT NOT NULL DEFAULT '';`,

	// 4: coaches sign off their members' routines (ADR 0004 Decision 11).
	`CREATE TABLE coaches (
		id         TEXT PRIMARY KEY,
		club_id    TEXT NOT NULL REFERENCES clubs (id) ON DELETE CASCADE,
		token_hash TEXT NOT NULL UNIQUE,
		name       TEXT NOT NULL,
		created_at TEXT NOT NULL
	);
	CREATE INDEX coaches_club ON coaches (club_id);
	ALTER TABLE clubs ADD COLUMN coaches_see_all BOOLEAN NOT NULL DEFAULT FALSE;
	ALTER TABLE members ADD COLUMN coach_id TEXT REFERENCES coaches (id) ON DELETE SET NULL;
	ALTER TABLE member_entries ADD COLUMN signed_at TEXT;
	ALTER TABLE member_entries ADD COLUMN signed_by TEXT NOT NULL DEFAULT '';
	ALTER TABLE member_entries ADD COLUMN sign_note TEXT NOT NULL DEFAULT '';
	ALTER TABLE competitions ADD COLUMN signoff BOOLEAN NOT NULL DEFAULT FALSE;
	ALTER TABLE entries ADD COLUMN signed_at TEXT;
	ALTER TABLE entries ADD COLUMN signed_by TEXT NOT NULL DEFAULT '';
	ALTER TABLE entries ADD COLUMN sign_note TEXT NOT NULL DEFAULT '';
	ALTER TABLE entries ADD COLUMN signoff_token TEXT NOT NULL DEFAULT '';
	ALTER TABLE entries ADD COLUMN signoff_hash TEXT;
	CREATE UNIQUE INDEX entries_signoff ON entries (signoff_hash);`,

	// 5: the timetable (roadmap: competitions 3), and which levels split men and women.
	`ALTER TABLE competitions ADD COLUMN split TEXT NOT NULL DEFAULT '{}';
	ALTER TABLE competitions ADD COLUMN timetable TEXT NOT NULL DEFAULT '';`,

	// 6: events across disciplines (ADR 0005 Decisions 1-3): a member keeps an
	// entry per discipline, the competition a copy of each, and a synchro
	// entry a partner link. SQLite can't change a key, so both tables are made
	// again and their rows copied.
	`CREATE TABLE member_entries_new (
		member_id         TEXT NOT NULL REFERENCES members (id) ON DELETE CASCADE,
		competition_id    TEXT NOT NULL REFERENCES competitions (id) ON DELETE CASCADE,
		discipline        TEXT NOT NULL DEFAULT '',
		entry             TEXT NOT NULL,
		updated_at        TEXT NOT NULL,
		signed_at         TEXT,
		signed_by         TEXT NOT NULL DEFAULT '',
		sign_note         TEXT NOT NULL DEFAULT '',
		partner_token     TEXT NOT NULL DEFAULT '',
		partner_hash      TEXT,
		partner_confirmed BOOLEAN NOT NULL DEFAULT FALSE,
		partner_member    TEXT,
		partner_entry     TEXT,
		PRIMARY KEY (member_id, competition_id, discipline)
	);
	INSERT INTO member_entries_new (member_id, competition_id, entry, updated_at, signed_at, signed_by, sign_note)
		SELECT member_id, competition_id, entry, updated_at, signed_at, signed_by, sign_note FROM member_entries;
	DROP TABLE member_entries;
	ALTER TABLE member_entries_new RENAME TO member_entries;
	CREATE INDEX member_entries_competition ON member_entries (competition_id);
	CREATE UNIQUE INDEX member_entries_partner ON member_entries (partner_hash);

	CREATE TABLE entries_new (
		id                TEXT PRIMARY KEY,
		competition_id    TEXT NOT NULL REFERENCES competitions (id) ON DELETE CASCADE,
		club_id           TEXT REFERENCES clubs (id) ON DELETE SET NULL,
		member_id         TEXT REFERENCES members (id) ON DELETE SET NULL,
		discipline        TEXT NOT NULL DEFAULT '',
		club_name         TEXT NOT NULL,
		individual        BOOLEAN NOT NULL,
		gymnast           TEXT NOT NULL,
		token_hash        TEXT UNIQUE,
		entry             TEXT NOT NULL,
		sent_at           TEXT NOT NULL,
		checked_at        TEXT,
		note              TEXT NOT NULL DEFAULT '',
		video_review      TEXT NOT NULL DEFAULT '',
		video_note        TEXT NOT NULL DEFAULT '',
		signed_at         TEXT,
		signed_by         TEXT NOT NULL DEFAULT '',
		sign_note         TEXT NOT NULL DEFAULT '',
		signoff_token     TEXT NOT NULL DEFAULT '',
		signoff_hash      TEXT,
		partner_token     TEXT NOT NULL DEFAULT '',
		partner_hash      TEXT,
		partner_confirmed BOOLEAN NOT NULL DEFAULT FALSE,
		partner_member    TEXT,
		partner_entry     TEXT,
		UNIQUE (competition_id, member_id, discipline)
	);
	INSERT INTO entries_new (id, competition_id, club_id, member_id, club_name, individual, gymnast, token_hash, entry, sent_at,
		checked_at, note, video_review, video_note, signed_at, signed_by, sign_note, signoff_token, signoff_hash)
		SELECT id, competition_id, club_id, member_id, club_name, individual, gymnast, token_hash, entry, sent_at,
		checked_at, note, video_review, video_note, signed_at, signed_by, sign_note, signoff_token, signoff_hash FROM entries;
	DROP TABLE entries;
	ALTER TABLE entries_new RENAME TO entries;
	CREATE INDEX entries_club ON entries (club_id);
	CREATE UNIQUE INDEX entries_signoff ON entries (signoff_hash);
	CREATE UNIQUE INDEX entries_partner ON entries (partner_hash);
	ALTER TABLE competitions ADD COLUMN events TEXT NOT NULL DEFAULT '{}';`,

	// 7: officials (ADR 0005 Decisions 5 and 13): what members offer to judge
	// and help, the competition's officials (sent by clubs, offered by
	// individuals, added by the organiser), and its panels and judging rule.
	`CREATE TABLE member_offers (
		member_id      TEXT NOT NULL REFERENCES members (id) ON DELETE CASCADE,
		competition_id TEXT NOT NULL REFERENCES competitions (id) ON DELETE CASCADE,
		offer          TEXT NOT NULL,
		updated_at     TEXT NOT NULL,
		PRIMARY KEY (member_id, competition_id)
	);
	CREATE TABLE officials (
		id             TEXT PRIMARY KEY,
		competition_id TEXT NOT NULL REFERENCES competitions (id) ON DELETE CASCADE,
		club_id        TEXT REFERENCES clubs (id) ON DELETE SET NULL,
		member_id      TEXT REFERENCES members (id) ON DELETE SET NULL,
		entry_id       TEXT REFERENCES entries (id) ON DELETE CASCADE,
		club_name      TEXT NOT NULL DEFAULT '',
		name           TEXT NOT NULL,
		offer          TEXT NOT NULL,
		qualified      BOOLEAN NOT NULL DEFAULT FALSE,
		added          BOOLEAN NOT NULL DEFAULT FALSE,
		updated_at     TEXT NOT NULL,
		UNIQUE (competition_id, member_id),
		UNIQUE (competition_id, entry_id)
	);
	CREATE INDEX officials_competition ON officials (competition_id);
	ALTER TABLE competitions ADD COLUMN officials TEXT NOT NULL DEFAULT '{}';`,

	// 8: levels in order, easiest first. Competitions from before kept the
	// order the form sent, so they're put in order when read
	// (competitions.OrderLevels) until the organiser moves a level.
	`ALTER TABLE competitions ADD COLUMN levels_ordered BOOLEAN NOT NULL DEFAULT FALSE;`,

	// 9: simulated timetables (ADR 0005 Decision 11), kept apart from the
	// real one so planning it never touches them.
	`ALTER TABLE competitions ADD COLUMN scenarios TEXT NOT NULL DEFAULT '[]';`,

	// 10: which coaches sign off, and coaches' qualifications with their
	// certificates, kept with the coach (ADR 0007 Decisions 3, 4 and 9).
	`ALTER TABLE coaches ADD COLUMN signs_off BOOLEAN NOT NULL DEFAULT TRUE;
	CREATE TABLE coach_qualifications (
		id            TEXT PRIMARY KEY,
		coach_id      TEXT NOT NULL REFERENCES coaches (id) ON DELETE CASCADE,
		qualification TEXT NOT NULL,
		cert_type     TEXT NOT NULL,
		certificate   BLOB NOT NULL,
		uploaded_at   TEXT NOT NULL
	);
	CREATE INDEX coach_qualifications_coach ON coach_qualifications (coach_id);`,

	// 11: approving coaches (ADR 0007 Decisions 2, 5, 6 and 7): the
	// competition's setting, which coach signed off, and the coaches clubs
	// send, with the organiser's decision. A sign-off counts from counts_from
	// ('' for all of them).
	`ALTER TABLE competitions ADD COLUMN approve_coaches BOOLEAN NOT NULL DEFAULT FALSE;
	ALTER TABLE competitions ADD COLUMN coach_levels TEXT NOT NULL DEFAULT '{}';
	ALTER TABLE member_entries ADD COLUMN signed_coach TEXT NOT NULL DEFAULT '';
	ALTER TABLE entries ADD COLUMN signed_coach TEXT NOT NULL DEFAULT '';
	CREATE TABLE competition_coaches (
		competition_id TEXT NOT NULL REFERENCES competitions (id) ON DELETE CASCADE,
		coach_id       TEXT NOT NULL REFERENCES coaches (id) ON DELETE CASCADE,
		club_id        TEXT NOT NULL,
		name           TEXT NOT NULL,
		qualifications TEXT NOT NULL DEFAULT '[]',
		sent_at        TEXT NOT NULL,
		status         TEXT NOT NULL DEFAULT '',
		note           TEXT NOT NULL DEFAULT '',
		decided_at     TEXT,
		counts_from    TEXT NOT NULL DEFAULT '',
		PRIMARY KEY (competition_id, coach_id)
	);
	CREATE INDEX competition_coaches_club ON competition_coaches (club_id, competition_id);`,

	// 12: an individual's coach, named on their entry with a qualification
	// and certificate, and the organiser's decision (ADR 0007 Decision 8).
	// It goes with the entry, and so the competition.
	`CREATE TABLE entry_coaches (
		entry_id      TEXT PRIMARY KEY REFERENCES entries (id) ON DELETE CASCADE,
		name          TEXT NOT NULL,
		qualification TEXT NOT NULL,
		cert_type     TEXT NOT NULL,
		certificate   BLOB NOT NULL,
		sent_at       TEXT NOT NULL,
		status        TEXT NOT NULL DEFAULT '',
		note          TEXT NOT NULL DEFAULT '',
		decided_at    TEXT,
		counts_from   TEXT NOT NULL DEFAULT ''
	);`,

	// 13: the organiser removes entries, or holds them for changes (roadmap
	// 2026-10-08), with an optional reason for the club, the member or both;
	// a held entry sent again waits for the organiser (resent).
	`ALTER TABLE entries ADD COLUMN removal TEXT NOT NULL DEFAULT '';
	ALTER TABLE entries ADD COLUMN removal_note TEXT NOT NULL DEFAULT '';
	ALTER TABLE entries ADD COLUMN removal_to TEXT NOT NULL DEFAULT '';
	ALTER TABLE entries ADD COLUMN resent BOOLEAN NOT NULL DEFAULT FALSE;`,

	// 14: draft and published timetables (roadmap 2026-10-07): the organiser
	// changes the draft (timetable), attendees see the published copy. One
	// published before this is its own published copy.
	`ALTER TABLE competitions ADD COLUMN published_timetable TEXT NOT NULL DEFAULT '';
	UPDATE competitions SET published_timetable = timetable WHERE timetable <> '' AND json_extract(timetable, '$.published');`,

	// 15: set up in private, go live when ready (roadmap 2026-10-07): when
	// entries open, '' while private. Those made before this went live
	// when they were made.
	`ALTER TABLE competitions ADD COLUMN live_at TEXT NOT NULL DEFAULT '';
	UPDATE competitions SET live_at = created_at;`,

	// 16: notifications (ADR 0008): who opted in, per competition, and each
	// competition's baseline of what was live and when telling is due.
	`CREATE TABLE notify_subscriptions (
		id             TEXT PRIMARY KEY,
		competition_id TEXT NOT NULL REFERENCES competitions (id) ON DELETE CASCADE,
		kind           TEXT NOT NULL,
		owner_id       TEXT NOT NULL,
		channel        TEXT NOT NULL,
		address        TEXT NOT NULL,
		keys           TEXT NOT NULL DEFAULT '',
		page           TEXT NOT NULL,
		topics         TEXT NOT NULL,
		token          TEXT NOT NULL UNIQUE,
		confirmed      BOOLEAN NOT NULL DEFAULT FALSE,
		created_at     TEXT NOT NULL
	);
	CREATE INDEX notify_subscriptions_owner ON notify_subscriptions (competition_id, kind, owner_id);
	ALTER TABLE competitions ADD COLUMN notify_baseline TEXT NOT NULL DEFAULT '';
	ALTER TABLE competitions ADD COLUMN notify_due TEXT NOT NULL DEFAULT '';
	ALTER TABLE competitions ADD COLUMN notify_no_wait BOOLEAN NOT NULL DEFAULT FALSE;`,

	// 17: the app's own settings, such as its push (VAPID) keys (ADR 0008
	// Decision 3).
	`CREATE TABLE settings (
		key   TEXT PRIMARY KEY,
		value TEXT NOT NULL
	);`,

	// 18: sign-offs from before migration 11 kept only the coach's name.
	// Where that name is exactly one of the club's coaches, it's that coach,
	// so their sign-offs count once a competition approves them (as asked,
	// 2026-10-08).
	`UPDATE member_entries SET signed_coach = (
		SELECT c.id FROM coaches c JOIN members m ON m.club_id = c.club_id
		WHERE m.id = member_entries.member_id AND lower(trim(c.name)) = lower(trim(member_entries.signed_by)))
	WHERE signed_coach = '' AND signed_by <> '' AND (
		SELECT COUNT(*) FROM coaches c JOIN members m ON m.club_id = c.club_id
		WHERE m.id = member_entries.member_id AND lower(trim(c.name)) = lower(trim(member_entries.signed_by))) = 1;
	UPDATE entries SET signed_coach = (
		SELECT c.id FROM coaches c WHERE c.club_id = entries.club_id AND lower(trim(c.name)) = lower(trim(entries.signed_by)))
	WHERE signed_coach = '' AND signed_by <> '' AND NOT individual AND (
		SELECT COUNT(*) FROM coaches c WHERE c.club_id = entries.club_id AND lower(trim(c.name)) = lower(trim(entries.signed_by))) = 1;`,

	// 19: more admin links, each able to do less, and the change history
	// (ADR 0009).
	`CREATE TABLE competition_links (
		id             TEXT PRIMARY KEY,
		competition_id TEXT NOT NULL REFERENCES competitions (id) ON DELETE CASCADE,
		token_hash     TEXT NOT NULL UNIQUE,
		name           TEXT NOT NULL,
		kind           TEXT NOT NULL,
		created_at     TEXT NOT NULL
	);
	CREATE INDEX competition_links_competition ON competition_links (competition_id);
	CREATE TABLE competition_log (
		id             INTEGER PRIMARY KEY AUTOINCREMENT,
		competition_id TEXT NOT NULL REFERENCES competitions (id) ON DELETE CASCADE,
		at             TEXT NOT NULL,
		who            TEXT NOT NULL,
		what           TEXT NOT NULL
	);
	CREATE INDEX competition_log_competition ON competition_log (competition_id, id);
	CREATE TABLE concerns (
		id             TEXT PRIMARY KEY,
		competition_id TEXT NOT NULL REFERENCES competitions (id) ON DELETE CASCADE,
		entry_id       TEXT NOT NULL DEFAULT '',
		who            TEXT NOT NULL,
		text           TEXT NOT NULL,
		at             TEXT NOT NULL,
		resolved_at    TEXT NOT NULL DEFAULT '',
		resolved_by    TEXT NOT NULL DEFAULT '',
		resolution     TEXT NOT NULL DEFAULT ''
	);
	CREATE INDEX concerns_competition ON concerns (competition_id);`,

	// 20: entry fees (roadmap 2026-10-08): what the competition charges, and
	// payments the organiser records, from a club or an individual's entry.
	`ALTER TABLE competitions ADD COLUMN fees TEXT NOT NULL DEFAULT '{}';
	CREATE TABLE payments (
		id             TEXT PRIMARY KEY,
		competition_id TEXT NOT NULL REFERENCES competitions (id) ON DELETE CASCADE,
		payer          TEXT NOT NULL,
		amount         INTEGER NOT NULL,
		note           TEXT NOT NULL DEFAULT '',
		at             TEXT NOT NULL,
		who            TEXT NOT NULL
	);
	CREATE INDEX payments_competition ON payments (competition_id, payer);`,

	// 21: limits per event with a waiting list (roadmap 2026-10-08): each
	// competition's limits, when each entry first came in (kept through
	// sending again, unless its level changes), and those the organiser lets
	// in over the limit.
	`ALTER TABLE competitions ADD COLUMN limits TEXT NOT NULL DEFAULT '{}';
	ALTER TABLE entries ADD COLUMN entered_at TEXT NOT NULL DEFAULT '';
	UPDATE entries SET entered_at = sent_at;
	ALTER TABLE entries ADD COLUMN let_in BOOLEAN NOT NULL DEFAULT FALSE;`,

	// 22: late changes (roadmap 2026-10-08): which the organiser allows, at
	// what fee, and each request, with the organiser's decision and the fee
	// charged.
	`ALTER TABLE competitions ADD COLUMN late TEXT NOT NULL DEFAULT '{}';
	CREATE TABLE late_requests (
		id             TEXT PRIMARY KEY,
		competition_id TEXT NOT NULL REFERENCES competitions (id) ON DELETE CASCADE,
		entry_id       TEXT NOT NULL,
		kind           TEXT NOT NULL,
		entry          TEXT NOT NULL,
		who            TEXT NOT NULL,
		note           TEXT NOT NULL DEFAULT '',
		at             TEXT NOT NULL,
		status         TEXT NOT NULL DEFAULT '',
		reason         TEXT NOT NULL DEFAULT '',
		decided_at     TEXT NOT NULL DEFAULT '',
		decided_by     TEXT NOT NULL DEFAULT '',
		fee            INTEGER NOT NULL DEFAULT 0
	);
	CREATE INDEX late_requests_competition ON late_requests (competition_id, entry_id);
	ALTER TABLE late_requests ADD COLUMN signed_at TEXT NOT NULL DEFAULT '';
	ALTER TABLE late_requests ADD COLUMN signed_by TEXT NOT NULL DEFAULT '';
	ALTER TABLE late_requests ADD COLUMN signed_coach TEXT NOT NULL DEFAULT '';
	ALTER TABLE late_requests ADD COLUMN sign_note TEXT NOT NULL DEFAULT '';`,

	// 23: when changes to entries, and coaches' sign-offs, close, if later
	// than the deadline (roadmap 2026-10-08).
	`ALTER TABLE competitions ADD COLUMN changes_until TEXT NOT NULL DEFAULT '';
	ALTER TABLE competitions ADD COLUMN signoffs_until TEXT NOT NULL DEFAULT '';`,

	// 24: flights started and finished on the day (roadmap 2026-10-08).
	`CREATE TABLE flight_times (
		competition_id TEXT NOT NULL REFERENCES competitions (id) ON DELETE CASCADE,
		flight         TEXT NOT NULL,
		started_at     TEXT NOT NULL DEFAULT '',
		finished_at    TEXT NOT NULL DEFAULT '',
		who            TEXT NOT NULL DEFAULT '',
		PRIMARY KEY (competition_id, flight)
	);`,

	// 25: check-in and scratches on the day (roadmap 2026-10-09).
	`CREATE TABLE checkins (
		competition_id TEXT NOT NULL REFERENCES competitions (id) ON DELETE CASCADE,
		entry_id       TEXT NOT NULL,
		status         TEXT NOT NULL,
		at             TEXT NOT NULL,
		who            TEXT NOT NULL,
		PRIMARY KEY (competition_id, entry_id)
	);`,

	// 26: messages from the organisers' desk (roadmap 2026-10-09).
	`CREATE TABLE desk_messages (
		id             TEXT PRIMARY KEY,
		competition_id TEXT NOT NULL REFERENCES competitions (id) ON DELETE CASCADE,
		text           TEXT NOT NULL,
		come           BOOLEAN NOT NULL DEFAULT FALSE,
		audience       TEXT NOT NULL,
		people         TEXT NOT NULL,
		clubs          TEXT NOT NULL,
		who            TEXT NOT NULL,
		at             TEXT NOT NULL,
		pushed         INTEGER NOT NULL DEFAULT 0,
		emailed        INTEGER NOT NULL DEFAULT 0
	);
	CREATE INDEX desk_messages_competition ON desk_messages (competition_id, at);`,

	// 27: scratch warnings cleared (roadmap 2026-10-09): a scratched person
	// who is still here to officiate or to compete in another entry.
	`CREATE TABLE scratch_clears (
		competition_id TEXT NOT NULL REFERENCES competitions (id) ON DELETE CASCADE,
		person         TEXT NOT NULL,
		kind           TEXT NOT NULL,
		who            TEXT NOT NULL,
		at             TEXT NOT NULL,
		PRIMARY KEY (competition_id, person, kind)
	);`,

	// 28: officials checked in for their panel on the day (roadmap
	// 2026-10-09): here or missing, per person and flight.
	`CREATE TABLE official_checkins (
		competition_id TEXT NOT NULL REFERENCES competitions (id) ON DELETE CASCADE,
		person         TEXT NOT NULL,
		flight         TEXT NOT NULL,
		status         TEXT NOT NULL,
		who            TEXT NOT NULL,
		at             TEXT NOT NULL,
		PRIMARY KEY (competition_id, person, flight)
	);`,

	// 29: desk messages that reach only a club's comp sec and coaches, not
	// its members.
	`ALTER TABLE desk_messages ADD COLUMN staff TEXT NOT NULL DEFAULT '[]';`,

	// 30: one link for a person with several roles (ADR 0010). Members,
	// coaches and gymnasts entering on their own are each a record of a
	// person: records with the same person_id are one person, and a personal
	// link opens all of them. Each member and coach so far is a person of
	// their own. A gymnast entering on their own is an individual, with a
	// personal link and their entries under it; each entry from before
	// becomes an individual of its own, reached by its entry link, and keeps
	// the person key it had (individualsFromEntries). shared_ties are
	// personal records holding a shared link (a club's admin link, or a
	// competition's admin or helper link), by the link's hash when tied, so a
	// link replaced since no longer matches.
	`ALTER TABLE members ADD COLUMN person_id TEXT;
	UPDATE members SET person_id = id;
	CREATE INDEX members_person ON members (person_id);
	ALTER TABLE coaches ADD COLUMN person_id TEXT;
	UPDATE coaches SET person_id = id;
	CREATE INDEX coaches_person ON coaches (person_id);
	CREATE TABLE individuals (
		id         TEXT PRIMARY KEY,
		person_id  TEXT NOT NULL,
		token_hash TEXT UNIQUE,
		name       TEXT NOT NULL,
		created_at TEXT NOT NULL
	);
	CREATE INDEX individuals_person ON individuals (person_id);
	ALTER TABLE entries ADD COLUMN individual_id TEXT REFERENCES individuals (id) ON DELETE SET NULL;
	ALTER TABLE entries ADD COLUMN person_key TEXT NOT NULL DEFAULT '';
	CREATE INDEX entries_individual ON entries (individual_id);
	CREATE TABLE shared_ties (
		id         TEXT PRIMARY KEY,
		record_id  TEXT NOT NULL,
		kind       TEXT NOT NULL,
		target_id  TEXT NOT NULL,
		link_hash  TEXT NOT NULL,
		created_at TEXT NOT NULL,
		UNIQUE (record_id, kind, target_id)
	);
	CREATE INDEX shared_ties_target ON shared_ties (kind, target_id);`,

	// 31: announcements on the venue screen (roadmap item 7).
	`CREATE TABLE screen_notices (
		id             TEXT PRIMARY KEY,
		competition_id TEXT NOT NULL REFERENCES competitions (id) ON DELETE CASCADE,
		text           TEXT NOT NULL,
		until          TEXT NOT NULL DEFAULT '',
		who            TEXT NOT NULL,
		at             TEXT NOT NULL
	);
	CREATE INDEX screen_notices_competition ON screen_notices (competition_id, at);`,

	// 32: who's up now (roadmap item 7): how far the marshal has got through
	// each flight's routines on the day.
	`CREATE TABLE up_now (
		competition_id TEXT NOT NULL REFERENCES competitions (id) ON DELETE CASCADE,
		flight         TEXT NOT NULL,
		position       INTEGER NOT NULL,
		who            TEXT NOT NULL,
		at             TEXT NOT NULL,
		PRIMARY KEY (competition_id, flight)
	);`,

	// 33: a notification no longer keeps the path of the person's page: it
	// holds their secret link, and only links' hashes are kept (ADR 0004).
	// The column stays, empty, as dropping it means rebuilding the table.
	`UPDATE notify_subscriptions SET page = '';`,

	// 34: each flight has an ID of its own (competitions.ScheduledFlight),
	// and what happens to it on the day (its times, its panel's check-ins,
	// who's up) is kept by that, not by its day, area, event and number,
	// which moving or renumbering it changes. Who's up is the gymnast on and
	// their 1st or 2nd routine, not a place in the running order, which
	// someone joining or leaving the flight changes (flightIDs).
	`ALTER TABLE up_now ADD COLUMN entry TEXT NOT NULL DEFAULT '';
	ALTER TABLE up_now ADD COLUMN round INTEGER NOT NULL DEFAULT 0;`,

	// 35: a club's coach is keyed by their record, not their club and name
	// as typed (coachKeysByRecord): the keys saved under the old form move
	// to the new. Nothing in the schema changes.
	`SELECT 1;`,

	// 36: an individual's notifications belong to the individual, not the
	// entry they signed up on (individualSubscriptions).
	individualSubscriptions,

	// 37: a member's routines, kept on their page (ADR 0011 Decision 1). The
	// source is the id the routine had in the browser it came from, so saving
	// it again changes it rather than adding another; a coach's note on it,
	// with when, so a note older than the routine's last change can say so.
	`CREATE TABLE IF NOT EXISTS member_routines (
		id           TEXT PRIMARY KEY,
		member_id    TEXT NOT NULL REFERENCES members (id) ON DELETE CASCADE,
		source       TEXT NOT NULL DEFAULT '',
		name         TEXT NOT NULL,
		skills       TEXT NOT NULL,
		requirements TEXT NOT NULL DEFAULT '',
		checks       TEXT NOT NULL DEFAULT '',
		note         TEXT NOT NULL DEFAULT '',
		note_by      TEXT NOT NULL DEFAULT '',
		note_at      TEXT NOT NULL DEFAULT '',
		updated_at   TEXT NOT NULL
	);
	CREATE INDEX IF NOT EXISTS member_routines_member ON member_routines (member_id);`,

	// 38: skill marks (ADR 0011 Decision 2): what a member is learning or can
	// do, the gymnast's mark and a coach's apart (side), each with who made it
	// (by_coach: the coach's id, "" for the gymnast) and when; the skill
	// itself is kept to show it. And whether every member of the club sees
	// everyone's skills (Decision 3).
	`CREATE TABLE skill_marks (
		member_id TEXT NOT NULL REFERENCES members (id) ON DELETE CASCADE,
		item      TEXT NOT NULL,
		side      TEXT NOT NULL,
		skill     TEXT NOT NULL DEFAULT '',
		state     TEXT NOT NULL,
		by_coach  TEXT NOT NULL DEFAULT '',
		by_name   TEXT NOT NULL,
		at        TEXT NOT NULL,
		PRIMARY KEY (member_id, item, side)
	);
	ALTER TABLE clubs ADD COLUMN skills_open INTEGER NOT NULL DEFAULT 0;`,

	// 39: the club's own skills (ADR 0011 Decision 4), kept by its coaches: a
	// club's name for a skill the catalog describes (skill: the skill as JSON,
	// with the name as its custom_name), or something else to track (skill
	// empty), with a note. Marks on one of the second kind have the item
	// "c:<id>".
	`CREATE TABLE club_skills (
		id         TEXT PRIMARY KEY,
		club_id    TEXT NOT NULL REFERENCES clubs (id) ON DELETE CASCADE,
		name       TEXT NOT NULL,
		note       TEXT NOT NULL DEFAULT '',
		skill      TEXT NOT NULL DEFAULT '',
		by_name    TEXT NOT NULL,
		created_at TEXT NOT NULL
	);
	CREATE INDEX club_skills_club ON club_skills (club_id);`,

	// 40: feedback about the app (roadmap, ready for the dry run), from any
	// of a competition's pages, for the organiser and the maintainer: the
	// words, a reply-to if given, the role and the page (its route pattern,
	// never its path, which holds a secret link). The button is on for every
	// competition, those already made too, until the organiser turns it off.
	`ALTER TABLE competitions ADD COLUMN feedback BOOLEAN NOT NULL DEFAULT TRUE;
	CREATE TABLE feedback (
		id             TEXT PRIMARY KEY,
		competition_id TEXT NOT NULL REFERENCES competitions (id) ON DELETE CASCADE,
		text           TEXT NOT NULL,
		reply_to       TEXT NOT NULL DEFAULT '',
		role           TEXT NOT NULL,
		page           TEXT NOT NULL,
		at             TEXT NOT NULL,
		done_at        TEXT NOT NULL DEFAULT '',
		done_by        TEXT NOT NULL DEFAULT ''
	);
	CREATE INDEX feedback_competition ON feedback (competition_id, at);`,

	// 41: desk messages sent in the background (roadmap, ready for the dry
	// run): how many addresses couldn't be told, once it's finished.
	`ALTER TABLE desk_messages ADD COLUMN failed INTEGER NOT NULL DEFAULT 0;`,

	// 42: club levels (ADR 0011 Decision 5): a club's levels to track
	// gymnasts against, in order (position): requirements in the usual format
	// (set, as JSON), made in the requirements editor (source: the browser's
	// id for them, so saving again changes the level), and the club's own
	// skills to track that the requirements can't describe (club_items: a
	// JSON list of club skill ids).
	`CREATE TABLE club_levels (
		id         TEXT PRIMARY KEY,
		club_id    TEXT NOT NULL REFERENCES clubs (id) ON DELETE CASCADE,
		source     TEXT NOT NULL DEFAULT '',
		name       TEXT NOT NULL,
		set_json   TEXT NOT NULL,
		club_items TEXT NOT NULL DEFAULT '[]',
		position   INTEGER NOT NULL,
		by_name    TEXT NOT NULL,
		updated_at TEXT NOT NULL
	);
	CREATE INDEX club_levels_club ON club_levels (club_id, position);`,

	// 43: a coach adds routines to a gymnast's page (ADR 0011 Decision 1, as
	// built): added_by is the coach's id ('' for the member's own), so saving
	// the same browser routine again changes only the one its adder kept, and
	// added_name the coach's name, to show.
	`ALTER TABLE member_routines ADD COLUMN added_by TEXT NOT NULL DEFAULT '';
	ALTER TABLE member_routines ADD COLUMN added_name TEXT NOT NULL DEFAULT '';`,

	// 44: requirements kept with the person (ADR 0013): a person's own
	// requirement sets and levels (kind), each as the JSON the browser keeps,
	// by the browser's id for it (source), so saving it again changes it.
	// They belong to the person (ADR 0010), whichever of their links saved
	// them, and go with the person (Store.DeleteExpired).
	`CREATE TABLE person_requirements (
		id         TEXT PRIMARY KEY,
		person_id  TEXT NOT NULL,
		kind       TEXT NOT NULL,
		source     TEXT NOT NULL,
		name       TEXT NOT NULL,
		data       TEXT NOT NULL,
		updated_at TEXT NOT NULL,
		UNIQUE (person_id, kind, source)
	);
	CREATE INDEX person_requirements_person ON person_requirements (person_id);`,

	// 45: judging qualifications (ADR 0014), each with its certificate, as a
	// coach's are (migration 10): a club member's, kept with them for the
	// club's competitions, or an individual's, kept with one of their
	// entries (and gone with it).
	`CREATE TABLE judge_qualifications (
		id            TEXT PRIMARY KEY,
		member_id     TEXT REFERENCES members (id) ON DELETE CASCADE,
		entry_id      TEXT REFERENCES entries (id) ON DELETE CASCADE,
		qualification TEXT NOT NULL,
		cert_type     TEXT NOT NULL,
		certificate   BLOB NOT NULL,
		uploaded_at   TEXT NOT NULL,
		CHECK ((member_id IS NULL) <> (entry_id IS NULL))
	);
	CREATE INDEX judge_qualifications_member ON judge_qualifications (member_id);
	CREATE INDEX judge_qualifications_entry ON judge_qualifications (entry_id);`,

	// 46: a kept set of requirements written for a level only (ADR 0013): kept
	// with it, so another device lists it under its level, not with the
	// person's own requirements.
	`ALTER TABLE person_requirements ADD COLUMN in_level INTEGER NOT NULL DEFAULT 0;`,

	// 47: feedback about the app goes to the maintainer, from every page,
	// not to each competition's organiser (migration 40's feedback moves
	// here, keeping the competition's name). Each piece keeps the page's
	// route pattern (never its path, which holds a secret link), the
	// competition it was sent from if any, and details from the browser;
	// what was captured with it (a picture of the screen, a copy of the
	// page, gzipped) is kept apart, so it can be deleted on its own.
	// competitions.feedback, the organiser's button, is left unused (48
	// makes it the switch for messages to the organiser).
	`CREATE TABLE site_feedback (
		id             TEXT PRIMARY KEY,
		text           TEXT NOT NULL,
		reply_to       TEXT NOT NULL DEFAULT '',
		role           TEXT NOT NULL,
		page           TEXT NOT NULL,
		competition_id TEXT NOT NULL DEFAULT '',
		competition    TEXT NOT NULL DEFAULT '',
		details        TEXT NOT NULL DEFAULT '',
		at             TEXT NOT NULL,
		done_at        TEXT NOT NULL DEFAULT ''
	);
	CREATE INDEX site_feedback_at ON site_feedback (at);
	CREATE TABLE site_feedback_captures (
		feedback_id  TEXT PRIMARY KEY REFERENCES site_feedback (id) ON DELETE CASCADE,
		picture      BLOB,
		picture_type TEXT NOT NULL DEFAULT '',
		snapshot     BLOB,
		at           TEXT NOT NULL
	);
	CREATE INDEX site_feedback_captures_at ON site_feedback_captures (at);
	INSERT INTO site_feedback (id, text, reply_to, role, page, competition_id, competition, at, done_at)
		SELECT f.id, f.text, f.reply_to, f.role, f.page, f.competition_id, c.name, f.at, f.done_at
		FROM feedback f JOIN competitions c ON c.id = f.competition_id;
	DROP TABLE feedback;`,

	// 48: messages to the organiser, from a member's, coach's, comp sec's or
	// individual's own link, join the concerns, named: the sender's role
	// ("" for a concern flagged from an admin link), their club's name when
	// sent, and their record (kind:id), for how many each sends.
	// competitions.feedback, left unused by 47, becomes the organiser's
	// switch for them, named for it, and on for every competition: it said
	// whether the old Feedback button showed, which isn't this.
	`ALTER TABLE concerns ADD COLUMN role TEXT NOT NULL DEFAULT '';
	ALTER TABLE concerns ADD COLUMN club TEXT NOT NULL DEFAULT '';
	ALTER TABLE concerns ADD COLUMN sender TEXT NOT NULL DEFAULT '';
	CREATE INDEX concerns_sender ON concerns (competition_id, sender, at);
	ALTER TABLE competitions RENAME COLUMN feedback TO messages;
	UPDATE competitions SET messages = TRUE;`,

	// 49: a message to the organiser is about any of the sender's entries
	// (entries, a JSON list of ids) and, for a comp sec or coach, whole
	// events (events, a JSON list of names), not just one entry: a
	// message's entry_id moves into entries (a concern flagged from an
	// admin link keeps its one). The organiser can say they've received it
	// (acknowledged_at, _by), and both sides add to it as a thread
	// (concern_posts: by_sender for the sender's, otherwise the
	// organiser's, who by the link's name); resolution stays the
	// organiser's own note.
	`ALTER TABLE concerns ADD COLUMN entries TEXT NOT NULL DEFAULT '[]';
	ALTER TABLE concerns ADD COLUMN events TEXT NOT NULL DEFAULT '[]';
	ALTER TABLE concerns ADD COLUMN acknowledged_at TEXT NOT NULL DEFAULT '';
	ALTER TABLE concerns ADD COLUMN acknowledged_by TEXT NOT NULL DEFAULT '';
	UPDATE concerns SET entries = json_array(entry_id), entry_id = '' WHERE role <> '' AND entry_id <> '';
	CREATE TABLE concern_posts (
		id         TEXT PRIMARY KEY,
		concern_id TEXT NOT NULL REFERENCES concerns (id) ON DELETE CASCADE,
		at         TEXT NOT NULL,
		by_sender  BOOLEAN NOT NULL DEFAULT FALSE,
		who        TEXT NOT NULL,
		text       TEXT NOT NULL
	);
	CREATE INDEX concern_posts_concern ON concern_posts (concern_id, at);`,

	// 50: club roles (ADR 0015): the club admin names roles, each a set of
	// permissions (a JSON list), and makes a link for each person, with a
	// role; and the club's history of changes made through any of its
	// links. A role with links can't be removed (role_id has no ON DELETE),
	// but a club's roles and links go with it. Clubs start with none.
	`CREATE TABLE club_roles (
		id          TEXT PRIMARY KEY,
		club_id     TEXT NOT NULL REFERENCES clubs (id) ON DELETE CASCADE,
		name        TEXT NOT NULL,
		permissions TEXT NOT NULL DEFAULT '[]',
		position    INTEGER NOT NULL DEFAULT 0
	);
	CREATE INDEX club_roles_club ON club_roles (club_id, position);
	CREATE TABLE club_links (
		id         TEXT PRIMARY KEY,
		club_id    TEXT NOT NULL REFERENCES clubs (id) ON DELETE CASCADE,
		role_id    TEXT NOT NULL REFERENCES club_roles (id),
		name       TEXT NOT NULL,
		token_hash TEXT NOT NULL UNIQUE,
		created_at TEXT NOT NULL
	);
	CREATE INDEX club_links_club ON club_links (club_id);
	CREATE INDEX club_links_role ON club_links (role_id);
	CREATE TABLE club_log (
		id      INTEGER PRIMARY KEY AUTOINCREMENT,
		club_id TEXT NOT NULL REFERENCES clubs (id) ON DELETE CASCADE,
		at      TEXT NOT NULL,
		who     TEXT NOT NULL,
		what    TEXT NOT NULL
	);
	CREATE INDEX club_log_club ON club_log (club_id, id);`,

	// 51: a sandbox's copies (ADR 0016): what each seed made (its
	// competitions, clubs and individuals, and the feedback it sent), so
	// deleting a copy deletes exactly that, and its links by role, for the
	// start page. expires_at is empty for the shared copy.
	`CREATE TABLE sandbox_copies (
		id         TEXT PRIMARY KEY,
		created_at TEXT NOT NULL,
		expires_at TEXT NOT NULL DEFAULT '',
		size       INTEGER NOT NULL,
		links      TEXT NOT NULL
	);
	CREATE TABLE sandbox_items (
		copy_id TEXT NOT NULL REFERENCES sandbox_copies (id) ON DELETE CASCADE,
		kind    TEXT NOT NULL,
		id      TEXT NOT NULL,
		PRIMARY KEY (copy_id, kind, id)
	);`,

	// 52: the rule of judging only levels below one's own is gone (judges
	// offer each role up to a level of their own): competitions with it
	// take the default, anyone as they offer.
	`UPDATE competitions SET officials = json_remove(officials, '$.judge') WHERE json_extract(officials, '$.judge') = 'below';`,

	// 53: the marshal's Warm-up over tap (roadmap 15): when a flight's
	// warm-up ended and its competing began; empty for not yet, or skipped.
	`ALTER TABLE flight_times ADD COLUMN warm_up_over_at TEXT NOT NULL DEFAULT '';`,

	// 54: late requests (2026-11-11): each carries a thread, a message to
	// the organiser of its own (thread: the concern's id; concerns.late
	// keeps it out of the messages and concerns), and reaches the organiser
	// at once, signed off or not: one waiting for a coach is waiting now.
	`ALTER TABLE late_requests ADD COLUMN thread TEXT NOT NULL DEFAULT '';
	ALTER TABLE concerns ADD COLUMN late BOOLEAN NOT NULL DEFAULT FALSE;
	UPDATE late_requests SET status = '' WHERE status = 'coach';`,

	// 55: what a club's members send themselves (2026-11-11), each off
	// until the club turns it on: their new entries, changes to them, late
	// changes and late entries. Off, the comp sec sends it. And a
	// competition's organiser can take members' only as their club sends
	// them (clubs_send), whatever the club's settings.
	`ALTER TABLE clubs ADD COLUMN member_sends_entries BOOLEAN NOT NULL DEFAULT FALSE;
	ALTER TABLE clubs ADD COLUMN member_sends_changes BOOLEAN NOT NULL DEFAULT FALSE;
	ALTER TABLE clubs ADD COLUMN member_asks_late_changes BOOLEAN NOT NULL DEFAULT FALSE;
	ALTER TABLE clubs ADD COLUMN member_asks_late_entries BOOLEAN NOT NULL DEFAULT FALSE;
	ALTER TABLE competitions ADD COLUMN clubs_send BOOLEAN NOT NULL DEFAULT FALSE;`,

	// 56: what a club removes stays with the organiser (2026-11-11). The
	// competition's copy of an entry whose member, or club, is removed is
	// marked removed by the club (when, by whom, and whether after entries
	// closed, for fees), rather than reading as withdrawn; a coach sent to a
	// competition keeps their row, with their club's name and the
	// qualifications sent, so their sign-offs keep counting: coach_id no
	// longer cascades, so the table is rebuilt. signoff_again is the reason
	// the organiser asked for an entry to be signed off again, until it is.
	// partner_gone (JSON, '' for none) flags a pair's entry whose partner the
	// club removed, or took out of the competition. An official whose offer
	// the club took back stays, marked (taken_back_at), keeping the person
	// key they had as a member.
	`ALTER TABLE entries ADD COLUMN club_removed_at TEXT NOT NULL DEFAULT '';
	ALTER TABLE entries ADD COLUMN partner_gone TEXT NOT NULL DEFAULT '';
	ALTER TABLE member_entries ADD COLUMN partner_gone TEXT NOT NULL DEFAULT '';
	ALTER TABLE officials ADD COLUMN taken_back_at TEXT NOT NULL DEFAULT '';
	ALTER TABLE officials ADD COLUMN taken_back_by TEXT NOT NULL DEFAULT '';
	ALTER TABLE officials ADD COLUMN person_key TEXT NOT NULL DEFAULT '';
	ALTER TABLE entries ADD COLUMN club_removed_by TEXT NOT NULL DEFAULT '';
	ALTER TABLE entries ADD COLUMN club_removed_late BOOLEAN NOT NULL DEFAULT FALSE;
	ALTER TABLE entries ADD COLUMN signoff_again TEXT NOT NULL DEFAULT '';
	ALTER TABLE member_entries ADD COLUMN signoff_again TEXT NOT NULL DEFAULT '';
	CREATE TABLE competition_coaches_new (
		competition_id         TEXT NOT NULL REFERENCES competitions (id) ON DELETE CASCADE,
		coach_id               TEXT NOT NULL,
		club_id                TEXT NOT NULL,
		club_name              TEXT NOT NULL DEFAULT '',
		name                   TEXT NOT NULL,
		qualifications         TEXT NOT NULL DEFAULT '[]',
		sent_at                TEXT NOT NULL,
		status                 TEXT NOT NULL DEFAULT '',
		note                   TEXT NOT NULL DEFAULT '',
		decided_at             TEXT,
		counts_from            TEXT NOT NULL DEFAULT '',
		removed_at             TEXT NOT NULL DEFAULT '',
		removed_by             TEXT NOT NULL DEFAULT '',
		removed_qualifications TEXT NOT NULL DEFAULT '[]',
		asked_again_at         TEXT NOT NULL DEFAULT '',
		PRIMARY KEY (competition_id, coach_id)
	);
	INSERT INTO competition_coaches_new (competition_id, coach_id, club_id, club_name, name, qualifications, sent_at, status, note, decided_at, counts_from)
		SELECT cc.competition_id, cc.coach_id, cc.club_id, COALESCE((SELECT name FROM clubs WHERE id = cc.club_id), ''),
			cc.name, cc.qualifications, cc.sent_at, cc.status, cc.note, cc.decided_at, cc.counts_from FROM competition_coaches cc;
	DROP TABLE competition_coaches;
	ALTER TABLE competition_coaches_new RENAME TO competition_coaches;
	CREATE INDEX competition_coaches_club ON competition_coaches (club_id, competition_id);`,
	// 57: copying a competition (2026-11-13). made_as says how it was
	// made: '' new, 'copy' from another's set-up, 'rehearsal' a copy with
	// its entries that only its own admin link opens, deleted 30 days after
	// it's made (extended once: extended); copied_from is the name copied.
	// setup_kept_at is when a finished competition's people were deleted
	// and its set-up kept, '' while it has them. A rehearsal's clubs and
	// individuals are rows of its own (rehearsal_id), with no working
	// links, deleted with it.
	`ALTER TABLE competitions ADD COLUMN made_as TEXT NOT NULL DEFAULT '';
	ALTER TABLE competitions ADD COLUMN copied_from TEXT NOT NULL DEFAULT '';
	ALTER TABLE competitions ADD COLUMN setup_kept_at TEXT NOT NULL DEFAULT '';
	ALTER TABLE competitions ADD COLUMN extended BOOLEAN NOT NULL DEFAULT FALSE;
	ALTER TABLE clubs ADD COLUMN rehearsal_id TEXT REFERENCES competitions (id) ON DELETE CASCADE;
	ALTER TABLE individuals ADD COLUMN rehearsal_id TEXT REFERENCES competitions (id) ON DELETE CASCADE;
	CREATE INDEX clubs_rehearsal ON clubs (rehearsal_id);
	CREATE INDEX individuals_rehearsal ON individuals (rehearsal_id);`,
	// 58: the emails and pushes to send, kept until they go (2026-11-13),
	// so a restart or a failed send loses none. kind is 'email' or 'push';
	// address is the email or push endpoint, keys a push's keys; body is
	// an email's text or a push's JSON. state is 'waiting' (due at
	// next_at), 'sending', or 'failed' after its last try, with why in
	// plain words, kept 7 days for the organiser's counts. who is the
	// subscription's owner in words, never the address; drop_ids are the
	// push subscriptions dropped if the push service says it's gone.
	// round_id ties a delivery to a round: a desk message (its id) or one
	// round of change notifications, whose counts of what went are kept in
	// delivery_rounds. Neither table has a foreign key: competition_id is
	// '' for an email to the maintainer, and dropLeftovers deletes the
	// rows of competitions that are gone.
	`CREATE TABLE deliveries (
		id              TEXT PRIMARY KEY,
		kind            TEXT NOT NULL CHECK (kind IN ('email', 'push')),
		competition_id  TEXT NOT NULL,
		round_id        TEXT NOT NULL,
		subscription_id TEXT NOT NULL,
		drop_ids        TEXT NOT NULL,
		who             TEXT NOT NULL,
		about           TEXT NOT NULL,
		address         TEXT NOT NULL,
		keys            TEXT NOT NULL,
		subject         TEXT NOT NULL,
		body            TEXT NOT NULL,
		headers         TEXT NOT NULL,
		made_at         TEXT NOT NULL,
		tries           INTEGER NOT NULL DEFAULT 0,
		next_at         TEXT NOT NULL,
		state           TEXT NOT NULL DEFAULT 'waiting',
		why             TEXT NOT NULL DEFAULT ''
	);
	CREATE INDEX deliveries_next ON deliveries (state, next_at);
	CREATE INDEX deliveries_round ON deliveries (round_id);
	CREATE TABLE delivery_rounds (
		id             TEXT PRIMARY KEY,
		competition_id TEXT NOT NULL,
		kind           TEXT NOT NULL,
		made_at        TEXT NOT NULL,
		pushed         INTEGER NOT NULL DEFAULT 0,
		emailed        INTEGER NOT NULL DEFAULT 0,
		failed         INTEGER NOT NULL DEFAULT 0
	);
	CREATE INDEX delivery_rounds_competition ON delivery_rounds (competition_id, kind, made_at);`,
	// 59: indexes on the columns pages and deletes look rows up by, which
	// were scanned whole (2026-11-13): a member's removed entries, a
	// synchro partner's entries (a person's or an entry's), and the foreign
	// keys that deleting a member, coach, club, entry or competition
	// searches. Each is a column a query's plan showed as SCAN.
	`CREATE INDEX IF NOT EXISTS entries_member ON entries (member_id);
	CREATE INDEX IF NOT EXISTS entries_partner_entry ON entries (partner_entry);
	CREATE INDEX IF NOT EXISTS entries_partner_member ON entries (partner_member);
	CREATE INDEX IF NOT EXISTS member_entries_partner_member ON member_entries (partner_member);
	CREATE INDEX IF NOT EXISTS member_entries_partner_entry ON member_entries (partner_entry);
	CREATE INDEX IF NOT EXISTS members_coach ON members (coach_id);
	CREATE INDEX IF NOT EXISTS officials_member ON officials (member_id);
	CREATE INDEX IF NOT EXISTS officials_entry ON officials (entry_id);
	CREATE INDEX IF NOT EXISTS officials_club ON officials (club_id);
	CREATE INDEX IF NOT EXISTS member_offers_competition ON member_offers (competition_id);`,
	// 60: a competition its organiser deletes is kept 14 days, to put back
	// (2026-12-22): when, and by which link; when they asked for it to be
	// deleted now, and why; and when it was last put back, for the dashboard
	// to say so until the admin link is replaced. Each is '' for never.
	`ALTER TABLE competitions ADD COLUMN deleted_at TEXT NOT NULL DEFAULT '';
	ALTER TABLE competitions ADD COLUMN deleted_by TEXT NOT NULL DEFAULT '';
	ALTER TABLE competitions ADD COLUMN delete_asked_at TEXT NOT NULL DEFAULT '';
	ALTER TABLE competitions ADD COLUMN delete_asked_why TEXT NOT NULL DEFAULT '';
	ALTER TABLE competitions ADD COLUMN put_back_at TEXT NOT NULL DEFAULT '';`,
	// 61: a club its club admin deletes is kept 14 days too (2026-12-23), as
	// 60 keeps a competition; and the admin links replaced, of competitions
	// and clubs, by hash, so an old one can say when it was and what to do.
	`ALTER TABLE clubs ADD COLUMN deleted_at TEXT NOT NULL DEFAULT '';
	ALTER TABLE clubs ADD COLUMN deleted_by TEXT NOT NULL DEFAULT '';
	ALTER TABLE clubs ADD COLUMN delete_asked_at TEXT NOT NULL DEFAULT '';
	ALTER TABLE clubs ADD COLUMN delete_asked_why TEXT NOT NULL DEFAULT '';
	ALTER TABLE clubs ADD COLUMN put_back_at TEXT NOT NULL DEFAULT '';
	CREATE TABLE replaced_links (
		link_hash      TEXT PRIMARY KEY,
		competition_id TEXT REFERENCES competitions (id) ON DELETE CASCADE,
		club_id        TEXT REFERENCES clubs (id) ON DELETE CASCADE,
		replaced_at    TEXT NOT NULL,
		replaced_by    TEXT NOT NULL
	);
	CREATE INDEX replaced_links_competition ON replaced_links (competition_id);
	CREATE INDEX replaced_links_club ON replaced_links (club_id);`,
}

// migrationSteps are the parts of migrations that need Go, by version: run
// after that migration's SQL, in its transaction.
var migrationSteps = map[int]func(context.Context, *sql.Tx) error{
	30: individualsFromEntries,
	34: flightIDs,
	35: coachKeysByRecord,
}

// rebuilds are the migrations, by version, that rebuild a table, so run
// with foreign keys off (see migrations).
var rebuilds = map[int]bool{56: true}

// migrate runs the migrations the database hasn't had yet.
func (s *Store) migrate(ctx context.Context) error {
	if _, err := s.db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS migrations (
		version    INTEGER PRIMARY KEY,
		applied_at TEXT NOT NULL
	)`); err != nil {
		return fmt.Errorf("creating the migrations table: %w", err)
	}
	var done int
	if err := s.db.QueryRowContext(ctx, `SELECT COALESCE(MAX(version), 0) FROM migrations`).Scan(&done); err != nil {
		return fmt.Errorf("reading the schema version: %w", err)
	}
	if done > len(migrations) {
		return fmt.Errorf("the database's schema is at version %d, but this version of the app knows only up to %d: "+
			"it was used by a newer version. Run that version again, or restore a backup taken before it", done, len(migrations))
	}
	if done > 0 && done < len(migrations) {
		if err := s.copyBeforeMigrating(ctx, done+1); err != nil {
			return fmt.Errorf("not migrating, as the database couldn't be copied first: %w", err)
		}
	}
	for v := done + 1; v <= len(migrations); v++ {
		run := s.tx
		if rebuilds[v] {
			run = s.rebuildTx
		}
		err := run(ctx, func(tx *sql.Tx) error {
			if _, err := tx.ExecContext(ctx, migrations[v-1]); err != nil {
				return err
			}
			if step := migrationSteps[v]; step != nil {
				if err := step(ctx, tx); err != nil {
					return err
				}
			}
			_, err := tx.ExecContext(ctx, `INSERT INTO migrations (version, applied_at) VALUES ($1, $2)`, v, s.stamp())
			return err
		})
		if err != nil {
			return fmt.Errorf("migration %d: %w", v, err)
		}
	}
	return nil
}

// rebuildTx runs fn in a transaction with foreign keys off, for a migration
// that rebuilds a table, committing if it returns nil and every reference
// still holds. It has a connection of its own, which gets its foreign keys
// back before it goes back to the pool.
func (s *Store) rebuildTx(ctx context.Context, fn func(*sql.Tx) error) error {
	conn, err := s.db.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()
	if _, err := conn.ExecContext(ctx, `PRAGMA foreign_keys = OFF`); err != nil {
		return err
	}
	defer conn.ExecContext(context.WithoutCancel(ctx), `PRAGMA foreign_keys = ON`)
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	if err := fn(tx); err != nil {
		tx.Rollback()
		return err
	}
	var table string
	switch err := tx.QueryRowContext(ctx, `SELECT "table" FROM pragma_foreign_key_check`).Scan(&table); {
	case err == nil:
		tx.Rollback()
		return fmt.Errorf("rows in %s refer to rows that are gone", table)
	case !errors.Is(err, sql.ErrNoRows):
		tx.Rollback()
		return err
	}
	return tx.Commit()
}

// dropTies deletes the shared links tied to a member, coach or individual
// who is gone, or to a club, competition or helper link that is gone:
// shared_ties has no foreign keys, as its columns refer to several tables.
func dropTies(ctx context.Context, tx *sql.Tx) error {
	_, err := tx.ExecContext(ctx, `DELETE FROM shared_ties WHERE record_id NOT IN (
			SELECT id FROM members UNION ALL SELECT id FROM coaches UNION ALL SELECT id FROM individuals)
		OR (kind = 'club' AND target_id NOT IN (SELECT id FROM clubs))
		OR (kind = 'organiser' AND target_id NOT IN (SELECT id FROM competitions))
		OR (kind = 'helper' AND target_id NOT IN (SELECT id FROM competition_links))
		OR (kind = 'clublink' AND target_id NOT IN (SELECT id FROM club_links))`)
	return err
}

// dropEntryRows deletes the check-ins, late changes and concerns about
// entries that are gone, in a competition ("" for every one): they keep the
// entry's id without a foreign key. A concern about no entry stays.
func dropEntryRows(ctx context.Context, tx *sql.Tx, competitionID string) error {
	for _, table := range []string{"checkins", "late_requests", "concerns"} {
		// A late request a club withdrew stays for the organiser, with its thread.
		keep := map[string]string{
			"late_requests": ` AND status <> 'withdrawn'`,
			"concerns":      ` AND NOT (late AND id IN (SELECT thread FROM late_requests WHERE competition_id = concerns.competition_id AND status = 'withdrawn'))`,
		}[table]
		if _, err := tx.ExecContext(ctx, `DELETE FROM `+table+` WHERE ($1 = '' OR competition_id = $1) AND entry_id <> ''
			AND entry_id NOT IN (SELECT id FROM entries WHERE competition_id = `+table+`.competition_id)`+keep, competitionID); err != nil {
			return err
		}
	}
	return nil
}

// tx runs fn in a transaction, committing if it returns nil, and counts
// what it changed (database.watching).
func (s *Store) tx(ctx context.Context, fn func(*sql.Tx) error) error {
	return s.db.watching(ctx, func(conn *sql.Conn) error {
		tx, err := conn.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		if err := fn(tx); err != nil {
			tx.Rollback()
			return err
		}
		return tx.Commit()
	})
}

// stamp is the time now, as stored.
func (s *Store) stamp() string {
	return s.now().UTC().Format(timeLayout)
}

// parseTime reads a stored time.
func parseTime(v string) time.Time {
	t, _ := time.Parse(timeLayout, v)
	return t
}

// formatTime is a time as stored, "" for none.
func formatTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format(timeLayout)
}

// newToken is a secret link token: 128 bits from crypto/rand, as base64url.
func newToken() string {
	b := make([]byte, 16)
	rand.Read(b) // never returns an error (crypto/rand, Go 1.24+)
	return base64.RawURLEncoding.EncodeToString(b)
}

// newID is a row's id: random, so ids say nothing about how many there are.
func newID() string {
	b := make([]byte, 12)
	rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

// hash is how a token is stored and looked up. Finding a row by its token's
// hash leaks nothing useful through timing: the hash can't be worked back to a
// token.
func hash(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// affected turns an update or delete that touched nothing into ErrNotFound.
func affected(res sql.Result, err error) error {
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil {
		return err
	} else if n == 0 {
		return ErrNotFound
	}
	return nil
}

// notFound turns sql.ErrNoRows into ErrNotFound.
func notFound(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	return err
}
