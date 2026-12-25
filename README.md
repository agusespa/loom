<p align="center"> <img src="web/static/icons/icon-192-e2911af0c5e4.png" alt="Loom icon: five coloured threads coming down and merging into one white thread" width="128"> </p>

# Loom

A self-hosted life dashboard for your phone: this week's habits, your goals, and how each part of your life is going.

- **Habits**: a weekly target for each, with adherence, streaks and usual days planned for you. Automations mark days done; you correct them with a tap.
- **Goals**: short-term or ongoing, with progress over time and a review at the end of the year.
- **Spheres**: a monthly check-in on eight parts of life, each with its own visions.
- **History**: habits and goals, a year at a time.
- **Integrations**: an HTTP API for automations, and MCP for AI assistants.

## Hosting

You need a server with Docker Compose and a domain on Cloudflare. The image is `ghcr.io/agusespa/loom` (amd64 and arm64).

1. In Cloudflare Zero Trust, create a tunnel and copy its token. Add a public hostname to it, e.g. `loom.example.com`, pointing to `http://loom:8080`.
2. Protect that hostname with Access, as described in [Authentication](#authentication).
3. On the server, create a `docker-compose.yml`:

   ```yaml
   services:
     loom:
       image: ghcr.io/agusespa/loom:latest
       restart: unless-stopped
       environment:
         TIMEZONE: Europe/Stockholm
       volumes:
         - ./data:/app/data

     cloudflared:
       image: cloudflare/cloudflared:latest
       restart: unless-stopped
       command: tunnel run
       environment:
         TUNNEL_TOKEN: ${TUNNEL_TOKEN}
   ```

4. Next to it, create a `.env` with `TUNNEL_TOKEN=<your tunnel token>`, and the data folder, which the container's user (UID 65532) must own:

   ```bash
   mkdir -p data && sudo chown 65532:65532 data
   ```

5. Run `docker compose up -d`, open `https://loom.example.com` on your phone and add it to your home screen.

To update, run `docker compose pull && docker compose up -d`.

## Authentication

Loom has no login of its own, and that includes its API and MCP. Cloudflare Access is what protects it:

> [!IMPORTANT]
> Never publish the container's port. Anything that can reach it directly can read and change your data, including other containers on the same Docker network, so only run services you trust there.

- **You, in the browser**: create a self-hosted Access application covering the whole hostname, with an Allow policy for your own email address.
- **Automations on the same Docker network** (e.g. n8n): call `http://loom:8080` directly. No credentials are needed.
- **Scripts and MCP clients elsewhere**: create an Access service token, allow it with a **Service Auth** policy, and send its `CF-Access-Client-Id` and `CF-Access-Client-Secret` headers with every request.
- **AI assistants that log in with OAuth** (e.g. Claude on the web or phone): turn on **Managed OAuth** in the Access application's advanced settings and add the assistant's callback URL to the allowed redirect URIs. For Claude, these are `https://claude.ai/api/mcp/auth_callback` and `https://claude.com/api/mcp/auth_callback`. Then add `https://loom.example.com/mcp` as a custom connector, leaving the OAuth client fields empty.

## Configuration

| Variable | Default | Purpose |
| --- | --- | --- |
| `TIMEZONE` | `Europe/Stockholm` | Decides which day is today. |
| `DAY_START_HOUR` | `5` | Hour the day rolls over, so things done after midnight count for the day before. |
| `DB_PATH` | `/app/data/loom.db` | Database file. |
| `PORT` | `8080` | Listen port. |

## Tracking habits

Automations set a habit's status for a day, `done` or `planned`, with the habit's key from `GET /api/habits`:

```bash
curl -X PUT http://loom:8080/api/days/2026-01-31/<habit key> \
  -H 'Content-Type: application/json' -d '{"status": "done"}'
```

## Backups

Everything is in `./data/loom.db` (SQLite). Back it up with `sqlite3` rather than by copying the file, which can miss recent changes:

```bash
sqlite3 ./data/loom.db ".backup '/path/to/backup.db'"
```

To restore, stop the app, delete `loom.db-wal` and `loom.db-shm`, copy the backup over `loom.db`, make sure UID 65532 owns it, and start the app again.
