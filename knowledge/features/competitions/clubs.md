---
type: Feature
title: Clubs and coaches
description: "The club's own pages: members, entering and sending them to competitions, coaches and signing off, and the skills and levels a club keeps and shares."
tags: [feature, competitions]
generated: { by: claude-code/cli, at: 2026-12-23T12:00:00Z }
---

**On this page**

- [The club's comp sec](#the-clubs-comp-sec)
- [Coaches](#coaches)
- [Club skills](#club-skills)
- [Club levels](#club-levels)
- [Sharing club levels](#sharing-club-levels)

# The club's comp sec

The club's link is the club admin's, and the club admin makes a link with a
role for each person who helps ([club roles](links.md#club-roles-and-links));
each sees these pages, offering only what their role can do. The pages have
a menu of four sections (roadmap 2026-10-13, finding your way round; the
menu is `views/menu.templ`, built for each page in `web/menus_club.go`;
Settings only for the club admin and a role with Club settings), each a page
of its own:

- **Competitions** (`/clubs/admin/{token}`, the default): a row for each
  competition the club is in (built 2026-10-15, like a member's list): its
  date, how many entries, and chips for how many are still to send, how
  many have problems, the timetable published and a message from the
  organisers. Each row opens the competition's own pages
  (`/competitions/{id}`), with its tabs under Competitions in the menu
  (`clubCompetitionMenu`): its name, facts and messages head each.
  - **Entries** (the competition's page itself): the club and calendar
    links, then a row saying how many are still to send (a state chip) with
    **Send new and changed** and, quieter, **Send all again**, then the same
    table as the organiser's, but for the club's members only. It shows the
    organiser's notes, which members are still missing a required video,
    and lets the comp sec edit an entry on a member's behalf (**Change**,
    under the member's name; the status wraps, so the table fits a laptop).
    The entries are a list section (`id="entries-<competition id>"`)
    searched by name and filtered by problems and by whether they're still
    to send.
  - **Coaches** (`/coaches`, only where it approves coaches): the coaches
    to send, ticked, each with where they stand.
  - **Judging and helping** (`/offers`): what members offer to officiate, each
    with **Change**.
  - **Fees** (`/fees`, only where it charges): what's left to pay as a
    chip, the invoice's lines and payments, how to pay, and **Print the
    invoice** (the printable invoice's Back returns here).

  The pages for editing a member's entry or offer are in this section too,
  with the competition's tabs; each names the member once, at its head, and
  goes back (and saving goes back) to Entries or Officiating.
  Sending, sending coaches and entering the club through its club link land
  on the competition's page.
- **Joining** (`/clubs/join/<token>`): a name the club already has (the
  same letters, ignoring case, accents and spacing) isn't joined at once: the
  page asks first, in place ("The club already has someone called Aoife
  Byrne", the name as the club has it; "It may be you: open your own page, or
  ask the competition secretary for a new link. Or it may be a different
  person with the same name: join anyway."), saying nothing more about
  the member and never their link; **Join anyway** makes the second member. A
  different name joins at once, whatever the phone already has. Just after
  joining, the member's page says it's saved on this phone and to send
  themselves its link, with **Copy my link** (2026-12-22; without JavaScript,
  and where the browser won't copy, the link is shown to copy by hand). One phone is
  often used for several people at a club (a parent joins each child, a coach
  handles several members), so this stays easy: a browser with pages saved at
  this club (member links saved with the club's one-way tag, `competitions.js`)
  shows, above the form, "On this phone at UCD: Aoife Byrne, Brian Byrne" with
  an **Open** for each, and the form under "Join as someone else"; with none
  saved the page is as it was. Links saved before the tag was kept aren't
  listed. A saved member link replaces another saved one only when it is the
  same member's (a new link from the comp sec); every other page stays, and
  two of one name are told apart by "(2)".
- **Members** (`/members`): the join link, the members (a coach to choose,
  and under each one's **More**: **Make a coach too**, **New link** for one
  who lost theirs, which ends the old one, and **Remove**) and the synchro
  entries other clubs' gymnasts made with them. Choosing a coach comes back
  to the member's row (`?at=<member>#member-<id>`), the notice ("Ciarán's
  coach is now Declan.") at the top and on the row, the list's search and
  filters kept for the tab as ever.
- **Coaches** (`/coaches`): the coaches (each with **More** for New link and
  Remove), their qualifications and whether they sign off; **Add a coach**
  opens the forms to add one, by name or from the members; **Who coaches
  see** is a setting row (every coach sees every member, or not).
- The Members list (`id="members"`) can be searched by name and filtered by
  coach (each of the club's coaches, or no coach), by whether the member has
  entries, and by whether they are a coach too. The Coaches list
  (`id="coaches"`; each coach's two table rows are one `<tbody>`, ruled off
  below, so "Signs off routines" and "Add a qualification" sit with their
  coach) can be
  searched by name and filtered by whether they sign off routines and whether
  they have qualifications. Both are sections that can be collapsed and start
  open ([lists of people](../../architecture/rendering.md#lists-of-people-search-and-filters)).
- **Settings** (`/settings`, for the club admin and a role with Club
  settings): for the club admin, **Roles** and **Links**
  ([club roles](links.md#club-roles-and-links)); then setting rows
  (rendering.md, "Settings and forms on a page"): who sees members' skills,
  the club's **History**, and for the club admin replacing the club admin
  link and deleting the club, each opening its form; when the club would be
  deleted if no one uses it, and (the club admin) who opens these pages from
  their own link, each with **Remove**
  ([one link, several roles](links.md#one-link-several-roles)).

**How long a club is kept** (ADR 0011 Decision 7, built 2026-10-15): until 13
months after it was last used (`store.ClubRetentionMonths`, `KeptUntil`), so
a summer break doesn't lose it. Opening a page through the club's admin or
join link, a member's or a coach's link marks it used, at most once a day
(`markUsed`), so page loads rarely write; anything changed marks it at once
(`touch`). Competitions keep their own retention (120 days after their date,
then their set-up alone: [copying a competition](copying-and-deleting.md#copying-a-competition)),
and so do individuals.

On Members, **More**, **Make a coach too** beside a member (and on Coaches, a member to
choose) makes them a coach of the club as well: no coach link, their member
link opens the coach's page. Members shows them with a Coach chip, Coaches as
"A member too: opens from their member link".

**Replacing a link asks first** (audit 2026-10-16, built 2026-10-19): a
member's or coach's **New link** and **Replace the club admin link** post once
to show the section with a box saying the old link stops working at once,
wherever it's saved, what stays, and where the new one shows; its button
posts again with `anyway=1` to replace it (`askClub`), and **Cancel**
goes back to the row. No browser `confirm()`. Individuals have no way to
replace their own link. **Remove** on a member or a coach asks the same way
(2026-10-19): a member's entries go with them, a coach's members have no
coach until one is chosen ([asking first](../../architecture/ui.md#asking-first)).

**Who signs off** (built 2026-10-19): an entry waiting for a coach's
sign-off (`whoSignsOff`) says who can give it: the club's coaches who sign
off routines and see the member, by name up to three ("Declan signs it off,
on their coach page."). Where no one can (no coach signs off, or the
member's own coach doesn't), it says why, and that it can still be sent;
the member is told to ask the comp sec, the comp sec gets a link to
Coaches. On the comp sec's Entries, a club with no coach who signs off gets
one notice above the entries (`NoSigner`) rather than a line on every row,
and rows say only when that member's coach doesn't sign off.

Each form returns to the section it's on, with its notice. The exceptions are
replacing the admin link, which shows the new link on Competitions (where it's
saved in the browser), and the new link made for a member or coach, which is
shown on that response only. Every page of the club's saves its admin link in
the browser when it's opened (`data-club-page`), as the organiser's dashboard
does (`data-competition-page`) and members', coaches' and gymnasts' pages do;
never on a page opened through someone's own link or a helper's link (a "~" in
the path). The new or replaced link is shown and saved too (`data-club-admin`).

# Coaches

Where a competition requires it, each entry needs a coach's **sign-off**
(ADR 0004 Decision 11).[^adr-0004]

- The comp sec adds the club's coaches on the club's Coaches section; each gets a coach
  link (shown once; **New link** replaces it). Each coach **signs off
  routines** or not (ADR 0007 Decision 3; new coaches do): one who doesn't
  sees their members' entries, checked, but has no sign-off buttons, and a
  sign-off from them is refused.
- Once a member's change can't be sent (see "When entries, changes and
  sign-offs close"), the coach's page for the entry shows and signs off what
  the competition holds (`heldAs`). Under it, apart, are the line saying the
  change wasn't sent, a collapsed "What Gus changed it to, not sent" with its
  card, and, where late changes are allowed, a note that the member can ask
  for one. The form posts the held copy it showed (`held`: its id and when it
  was sent); the sign-off then goes onto the competition's copy only
  (`Store.SignOffHeld`), never the member's unsent version. A form without it,
  or from before the copy changed, is refused ("This entry changed since you
  opened this page; nothing was changed."). Before the close, or with nothing
  unsent, the page is as it was.
- **Qualifications** (ADR 0007 Decision 4): the comp sec gives a coach up to
  four, each from the built-in list (British Gymnastics levels 1–4 and
  Gymnastics Ireland levels 1–3, in trampoline, tumbling and DMT) with a
  certificate: a JPEG, PNG, WebP or PDF up to 3 MB, its type checked from
  its bytes. A club's certificates take 60 MB at most together, and so do
  those of the coaches a competition's individuals name; none is taken
  while the server's disk has less than 1 GB free. Each refusal is a plain
  notice. It's stored in the database with the coach, opened by the comp
  sec (served as its own type, `nosniff`, not cached), and deleted with the
  qualification, the coach or the club.
- **Approval** (ADR 0007 Decisions 2, 5–7): where entries need sign-off, the
  organiser can tick **Coaches must be approved** and set the lowest level
  accepted per discipline (default Level 2; synchro goes by trampoline's).
  Each competition that does lists, on the club page, the club's coaches who
  sign off, to tick and **Send** (members' coaches ticked at first), with
  the organiser's decision and note; changing a coach's qualifications
  shows "send again", and sending them again makes them wait again. The
  organiser's **Coaches** page lists them by club, with their certificates
  (opened only for coaches sent there), whether they meet each level, and
  **Approve**, **Not approved** or **Withdraw approval**, with a note;
  approving a withdrawn coach again asks whether their earlier sign-offs
  count, or only those from then (`counts_from`). Deciding comes back to
  the coach (`#coach-<id>`, `#named-<entry>`), the notice staying in sight;
  **Approve** for a coach sent with no qualifications asks first, in a box
  at the top of Coaches (the note typed kept), and the notice says so.
  **Withdraw approval** isn't asked about: its notice has **Undo**, which
  approves them again with their sign-offs before (`undo=coach-<id>`). Turning approval on where entries are signed off by
  coaches not approved asks first, saying how many entries that leaves
  waiting for a coach's sign-off (`waitingOnApproval`,
  `Store.UnapprovedSignoffs`). A sign-off records which
  coach gave it (`signed_coach`); it counts only while that coach is
  approved, worked out as entries are read, so nothing is erased. An
  unapproved coach sees why on their page and can't sign off; the
  organiser's entry shows "Signed off by Ann, who isn't an approved coach".
  The gymnast's, the comp sec's and the coaches' pages say the same, at once
  (2026-12-23, `memberSignoffCounts`, `MemberEntry.Unapproved`): **Waiting for
  sign-off** by Ann, with an asterisk explained under the table, and the entry
  waits for the club's other approved coaches again. Withdrawing an approval
  once sign-offs have closed, the notice says another coach can sign only the
  entries accepted late, unless sign-offs are let in later.
  Sign-offs from before this kept only a name: where it's exactly one of
  the club's coaches, it's theirs (migration 18) and counts once they're
  approved; otherwise it doesn't count at a competition that approves
  coaches.
- A member chooses their coach under Your details, or the comp sec does on
  the club's Members section. A coach sees their own members and every member without a
  coach; the club can let **every coach see every member**.
- **Going through those waiting** (2026-12-22): where a coach may sign off
  entries of a competition, its facts are followed by **Sign off the 6
  waiting →**, and the list starts with them under "6 waiting for you", the
  rest under "The rest" (the two headings go while the list is searched or
  filtered). The button opens the first with `walk=1`: after **Sign off** or
  **Not yet** the next opens, saying how many are left; **Skip this one** goes
  on without answering; after the last it's back to the list, saying that all
  are signed off, or how many skipped are still waiting. Without the button
  (sign-offs closed, a coach who doesn't sign off or isn't approved) the count
  is a chip as before. An entry opened from the list behaves as it did.
- The coach's page lists each competition's entries they see, with problems
  and sign-off, and how many are waiting. The coach and the comp sec count
  an entry's problems as the organiser does (`competitions.EntryProblems`):
  a synchro pair's levels and the card, not a missing sign-off, from the
  competition's copy while it's what the member has, else from the member's
  own. Opening one shows it checked, with
  **Sign off** and **Not yet**, and a note the member and comp sec see.
- A changed entry needs signing off again: the change clears the sign-off and
  a coach's **Not yet** (who said it and their note), so it shows waiting for
  sign-off, not "Needs changes". The sign-off goes to the
  competition with the entry when the club sends it.
- Unsigned entries can still be sent: the organiser's dashboard has a Coach
  column (**Waiting**, with a filter and a tile for those) and the CSV says
  who signed off.
- An individual's entry page gives a **sign-off link** to send their coach,
  who signs off under their name, without a coach page. Where the
  competition approves coaches (ADR 0007 Decision 8), the entry page first
  asks for **Your coach**: a name, a qualification from the list and a
  certificate, stored with the entry (deleted with it, or the competition).
  The organiser's Coaches page lists them under **Gymnasts on their own**, to approve
  as clubs' coaches are. Until approved, the sign-off link says why and
  can't be used; once approved, the coach signs off as the named coach,
  and the sign-off counts while they stay approved. Naming another coach
  waits for approval again.
- Printed cards fill in the **Coach** field: the coach who signed the entry
  off, or else the member's chosen or assigned coach.
- The coach's own page has one search and filters (`id="coach-entries"`, noun
  "entries") over the entries of every competition: by member's name, and by
  competition (only when there is more than one), level, problems, and
  sign-off (signed off, not yet, waiting). Each competition is a group that
  hides when none of its entries match. The page isn't a section, as each
  competition has its own heading
  ([lists of people](../../architecture/rendering.md#lists-of-people-search-and-filters)).
- The organiser's Coaches page (coaches sent for approval) has the same
  search and filters (`id="coaches"`): by coach's name, club (or
  "Gymnasts on their own") and status (approved, waiting, not approved, approval
  withdrawn). Each club's box is a group that hides when none of its coaches
  match.

# Club skills

Built 2026-10-15 ([ADR 0011](../../../docs/adr/0011-club-routines-and-skill-tracking.md)
Decision 4; `store/clubskills.go`, migration 39). A coach's page has a third
section, **Club skills** (`/clubs/coach/{token}/club-skills`), where any of
the club's coaches keeps the club's own skills, up to 200
(`store.MaxClubSkills`):

- **A name for a skill.** Search the catalog (`catalog.Search`) and give a
  skill the club's name ("Swivel Hips" for Seat Half Twist To Seat). It's
  kept as the skill with the name as its `custom_name`, the routine builder's
  own label for a skill, so it's still that skill: its marks are the skill's
  (found with `TrampolineSkill.Equal`), and naming it again renames it. On
  the club's pages the name shows in place of the skill's own: on Skills
  (with the skill's own name and notation beside it), in the notice after
  marking it, and on kept routines' cards (`displayName` shows a
  `custom_name`), unless the routine gave the skill a name of its own.
- **Something else to track** (a drill, a conditioning test): a name and an
  optional note, not for routines. Its marks are kept under its own item
  (`c:<id>`); marking one posts `club` (its id) instead of `skill`.
- Names are unique in the club, ignoring case. Each shows who added it
  (`WhoChip(RoleCoach, name)`). **Remove** takes something to track with its
  marks; a name only stops showing, as the marks are the skill's.
- On every Skills page, **Mark a skill** starts with **Your club's skills**,
  and a search finds them by their club name as well as the catalog.

# Club levels

Built 2026-10-15 ([ADR 0011](../../../docs/adr/0011-club-routines-and-skill-tracking.md)
Decision 5; `web/levelpages.go`, `store/levels.go`, migration 42). A club's
levels to track gymnasts against ("Club Grade 1"), in order, up to 50.

- **Written on the club's page** (2026-10-15, step 3 of the [requirements
  workflow](../../roadmap.md)). The Levels section has **New level**, and
  **Start from a set routine** (2026-10-16), each competition's set routines
  by organisation, opening the editor with that set routine as the level's
  first item (`?set=<reference>`); and each
  level **Change** and **Copy as a new level**, opening the requirements
  editor on a page of its own (`web/leveleditor.go`): the kinds of rule a
  level tracks (a skill or kind of skill, several of a kind, a link: this,
  then this, each by a different skill), the club's own named skills first
  in every pick list ("Your club's skills", read back by the club's name for
  them), and **Save level**, which saves it straight to the club (a new one
  last; a change in place, `Store.UpdateClubLevel`). One copy, on any phone;
  the ways in from the Requirements page below stay.
- **Written on the Requirements page.** A level is requirements in the usual
  format, written in the Requirements page's editor, unchanged. **Save** there
  closes the editor (`saveLevel`, `saveEditing` in `static/js/requirements.js`),
  scrolls to the saved row in its list and picks it out for a moment
  (`showSaved`, `comp-picked`); with problems found, or no name, or Save
  anyway declined, it stays open. Writing requirements for a level's
  exercise (**Use in this level**) keeps the level editor open. Each saved set
  of requirements there has **Save to club levels** for each coach's page
  saved in the browser (`RoutineStore.coachLinks`: `trampolineCoachLinks`,
  and the member links in `trampolineMemberLinks` saved with `coach: true`,
  from a member page whose link opens a coach's role too, ADR 0010), which
  posts it with the link to `POST /clubs/levels/save` (`saveToClub` in
  `requirements.js`) and opens the coach's **Levels** section. The server
  finds the coach's role from the link (`coachFromLink` in
  `web/levelpages.go`): a coach's own link, or a member's or individual's
  personal link with a coach's role, asking which club where there are
  several. Saving the same
  requirements again (the same browser id) changes the level. Rules that can
  be tracked from skills are kept: `count`, `separate` and `includes` (a
  skill, a kind of skill, a link), and `sequence` (a set routine); the rest
  (the number of elements, difficulty and others about a single routine) are
  left out, and the notice says how many.
- **The coach's Levels section** (`/clubs/coach/{token}/levels`): each level
  with its requirements in words (`requirements.Describe`), who saved it
  (`WhoChip`), **Open in the Requirements page** (a share link,
  `/requirements#share=j…`, to change it and save again), **Earlier**,
  **Later** and **Remove** (marks stay). The club's own skills to track
  (a drill, a handstand) are rules of the level like any other
  (`requirements.Track`, 2026-10-16), each where the coach put it, chosen in
  the editor as **One of your club's own skills**; the Levels page, the
  Skills pages and a shared level's link all keep that order (a shared
  level's rule points at its link's list of club skills, `store.SharedItem`,
  and at the other club's own once added). A level saved before keeps its
  list of club skills (`club_items`) after its rules, until it's changed in
  the editor, when they become rules at the end, to move. A level needn't be
  a set routine or any one kind of rule: a new one starts empty, and **Add a
  skill** (searchable) adds each skill picked, a trampoline skill, a kind of
  skill or one of the club's own, as a line of its own, so ten independent
  skills are ten picks; **Or add another kind of rule** adds the rest (several
  of a kind, a link, each by a different skill). On a club's level each line
  is folded to its name (a single skill reads as just its name, "Tuck Jump",
  there and on the Skills pages), with **Change** to open it; lines left open
  stay open as the editor redraws.
- **Progress, on every Skills page** (the member's, a coach's for a gymnast,
  the comp sec's and other members'): under **Levels**, each level with how
  many items each side has done (a gymnast chip, "2 of 5"; a coach chip) and
  its items, each worked out on each side apart:
  - a skill, kind of skill or number of them is worked out from that side's
    marks with the requirements engine (`requirements.Evaluate`, against the
    skills marked Can do as a list with no order): **Can do** when they meet
    it, **Learning** when they would with the skills being learnt too
    ("From the skills marked", no buttons);
  - a link or a set routine is marked as a whole, like a skill, under its
    own item (`r:` and a hash of the rule without its wording, so the same
    link in two levels is one item); a kept routine that already does it is
    named beside it ("Done in Drops"), for the coach to mark;
  - the club's own skills to track are their marks.
- **Filtering lists by level** (built 2026-10-15). The comp sec's Members
  and a coach's Gymnasts have a **Level** filter where the club has levels
  (`levelFilter`): for each level, **completed** (every item Can do on a
  coach's side) and **working on** (something marked on either side, not
  completed), grouped by level. Each member's standing is worked out as
  their Skills page does it (`levelStandings`: `store.ClubMarks`,
  `trackingOf` and `levelsProgress`), only for members with marks.

# Sharing club levels

Built 2026-10-15 ([ADR 0011](../../../docs/adr/0011-club-routines-and-skill-tracking.md)
Decision 6; `web/levelshare.go`). Each level on a coach's Levels section has
**Share with another club**: a link (`/clubs/levels/shared#share=j` and the
level as base64url JSON: `{v: 1, level: {name, set, track: [{name, note}]}}`)
carrying its requirements and the club skills it tracks. No marks or
people's names go with it, and the fragment reaches the server only when
someone opens it.

- **Opening it.** The page (`GET /clubs/levels/shared`) has a script
  (`sharedLevel` in `competitions.js`) that reads the fragment and posts it
  (`POST /clubs/levels/shared`), which shows the level: its requirements in
  words, how many about a single routine aren't tracked, and the club skills
  it brings.
- **Adding it.** The coach chooses one of the coach pages saved in the
  browser (members' who coach too included), or pastes their link, and
  taps **Add to my club's levels** (`POST /clubs/levels/import`). The coach
  is found from the link by `coachFromLink`, as for Save to club levels: a
  coach's own link, or a member's whose person coaches too (ADR 0010),
  asking which club where there are several. The club
  gets its own copy, last, with no tie to the original
  (`store.ImportClubLevel`). Each club skill it tracks is the club's own of
  that name where it has one, a new one otherwise; a name the club gives a
  catalog skill isn't taken. It opens their Levels section, saying how many
  club skills it added.
