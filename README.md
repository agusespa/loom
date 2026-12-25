<p align="center"> <img src="web/static/icons/icon-192-e2911af0c5e4.png" alt="Loom icon: five coloured threads coming down and merging into one white thread" width="128"> </p>

# Loom

A life dashboard you install on your phone as a PWA: this week's habits, how they compare with last week, your goals, and how each part of your life is going.

Loom is where habit days and goals live. **Your automations do the tracking**: an n8n workflow (or anything else that can make HTTP requests) works out each habit's status from the sources you connect, such as a calendar, a fitness app or a phone shortcut. When an automation gets a day wrong, or something wasn't recorded, you fix it in the app: tap a day and pick a status.

```
Calendar, apps, shortcuts ─▶ automation ─▶ PUT /api/days/...   ─▶ SQLite ─▶ GET /api/week ─▶ PWA
Corrections in the app                  ─▶ PUT /api/days/...   ─┤
Goals in the app                        ─▶ /api/goals          ─┤
Monthly check-ins in the app            ─▶ /api/spheres        ─┘
```

Loom has no login of its own. Put it behind an access proxy such as Cloudflare Access, which is what protects edits made in the app, and let your automations call it over a private network.

## Install

Run `ghcr.io/agusespa/loom` (amd64 and arm64; tags `:X.Y.Z`, `:X.Y` and `:latest`). The version shows in Settings, behind the gear on the Profile tab. The image runs as distroless `nonroot` (uid 65532), so the data directory must be owned by that user.

## Data model

**Habits** are added, changed, reordered, archived and deleted in the app (or with `POST /api/habits`, `PUT /api/habits/{key}`, `DELETE /api/habits/{key}` and `PUT /api/habit-order`). Each has a weekly `target`: the days a week it should be done, 1 to 7 (7 is every day). It can have `usual_days`, which Loom plans for it each week. Its key is made from its name when it's created and never changes, so automations can rely on it. Changing a target applies from that week on: past weeks keep the target they had. An archived habit leaves the dashboard (grid, adherence, insights) but keeps its history; deleting one removes its days too.

**Habit days** hold a `status` per habit per tracker day, `done` or `planned`, and a `source` saying who set it: you in the app, an automation, or Loom planning a usual day. A plan is an intention: it counts neither way. One whose day passes without being done shows as not done. Loom plans each habit's usual days once its week starts; a plan you clear isn't made again that week, even when you change the usual days. Loom tells the app from automations itself (browsers send `Sec-Fetch-Site`, and the access proxy adds the signed-in user; automations carry neither), so clients can't claim a source. A blank day has no row. The tracker day runs from 05:00 to 05:00 (`DAY_START_HOUR`), so something done after midnight still counts for the day before. Your automations decide which date something belongs to. Loom uses the boundary only to know which day is "today".

The tables are `STRICT` and carry their own checks (key and date formats, ranges, allowed values), so a bad write is refused even if it gets past the Go validation.

**Goals** are kept in the Goals tab (or with `GET` and `POST /api/goals`, and `PUT` and `DELETE /api/goals/{id}`). Each has a `horizon`: `short_term`, which may have a `due` date, or `perennial` for ongoing ones. Every year a goal is worked on ends with a result: `achieved`, `partly` or `missed`. From 15 December the tab is about next year's goals and offers a review of the year that is ending: you give each open goal its result and say whether it carries on into the next year or is closed. Loom never decides that by itself, so the review stays there until every goal has a result. A goal can also be closed at any other time, with a result for that year. Results are kept per year under History, and a goal that carries on keeps its progress. Progress is a number from 0 to 1. Every change to it is kept, one value a day, so the list can show how far a goal has moved in the last 30 days.

**Spheres** are the parts of life you rate once a month in the Spheres tab: health, mind, career, finances, creativity, love, family, and friends and fun. The list is fixed, in `internal/store/spheres.go`, with colors and icons in `web/src/lib/spheres.ts`. A check-in (`PUT /api/spheres/{key}`; `GET /api/spheres` lists them all) gives a sphere a `score` from 1 to 10, says whether the `focus` it got was `too_little`, `right` or `too_much`, and can note what would `improve` it most. Above the score are a few statements of what good looks like for that sphere; they're only for reading and nothing is saved. Each sphere has one check-in a month: another in the same month replaces it, and earlier months are kept. The wheel shows the latest scores, and the line under it the sphere that most needs more focus and the one that could do with less. They're your own judgement: Loom never works them out. The tab asks for a check-in once a month, but not within two weeks of the last one.

