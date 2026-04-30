# Camble Shortener

Internal URL shortener. Hides long URLs (with UTM params, etc.) behind short `camble.io/xxxx` links. Dashboard with click analytics at `camble.online`.

## Quick Start

```bash
# Build frontend
cd frontend && npm install && npm run build && cd ..

# Build Go binary
go build -o camble-shortener .

# Run
./camble-shortener
```

Server starts on `http://localhost:8080`. SQLite database is auto-created on first run.

## Configuration

| Env Variable | Default | Description |
|---|---|---|
| `PORT` | `8080` | Server listen port |
| `DB_PATH` | `./camble.db` | Path to SQLite database file |
| `SHORT_HOST` | `camble.io` | Hostname that triggers short link redirects |

## Deployment

### 1. Build the binary

```bash
cd frontend && npm install && npm run build && cd ..
go build -o camble-shortener .
```

This produces a single `camble-shortener` binary with the React frontend embedded. No external files needed.

### 2. Copy to your server

```bash
scp camble-shortener user@yourserver:/opt/camble/camble-shortener
```

### 3. Create a systemd service

```ini
# /etc/systemd/system/camble-shortener.service
[Unit]
Description=Camble URL Shortener
After=network.target

[Service]
Type=simple
User=camble
WorkingDirectory=/opt/camble
ExecStart=/opt/camble/camble-shortener
Environment=PORT=8080
Environment=DB_PATH=/opt/camble/data/camble.db
Environment=SHORT_HOST=camble.io
Restart=always
RestartSec=5

[Install]
WantedBy=multi-user.target
```

```bash
sudo systemctl daemon-reload
sudo systemctl enable --now camble-shortener
```

### 4. Configure your reverse proxy

Both `camble.io` and `camble.online` must point to the same server. The app uses the `Host` header to decide behavior.

#### Nginx

```nginx
server {
    listen 443 ssl;
    server_name camble.io camble.online;

    ssl_certificate     /etc/letsencrypt/live/camble.io/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/camble.io/privkey.pem;

    location / {
        proxy_pass http://127.0.0.1:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
    }
}
```

#### Caddy

```
camble.io, camble.online {
    reverse_proxy localhost:8080
}
```

### 5. DNS

Point both domains to your server's IP:

```
camble.io      A  → <server-ip>
camble.online  A  → <server-ip>
```

## How It Works

- Requests to `camble.io/<code>` → look up code, log click, 302 redirect to destination
- Requests to `camble.online` → serve the dashboard (create links, view analytics)
- Everything runs from a single process with an embedded SQLite database

## Development

```bash
# Terminal 1: Go server
go run .

# Terminal 2: Frontend dev server (hot reload, proxies /api to :8080)
cd frontend && npm run dev
```

### Tests

```bash
go test -v ./...
```
