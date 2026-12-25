-- SQLite application ID for Loom (ASCII LOOM).
PRAGMA application_id = 0x4c4f4f4d;
-- Same number as schemaVersion in store.go.
PRAGMA user_version = 1;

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

-- How each sphere of life is going, rated by hand once a month. The spheres
-- themselves are in spheres.go.
CREATE TABLE sphere_check_ins (
	sphere  TEXT NOT NULL
	        CHECK (length(sphere) BETWEEN 1 AND 32 AND sphere GLOB '[a-z]*' AND sphere NOT GLOB '*[^a-z0-9_]*'),
	date    TEXT NOT NULL CHECK (date(date) IS date), -- the day it was last set
	score   INTEGER NOT NULL CHECK (score BETWEEN 1 AND 10),
	focus   TEXT NOT NULL CHECK (focus IN ('too_little', 'right', 'too_much')),
	improve TEXT NOT NULL CHECK (length(improve) <= 200) -- what would improve it most
) STRICT;

-- One a month.
CREATE UNIQUE INDEX sphere_check_ins_month ON sphere_check_ins (sphere, substr(date, 1, 7));

-- What you do for a sphere, listed by hand. One can point to a habit, whose
-- days then show how much of it was done.
CREATE TABLE sphere_activities (
	id     INTEGER PRIMARY KEY,
	sphere TEXT NOT NULL
	       CHECK (length(sphere) BETWEEN 1 AND 32 AND sphere GLOB '[a-z]*' AND sphere NOT GLOB '*[^a-z0-9_]*'),
	name   TEXT NOT NULL CHECK (length(trim(name)) BETWEEN 1 AND 60),
	habit  TEXT REFERENCES habits(key) ON DELETE SET NULL
) STRICT;

-- How much of an activity was done, answered in the check-in.
CREATE TABLE activity_answers (
	activity INTEGER NOT NULL REFERENCES sphere_activities(id) ON DELETE CASCADE,
	date     TEXT NOT NULL CHECK (date(date) IS date), -- the day it was last set
	amount   TEXT NOT NULL CHECK (amount IN ('none', 'little', 'regular'))
) STRICT;

-- One a month, like the check-ins.
CREATE UNIQUE INDEX activity_answers_month ON activity_answers (activity, substr(date, 1, 7));

-- The life you want in each sphere, one statement a row, in your own words.
CREATE TABLE sphere_visions (
	id     INTEGER PRIMARY KEY,
	sphere TEXT NOT NULL
	       CHECK (length(sphere) BETWEEN 1 AND 32 AND sphere GLOB '[a-z]*' AND sphere NOT GLOB '*[^a-z0-9_]*'),
	text   TEXT NOT NULL CHECK (length(trim(text)) BETWEEN 1 AND 120)
) STRICT;
