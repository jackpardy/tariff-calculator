---
type: Feature
title: Entries
description: "The organiser's side of entries: the menu and Settings, the dashboard, one entry and its problems, removing and holding, video proof, printing, events and synchro, everyone on one page, and searching lists."
tags: [feature, competitions]
generated: { by: claude-code/cli, at: 2026-12-23T12:00:00Z }
---

**On this page**

- [The organiser](#the-organiser)
- [The menu and the Settings page](#the-menu-and-the-settings-page)
- [Dashboard](#dashboard)
- [States and roles on the pages](#states-and-roles-on-the-pages)
- [One entry](#one-entry)
    - [Removed by the club](#removed-by-the-club)
- [Removing and holding entries](#removing-and-holding-entries)
- [Video proof](#video-proof)
- [Printing and export](#printing-and-export)
- [Events and synchro](#events-and-synchro)
- [All people](#all-people)
- [Searching lists of people](#searching-lists-of-people)

# The organiser

The tariff sheet is only one of the organiser's views: the printable one. The
organiser's first need is an **overview of every entry with its problems**.

# The menu and the Settings page

Every page of the organiser's section has a **menu** under its title (the
shared `pageMenu` in `views/menu.templ`, built by `orgMenu` in
`web/menus.go`): **Entries** (Entries, People, Late requests, Coaches when coaches are
approved, Fees), **Timetable** (Timetable, Officials, Simulate, and once the
timetable is planned the two "what if" pages), **On the day** (once the
timetable is published: On the day, Desk messages, Venue screen) and
**Settings** (Settings, History). Late requests and Coaches show a count of
what waits; the menu works that out on every page. It shows only what the
admin link may open (ADR 0009): a cards link sees Entries (with People); a
chair of judges adds the day's pages, and finds the printed sheets in the
entries page's **Print** menu; the timetable team adds Timetable and Officials. The
menu is left off printouts, the CSV, invoices, cards and the venue screen. The
bar scrolls sideways on a phone if it must; there a section's badge is only
its number, so the four sections fit at 375px.

**Settings** (`GET /competitions/admin/{token}/settings`, in `web/settingspages.go`)
holds what used to fold away on the entries page, in groups with a list of
jump links at the top: Links (helpers' links for the organiser, the club
link, the link for entering on their own), Entries and deadlines, Limits and waiting
lists, Events and levels (trampoline levels, other events, order of levels, men and women), Sign-off
and coaches, Video, Going live, Telling people about changes (when people
can ask to hear), Entering on their own, Messages to you, and Admin link and deleting (the
organiser only). Each setting is a row saying how it's set, with **Change**
opening its form (`changeLine`, rendering.md "Settings and forms on a
page"); replacing the admin link and deleting each open a step before they
act, and **Make a link** opens the helpers' link form (a name names one link,
so reloading the page that shows a new link makes no other; removing one asks
first). A co-organiser's link
opens it without the links box, replacing the admin link or deleting. Each
form posts to its own route, which comes back to the Settings page with a
notice (moving a level comes back to `#level-order`, which opens its row); the history records them as
before. While the competition is private the entries page puts the **Go live
now** box first (under the admin link just after it's made), saying **Private:
nobody can enter yet**, when it goes live if a time is set, or, with entries
already made, **Paused: nobody can send or change entries**.

# Dashboard

The entries come first: the search and filters, then one table per level
(event), each folding away under its heading, which says how many are shown
("12 of 96"); no list jumps to them, as they fold and the search finds
anyone. Open concerns are a chip at the top linking to them, below the
entries; then Print and Download CSV, Remove or hold, the concerns, and the
competition's facts and counts. More than three filters (`maxInlineFilters`
in `views/lists.templ`) sit under a **Filters** button saying how many are
on, on any list. The tables have a **Columns** menu (`static/js/tables.js`):
tick which columns show (the gymnast's always does), **Clip long text to one
line**, and drag a heading's edge to resize its column; kept in the browser
for every level's table, and on a phone (where they're cards) only hidden
columns count. Until the viewer chooses, the columns named in the tables'
`data-table-hidden` are hidden: Sent, so the rest fit a 1,300 px window
(two-word headings, a long club and the coach's chips wrap, a set is named
without its level: "option 2"), Coach and Checked in sight; measured at
1,198 px wide in a 1,198 px box at 1,300, 1,338 in 1,338 at 1,440. Any table that scrolls sideways fades at the edge
with more to see ([the shared look](../../architecture/ui.md#scrolling-sideways)).
The Coach column is the coach's name, then **Signed off**, **Needs changes**
or **Waiting**, on one line; a coach not approved to sign off has an asterisk
instead, explained under the table (`views.signoffCell`).
Levels start folded, with one **Expand all** button (it reads **Collapse all**
once every level is open); the browser
remembers which were left open, and a search or filter opens the levels it
finds people in. A folded level's rows come in a `<template data-lazy>`, put in
the page when it opens or a search needs them (`competitions.js`, `lazyRows`;
`tables.js` then hides their hidden columns): every level's rows at once were
16,000 elements for a phone to lay out. Levels a filter opens come in the page. Finding entries (roadmap 2026-10-08), all in
the page's address so a view can be kept or shared:

- **search** (`q`): every word in the gymnast's or synchro partner's name,
  ignoring case, accents and punctuation (`competitions.NameMatches`);
- **filters**: club, coach (who signed off, else the member's coach; or
  none), checked, signed off, video (missing, to review, need more, OK),
  men or women, problems only (signed off or not has **Waiting for a
  coach** too);
- **sort**: by club (as stored), gymnast, latest sent or coach;
- **print and CSV what's shown**: a **Print** menu (Cards, Cards not
  checked, and for a link with the sheets but no timetable page the
  timetable's sheets) and **Download CSV**, above the search; the cards and
  the CSV take the same filters, and each open level has **Print this
  level's cards**. A level where men and women rank apart is two sections,
  "BUCS L7 · Men" and "BUCS L7 · Women" (2026-10-22), each with **Print
  these cards** (that category, `part=`), its rows without the category tag
  the heading gives; a limit on the level shows on both, for the level.

| Gymnast | Club | 1st exercise | 2nd exercise | Requirements | Problems | Video | Sent | Checked |
|---|---|---|---|---|---|---|---|---|
| A. Murphy | UCD | Set 1 | 4.6 | 5/5 ✓ | – | not needed | 3 Mar, 21:04 | ✓ |
| B. Kelly | DCU | Set 2 | 5.9 | 4/5 ✗ | Repeat (element 7) | missing | 4 Mar (changed since) | – |
| C. Ryan | On their own | 2.1 | 6.2 | 9/10 ✗ | Element 10 must land on feet. | provided | 5 Mar | – |

- **What needs doing**, as tiles above the list (`web/dashboardtiles.go`):
  messages and concerns open, cards with problems, entries waiting for a
  coach, not checked, on waiting lists, and the days until entries close.
  Each opens what it counts; one with nothing to do isn't shown, nor is one
  the link can't act on, and with nothing to do there's no row. The counts at
  the foot are only those no tile says (withdrawn, removed by the club,
  clubs).
- **A problem is a wrong card** (2026-12-22): a missing coach's sign-off is
  shown in the Coach column as **Waiting**, and isn't counted or listed as a
  problem on the organiser's pages or a coach's and club's lists. A member's
  or individual's own pages still say their entry needs signing off. The
  Problems column says what's wrong in a few words ("9 elements, needs 10 ·
  element 9 repeats", or the first and "+3 more"); the long words are on the
  entry's page and the chip's title.
- Each club's rows show when the club last sent its entries.
- Every column comes from the same checks as the
  [routine builder](../routine-builder.md): [routine validation](../../domain/routine-validation.md),
  [requirements](../../requirements/framework.md) and the
  [level](../../requirements/levels.md) carry-over between exercises.

# States and roles on the pages

The pages the dry run leans on show each state with `views.StateChip` and
who did something, or whose it is, with `views.WhoChip`
([one palette](../../architecture/rendering.md#states-and-roles-one-palette)),
and no Bulma colour for a state (buttons keep theirs):

| Page | States | Roles |
|---|---|---|
| On the day | each area's lateness (amber late, green on time or early, grey not started or not measured); each flight not started, under way, running late (under way in an area running late) or finished; each gymnast not yet, Here or Scratched, and each official not yet, Here or Missing; the Check-in and Panel headings count who's here (green once everyone is here or out) and out; a panel's seat no one is in, "Needs someone" | |
| Dashboard | Checked; problems (amber, with how many); video missing, provided, OK or need more; sign-off signed off, waiting, needs changes or coach not approved; Withdrawn; and under Removed and on hold, Removed, On hold, and changed and sent again | the coach who signed off; an individual's entry, "Gymnast · on their own" |
| One entry | Checked; the video review | |
| The comp sec's entries | not sent grey, sent or on a waiting list blue, changed since sent or on hold amber, checked green, withdrawn or removed red (sent again after a hold, blue); problems and missing video amber; the sign-off | the coach who signed off |
| A member's or individual's disciplines, and their competitions list | the same states in a word or two; problems; timetable published; a message from the organisers | |
| The rota (timetable) and Officials | a seat with no one; every seat filled; everything fits; a gymnast moved since | on the timetable a seat's name links to their page instead (2026-10-22: a chip on every seat crowded the panel); on Officials, who offered: a gymnast if they compete, else the organiser's own (added on the Officials page) or a club's judge (`seatRole`) |
| A coach's entries | how many to sign off; problems; the sign-off, as on the comp sec's; can't sign off (not approved) | the coach who signed off |
| My competition (and the organiser's page of a person) | each event Checked, N problems, or Sent; Scratched; check-in (Here, Not checked in) | |
| Tell me about changes | an email On, or waiting for you to confirm it | |
| Every entry card (step 3: the organiser's, the comp sec's, a member's, an individual's, a coach's sign-off page) | the sign-off, as on the rows (signed off, waiting, needs changes, coach not approved); No problems found | the coach who signed off |
| Late requests (an entry's row, the comp sec's rows, asking for one) | Asked, Waiting for sign-off or Signed off (in progress), Accepted (done), Turned down or Withdrawn by the club (stopped), as the chip before what it is | |
| An individual's competition page | checked by the organiser; fees paid | |

A chip opens what it's about where the link has a page for it
(`views.WhoLink`; 2026-10-16): on the organiser's entries a coach's chip
opens their page in People, and on the comp sec's a problems chip opens the
entry, with its problems, and a coach's chip their row on the club's Coaches
page (`coach-<id>`, picked out for a moment).

On the day, a panel now lists its empty seats too, once anyone has a seat on
it (`panelOf`); the counts are worked out on the page from the rows
(`checkinCount`, `seatCount`). `views/status_test.go` fails if these
templates show a state in Bulma's colours again.

# One entry

Both exercises are shown side by side, as in the builder's Levels mode: the
elements, FIG notation, tariff, flags (repeats, transitions, interruptions,
carry-over) and each requirement with ✓ or ✗. Two buttons follow.

An element's name is the catalogue's, or the coach's own words; one the
catalogue has no name for is described from its parts if it has no
somersault ("Full Twist To Back"), and is "Custom Skill" if it's more
complicated than that, its FIG notation beside it saying what it is
(decided 2026-10-15). Names are worked out again for elements saved
without one. A * marks an element that meets one of the
requirements, explained under the table. A set routine performed as written
names each element in the set's own words ("Seat landing"), as its Set
routine line does. The validation's flags read as sentences
(`skills.ElementNotes`): "Element 10 must land on feet.", "Element 4 takes
off from front, but element 3 lands on back.", on the card's rows and in the
problem lists gymnasts, comp secs, coaches and the organiser see. The buttons:

- **Mark checked**, with an optional note. The note is shown to the club's comp
  sec and the member. **Mark checked and next** opens the next entry still
  to check that the entries page's search, filters and sort show (`listed`,
  `nextToCheck`), in its level first. An entry opened from the entries page
  carries them in its address (`listQuery`: the filter keys and `sort`; the
  page's script adds a search typed since, `data-list-carry-links`), its
  forms post them back, and **← Entries** goes to the list as it was at
  `#entry-<id>`, where the script opens the entry's level and picks out its
  row (`backToEntry`). Removing or holding entries comes back filtered too.
- **Print card.**

If the competition asks for video, the entry also lists the skills that need
it, the member's link for each exercise (opens in a new tab) with its note,
and **Video OK** or **Need more** (with a note back to the club).

The organiser never edits a routine. A problem goes back to the club as a note.
The club fixes it and sends it again.

An entry the club sent for a member who has since withdrawn it is marked
**Withdrawn** and isn't counted or printed. It goes when the club sends
everyone's entries again: the organiser only sees what the club sends (ADR
0004 Decision 2). The comp sec can withdraw a member's entry too, from the
member's entry page.

## Removed by the club

What a club removes stays with the organiser (2026-11-11, migration 56).
When a club removes a member (or goes for good, 14 days after its club admin
[deletes it](copying-and-deleting.md#deleting-a-club) or when its record expires), the
competition's copy of each entry it sent for them is kept, marked **Removed
by the club** (`entries.club_removed_at`, with who did it, from the club
link's name, and whether it was after entries closed), before or after the
deadline. It's out of the competition as a withdrawn entry is
(`Entry.Withdrawn`): not counted, put in a flight (it comes out of a draft or
published timetable the way a withdrawal does), printed, in the CSV's rows or
charged (but see [entry fees](opening-and-closing.md#entry-fees)). It stays listed, with the gymnast's name,
club, level and routine as last sent: on the organiser's entries with a
**Removed by the club** chip and its own count ("2 removed by the club"), on
its own page ("Removed by the club. UCD removed Ann Ryan on 11 Nov, 14:02,
by Club admin, after entries closed …"), on **People** (their page lists
what the club removed, linking to each entry) and in the **History** ("UCD
(Club admin)": "Ann Ryan · BUCS L3: removed by the club, after entries
closed"). One removed after entries closed is listed on the dashboard as
needing attention. Sending everyone's again leaves it (only withdrawn copies
go), and before the deadline the club can enter and send a replacement as
usual. The same name joining again is a new member; the removed copy stays.
A synchro pair's entry whose partner is removed (or taken out of the
competition, below) stays in, but is flagged (`entries.partner_gone`, and the
entrant's own `member_entries.partner_gone`): the organiser sees "Adam Brown
was removed by UCD on 11 Nov: this pair may need a new partner" as a problem
on its row (so the problems filter finds it) and its page, and the dashboard
lists it as needing attention ("1 pair may need a new partner"), whenever it
happened; the entrant and their club see "Your partner Adam Brown is no
longer a member of UCD: tell the organiser, or change your partner" (taken
out: "… was taken out of this competition by UCD: …"). It clears when the
entrant names another partner (on the competition's copy once the club sends
it), or the entry goes, or an accepted late change names another partner, or
the organiser taps **Mark as dealt with** on the entry's page (`POST
…/entries/{id}/partner-dealt-with`, in the history). The history says so too. A partner has no way to
withdraw their side of a pair (they only confirm it), so there's nothing
else to flag.

A club's member's offer to judge or help goes with them too: removing a
member (or deleting the club) takes back their offers (`keepOffers`,
`officials.taken_back_at`), so the official stays, out of every rota and
seat (`Officials` leaves them out, so a seat they held shows in the
timetable's seat problems as a withdrawn offer's does), but listed under
**Offers taken back by their club** on Officials, on **People** (on their
removed row: "BUCS L3 · removed by the club · offer taken back by the club")
and their page ("Their offer to judge or help (marshal) was taken back by
the club on 11 Nov, 14:02, by Club admin: they're in no rota or seat."), and
in the history ("X: offer to judge or help taken back by the club"). A
member who offers again and is sent is an official again.

**Taking a member out of one competition.** On the club's Entries page for
a competition (links with Enter and change entries), **Enter a member** and
**Take a member out** sit side by side, each opening its form under both
(2026-12-22). The second says "They stay in the club. You're asked before
anything changes." and chooses a member with entries or an offer there and **Their
entries**, **Their offer to judge or help** or **Both** (`POST
…/competitions/{id}/take-out`); the member stays in the club. It asks first
("Take Y out of Student Open?": what comes out, that sent entries stay with
the organiser marked removed by the club, that they're taken off any seats,
and, after entries close, what the organiser charges, as for removing a
member). Entries taken out are **Removed by the club** (no longer the
member's, so they can be entered again while entries are open), charged
after entries close as removed ones are; the offer is taken back as above.
As withdrawing, it works only while changes to entries are open: after
that the page says "Changes to entries have closed, so the club can't take
anyone out of this competition now: tell the organiser, or remove the member
from the club.", and a post is turned down. A member withdrawing their own
entry or offer is unchanged (their entry reads Withdrawn). Entries already removed or held by the
organiser stay as they are. Copies removed before migration 56 (a member
removed earlier, `member_id` empty) still read as withdrawn, and live
entries of a club deleted earlier stay live.

When a club removes a coach (or goes for good), each competition they were
sent to keeps them on its **Coaches** page (`competition_coaches` no longer
cascades from `coaches`), marked **Removed by the club**, with their name,
club, approval as it was and the kinds of qualification sent; their
certificates go with the club's record, and the row says so. Their
sign-offs keep counting: no entry changes by itself. They can't sign
anything now (their link is gone). Where they signed entries still in the
competition, their row offers **Ask for these to be signed off again**
(organiser and co-organiser links): asked first, naming the entries (and
saying so if sign-offs have closed), it takes the sign-off from each, on the
competition's copy and the member's own (`AskSignoffAgain`), so each waits
for a coach's sign-off again with the reason shown to the club, the
gymnast, their coaches and the organiser: "Signed off by Ann Byrne, who is
no longer one of UCD's coaches: the organiser has asked for another coach to
sign it off." Those who asked to hear about changes to the card are told.
Another coach signing it off clears the reason.

An entry someone made on their own and withdrew is kept, marked withdrawn
(`removal = 'withdrawn'`, `store.Withdrew`): left out of everything counted,
printed or timetabled as a removed entry is, but still on their page with its
links working, saying so, with **Put it back** until entries close (at the
back of any waiting list). The organiser sees it under **Removed, withdrawn
and on hold**, without Restore: only they can put it back. Its sign-off link
says it was withdrawn, and the coach they named goes, with the certificate.

# Removing and holding entries

Each row of the dashboard has a tick box (and each level's header ticks the
whole table, so filtering by club takes a whole club). Under **Remove or
hold entries** the organiser chooses:

- **Remove**: the entry is taken out and can't be sent or changed again
  (a club's Send skips it; an individual's page can't change it) until the
  organiser **restores** it.
- **Hold, asking for changes**: taken out until the club or gymnast changes
  it and sends it again; it then shows "Changed and sent again: waiting for
  you", and **Accept back in** returns it.

Either way there's an optional reason, shown to the club, the gymnast or
both (an individual always sees theirs). Removed and held entries are left
out of `Store.Entries`, so out of every count, card, CSV, timetable, rota
and "My competition", and listed at the end of the dashboard under
**Removed and on hold**, to restore or accept. The club page and the
member's and individual's pages say what the organiser did ("Removed by
the organiser", "On hold: the organiser asks for changes", "On hold:
changed, send it again", "Changed and sent again: waiting for the
organiser") with the reason where it's for them.

# Video proof

When creating the competition, the organiser chooses whether video proof is
needed: **none**, **for some skills** (described like a requirement, e.g. "any
triple" or "tariff 1.5 or more") or **whole routine**. Videos are links (an
unlisted YouTube video, a Drive file shared with anyone with the link, Vimeo,
Dropbox or OneDrive), never uploaded, and never played inside the app (ADR
0004 Decision 10).[^adr-0004]

# Printing and export

- The [tariff sheet](../tariff-sheet.md) (competition card) with its details
  filled in from the entry: gymnast, club, level, competition and exercise.
- **Print all** for a level, a club, or the entries not checked yet: one card
  per page, ready for the judges' table. A selection of more than 100 cards
  (`cardsAtOnce`) over more than one level lists its levels instead, each
  with its cards and a link to print it (a level of more than 100 in parts by
  category, `part=Men`), and **Every level on one page** (`all=1`); a level's
  page has **Other levels** and **Next: …**. All 899 of the demo's cards on
  one page were 3.9 MB and 112,000 elements, freezing a phone.
- **CSV** for the scoring system (name, club, level, tariff per exercise,
  problems counted and listed; checked and withdrawn are "yes" or "no"). A
  single PDF of all cards is the cards page saved as PDF from the browser's
  print dialog.

# Events and synchro

A competition offers **events**: a discipline at a level.

- **Trampoline** levels as before; **synchro** levels, where a pair does one
  routine, the level's voluntary (its second exercise, or its only one),
  checked like a trampoline routine; and **tumbling** and **DMT**
  levels the organiser names, which are a level only, not checked yet. The
  organiser picks them when creating the competition and can change synchro,
  tumbling and DMT on the Settings page.
- **Changing the trampoline levels** (2026-11-30): Settings, Events and
  levels, **Trampoline levels** ("4 levels: 3 built-in, 1 your own"), first
  in the group, opens the creation form's ticks: **Your own levels in this
  competition**, each own level the competition holds by name, ticked (the
  competition keeps its own copy, so they show even where the browser no
  longer has them); **Your own levels**, the browser's others; then the
  built-in levels, with those offered ticked. The browser's are filled by `static/js/competitions.js`
  (`ownLevels`, which fills the new-competition form too), always shown with
  **+ New level**: as on the new form, the form is kept (`FormDraft`, with
  Settings' own path to come back to), the level made on the Requirements
  page, and back on Settings the Trampoline levels row is open as it was
  left, the new level ticked and "Added Club open." said. Where the browser
  has a copy of a held level that differs, **Use my latest copy** sits
  beside it ("(now called Club starter)" if renamed). A held level is the
  browser's if it came from it: own levels are now copied in with their id
  in the browser (`Level.Own`); one copied before, or from another browser,
  matches by name. Copies are compared with keys sorted and empty values
  left out. `POST .../levels` (`setLevels`, `Competition.WithLevels`,
  `Store.SetLevels`) keeps the organiser's order for levels that stay, a
  replaced level in its place, and places new ones as when creating; it is
  refused, with a notice, when `Validate` refuses it (no level in any
  event, say) or two levels share a name. Entries stay where they are: in a level taken away, each shows
  "the competition doesn't offer the level" until moved or removed, and the
  notice counts them by level as the events' change does; at a level with a
  new copy they're checked against it at once, and the notice says how many
  now show problems and how many did before. Coaches' sign-offs and the
  organiser's checked marks are kept (the owner's decision). A replaced
  level of another name is a **rename**: the men and women split and the
  timetable's separate flights, events' own times and rules follow it
  (`Split.Follow`, `Setup.FollowLevels`), a level taken away is split and
  timed on its own no more (a rule about it stays, to be seen), and judges'
  offers that name the old name are asked about as for tumbling and DMT
  ([ADR 0017](../../../docs/adr/0017-judge-levels-by-role.md)). The level's
  entries move with it, in the same transaction as the levels
  (`Store.SetLevels`): the competition's copies (club and individual), the
  members' own copies (so a club's entries stay "sent") and late changes
  still to decide; sign-offs and checked marks are kept, and the history
  isn't rewritten. Its limit follows too. The notice says "Club novice is
  now Club starter: its 4 entries moved with it." A rename also renames the
  event in the stored timetables, the draft's and the published copy's, in
  the same save (`Store.FollowLevels`, `Schedule.FollowLevels`: flights,
  unplaced flights, the setup's times, rules and separate flights, and the
  simulated timetables' counts); it's the same level, so it needn't wait for
  a publish. What's kept by a flight's ID (times, check-ins, who's up) stays.
  **Tumbling and DMT renames** (2026-12-05) do the same: on Events, a line
  changed in place is a rename (`Competition.TypedRenames`, by
  `competitions.RenamedLevels`, the rule judges' offers already used): as
  many lines taken away as put in between two that stayed, so "Novice" typed
  over as "Starter" is one, and so is the only line typed over; a level
  taken away and another added elsewhere, or a level only moved, isn't. Its
  entries move in the same transaction as the events (`Store.SetEvents`,
  the same three kinds of copy, matched by discipline, so DMT Novice stays
  when Tumbling Novice is renamed), its split and limit follow
  (`Competition.FollowEvents`, by event name, `EventsRenamed`), and its
  flights in the draft and published timetable and the setup's separate
  flights, times and rules follow (`Store.FollowLevels`); sign-offs and
  checked marks are kept. The notice says "Tumbling Novice is now Tumbling
  Starter: its 2 entries moved with it.", and judges' offers are asked about
  as before. Flights for a
  level taken away (here or on Events) are left alone: the Flights card lists
  them as a problem ("3 flights are for BUCS L5, which is no longer offered:
  move or remove its entries, then plan again", `Schedule.NotOffered`), the
  notice adds "The timetable has 3 flights for BUCS L5: ...", and the
  officials report no seat problems, empty seats or broken rules for them
  (`Schedule.SetOffered`, set when the competition is read; assigning
  officials again skips their panels).
- A gymnast can enter **several events**: a member's competition page has a row per
  discipline (enter, change, withdraw each on its own), the club page and
  dashboard list each entry under its event ("Synchro BUCS L3", "Tumbling
  Novice"), and an individual enters each discipline separately.
- **Synchro pairs** can be any two gymnasts, and a gymnast can be in two
  pairs in the same event with different partners, so being confirmed into
  a second pair isn't a problem (confirmed by the owner, 2026-10-17). The entry names the partner and
  shows a **partner link** to send them; the partner confirms who they are
  with their own member page or entry link (or as having no other entry), so
  the timetable can later check their clashes. Where links are saved in their
  browser, the page offers them, starting on "Choose who you are" and leaving
  out the synchro entry itself (saved under the pair's names, which the page
  gives as `data-saved-self`). Whoever entered the pair can't confirm it as
  the partner, with their own page or another of their entries
  (`ErrOwnPair`): only the partner can. Naming a different partner
  needs a new confirmation. Once confirmed, the pair's entry shows under
  **Synchro as a partner** on the partner's page (member or individual),
  their coach's (unless they already see the entrant) and their club's comp
  sec's (unless the entrant is their own member), whether or not that club
  is entered (`PairEntries`): as checked, with its sign-off, sent or not,
  and once published, the flight. Only the entrant's side changes it. Both
  gymnasts' entries carry the pair-level warning the dashboard gives
  ("… compete individually, so as a pair they do BUCS L4 in synchro").
- **Paired synchro levels:** the organiser can pair synchro levels into one
  event, one a line ("BUCS L1 + BUCS L2" makes "Synchro BUCS L1/L2"),
  flighted, ranked, judged and timetabled as one. Each pair says which level
  they're doing ("BUCS L1/L2 (doing BUCS L1)", kept as the entry's
  `choice`), and their routine is checked against it. Pairings are set when
  creating the competition or on the Settings page; entries made before
  a level was paired need re-entering in its event.
- **A pair's level:** a pair does the level they both compete at
  individually, or the easier of two a level apart (by the competition's
  order of levels); more than a level apart, they usually can't pair. Once
  the partner has confirmed and both have individual trampoline entries, a
  synchro entry at another level is flagged on the dashboard, first among its
  problems ("A (BUCS L3) and B (BUCS L4) compete individually, so as a pair
  they do BUCS L4 in synchro, not BUCS L3").

# All people

**People** (under Entries in the menu; `GET /competitions/admin/{token}/people`,
`web/peoplepages.go`) lists everyone at the competition once, by name, under a
count ("441 people"). A person is one **person key**, whatever they do: a
member is `m:<member id>` whether they compete, judge or both; a gymnast
entering on their own is `i:<id>` for the person, kept on each entry (entries
from before [one link a person](links.md#one-link-several-roles) keep
`i:<lower-cased name>`); a synchro partner nobody has
linked is `p:<entry id>`; an official the organiser added is `o:<official
id>`; a club's coach is `c:<coach id>`, the coach who signed the entry off
or else the member's coach, so renaming them or a sign-off typed
differently is still them (keys saved under the old `c:<club id>:<name>`
moved at migration 34); a coach an individual named, who has no record, is
`c::<lower-cased name>`. Keys are made and read only in
`store/personkey.go`. The list is built from the live entries (not withdrawn, not
on the waiting list), the officials and the coaches (those entries name, those a
club sent and those an individual named), so a coach with no entries yet is
there too. Keys of one person (a member who is a coach too, or who also
enters on their own) are one row and one page, with all their roles
([one link, several roles](links.md#one-link-several-roles)); the page is at
the first key found, and another of their keys redirects to it.

Each row has the name (a link), the club ("On their own" for someone entering
without a club, nothing for an official with no club) and **what they do**: the
events they compete in ("Trampoline BUCS L7, Synchro BUCS L6/L7"), what they
offered ("Judge, Chair, Recorder, Marshal") and "coaches 6" (the gymnasts
they coach). The list can be searched by name and filtered by club and by what
they do (gymnast, official, coach; judging, chairing, recording or marshalling
makes an official), from the same pieces as the Officials list
([lists of people](../../architecture/rendering.md#lists-of-people-search-and-filters)).
Its rows carry the shared row attributes, with the roles from `dirPerson.roles`
as the "does" values; the list is `id="people"`.

Each name opens `GET /competitions/admin/{token}/people/{key}`. The key is
escaped as one path segment (`url.PathEscape`, which leaves the colons and
escapes a slash, a question mark, a percent sign and a hash in a name); Go's
mux matches the escaped path and gives the handler the key unescaped. An
unknown key is a 404 ("Person not found"). The page is read-only and is the
person's own **My competition** page (`views.MyCompetition`) built by the
same code (`dayOf` in `web/mypages.go`, which the member's page and this one
both call), with the parts that are only for the person left out (notify, the
calendar, "I'm here for the rest", the score sheets link) and these added:

- **Who they are**: name, club, and a tag for each role.
- **Entries**: each event with its card status and a link to the entry, who
  coaches it (linking to the coach's page), and once the timetable is
  published their flight, place, rough times and check-in, as a chip (Here,
  Scratched or Not checked in).
- **Officiating**: what they offered and who sent it, which events they may
  judge under the judging rule, with the roles there ("BUCS L7 (execution,
  chair and HD)"), whether they're marked
  qualified where the rule asks, their seats (the published timetable's, or
  the draft's once planned) and whether they're here for their panels.
- **Coaching**: the entries they coach, each gymnast linking to their page,
  and where the competition approves coaches, how the coach stands.
- Scratch warnings (a scratched gymnast still down to officiate or compete),
  and the desk messages that reached them (to them, to their club, and for a
  coach, to the club's coaches and the gymnasts they coach).
- The timetable with them picked out, for anyone competing or on a panel.

Names link there from the dashboard's entry tables (a small "person" link
beside the name, and "partner" for a pair, since the name already opens the
entry), the Officials page's People table (the name) and the Coaches page (the
name). Any admin link that can see the dashboard can open the list and the
pages (`allowed` in `web/access.go`) except the venue screen link.

# Searching lists of people

Every list of people has the same search and filters, from one set of shared
pieces ([how](../../architecture/rendering.md#lists-of-people-search-and-filters)).
"Find a name" looks at a name's letters only, ignoring case, accents, spaces
and punctuation, the same in the browser as on the server, so "marykate"
finds Mary Kate and "oneill" finds O'Néill; the count says how many are
shown, and Clear shows everyone again. Each filter's choices say how many
they would leave given the search and the other filters ("UCD (12)"),
greyed out when that's nobody (but the one chosen); the filters chosen are
chips after the count ("Club: UCD ×"), each taking its filter off. A
withdrawn entry is listed, marked, but counted nowhere: not in "N of M", a
level's count or what a choice would leave (`ListRow.Uncounted`), as it isn't
in the total. All
people can also be narrowed by the level someone can judge, so a judge from
a club for a level is found, or plainly not there. The lists are the dashboard's
entries, All people, Officials, the organiser's Coaches, the desk's People I
pick, the club's Members, Coaches and each competition's entries, a
coach's own entries, and the names on the timetable and On the day. On the dashboard the filters work on the server, so its
Print menu's cards and Download CSV follow them (a level's own
**Print this level's cards** button is inside the open level), and the search
also narrows the entries as it's typed and opens the levels it finds them in.

Names are listed in the order people expect, ignoring case and accents
(`competitions.CompareNames`): Aberdeen before ATU Sligo, DCU before DkIT,
Éabha before Tadhg. The store sorts members, coaches, officials, clubs and
entries this way after reading them, and the pages' own sorts (club filters,
the dashboard's sort, people) use the same compare.
