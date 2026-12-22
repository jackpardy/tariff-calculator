* **Update**: when the database can't be written, the background sender now waits before trying again, longer each time, instead of looping without end and filling the log ([sending](operations/deploy.md))
* **Update**: a database error while someone asks again to enter late is reported as one, not as "That can't be asked for now" ([late requests](features/competition-entries.md))
* **Update**: two phones marking the same gymnast, official or flight at the same moment can no longer leave the wrong tap standing; the store checks as it writes ([taps on the day](features/competition-entries.md))
* **Update**: the Late requests page says when the requests' messages can't be read, instead of showing the requests with none ([late requests](features/competition-entries.md))