Tap a sphere to see its last check-in, its visions and its activities, and to change them. A **vision** is a short statement of the life you want there, in your own words (`POST /api/spheres/{key}/visions`, and `PUT` and `DELETE /api/visions/{id}`). The check-in shows them as something to aim for, apart from the statements above the score, which are what to score against.

Each sphere can list the **activities** you do for it, so there's something to judge its focus by (`POST /api/spheres/{key}/activities`, and `PUT` and `DELETE /api/activities/{id}`). The check-in asks how much of each you did in the last 30 days: `none`, `little` or `regular`, one answer a month. An activity can point to a habit instead, and then shows how many of those 30 days the habit was done. The score and the focus stay your own call either way.

**Adherence** is done / (done + missed), week by week. Days done count up to the habit's target; the rest of the target is still open while the week has days enough left to do it (today among them until it's done), and missed once it hasn't. A habit counts from the day it was added (or an earlier day logged done, which moves its start back), and in that first week its target shrinks to the share of the week left, so starting midweek isn't a failure. The header shows the week's adherence; the insight cards under it the last 8 weeks. Tap them for each habit's streak: days in a row for daily habits, and weeks in a row that met the target for the rest.

**History**, in the Profile tab, is a year at a time: adherence week by week, and the days each habit was done (`GET /api/history?year=2026`; without `year`, the current one). Years are made of whole weeks, like week numbers: a week belongs to the year its Thursday is in. Archived habits show their days but don't count toward adherence. Settings, behind the gear on the Profile tab, sets the app to light, dark or the system's appearance, which is kept on each device.

## Configuration

| Env | Default | |
|---|---|---|
| `PORT` | `8080` | |
| `DB_PATH` | `data/loom.db` | `/app/data/loom.db` in the image |
| `TIMEZONE` | `Europe/Stockholm` | Decides which day is "today" |
| `DAY_START_HOUR` | `5` | When the tracker day rolls over |

## MCP

AI assistants can read and correct your habit days, and follow your goals, through the Model Context Protocol at `/mcp` (Streamable HTTP):

| Tool | Does |
| --- | --- |
| `get_week` | One week as the dashboard shows it, from any date in it (the current week by default), with today's tracker day. |
| `list_habits` | Every habit, archived ones included. |
| `list_days` | Days with a status, across habits, optionally before a date. |
| `set_day` | Sets a habit's status on a day, optionally only if its current status is one of those given. |
| `clear_day` | Leaves a habit's day blank. |
| `list_goals` | Every goal, closed ones included, with its yearly results and its progress over time. |
| `set_goal_progress` | Records a goal's progress as of today. |

What an assistant sets counts as your own correction (`source` `app`), as if you had tapped it in the app. Habits can't be changed through it, and goals only in their progress. Spheres aren't available to assistants.

Through the tunnel, Access stops requests before they reach the app. How a client gets through depends on where it runs.

**Clients that can send headers** (MCP clients on your own machine, scripts): create an Access **service token**, add a policy with the **Service Auth** action that allows it, and send its `CF-Access-Client-Id` and `CF-Access-Client-Secret` headers. For example, in Claude Code:

```bash
claude mcp add --transport http loom https://loom.example.com/mcp --header "CF-Access-Client-Id: <client id>" --header "CF-Access-Client-Secret: <client secret>"
```

**Assistants that connect from their own cloud** (web and phone apps) log in with OAuth and can't send a service token. Let Cloudflare Access be the OAuth server instead:

1. In Zero Trust, edit the Access application and, under **Advanced settings**, turn on **Managed OAuth**. Under **Allowed redirect URIs**, add your assistant's OAuth callback URL, or it can't register (`redirect_uri is not allowed`). For Claude, these are `https://claude.ai/api/mcp/auth_callback` and `https://claude.com/api/mcp/auth_callback`.
2. Add `https://loom.example.com/mcp` as a custom connector in your assistant, with any OAuth client fields left empty. You log in through your normal Access policy.
