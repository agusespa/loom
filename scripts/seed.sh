#!/usr/bin/env bash
# Fill a local loom with sample data for the current week: ./scripts/seed.sh [base-url]
# Pretends to be n8n. Never point it at the real instance.
set -euo pipefail

BASE="${1:-http://localhost:8080}"
case "$BASE" in
  http://localhost:*|http://127.0.0.1:*) ;;
  *) echo "refusing to seed $BASE: local URLs only" >&2; exit 1 ;;
esac

put() { curl -fsS -X PUT -H 'Content-Type: application/json' --data "$2" "$BASE$1" >/dev/null; }

# offset N: the date N days after this week's Monday (BSD or GNU date).
mon=$(( 1 - $(date +%u) ))
offset() {
  local n=$(( mon + $1 )) sign=""
  (( n >= 0 )) && sign="+"
  date -v"${sign}${n}d" +%F 2>/dev/null || date -d "$n days" +%F
}

# The habits, unless they exist. Done days logged below move their start back.
have=$(curl -fsS "$BASE/api/habits")
for h in 'workout Workout 3' 'dance Dance 4' 'writing Writing 4'; do
  read -r key name target <<<"$h"
  if ! grep -q "\"key\":\"$key\"" <<<"$have"; then
    curl -fsS -X POST -H 'Content-Type: application/json' \
      --data "{\"name\":\"$name\",\"target\":$target}" "$BASE/api/habits" >/dev/null
  fi
done

put "/api/days/$(offset 0)/workout" '{"status":"done"}'
put "/api/days/$(offset 4)/workout" '{"status":"done"}'
put "/api/days/$(offset 6)/workout" '{"status":"planned"}'
put "/api/days/$(offset 1)/dance" '{"status":"done"}'
put "/api/days/$(offset 5)/dance" '{"status":"planned"}'
for i in 0 2 3; do put "/api/days/$(offset $i)/writing" '{"status":"done"}'; done
put "/api/days/$(offset 4)/writing" '{"status":"done"}'
# Earlier weeks, for the trend.
for w in 2 3 4 5 6 7; do
  b=$(( -7 * w ))
  put "/api/days/$(offset $b)/workout" '{"status":"done"}'
  if (( w % 3 != 0 )); then put "/api/days/$(offset $(( b + 2 )))/workout" '{"status":"done"}'; fi
  if (( w % 2 == 0 )); then put "/api/days/$(offset $(( b + 3 )))/dance" '{"status":"done"}'; fi
  put "/api/days/$(offset $(( b + 1 )))/writing" '{"status":"done"}'
done
# Last week, for the comparison.
put "/api/days/$(offset -7)/workout" '{"status":"done"}'
put "/api/days/$(offset -3)/dance" '{"status":"done"}'

# Goals, unless there are some.
if curl -fsS "$BASE/api/goals" | grep -q '"goals":\[\]'; then
  y=$(date +%Y)
  goal() { curl -fsS -X POST -H 'Content-Type: application/json' --data "$1" "$BASE/api/goals" >/dev/null; }
  past() { printf '{"year":%d,"outcome":"%s"}' "$((y - $1))" "$2"; }
  goal '{"horizon":"short_term","name":"Build a robot","closed":true,"results":['"$(past 1 achieved)"']}'
  goal '{"horizon":"short_term","name":"Learn to juggle","closed":true,"results":['"$(past 2 missed),$(past 1 missed)"']}'
  goal '{"horizon":"short_term","name":"Play a song on the piano","progress":0.4,"results":['"$(past 1 partly)"']}'
  goal '{"horizon":"short_term","name":"Bench 100 kg","priority":"high","progress":0.9,"due":"'"$((y + 1))"'-03-31"}'
  goal '{"horizon":"short_term","name":"Read 24 books","priority":"mid","progress":0.8,"due":"'"$y"'-01-31"}'
  goal '{"horizon":"short_term","name":"Learn a new dance routine","priority":"low","progress":0.3}'
  goal '{"horizon":"perennial","name":"Train four times a week","priority":"high","progress":0.75}'
  goal '{"horizon":"perennial","name":"Write every day","priority":"mid","progress":0.5}'
fi

# What is done for the spheres, unless something is listed.
if ! curl -fsS "$BASE/api/spheres" | grep -q '"habit"'; then
  does() {
    curl -fsS -X POST -H 'Content-Type: application/json' \
      --data "{\"name\":\"$2\",\"habit\":${3:-null}}" "$BASE/api/spheres/$1/activities" >/dev/null
  }
  does health 'Work out' '"workout"'
  does health 'Cook at home'
  does mind 'Meditate'
  does career 'Take a course'
  does finances 'Review the budget'
  does creativity 'Write' '"writing"'
  does creativity 'Play the piano'
  does love 'Plan a date'
  does family 'Call home'
  does friends 'Dance' '"dance"'
  does friends 'See friends'
fi

# This month's check-in, unless there is one.
if ! curl -fsS "$BASE/api/spheres" | grep -q '"score"'; then
  sphere() { put "/api/spheres/$1" "{\"score\":$2,\"focus\":\"$3\",\"improve\":\"${4:-}\"}"; }
  sphere health 7 right 'Stretch after training'
  sphere mind 5 right
  sphere career 8 too_much 'Stop working at six'
  sphere finances 6 right
  sphere creativity 5 right 'Practice the piano before dinner'
  sphere love 6 right
  sphere family 4 too_little 'Call every Sunday'
  sphere friends 5 too_little
fi
echo "seeded $BASE"
