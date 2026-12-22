* **Update**: when the database can't be written, the background sender now waits before trying again, longer each time, instead of looping without end and filling the log ([sending](operations/deploy.md))
* **Update**: a database error while someone asks again to enter late is reported as one, not as "That can't be asked for now" ([late requests](features/competition-entries.md))
