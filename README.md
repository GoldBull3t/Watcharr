# Watcharr

[![Docker](https://img.shields.io/badge/docker-ghcr.io%2Fgoldbull3t%2Fwatcharr-2496ED?logo=docker&logoColor=white)](https://ghcr.io/goldbull3t/watcharr)
[![License: GPL v3](https://img.shields.io/badge/license-GPL--3.0-blue.svg)](LICENSE)

A personal fork of [Watcharr](https://github.com/sbondco/Watcharr) — a self-hosted tracker for movies, TV shows, and video games built with Go and SvelteKit.

This fork stays compatible with upstream Watcharr while adding a built-in **Stremio / NuvioTV addon**, an **Up Next** episode workflow, expanded gaming and discovery tools, and a streamlined UI.

---

## Screenshots

<img width="1913" height="913" alt="Watcharr Dashboard" src="https://github.com/user-attachments/assets/c7c07bae-be86-4054-a999-4968ea22a9cd" />
<img width="1906" height="914" alt="Watcharr Details & Sagas" src="https://github.com/user-attachments/assets/b1927bdc-5285-4e03-aa63-fd7930a2c9d7" />
<img width="1912" height="916" alt="Watcharr Media Table & Grid" src="https://github.com/user-attachments/assets/d43ad80e-6024-42cd-ad5b-9d87507bbe54" />

---

## What's Included

### Stremio / NuvioTV Addon (`v1.4.0`)
- **Catalogs:** *Up Next* (Series & Movies), *Watching*, *Planned*, *Finished*, *On Hold*, *Dropped*, and *My Top Rated (8+)*, with `skip`, `genre`, and `search` support.
- **Direct Next-Episode Playback:** Series in *Up Next*, *Watching*, and *On Hold* expose `behaviorHints.defaultVideoId` pointing to the next unwatched episode.
- **Watched Markers:** Finished episodes are prefixed with `✓` in metadata responses.
- **Parallel Cached Metadata:** TMDB season details are fetched concurrently and cached in memory; external `tt...` IMDb IDs are resolved via TMDB even if not yet in your library.
- **Configurable Catalogs:** Filter which catalogs appear directly from **Profile → Settings → Addon**, or via `/api/addon/<token>/c/<catalogs>/manifest.json`.
- **Scrobbling:** Native `/api/addon/<token>/scrobble` endpoint plus Simkl-compatible `/scrobble/start` and `/scrobble/stop`.

### Web UI & Tracking
- **Up Next Rail:** Shows the next unwatched episode for active series with one-click watched marking.
- **Unified Profile & Server Settings:** Admin server configuration (General & Access, Services & Integrations, System & Maintenance) integrated as a dedicated tab inside Profile & Settings.
- **Gaming Tracking:** Hours played, platform tags, completion states, and Steam sync support.
- **Discovery & Social:** Watchlist Roulette, Watch Together list comparison, franchise/saga tracking, release calendar, and quick trailer lightbox.
- **Localization:** English and Portuguese (PT) interface support.

### Integrations & Storage
- **Databases:** SQLite (default, stored in `/data`), PostgreSQL, or MySQL via `DB_TYPE` and `DATABASE_URL`.
- **Media & Metadata:** TMDB, TheTVDB, OMDb, MDBList, IGDB (Twitch), Jellyfin, Emby, Plex, Sonarr, Radarr, Overseerr/Jellyseerr.
- **Auth & Ops:** Local accounts, OIDC (OAuth2), Trusted Header SSO, scheduled gzip database backups, and outbound webhooks.

---

## Docker Quick Start

Pre-built multi-architecture images (`linux/amd64` and `linux/arm64`) are published to GitHub Container Registry.

### Docker Run

```bash
docker run -d \
  --name watcharr \
  -p 3080:3080 \
  -v ./data:/data \
  --restart unless-stopped \
  ghcr.io/goldbull3t/watcharr:latest
```

### Docker Compose

```yaml
services:
  watcharr:
    image: ghcr.io/goldbull3t/watcharr:latest
    container_name: watcharr
    restart: unless-stopped
    ports:
      - "3080:3080"
    volumes:
      - ./data:/data
    environment:
      - PORT=3080
      - TZ=UTC
      # Allow webhooks to private LAN IPs (e.g., Home Assistant):
      # - ALLOW_LOCAL_WEBHOOKS=true
      # Optional external database (defaults to SQLite in /data):
      # - DB_TYPE=postgres
      # - DATABASE_URL=postgres://user:password@localhost:5432/watcharr?sslmode=disable
```

Start the container:

```bash
docker compose up -d
```

Then open **`http://localhost:3080`**.

---

## Stremio / NuvioTV Setup

1. Open **Profile → Settings** and open the **NuvioTV / Stremio Addon** modal to get your personal API token.
2. Select which catalog groups you want enabled (optional).
3. Copy the generated manifest URL into Stremio or NuvioTV:
   - All catalogs: `https://<your-host>/api/addon/<token>/manifest.json`
   - Selected catalogs: `https://<your-host>/api/addon/<token>/c/up_next_series,watching_movies/manifest.json`

---

## Local Development

### Requirements
- [Go](https://go.dev/) (see `server/go.mod`)
- [Node.js 20+](https://nodejs.org/)

### Backend

```bash
cd server
go run .
```

Runs on `http://localhost:3080`.

### Frontend

```bash
npm install
npm run dev
```

Runs on `http://localhost:5173`.

### Tests

```bash
# Backend
cd server && go test ./...

# Frontend
npm test
```

---

## License

Licensed under the [GNU General Public License v3.0](LICENSE).  
Based on [Watcharr](https://github.com/sbondco/Watcharr) by Sam Bond and upstream contributors.
