# URL Shortener

A lightweight URL shortening service written in Go. Supports creating, resolving, and deleting short URL aliases backed by a SQLite database.

## Features

- Create short URL aliases (custom or auto-generated)
- Redirect to original URLs via alias
- Delete URL mappings
- Structured JSON logging with per-environment configuration

## Build

```bash
git clone https://github.com/eugene-pi/url-shortener
cd url-shortener
go build -o us.exe ./cmd/url-shortener
```

## Run

```bash
./us.exe --config config/local.yaml
```

The server starts at the address defined in the config file (default: `localhost:8082`). The SQLite database file and its parent directory are created automatically on first run.

## Configuration

Configuration is loaded from a YAML file passed via `--config`. Example (`config/local.yaml`):

```yaml
env: "local"                          # local | dev | prod
storage_path: "./storage/storage.db"  # path to SQLite database
http_server:
  address: "localhost:8082"
  timeout: 4s
  idle_timeout: 30s
```

| Key | Description |
|-----|-------------|
| `env` | Environment mode. `local`/`dev` → text logs at DEBUG level; `prod` → JSON logs at INFO level |
| `storage_path` | Path to the SQLite database file. Directory is created if it doesn't exist |
| `http_server.address` | Host and port the server listens on |
| `http_server.timeout` | Request processing timeout |
| `http_server.idle_timeout` | Idle connection timeout |

## API

### Create a short URL

```
POST /save
Content-Type: application/json
```

```json
{
  "url": "https://example.com/very/long/url",
  "alias": "myalias"
}
```

`alias` is optional — one is generated automatically if omitted.

**Response:**
```json
{ "status": "OK", "alias": "myalias" }
```

---

### Redirect to original URL

```
GET /{alias}
```

Returns HTTP 302 and redirects to the stored URL.

---

### Delete a URL mapping

```
DELETE /{alias}
```

**Response:**
```json
{ "status": "OK" }
```

## Project Structure

```
url-shortener/
├── cmd/url-shortener/     # Application entry point
├── internal/
│   ├── config.go          # Configuration struct
│   ├── httpsrv/handlers/  # HTTP handlers (save, redirect, remove)
│   └── storage/
│       ├── storage.go     # Storage interface and error types
│       └── sqlite/        # SQLite implementation
└── config/
    └── local.yaml         # Default configuration
```
