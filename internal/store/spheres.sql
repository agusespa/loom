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
