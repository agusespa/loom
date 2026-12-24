#!/usr/bin/env python3
"""One-time rebuild from a stopped Loom database or a SQLite backup.

Run python3 scripts/import_loom.py BACKUP.db NEW.db with Python 3.9+ and
SQLite 3.37+. Keep the original until the new database has been verified.
Point DB_PATH at NEW.db and add your goals in the app: they aren't copied. The
output is private to the invoking user, so check ownership before running Loom
in Docker.
"""

import argparse
import os
import sqlite3
import tempfile
from contextlib import closing
from datetime import datetime, timedelta
from pathlib import Path
from zoneinfo import ZoneInfo

SCHEMA = Path(__file__).resolve().parents[1] / "internal/store/schema.sql"


def tracker_day():
    now = datetime.now(ZoneInfo(os.getenv("TIMEZONE", "Europe/Stockholm")))
    hour = int(os.getenv("DAY_START_HOUR", "5"))
    if not 0 <= hour <= 23:
        raise ValueError("DAY_START_HOUR must be 0-23")
    return (now.date() - timedelta(days=int(now.hour < hour))).isoformat()


def convert(db, source):
    db.execute("PRAGMA foreign_keys = ON")
    db.executescript(SCHEMA.read_text())
    db.execute("ATTACH DATABASE ? AS src", (source.as_uri() + "?mode=ro",))
    db.execute("BEGIN")
    cols = {row[1] for row in db.execute("PRAGMA src.table_info(habits)")}
    counts = dict(db.execute("SELECT status, count(*) FROM src.habit_days GROUP BY status"))
    if set(counts) - {"done", "planned", "missed"}:
        raise ValueError("unexpected habit day status")
    if "usual_days" in cols:
        # A development database with weekly targets already has target history.
        db.execute("""INSERT INTO habits (key, name, position, archived, usual_days)
                      SELECT key, name, position, archived, usual_days FROM src.habits""")
        db.execute("INSERT INTO habit_targets SELECT habit, since, target FROM src.habit_targets")
        db.execute("INSERT INTO planned_weeks SELECT habit, week FROM src.planned_weeks")
    elif "plannable" in cols:
        db.execute("""INSERT INTO habits (key, name, position, archived)
                      SELECT key, name, position, archived FROM src.habits""")
        fallback = "coalesce(h.target, 7)" if "target" in cols else "7"
        db.execute(f"""
            INSERT INTO habit_targets (habit, since, target)
            SELECT h.key, coalesce(min(d.date), ?),
                   CASE h.key WHEN 'workout' THEN 3 WHEN 'dance' THEN 4
                              WHEN 'writing' THEN 4 ELSE {fallback} END
            FROM src.habits h LEFT JOIN src.habit_days d ON d.habit = h.key
            GROUP BY h.key
        """, (tracker_day(),))
    else:
        raise ValueError("unrecognized habit schema")
    db.execute("""INSERT INTO habit_days (date, habit, status, source, updated_at)
                  SELECT date, habit, status, source, updated_at FROM src.habit_days
                  WHERE status IN ('planned', 'done')""")
    if db.execute("""SELECT 1 FROM habits h WHERE NOT EXISTS
                     (SELECT 1 FROM habit_targets t WHERE t.habit = h.key)""").fetchone():
        raise ValueError("habit missing a target")
    kept = dict(db.execute("SELECT status, count(*) FROM habit_days GROUP BY status"))
    dropped = counts.pop("missed", 0)
    if kept != counts or db.execute("PRAGMA main.integrity_check").fetchall() != [("ok",)]:
        raise ValueError("database verification failed")
    db.execute("PRAGMA main.user_version = 1")
    db.commit()
    return db.execute("SELECT count(*) FROM habits").fetchone()[0], kept, dropped


def rebuild(source, output):
    if any(Path(str(output) + ext).exists() for ext in ("", "-wal", "-shm", "-journal")):
        raise FileExistsError(f"destination or SQLite sidecar already exists: {output}")
    with tempfile.TemporaryDirectory(dir=output.parent) as tmp:
        staged = Path(tmp) / "loom.db"
        staged.touch(mode=0o600)
        with closing(sqlite3.connect(staged.as_uri(), uri=True)) as db:
            result = convert(db, source)
        # Publish only a fully closed, verified database. Never replace a file.
        os.link(staged, output)
        return result


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("source", type=Path)
    parser.add_argument("output", type=Path)
    args = parser.parse_args()
    try:
        habits, days, missed = rebuild(args.source.resolve(strict=True), args.output.absolute())
    except (OSError, sqlite3.Error, ValueError, KeyError) as error:
        parser.exit(1, f"Import failed: {error}\n")
    print(f"Imported {habits} habits, {days.get('done', 0)} done, "
          f"{days.get('planned', 0)} planned. Skipped {missed} misses. Goals aren't copied: add them in the app.")
