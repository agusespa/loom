-- SQLite application ID for Loom (ASCII LOOM).
PRAGMA application_id = 0x4c4f4f4d;

CREATE TABLE habits (
	key       TEXT PRIMARY KEY
	          CHECK (length(key) BETWEEN 1 AND 32 AND key GLOB '[a-z]*' AND key NOT GLOB '*[^a-z0-9_]*'),
	name      TEXT NOT NULL CHECK (length(trim(name)) BETWEEN 1 AND 40),
	position  INTEGER NOT NULL,
	usual_days INTEGER NOT NULL DEFAULT 0 CHECK (usual_days BETWEEN 0 AND 127), -- Monday is bit 0
	-- Archived habits leave the screen but keep their history.
	archived  INTEGER NOT NULL DEFAULT 0 CHECK (archived IN (0, 1))
) STRICT;

CREATE TABLE habit_targets (
	habit  TEXT NOT NULL REFERENCES habits(key) ON DELETE CASCADE,
	since  TEXT NOT NULL CHECK (date(since) IS since),
	target INTEGER NOT NULL CHECK (target BETWEEN 1 AND 7),
	PRIMARY KEY (habit, since)
) STRICT;

CREATE TABLE habit_days (
	date       TEXT NOT NULL CHECK (date(date) IS date),
	habit      TEXT NOT NULL REFERENCES habits(key) ON DELETE CASCADE,
	status     TEXT NOT NULL CHECK (status IN ('planned', 'done')),
	source     TEXT NOT NULL CHECK (source IN ('app', 'n8n', 'loom')),
	updated_at INTEGER NOT NULL CHECK (updated_at > 0), -- Unix ms
	PRIMARY KEY (date, habit)
) STRICT;

-- The weeks each habit's usual days were already planned, so a plan
-- cleared by hand isn't made again.
CREATE TABLE planned_weeks (
	habit TEXT NOT NULL REFERENCES habits(key) ON DELETE CASCADE,
	week  TEXT NOT NULL CHECK (date(week) IS week), -- its Monday
	PRIMARY KEY (habit, week)
) STRICT;

-- A copy of the Notion goal databases, replaced on every sync.
CREATE TABLE goals (
	id        TEXT PRIMARY KEY CHECK (length(id) BETWEEN 1 AND 64), -- Notion page ID
	list      TEXT NOT NULL CHECK (list IN ('short_term', 'perennial')),
	name      TEXT NOT NULL CHECK (length(trim(name)) BETWEEN 1 AND 500),
	type      TEXT CHECK (length(type) <= 40),
	priority  INTEGER CHECK (priority IN (1, 2, 3)), -- 1 high, 2 mid, 3 low
	progress  REAL CHECK (progress BETWEEN 0 AND 1),
	due       TEXT CHECK (date(due) IS due),
	url       TEXT NOT NULL CHECK (url LIKE 'https://%' AND length(url) <= 1000),
	synced_at INTEGER NOT NULL CHECK (synced_at > 0) -- Unix ms
) STRICT;
