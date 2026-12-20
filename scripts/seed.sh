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

put /api/goals/short_term '{"goals":[
  {"id":"s1","name":"Bench 100 kg","type":"Performance","priority":"high","progress":0.92,"due":"2027-03-31","url":"https://www.notion.so/s1"},
  {"id":"s2","name":"Read 24 books","type":"Outcome","priority":"mid","progress":0.79,"due":"2026-12-31","url":"https://www.notion.so/s2"},
  {"id":"s3","name":"Learn a new dance routine","priority":"low","progress":0.3,"url":"https://www.notion.so/s3"}
]}'
put /api/goals/perennial '{"goals":[
  {"id":"p1","name":"Train four times a week","type":"Performance","priority":"high","progress":0.75,"url":"https://www.notion.so/p1"},
  {"id":"p2","name":"Write every day","type":"Performance","priority":"mid","progress":0.5,"url":"https://www.notion.so/p2"}
]}'
echo "seeded $BASE"
