---
type: Feature
title: Members and gymnasts on their own
description: "What a club's member and a gymnast entering on their own see: their entry, the routines, requirements and skills on their page, and their competition with its times."
tags: [feature, competitions]
generated: { by: claude-code/cli, at: 2026-12-23T12:00:00Z }
---

**On this page**

- [A member](#a-member)
- [Entering on your own](#entering-on-your-own)
- [My competition](#my-competition)
    - [Personal and club timetables](#personal-and-club-timetables)
- [Requirements on your page](#requirements-on-your-page)
- [Routines on your page](#routines-on-your-page)
- [Skills](#skills)

# A member

A member's pages are tabs (`memberMenu` in `web/menus_club.go`; skills will be
another, ADR 0011):

- **Competitions** (`/clubs/member/{token}`, the default): one row for each
  competition the club is in, with its date, the status line (for example
  "Not entered", "Saved, not sent yet", "2 entries"), a tag for problems on
  their cards, "Timetable published" and "Message from the organisers", each
  linking to the competition's page. Synchro entries others made with them stay
  here, above the list, because the competition may not be one their club is
  entered in. The page also holds a hidden `data-member-link`, so the link is
  saved in the browser on the first visit (as it is on every member page).
- **A competition's page** (`/clubs/member/{token}/competitions/{id}`): the
  facts, the one **My competition →** link (their flights and times, the
  timetables and calendars are all there), desk messages, Tell me about
  changes, each
  discipline's entry, officiating, and the judging offer. Each discipline is a
  row (discipline, level, status such as "Checked", "2 problems", "Not entered"
  or "Waiting list, 3rd") that opens to its card and forms; before they've
  entered any, a card with a button for each takes the rows' place. It's closed unless
  a form just posted had problems, or the notice is about it (the redirect after
  a save or withdrawal carries `discipline`). An open row ends with **Change
  your entry** and **Withdraw**, each a button opening its form (withdrawing
  is ticked to be sure, `withdrawForm`, as on an individual's entry). Saving, withdrawing and offering
  go back to this page; so do the late-change and timetable pages, and My
  competition links back to it ("← ISTO 2027: your entries").
- **Routines** (`/clubs/member/{token}/routines`; see
  [routines on your page](#routines-on-your-page)).
- **Your details** (`/clubs/member/{token}/details`): their personal link,
  their coach (a setting row, **Your coach**, with Change), and **Your other links**
  (a section: the roles as rows, and **Add a link** opening the form)
  ([one link, several roles](links.md#one-link-several-roles)); choosing a
  coach and adding or undoing a link return here.

Each of their entries per competition: the level, the routine(s), the check
result, and whether it has been **sent** or **changed since sent**. Where the
competition asks for video, the entry says which skills need it ("Video needed
for: Triple Back") and has a field for a link per exercise, with a reminder to
make a YouTube video unlisted, not private. They can replace the level or
routine at any time until the deadline.

The entry form (`entryForm` in `views/entry.templ`, used by members, the
comp sec and individuals) has one Men or Women choice, shown only while the
chosen level ranks them separately; changing level keeps what's ticked, and an
existing entry opens with its own ticked.

**Yet to enter** (2026-12-22): while entries are open, a member with no entry
sees a card first, "You haven't entered yet", saying until when they can change
it, with one button for each discipline ("Enter trampoline", `enterCard`) that
opens its form in place. **My competition** shows once there's something of
theirs on it: an entry, a pair they're the partner in, a duty, or an offer to
judge or help. Entered in one discipline, it's listed first, and the others are
rows that open, as before. Closed, there's no button. A gymnast on their own
has a page only once they've entered, so theirs is as it was.

**What's in a set** (2026-12-22): under each choice of a set routine, on every
entry form, its skills in order, named as the Routine Builder names them with
their FIG notation (`setSkills`). They're always shown, so nothing moves as one
is tapped.

**To the Routine Builder and back** (2026-10-19, 2026-12-22): under each
voluntary's routine, **Open the Routine Builder →** opens
`/?back=<the form's address>?discipline=<d>` (`routineBuilder`; `builderBack`
takes only a path under `/clubs/` or `/competitions/`, and the page is then
`no-referrer`, `no-store`). The builder says which competition, level and
exercise it's for and checks against that level, the competition's own levels
too, without changing the requirements saved with the routine. **Use this
routine →** goes back with it chosen; an empty one can't be used. The form then
says "Meets ISTO Intermediate", or how many requirements aren't met
(`POST /entry-routine`), and **Change it in the Routine Builder →** opens that
routine.

The form is kept meanwhile as a **draft** (`EntryTrip` in
`static/js/routines.js`), so that a draft never replaces what's saved, or shows
on another person's form:

- **Where**: this browser only (`trampolineEntryTrips` in local storage), with
  every field of that one form. Nothing goes to the server.
- **Key**: a random id for the trip, which only the builder's address
  (`&trip=`), the way back (`#trip=`) and the form's place in the tab's history
  have. The form must also post to the same place, for the same discipline.
  The page opened any other way finds no draft.
- **Used** once, on coming back by the builder's button or the browser's Back.
  Leaving the form again without sending it keeps it for that same place in
  the history, so going back and forth works.
- **Dropped** when it's used, when the form is sent, or after a day.

# Entering on your own

A gymnast entering on their own has one personal page,
`/competitions/gymnast/{token}` (`web/gymnastpages.go`), like a member's
without the club: **Competitions** (each competition entered, with how many
entries), each competition's page and **Your details** (the link, and Your
other links). A competition's page (built 2026-10-15, as a member's) has the
facts, the My competition link, messages, Tell me about changes and their
officiating, then a row per discipline, with its status, that opens to all
of that entry (`entryBody`): checked, the flight, the organiser's notes,
the card, **Change the entry** and **Withdraw**, **Your coach** and the
sign-off link for their coach, fees and their offer to officiate; then
**Enter another discipline** while entries are open, opening on the first
discipline not entered yet. It's one of their pages (their tabs, **← the
competition** back to it, `GymnastEnterPage`): a tab for each discipline not
entered yet, a link to each entered one (its row, `?entry=<id>`), and their
name fixed, not a field. A second entry in one is refused with a link to
change that entry instead. Each row's forms post
to the entry's own address, `/competitions/entry/{token}`, whose GET now
redirects here with `entry=<id>` to open that row, so every entry link
already sent lands on this page; a change with problems shows this page with
the row and its form open.

- **Entering.** The competition's link for entering on their own asks for **your
  page's link, if you have one**, offering the pages saved in this browser
  (own pages, member pages, entry links). Given, the entry joins that person
  (a member's link makes them a person who also enters on their own); blank,
  it makes someone new with a personal link of their own. The entry opens at
  `/competitions/entry/{personal}~{entry id}`, on their page, with the
  personal link to keep (saved in the browser as `trampolineGymnastLinks`).
  Another discipline of the same competition is entered from their page,
  under the same link.
- **Entry links from before** still work: each opens its entry, now on its
  person's page (the menu, and back to the competition), and the same token
  opens that person's page at `/competitions/gymnast/{token}`. Migration 30
  made each existing individual entry an individual of its own, so no one
  gains access to anyone else's entries; the person joins their entries with
  **Your other links**.
- **Grouped by the person.** Each entry keeps its person's key for its
  competition (`entries.person_key`): new people get `i:<individual id>`,
  entries from before keep `i:<lower-cased name>`, so keys saved in
  timetables, desk messages, scratch warnings cleared and officials'
  check-ins still find them. A person's later entries in a competition take
  the key they already have there. When two people's links are joined and
  both have entries in one competition, they keep the key entered first, and
  what was saved under the other moves to it (unless someone else of that name
  from before still has it). Undoing gives the one leaving a new key. Your
  competition, the rota and seats, check-in, desk messages, calendars and All
  people group by this key, so a misspelling no longer splits someone and two
  people of one name stay apart (those from before stay as they were until
  joined).
- Individuals with no entries left are deleted 120 days after they were made
  (clubs are kept longer, ADR 0011 Decision 7).

# My competition

From a member's page for a competition or an individual's entry, **My
competition** opens one page for the day. It's one of their pages: their club
(or "Entered on your own") and name at the top, their tabs, a back link that
names the competition ("← ISTO 2027: your entries"), then **My competition**
with the competition's name and date, and their links: Your timetable, Club
timetable (a member's), Add to calendar, Club calendar (a member's) and Tell
me about changes. The page they came from has only the one link to it (and
Tell me about changes), not the timetables and calendars as well.

- Every event they're in that has reached the competition (a member's sent
  entries; an individual's entries, as one person; synchro as either
  partner), with its card's status as a chip: Checked, N problems (listed),
  or Sent ([the same words](../../architecture/ui.md#the-same-words)).
- Once the timetable is published, their events come in the order they warm
  up (`byWarmUp`), any not in a flight last, each with its flight, area, day
  and warm-up, where
  they are in the running order ("3rd of 12"), and about when each routine
  is, worked out from the flight's timings (a guide only). While their
  flight runs, a chip beside it says **Warming up** or **Competing**
  (roadmap 15), and for a panel they sit on, a line at the top: "On your
  panel now: BUCS L3 · Panel 1 [Competing]" ("On their panel now" on the
  organiser's page of a person, which shows the same chips).
- What they officiate, and the flights they're in or on the panel of (and
  blocked time they have a seat in), by day and area, with their name in bold
  (`theirItems`). **Show the whole timetable** (`?timetable=all`) shows every
  flight, theirs open and outlined, and **Only yours** goes back: the whole of
  it made the page 11,000–13,700 px long on a phone. The organiser's page of a
  person does the same ("Their flights and panels").

## Personal and club timetables

Once the timetable is published (roadmap 2026-10-08), the panel timeline
(days side by side, a column per area, time running down evenly) is also
shown focused (`timelineFocus`):

- **Your timetable** (on "My competition"): the flights they compete in ("You compete") and the panels
  they sit on ("You: Execution judge") picked out in green.
- **Club timetable** (the comp sec's page, a coach's, a member's My
  competition): every
  flight with one of the club's gymnasts, named, or one of its people
  officiating ("Officials: Ann (E2)"; members, and the organiser's judges
  from the club), picked out.

The rest is faint, or with **Only these**, left out (blocked time stays).
Each prints like the panel timeline; notes are in each cell's hover text
too. Where a page has more than two of the timetables and calendars (a
member's My competition has all four), they're in one menu, **Timetables
and calendars** (`timelineLinks`), beside Tell me about changes.

**Add to calendar** (roadmap 2026-10-09): next to those links, the same
flights and duties as an iCalendar file (`calendar.ics`, `calendar.go`):
**Add to calendar** for a person (their flights, as a synchro partner too,
and the seats they hold) and **Club calendar** for a club (every flight one
of its gymnasts competes in and every seat one of its people holds, named;
the same rule as the club timetable). One event per flight and person, from
the warm-up to about the end, in UTC, with the area as the location and the
times in the description. The links are secret and stay the same, and each
event's UID is stable (competition, whose, flight, role), so a calendar app
subscribed to one picks up changes when the timetable is published again
(the file also asks for an hourly refresh). Before it is published the
file is a valid empty calendar, and fills in later. Only the published
timetable is used.

# Requirements on your page

Built 2026-10-15 ([ADR 0013](../../../docs/adr/0013-requirements-with-the-person.md);
`web/keptpages.go`, `store/kept.go`, migration 44, `KeptRequirements` in
`static/js/sets.js`). A person's own requirement sets (set routines among
them) and levels are kept on their page, whichever personal link (member,
coach, individual) they use: they belong to ADR 0010's person, up to 50 of
each, 64 KB each, and go with the person (`DeleteExpired` drops those of
people with no record left).

- **Save to my page** on the Requirements page, beside each of your
  requirements, set routines and levels, for each personal page saved in the
  browser, posts it (`POST <link>/requirements`, `items` a JSON list) by its
  id in the browser, so saving again changes it. It shows **On your page**
  from then on; saving it in the editor saves it there too, and **Delete**
  takes it off the page as well. A level's own requirements (`inLevel`)
  stay its own on the page too (the `in_level` column, migration 46), so
  they don't come back in Your requirements on another browser.
- **Reading them**: the Requirements page and the Routine Builder read each
  saved personal link's `<link>/requirements.json` on load and merge it into
  `SetStore` and `LevelStore`, the page's copy winning, each marked `kept`.
  **Check against** lists kept ones first under **Yours**, marked **On your page**. Without a
  signal, the browser's copies stand.
- **The Requirements tab** on a member's, coach's and individual's pages
  lists them (a set's rules and a level's exercises in words), with **Take
  off** and **Add from this browser** (those saved here not kept yet, in one
  go).
- **Following the person** (2026-11-11). Kept requirements belong to the
  person, not a link. Adding another of your links to your page moves what
  that page kept onto yours (`moveKept`, `store/kept.go`; the newer of two with
  the same kind and id stays; over the 50 limit all stay, and only new ones
  are stopped); taking a role off again leaves them where they are. A new
  link from the comp sec for a member or coach takes them to the new link,
  unless another of that person's pages still exists, which keeps them.

# Routines on your page

Built 2026-10-15 ([ADR 0011](../../../docs/adr/0011-club-routines-and-skill-tracking.md)
Decision 1; `web/routinepages.go`, `store/routines.go`, migration 37). A
member keeps routines on their page, on the server, so they open on any phone
and their coaches and comp sec see them. The routine builder still keeps its
own in the browser; nothing is copied unless the member asks.

- **Keeping one.** In the routine builder, **More** has **Save to my page**
  for each member page saved in this browser (`RoutineStore.memberLinks`,
  from `trampolineMemberLinks`; "Save to <name>" when there are several). It
  posts the routine to the member's link and opens their Routines tab. The
  Routines tab also lists the routines saved in this browser, ticked, to
  **Add to my page** at once (`keepRoutines` in `competitions.js`; hidden
  without the script or without routines). Each is posted as
  `RoutineStore.keepable` gives it: its browser id, name, skills without names
  or tariffs, what it's checked against (a built-in reference, or its own
  requirements as JSON, `SetStore.payload`) and its checks. One with the same
  browser id is changed rather than added. Empty routines are skipped, and
  ones that can't be read are counted in the notice. A member keeps up to 30
  (`store.MaxRoutines`), each up to 30 skills; past that the notice says how
  many didn't fit. The request may be up to 512 KB (`keepsRoutines`), more
  than other forms.
- **The Routines tab** lists them by name, each a row (skills, difficulty
  where it's scored, when it changed, and the coach's role chip, "left a
  note", when there's a note) that opens to
  its card, checked as the builder checks it, against its requirements, or the
  Code of Points only. **Open in the Routine Builder** is a share link
  (`/#share=j…`, `builderLink`) with the routine and its own requirements, so
  the builder's usual "Shared with you" adds a copy. **Rename** and **Delete
  from your page** (asking first) are under it.
- **Entering a competition.** Each voluntary's routine choice offers
  **Kept on your page** (from the server, `EntryForm.Kept`) as well as
  **Saved in this browser**; choosing a kept one posts its skills as a browser
  routine's are. The comp sec changing a member's entry gets the member's
  ("Kept on their page"), not only the routines in their own browser.
- **Coaches.** A coach's page has a menu, **Entries** (the page it always
  was, starting with the competitions), **Your details**
  (`/clubs/coach/{token}/details`, built 2026-10-15: their coach link and
  Your other links, as a member's and an individual's are; only on the
  coach's own link, as a member who coaches too has them on their member
  page) and **Gymnasts** (`/clubs/coach/{token}/gymnasts`, a `comp-stack`
  table): the members they see (their own and those without a coach, or everyone where the club says
  so), with how many routines each keeps, searchable and filtered by having
  routines and by whether they chose this coach. Each opens the gymnast's
  routines, checked, with **Your note** on each: the member sees it under
  the coach's role chip (`WhoChip(RoleCoach, name)`), and "written before the routine last changed" once it's
  older than the routine. A coach who doesn't see the member gets 404.
  Also on each routine, for the coach (built 2026-10-15):
  - **Skills not marked Can do.** The skills in it that no coach has marked
    Can do (the gymnast's own marks don't count), each once, matched with
    `TrampolineSkill.Equal` as marks are (`notMarkedCan`): an Attention chip
    in the row ("1 skill not marked Can do") and their names, by the club's
    name where it has one, with a link to the gymnast's Skills. The member
    isn't shown this.
  - **Check against a level the coach chooses.** A choice of the club's
    levels and the built-in sets, by group (`checkChoices`), sent as `GET`
    with `routine` and `against` (`club:<id>` or `builtin:<id>`): that
    routine opens checked against it, as the routine builder checks one,
    and its Open in the Routine Builder link carries it. Anything else
    shows the routine as it was checked.
- **A coach adding routines.** The coach's page for a gymnast has **Add
  routines from this browser** (the same list as the member's, unticked to
  start with, `data-keep-unticked`), posting to
  `/clubs/coach/{token}/gymnasts/{member}/routines` (`AddRoutinesAsCoach`,
  migration 43). The routine is the member's, kept with `added_by` (the
  coach's id) and `added_name`, and shows "added it" under the coach's role
  chip; the member renames or deletes it as their own. Adding the same
  browser routine again changes only the one that coach added, never the
  member's own (the update matches `added_by` as well as the source), and
  the member saving theirs never changes a coach's.
- **The comp sec.** Members shows "3 routines" beside a member who keeps
  any, opening them to look at (no note, no changes).
- Routines go with the member when they're removed, and with the club.

# Skills

Built 2026-10-15 ([ADR 0011](../../../docs/adr/0011-club-routines-and-skill-tracking.md)
Decisions 2 and 3; `web/skillpages.go`, `views/skills.templ`,
`store/marks.go`, migration 38). A member marks the skills they're
**Learning** and **Can do**; a coach who sees them marks them too.

- **Both marks show.** The gymnast's mark and a coach's are kept apart
  (`skill_marks.side`), so a skill can be Can do to the gymnast and Learning
  to their coach, and when both say Can do, both marks show it. Each is a
  role chip and a state chip from the one palette
  ([states and roles](../../architecture/rendering.md#states-and-roles-one-palette)):
  `WhoChip(RoleGymnast, name)` or `WhoChip(RoleCoach, name)` ("You" for the
  viewer's own), then `StateChip(InProgress, "Learning")` or
  `StateChip(Done, "Can do")`, and when. Marked skills are listed as **Can
  do** (every mark says so), **Learning**, and **Marked differently** (the
  two disagree). Each side changes and takes off only its own mark; a coach's
  replaces another coach's.
- **Which skill.** A mark is found by its skill with
  `TrampolineSkill.Equal`, the app's one rule for "the same skill": a full
  twisting back marked in any shape is one item, while a tuck and a pike back
  are two. Marks are kept with the skill (`skill_marks.skill`) under an item
  id (`s:<id>`), so club skills and level items can be marks too later.
  Matching is pairwise ([open questions](../../open-questions.md#code-to-restructure)).
- **The member's Skills tab** (`/clubs/member/{token}/skills`): their marked
  skills, each with **Learning**, **Can do** or **Take off** for their own
  mark; then **Mark a skill**: a search (the routine builder's,
  `catalog.Search`: a name or FIG notation), the skills in their kept
  routines, and the catalog by tab (`catalog.Categories`, each somersault in
  tuck, pike and straight), each with its marks if it has any. Marking
  returns to the tab, keeping the search.
- **Coaches.** Gymnasts shows how many skills each can do and, as an
  attention chip, how many the gymnast marked that no coach has marked the
  same ("2 to confirm"), with a filter for those. A gymnast's page links to
  their **Skills** (`/clubs/coach/{token}/gymnasts/{member}/skills`), where
  the coach marks skills the same way; **Confirm Can do** (or Learning) gives
  a skill the coach's mark in the gymnast's state. A coach who doesn't see
  the member gets 404.
- **The comp sec** sees "can do 3" beside a member with marks on Members,
  opening their skills to look at. On Settings, **Let every member see
  everyone's skills** (off to start with; `clubs.skills_open`): then each
  member's Skills tab lists the club's other members, each opening their
  skills to look at (`/clubs/member/{token}/skills/{member}`, 404 while it's
  off).
- Up to 500 skills marked a member (`store.MaxMarks`). Marks go with the
  member, and with the club.
