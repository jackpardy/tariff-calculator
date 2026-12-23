---
type: Glossary
title: Glossary
description: Trampolining and app terms as this project uses them, including the rule that requirement lists are called "requirements", never "sets".
tags: [glossary, wording]
generated: { by: claude-code/cli, at: 2026-10-04T17:45:00Z }
---

# Wording rule

In trampolining, a **set** is a set (compulsory) routine. So in the app a list
of competition rules is always called **requirements**, never a "set" or
"requirement set". The code still uses `requirements.Set` and "set" in
identifiers. That's fine internally, but it should not leak into text users
see. See [requirements framework](requirements/framework.md).

# Skills and routines

| Term | Meaning |
|---|---|
| **Skill** / **element** | One move between two contacts with the bed. The app says "skill"; rule books say "element". |
| **Routine** / **exercise** | Ten elements performed one after another (CoP §4.1). See [routine validation](domain/routine-validation.md). |
| **Tariff** / **difficulty** | The difficulty value of a skill or routine under the Code of Points §17. See [tariff](domain/tariff.md). |
| **Rotation** | Somersault rotation, in quarter somersaults (90°). 4 is a single somersault, 8 a double, 16 a quadruple. |
| **Twist** | Twisting, in half twists (180°). 2 is a full twist. |
| **Twist phase** | One somersault of a multiple somersault, which has its own twist count, e.g. a Full Full is twists `2 2`. See [skill model](domain/skill-model.md). |
| **Shape** | Body shape: tuck, pike, straight, or straddle (jumps only). Only part of a skill's identity where the Code of Points says so. |
| **Take-off / landing position** | Feet, seat, front or back. |
| **FIG notation** | The Code of Points shorthand, e.g. `(8 2 3 /)`: rotation, twist per phase, shape. |
| **Repeat** / **duplicate** | The same element performed again; its difficulty counts once (CoP §14). |
| **Interruption** | A straight jump or impossible landing mid-routine; the routine stops counting there (CoP §15). |
| **Set routine** | A compulsory routine: a fixed sequence of elements. See [set routines](requirements/set-routines.md). |
| **Requirements** | A competition level's rules for a routine (required elements, limits, difficulty bounds), or a set routine. See [requirements framework](requirements/framework.md). |
| **Level** | A competition level's two exercises, paired: what each is checked against (e.g. set routine option 1 or 2, then a voluntary). See [levels](requirements/levels.md). |
| **Special requirements** | Elements a first exercise must include, each met by a different element and starred (*) on the competition card. |
| **Checks** | The routine's own choice of what is scored: difficulty on or off, repeats flagged or not, how many elements score. |
| **Tariff sheet** / **competition card** | The printed card handed to judges. See [tariff sheet](features/tariff-sheet.md). |
| **CoP** | The FIG Trampoline Code of Points 2025–2028. |
| **FIG** | Fédération Internationale de Gymnastique. |
| **BG** | British Gymnastics. |
| **GI** | Gymnastics Ireland. |
| **BUCS** | British Universities & Colleges Sport (student championships). |
| **ISTO** | Irish Student Trampoline Open, the app's main audience. |
| **AG1/AG2/AG3** | FIG age groups 11–12, 13–14 and 17–21; Junior is 15–16. |

# Competitions and clubs

| Term | Meaning |
|---|---|
| **Organiser** | Whoever runs a competition, with its **admin link**. A **co-organiser** has a helper's link that does everything but links and deleting. See [links](features/competitions/links.md). |
| **Secret link** | The address that opens one person's page: there are no accounts, so whoever has the link has the page ([ADR 0004](../docs/adr/0004-server-storage-secret-links.md)). |
| **Helper's link** | A link the organiser makes that does less: checking cards, marshals, chairs of judges, timetable and officials, or the venue screen. |
| **Comp sec** | A club's competition secretary, who sends the members' entries. |
| **Club admin** | Whoever has the **club admin link**, which does everything for a club and makes its roles and links. |
| **Member** / **gymnast on their own** | Someone entering through their club / without one, each with a personal link. |
| **Entry** | One gymnast (or synchro pair) in one event, with the routine and its **card**. |
| **Discipline** / **event** | Trampoline, synchro, tumbling or DMT (double mini trampoline) / a discipline at one level, such as "Synchro BUCS L3". |
| **Sign-off** | A coach saying a routine is safe and ready. Where coaches must be **approved**, only an approved coach's counts. |
| **Held** / **removed** / **withdrawn** | Taken out by the organiser until it's changed / taken out by the organiser / taken out by the gymnast or their club. |
| **Late request** | Asking, once entries have closed, to enter late or change the level or routine. |
| **Flight** | A group of an event's gymnasts who warm up together, then compete in **running order**. |
| **Area** | A trampoline panel, tumbling track or DMT bed at the venue. |
| **Panel** | The officials judging together: a **chair**, **execution** (E), **difficulty** (D), **HD** (horizontal displacement) and **synchronisation** judges, with a **recorder** and a **marshal**. A trampoline area is called a panel too ("Panel 1"). |
| **Rota** | Who sits in each seat of each panel ([officials](features/competitions/officials.md#officials-rota)). |
| **Changeover** | Clearing the area between flights, before the next warm-up. |
| **Draft** / **published** | The timetable the organiser is working on / the one everyone sees. |
| **Scratched** | Didn't turn up, or dropped out on the day. |
| **Desk** | The organisers' desk at the venue, and the messages sent from it. |
| **Maintainer** | Whoever runs the app, with a page of their own for feedback and links to put right. |
| **Rehearsal copy** | A private copy of a competition with its entries, to practise the day. |
| **Sandbox** | A second copy of the app full of made-up people ([sandbox](features/sandbox.md)). |
