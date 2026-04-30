# Camble URL Shortener — Design Spec

## Overview

Internal URL shortener for the Camble team. Hides long URLs (especially those with UTM parameters) behind short `camble.io/xxxx` links. Provides basic click analytics via a dashboard at `camble.online`.

## Domains

- **camble.io** — short link redirects only (`camble.io/abc123` → destination)
- **camble.online** — dashboard UI and API

Both domains point to the same server process. The Go server differentiates behavior based on the `Host` header.

## Architecture

Single Go binary monolith:
- Serves redirect logic for `camble.io` requests
- Serves the React SPA and JSON API for `camble.online` requests
- Uses SQLite for storage (file-based, zero external dependencies)
- React frontend is compiled to static files and embedded into the Go binary via `go:embed`

## Data Model

### links

| Column     | Type      | Notes                              |
|------------|-----------|------------------------------------|
| id         | INTEGER   | auto-increment PK                  |
| code       | TEXT      | unique short code (e.g. `abc123`)  |
| url        | TEXT      | full destination URL               |
| created_at | TIMESTAMP | when the link was created          |

### clicks

| Column     | Type      | Notes                              |
|------------|-----------|------------------------------------|
| id         | INTEGER   | auto-increment PK                  |
| link_id    | INTEGER   | FK to links.id                     |
| referrer   | TEXT      | HTTP Referer header (nullable)     |
| clicked_at | TIMESTAMP | when the click happened            |

### Short code generation

6 random alphanumeric characters (a-z, A-Z, 0-9). ~56 billion possible codes. On insert, check for collision and regenerate if needed.

## API Routes

### Redirect (Host: camble.io)

- `GET /:code` — look up code, log click (link_id, referrer, timestamp), 302 redirect to destination URL. Return 404 if code not found.

### API (Host: camble.online)

- `POST /api/links` — create a short link. Body: `{ "url": "https://..." }`. Returns the created link object with short code.
- `GET /api/links` — list all links with click counts, sorted newest first. Paginated via `?page=1&per_page=20`.
- `GET /api/links/:id` — single link with click history (timestamp, referrer per click).
- `DELETE /api/links/:id` — delete a link and all its click data.

### Static (Host: camble.online)

- `/*` — serves the embedded React SPA. Catch-all so client-side routing works.

## Frontend

React SPA built with Vite. Two views:

### Links list (home page)

- "Create link" form at top: paste a URL, submit, get back the `camble.io/xxxx` short link with a copy-to-clipboard button.
- Table of all links: short URL, destination (truncated), click count, created date.
- Click a row to navigate to link detail.

### Link detail

- Full destination URL.
- Total click count.
- Table of recent clicks: timestamp, referrer.
- Delete button with confirmation.

### Styling

Clean, minimal design. Good typography. No component library — just well-written CSS. Light theme.

## Build & Deploy

### Build steps

1. `cd frontend && npm run build` — produces static files in `frontend/dist/`
2. `go build -o camble-shortener` — embeds `frontend/dist/` via `//go:embed`, produces single binary

### Runtime config (environment variables)

| Variable | Default       | Description            |
|----------|---------------|------------------------|
| PORT     | 8080          | Server listen port     |
| DB_PATH  | ./camble.db   | Path to SQLite file    |

SQLite database is auto-created on first run. Migrations run on startup.

## Project Structure

```
CambleShortener/
├── main.go              # entry point, server setup, host-based routing
├── handler_redirect.go  # redirect + click logging
├── handler_api.go       # CRUD API for links
├── db.go                # SQLite setup, migrations, queries
├── model.go             # Link/Click structs
├── go.mod
├── frontend/
│   ├── index.html
│   ├── src/
│   │   ├── main.jsx
│   │   ├── App.jsx
│   │   ├── pages/
│   │   │   ├── LinksList.jsx
│   │   │   └── LinkDetail.jsx
│   │   └── style.css
│   ├── package.json
│   └── vite.config.js
```

## Scope

This is an internal tool — no authentication, no rate limiting, no public sign-up. The server should only be accessible to team members via network-level controls (VPN, firewall, etc.).

## Out of scope

- User accounts / authentication
- Custom short codes (could add later)
- QR code generation
- Link expiration
- Advanced analytics (geo, device, UTM breakdown)
