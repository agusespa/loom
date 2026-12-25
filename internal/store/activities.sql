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
