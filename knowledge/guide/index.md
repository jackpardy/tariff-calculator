# Guide

For anyone using the site. Start with **[How it works](how-it-works.md)**: a few steps for each role, with pictures. Then there's a guide for each:

* [How it works](how-it-works.md) - A short start for anyone who has never used the site. [PDF](how-it-works.pdf).
* [Routine builder guide](routine-guide.md) - Add skills, build and check a routine, work on a competition level, write your own requirements, and view, print and share. [PDF](routine-guide.pdf).
* [Gymnast's guide](gymnast-guide.md) - Enter through a club or on your own, synchro, the day itself, and what you can keep on your page. [PDF](gymnast-guide.pdf).
* [Coach's guide](coach-guide.md) - Sign off routines, and your gymnasts' and club's skills and levels. [PDF](coach-guide.pdf).
* [Club guide](club-guide.md) - Set a club up, send its entries, and give people links with a role. [PDF](club-guide.pdf).
* [Organiser's guide](organiser-guide.md) - Create a competition, check entries, late requests, limits, fees and coaches' approval. [PDF](organiser-guide.pdf).
* [Timetable guide](timetable-guide.md) - Find officials, plan flights and panels, publish, print, and "what if". [PDF](timetable-guide.pdf).
* [On the day](day-guide.md) - For marshals, chairs and organisers: running a panel, the venue screen, messages from the desk. [PDF](day-guide.pdf).
* [Your links, and what's kept](links-guide.md) - Looking after private links, one link for all your roles, and what's deleted when. [PDF](links-guide.pdf).
* [Features](features.md) - Everything the site can do, as a list. [PDF](features.pdf).

The guides say how to do things. How each part behaves in full, down to its limits and edge cases, is in [features](../features/index.md).

The PDFs are built by `scripts/guide-pdfs.py`; run it again whenever one of these pages changes. In a PDF, a link to another of them goes to its PDF, and a page with no PDF isn't linked. The pictures are taken by `GUIDE_PICTURES=1 go test ./web -run TestGuidePictures`, from the sandbox's made-up people; take them again when a page in one changes.
