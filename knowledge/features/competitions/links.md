---
type: Feature
title: Links and what each can do
description: "Every secret link: helpers' links with less than the organiser's, club roles, one link opening a person's several roles, a replaced admin link, and taking a saved link off a device."
tags: [feature, competitions]
generated: { by: claude-code/cli, at: 2026-12-23T12:00:00Z }
---

**On this page**

- [Helpers' links, history and concerns](#helpers-links-history-and-concerns)
- [Club roles and links](#club-roles-and-links)
- [One link, several roles](#one-link-several-roles)
- [A replaced admin link](#a-replaced-admin-link)
- [Removing a saved link from a device](#removing-a-saved-link-from-a-device)

# Helpers' links, history and concerns

On the Settings page the organiser makes **links for helpers**, each
named (who it's for) and of a kind: **checking cards** (see the entries,
mark cards checked with notes, review videos), **marshals** (see
[below](#the-marshals-link); named **Marshals** unless given another name),
**chairs of judges** (run On the day, see the entries, print the chair of
judges, score and marshal sheets and the panel timeline, and send desk
messages), **timetable and officials** (plan, change and publish
them, Notify now, see the entries), **venue screen** (see
[the venue screen](the-day.md#the-venue-screen); it can open that page and nothing
else, not even the dashboard or flagging a concern) and **everything but
links and deleting** (a co-organiser). Each is a secret link, kept as a hash and
shown once; **Remove** stops it. Up to 20. Every admin route goes through
one gate (`allowed` in `access.go`); pages show only what the link can do,
and say whose link it is.

**History** (`/history`) lists every change made through any admin link,
for the organiser and "everything" links only (it says what was paid and
what feedback was sent, which the narrower links can't see), latest first: when, which link (its name, "Organiser" for the admin link)
and what ("Marked a card checked: Ann Ryan · BUCS L3"); the latest 2,000
are kept. A change that was turned down isn't in it, however the notice
words it (a link with no name, a late change someone else decided first,
something already removed): a handler that refuses says so with
`noteRefused` (or `refuse`, which also redirects with the notice), and any
answer of 400 or more, or a page that only asks first, is left out too. The
club's history, under club links, is kept the same way.

<a id="the-marshals-link"></a>**The marshals' link** (`store.LinkMarshal`)
runs On the day and nothing else: the page and each area's, gymnasts' and
officials' check-in, Started, Warm-up over, Finished and Undo, who's up,
"still officiating" and "still competing", and correcting a flight's times
(and Feedback about the app, which every page has). No entries, people,
sheets, cards, concerns, desk messages (Notify on a row included), telling
everyone, or settings. It has no menu, names are plain text, and opening the
link, or any other page under it, goes to On the day; a change it may not
make is refused. Before the timetable is published it says so. On the day
links to no printed sheet, so the link prints none.

**Concerns:** anyone with an admin link that sees the entries can **flag a concern**, on an entry
or generally (**Flag a concern**, a button opening the form). They share a
list with [messages to the organiser](messages.md#messages-to-the-organiser): the
dashboard lists the open ones under a **Messages and concerns** heading with
a count chip (and a tile above the entries, linking down to them), with who
and when, and those resolved closed beneath
(with none open, one line opening to them); the organiser and co-organisers
mark each resolved, with a note of their own (messages also take replies,
below). Up to 2,000 a competition. The demo has helpers' links (printed by
`demo`), three cards checked, two concerns and a member's message, with the
organiser's reply and the member's answer.
The open ones naming an entry also show at the top of **that entry's page**,
under its sign-off, with who, when, the words and the replies, to every link
that sees them on the list, with **Reply** and **Resolve** for those that may,
coming back to the entry; its row on the list is tagged **Concern**. Resolved
ones are one line there.

# Club roles and links

Built 2026-10-21 (migration 50, `store/clubroles.go`, `web/clubaccess.go`,
`web/clubrolepages.go`, `views/clubroles.templ`). The club's link is the
**club admin**'s: it does everything, and only it makes, changes and
removes roles and links, sees every link, replaces the club admin link and
deletes the club. Its pages say, under the menu, that it's for setting the
club up, and point to **Settings → Roles** to make yourself a link with a
role (a club can call one "Comp sec") for every day. A link with a role
says whose it is ("You're using the link for Mary (Treasurer).").

**Roles** are the club's: the club admin names one and ticks what it can do
besides seeing the club. A club starts with none (Settings explains them,
with **Make a role** open); up to 10 (`store.MaxClubRoles`), one name each.
The permissions (`store.ClubPermissions`, `views.ClubPermissions`):

| Permission | Allows, besides seeing the club |
|---|---|
| *(every role)* See the club | Competitions and each one's entries, coaches sent and offers; Members and Coaches (looking); each member's routines and skills; timetables and calendars; the organisers' desk messages; Feedback |
| Enter and change entries | Enter a member, change or withdraw an entry, offers to help, late changes |
| Send entries | Send the entries, and the coaches to approve |
| Fees | Each competition's Fees tab and invoice |
| Manage members | The join link; a member's coach, New link, Remove; their judging qualifications |
| Manage coaches | Add a coach, make a member one, New link, Remove, Signs off, qualifications |
| Certificates | Open coaches' and judges' certificates (personal documents) |
| Talk to the organiser | Tell the organiser and answer the club's messages; hear about changes (Notify) |
| Club settings | The Settings tab: who coaches see, who sees members' skills, the History |

A role's **Change** renames it and sets its ticks, for every link with it at
once; **Remove the role** is offered only once it has no links (a role with
links is refused, saying how many). **Links** are for people: **Make a
link** takes a name (one link a name) and a role, and shows the link once
(kept as a hash, ADR 0004); each link listed is a setting row (its name,
role and when it was made) whose **Change** opens **Change role** (a
select) and **Remove**, which asks first and stops it at once. Up to 30
(`store.MaxClubLinks`). A link has the club admin's address shape
(`/clubs/admin/{token}`), so every page, bookmark and saved link works the
same; the store finds the club by either (`ClubByLink`, which says which
link; `ClubByAdmin` is the club alone). Entering the club in a competition
through its club link takes the club admin link or one whose role can enter
entries. The notice says what members can do then: add their entries, or from
when. Once entries have closed (2026-12-22) a club that's in already goes to
its page, and a new one is refused, unless the organiser takes late new
entries: it's then entered, and told members can only ask to enter late.

**Someone without a club** (2026-12-22) gets "New here?" first on the club
link, with **Create your club →** (`/competitions/club/{token}/new`), and
"Already have a club?" with the admin link box under it; with clubs saved in
the browser, those come first. The new club is entered at once and lands on
its page as any new club does: the notice to keep the admin link first, then
"*Club* is entered in *competition*" with a way to it. If entries have closed,
the competition has been paused since the form was shown, or its organiser has
deleted it, the club is still made and the page says it wasn't entered and
why. The same limit on making clubs applies.

**One gate.** Every route under `/clubs/admin/{token}`, those registered
under the shared roots too (late changes, timelines, calendars,
notifications, messages, feedback), is wrapped by `clubGate`, which looks
the link up once (handlers read it from the request, `clubAdmin`) and checks
`clubRoutes`: each route's permission, every role's (seeing the club) or the
club admin's alone. A route a role can't use is a 403 page: "This link
can't do that. Ask your club admin." A route left out of the table is the
club admin's alone, and `TestEveryClubRouteHasAPermission` fails; another
test tries every route with a role of each permission. Pages offer only what
the link can do (`views.ClubAccess`, kept in the request's context): no
Settings tab without Club settings, no Send without Send entries (where
sending stands, instead), no Fees tab without Fees, no Enter a member,
Change or late change without Enter and change entries, no join link,
coach select, New link or Remove on Members without Manage members, no Add
a coach, Signs off, New link, Remove or qualification forms on Coaches
without Manage coaches, no certificate links without Certificates, no Tell
the organiser or Notify without Talk to the organiser.

**Names go with what's done.** Feedback from a club link is saved as "Mary
(Treasurer), UCD" or "Club admin, UCD"; a message to the organiser and each
thing added to it as the same ([messages](messages.md#messages-to-the-organiser)).

**History** (`club_log`): each change made through any club link, when, who
("Club admin", or "Mary (Treasurer)") and what ("Withdrew Ann Ryan · BUCS
L3", "Sent the new and changed entries to Student Open", "Made a link for
Mary (Treasurer)"), worked out before the change (`describeClub`); asks,
refusals ("nothing was changed", "already") and deleting the club aren't
recorded, nor hearing about changes. The latest 1,000 a club are kept; Settings shows
the latest 50, with **See every change kept**.

**On a personal link** (ADR 0010): pasting a club role's link into one's own
page ties that role (tie kind `clublink`): their personal link then opens
the club as that role, with a tab named for it ("Treasurer"); the club
admin's link tied the same way opens the club admin's pages ("Club admin"
tab). Removing a link ends it on their page too.

# One link, several roles

Roadmap item 5, built 2026-10-14. A person's **records** are their club
memberships, their coaching for a club, and their entering on their own;
records with the same `person_id` are one person, and **whichever of their
personal links they open, tabs above the page** (Member, Coach, Club admin, a club role's name such as Treasurer ([ADR 0015](#club-roles-and-links)),
On your own, Organiser · competition, or a helper link's name · competition)
switch between their roles, each keeping its own menu. With one role there
are no tabs. The tabs are worked out for any page a personal link opens
(`withRoles` in `web/roles.go`, shown by the shared layout), so every page of
each role has them.

- **How the other roles open.** Links are kept only as hashes, so a page
  can't link to another of the person's links. Each role opens at its own
  paths with `{personal token}~{id}` in place of its token: the member, coach,
  individual or entry's id, the club's id for the comp sec's pages, the
  competition's or helper link's id for an admin link. Every lookup by token
  (`MemberByLink`, `CoachByLink`, `ClubByAdmin`, `AdminLink`,
  `IndividualEntry`, `IndividualByLink`) also accepts this, so all their
  pages and forms work unchanged. Such a page never shows itself as a link to
  keep or share; the personal link is the one to keep.
- **Adding a link.** On Your details (a member's, a coach's or an
  individual's), **Your other links** takes a pasted link: a member,
  coach or individual's page, an entry link, a club's admin link or a
  competition's admin or helper link. Pasting it proves they hold it, so
  there's nothing to approve. Their own link, one already there, a link that
  leads nowhere, and a join or entry link each get a plain notice. The box
  lists the other roles, each with **Undo**; it is only on the page of the
  link they hold, not one opened through it.
- **Personal links tie both ways; shared links one way.** Two personal links
  become one person, so each opens both. A club's admin link, or a
  competition's admin or helper link, may be held by several people: added to
  a personal page, it opens from there (with no more than it can do: a chair's
  link is still a chair's), but it never opens anyone's personal pages, and
  its pages have no tabs. It's kept against the record whose page it was added
  on, by the link's hash, so replacing or removing the link ends it; the comp
  sec (club Settings) and the organiser (Settings, under Links) see who has it
  and can **Remove** it.
- **Undo.** Undoing a personal role makes it a person of its own again; a
  shared link added on that record goes with it. Removing a member or coach
  ends what came through them. `shared_ties` has no foreign keys, so
  deleting a club or a competition, and the expiry of clubs, individuals and
  competitions, delete the ties to or from them (`dropTies`); deleting an
  entry deletes its check-in, late changes and concerns (`dropEntryRows`).
- **A new link from the comp sec opens only the club's records** (ADR 0010
  Decision 8, 2026-10-15). The comp sec sees the links it makes, so **New
  link** for a coach makes the coach a person of their own; for a member,
  the member and the club's coach who is the same person become a person of
  their own. The shared links added on those pages go. The person pastes
  their other links again to tie them.
- **The comp sec makes a member a coach too** (above): a coach record that is
  the same person, whose own link is never shown. Making that coach a link
  of their own (New link) takes them apart from the member first.

# A replaced admin link

Built 2026-12-23. Whoever has an admin link can replace it, which locks out
everyone else who has it, its owner too. So **a replaced admin link says so**,
a competition's or a club's, whatever address under it is asked for: what it
was for, when it was replaced and with which link, and to ask whoever replaced
it for the new one. It opens nothing else (410), and the browser keeps it,
with **Remove this link from this device**
([as on the list](#removing-a-saved-link-from-a-device)). Links added to someone's own page say
the same.

**Locked out?** on that page tells whoever runs the app: what happened, and a
name with an email or phone number, both needed. It's kept as
[feedback about the app](site-feedback.md#feedback-about-the-app) (its limits, its 90 days),
marked "Locked out". They check whose it really is and make a new link on the
server ([how](../../operations/deploy.md#a-lost-organiser-or-club-admin-link)):
nothing on a page can make one.

**The maintainer** is emailed each time an admin link is replaced (never a
rehearsal copy's), and each time someone says they're locked out, at most 6 of
each an hour for one competition or club; never a link, nor what was written.
Their page lists the **Admin links replaced** in the last 90 days, each with
the command that makes a new one.

In the code (`store/replacedlinks.go`, `web/replacedlinks.go`) `replaced_links`
keeps the old link's hash until its competition or club goes, and `gate` and
`clubGate` look there for a link they can't find.

# Removing a saved link from a device

**Competitions and clubs** (`/competitions`) lists the links the browser has
saved, each with **Remove this link from this device** (2026-12-22). It asks in place
("The link keeps working elsewhere. If it's saved nowhere else, copy it
first." **Copy the link**, **Remove**, **Keep it**). Removing takes that link
out of every list the browser keeps (`removeLink` in
`static/js/competitions.js`), with what was noted under its address and the
offline copies of its pages. Nothing changes on the server, and opening the
link again saves it again. Taps not yet sent from the On the day page are
left.
