# Competitions and clubs

Running a competition from entries to the day itself, at
[tariff.pardy.ie/competitions](https://tariff.pardy.ie/competitions) since
2026-10-06. How each part works and why; for how to use it, read the
[competitions guide](../../guide/competition-guide.md).

There are no accounts: each person has a secret link to their own page
([ADR 0004](../../../docs/adr/0004-server-storage-secret-links.md)). An
organiser makes a competition and sends clubs its link; a club's comp sec sends
their members' entries; each entry is checked against its level; then the
organiser plans the timetable and officials, and runs the day.

* [Entries](entries.md) - The organiser's menu, Settings and dashboard; one entry and its problems; removing, holding and what a club removed; video proof, printing, events and synchro, everyone on one page, and searching lists.
* [Opening, closing, limits and fees](opening-and-closing.md) - Levels, going live, when entries, changes and sign-offs close, late requests, limits and waiting lists, and entry fees.
* [Links and what each can do](links.md) - Helpers' links, club roles, one link for several roles, a replaced admin link, and taking a saved link off a device.
* [Clubs and coaches](clubs.md) - The comp sec's pages, coaches and signing off, and the skills and levels a club keeps.
* [Members and gymnasts on their own](members.md) - A member's page and entry, entering without a club, My competition and its times, and the routines, requirements and skills on a page.
* [Officials and the rota](officials.md) - Offers to judge or help, qualifications and levels, the rota, and what to do when an official has to leave.
* [The timetable](timetable.md) - Making and publishing it, flight times, the organiser's own rules, what a delay does, and the simulation.
* [The day itself](the-day.md) - Flights started and finished, check-in and scratches, who's up, taps without signal, the venue screen, and pages that open offline.
* [Messages and notifications](messages.md) - Messages to the organiser and from their desk, phone notifications and emails.
* [Copying, deleting and what's kept](copying-and-deleting.md) - A set-up copied for another competition, a rehearsal copy, putting back what was deleted, and how long everything is kept.
* [Feedback about the app](site-feedback.md) - The Feedback button, what goes with it, and the maintainer's page.

# In the code

| Where | What |
|---|---|
| `competitions/` | A competition, its levels, entries and their problems; the timetable, rota, delays and simulation. Nothing here reads the database or draws a page. |
| `store/` | Everything kept, in SQLite: one file a subject, its migrations in `store.go`. |
| `web/` | The pages' handlers, one file a part: `comppages.go` (routes and shared parts), `compsettings.go`, `dashboardpages.go`, `clubpages.go`, `coachpages.go`, `individualpages.go`, and one for each later part ([routes](../../architecture/http-routes.md#competition-pages)). |
| `views/` | Their pages: `competitions.templ` (the layout and shared parts), `dashboard.templ`, `entry.templ`, `clubs.templ` and the rest ([rendering](../../architecture/rendering.md)). |
| `static/js/competitions.js` | What a page does in the browser: saved links, lists' filters, drafts. |

An entry's card, its checks and its view are the routine tools' own: the
[tariff sheet](../tariff-sheet.md), the [view screen](../view.md) and
`requirements.Evaluate`. The pages are on only where `DATA_DIR` is set
([competition storage](../../operations/deploy.md#competition-storage)).
