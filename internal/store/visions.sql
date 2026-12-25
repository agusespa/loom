-- The life you want in each sphere, one statement a row, in your own words.
CREATE TABLE sphere_visions (
	id     INTEGER PRIMARY KEY,
	sphere TEXT NOT NULL
	       CHECK (length(sphere) BETWEEN 1 AND 32 AND sphere GLOB '[a-z]*' AND sphere NOT GLOB '*[^a-z0-9_]*'),
	text   TEXT NOT NULL CHECK (length(trim(text)) BETWEEN 1 AND 120)
) STRICT;
