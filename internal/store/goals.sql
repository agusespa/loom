-- Goals are kept here now instead of being copied from Notion.
ALTER TABLE goals RENAME TO notion_goals;

CREATE TABLE goals (
	id         INTEGER PRIMARY KEY,
	horizon    TEXT NOT NULL CHECK (horizon IN ('short_term', 'perennial')),
	name       TEXT NOT NULL CHECK (length(trim(name)) BETWEEN 1 AND 500),
	priority   INTEGER CHECK (priority IN (1, 2, 3)), -- 1 high, 2 mid, 3 low
	due        TEXT CHECK (date(due) IS due),
	-- The first year it's reviewed for. Once it has results, that's the year
	-- after the last one instead.
	from_year  INTEGER NOT NULL CHECK (from_year BETWEEN 2000 AND 2100),
	closed_on  TEXT CHECK (date(closed_on) IS closed_on), -- NULL while it's open
	created_at INTEGER NOT NULL CHECK (created_at > 0), -- Unix ms
	updated_at INTEGER NOT NULL CHECK (updated_at > 0), -- Unix ms
	CHECK (due IS NULL OR horizon = 'short_term')
) STRICT;

-- How a goal went, a year at a time. A goal that carries on has one for each
-- year behind it; a closed goal has at least one.
CREATE TABLE goal_results (
	goal    INTEGER NOT NULL REFERENCES goals(id) ON DELETE CASCADE,
	year    INTEGER NOT NULL CHECK (year BETWEEN 2000 AND 2100),
	outcome TEXT NOT NULL CHECK (outcome IN ('achieved', 'partly', 'missed')),
	PRIMARY KEY (goal, year)
) STRICT;

-- Every value a goal's progress has had, one a day at most. The latest is
-- the current one; a goal without any doesn't track progress.
CREATE TABLE goal_progress (
	goal     INTEGER NOT NULL REFERENCES goals(id) ON DELETE CASCADE,
	date     TEXT NOT NULL CHECK (date(date) IS date),
	progress REAL NOT NULL CHECK (progress BETWEEN 0 AND 1),
	PRIMARY KEY (goal, date)
) STRICT;

-- From 15 December on, goals are for the next year (see PlanningYear).
INSERT INTO goals (id, horizon, name, priority, due, from_year, created_at, updated_at)
SELECT rowid, list, name, priority, CASE list WHEN 'short_term' THEN due END,
       CAST(strftime('%Y', synced_at / 1000, 'unixepoch', '+17 days') AS INTEGER), synced_at, synced_at
FROM notion_goals;

INSERT INTO goal_progress (goal, date, progress)
SELECT rowid, date(synced_at / 1000, 'unixepoch'), progress
FROM notion_goals WHERE progress IS NOT NULL;

DROP TABLE notion_goals;
