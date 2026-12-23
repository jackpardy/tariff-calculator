---
type: Open Questions
title: Open questions
description: Rule documents, wording questions and device checks the project is waiting on, and who or what each one waits for.
tags: [todo, requirements, testing]
generated: { by: claude-code/cli, at: 2026-12-23T12:00:00Z }
---

# Waiting on documents

- **ISTO's score sheets.** Example paper score sheets for each event
  (trampoline, synchro, tumbling, DMT), to be got from ISTO (2026-10-08).
  The [recorders' score sheets](features/competitions/officials.md#officials-rota) are built
  to a general layout; their format may change to match ISTO's.
- **A past ISTO timetable**, with flight sizes and how long they really took.
- **TrampOnline's entry and bulk-upload formats**, for handing entries to
  scoring.
- **ISTO 2027's venue, fees and closing dates.**
- **Gymnastics Ireland levels.** Not published; the development plan goes to
  club secretaries on request.

# ISTO's 2027 levels

ISTO's 2027 routines arrived on 2026-12-23. Every set routine adds up to the
tariff printed with it. Before they're built in, the owner is checking how
they've been read, and three things the pages don't settle:

- Is there a most a somersault can turn in Level 6's voluntary? (720°, as in
  its set, unless told otherwise.)
- At Levels 5 to 7, can the two set skills that score be repeated in the
  voluntary? (No, unless told otherwise.)
- Do Disability routines need 10 skills, and can Levels 2 and 3 repeat any?
  (10, and a repeat doesn't count, unless told otherwise.)

# Rule wording to confirm

From the [British Gymnastics requirements](requirements/bg-national.md):

- Does "360° somersault" mean exactly 360°, or at least 360°?
- What counts as a "double" in each rule?
- Are the national qualifying scores (difficulty and total) in the set
  descriptions current?

# For ISTO's timetable

- Better default minutes per competitor for tumbling and DMT (2 is a guess),
  and the usual rest between a person's turns (20 minutes is a guess).

# Approved coaches

- **The list itself** ([ADR 0007](../docs/adr/0007-approved-coaches.md)): which
  British Gymnastics and Gymnastics Ireland coaching levels, by discipline, and
  their names. The same for [judges](../docs/adr/0014-judges-qualifications.md).

# Code to restructure

- **Finding a skill by its identity** (flagged 2026-10-15). The only rule for
  "the same skill" is `TrampolineSkill.Equal` (`skills/skills.go`), which
  compares two skills: repeats, carry-over, requirements and skill marks
  all use it pairwise. Skill marks find a skill's mark by comparing it with
  each of the member's (up to 500), which is fine at that size. Looking marks
  up directly, or indexing them in the database, would need a canonical form
  of a skill that `Equal` itself is built on, so the rule stays in one
  place; a second copy of the rule was written and taken out the same day.
  Worth doing if club levels make the comparisons many.

# Not yet tested on a real phone

- Push notifications, on Android and on an iPhone from the home screen.
- Pages working offline.
- Dragging to reorder, the keyboard with the skill card open, and Levels
  mode's tabs on a narrow screen.
- Printing the [tariff sheet](features/tariff-sheet.md).
- The share sheet and QR scanning ([sharing](features/sharing.md)).
- The [view screen](features/view.md) filling a phone or tablet held either way.
- The [venue screen](features/competitions/the-day.md#the-venue-screen) on a TV.

Tried in the iPhone simulator (2026-12-22, Safari on iOS 27.3), so not a real
phone either: every page, check-in and its taps without signal, entering, the
builder, the timetable's forms and a file chosen from the phone
([what Safari does differently](architecture/ui.md#fields-and-taps-on-an-iphone)).

Checked on an iPhone (2026-10-05): the tariff sheet scrolls to its toolbar, and
the pop-up menus (the builder's More, "Show on sheet") stay on screen.
