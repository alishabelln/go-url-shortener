# Go URL Shortener

## Overview

This is a small URL shortener service written in Go. It uses:
- `gin` for the HTTP API
- `go-redis/redis` as a Redis client to store short→long URL mappings

The service listens on port `9808` and uses Redis (default port `6379`) as the backing store.

## High-level flow / file map

- [main.go](main.go) — sets up the HTTP routes, initializes the store, and starts the server on port `:9808`.
- [handler/handlers.go](handler/handlers.go) — request handlers:
  - `CreateShortUrl` receives `POST /create-short-url`, validates JSON, calls the shortener and store.
  - `HandleShortUrlRedirect` handles `GET /:shortUrl` and issues the redirect to the original URL.
- [shortener/shorturl_generator.go](shortener/shorturl_generator.go) — generates a short token from the long URL + user ID.
- [store/store_service.go](store/store_service.go) — initializes a Redis client and exposes `InitializeStore()`, `SaveUrlMapping()` and `RetrieveInitialUrl()`.
- [web/](web/) — the browser frontend. [web/static/](web/static/) has `index.html`, `style.css`, `app.js` and `404.html`; [web/embed.go](web/embed.go) embeds them into the Go binary with `go:embed`.

## Routes

| Method | Path | What it does |
|---|---|---|
| GET | `/` | Web frontend (HTML page) |
| GET | `/static/*` | Frontend CSS/JS |
| GET | `/api` | JSON welcome message |
| POST | `/create-short-url` | Create a short link. Body: `{"long_url": "...", "user_id": "..."}`. `long_url` must be an `http://` or `https://` URL, otherwise `400` |
| GET | `/:shortUrl` | Redirect (`302`) to the original URL, or a `404` page if the link does not exist or has expired |

The frontend sends an anonymous random `user_id` that it generates once and keeps in the browser's localStorage.

## Tests

```bash
# Route and validation tests: no Redis needed
go test . ./shortener/...

# Store tests: need Redis running on localhost:6379
go test ./store/...

# Collision test: generates 1,000,000 short codes and checks none collide
go test ./shortener -run TestShortLinkCollisions -v

# Skip the slower collision test
go test -short ./...
```

## Prerequisites

- Go (1.20+ recommended)
- Docker (to run Redis quickly)
- Git (optional)

## Quick start (recommended)

1. Start Redis with Docker (map host 6379 to container 6379):

```bash
# pull and start Redis
docker run -d --name redis -p 6379:6379 redis
```

2. Connect to the running Redis container to verify or inspect keys (your requested step):

```bash
# open an interactive redis-cli shell inside the container
docker exec -it redis redis-cli

# inside redis-cli, you can run PING
> PING
PONG

# list keys (if any)
> KEYS *
```

Exit the `redis-cli` shell with `CTRL+C`.

3. Run the Go service (binds to localhost:9808):

```powershell
# from project root
go run main.go
```

You should see the server start and the `Redis started successfully` message.

4. Open the web frontend at <http://localhost:9808/>. Paste a long URL, click **Shorten**, and copy the short link.
   Your most recent links are listed below the form. They are stored only in your browser's localStorage.

5. Or create a short URL from the command line (PowerShell-safe example):

```powershell
# PowerShell (escape JSON) using curl.exe
curl.exe -X POST -H "Content-Type: application/json" -d "{\"long_url\":\"https://example.com/very/long/path\",\"user_id\":\"your-user-id\"}" http://localhost:9808/create-short-url

# Or use PowerShell native cmdlet
Invoke-RestMethod -Uri "http://localhost:9808/create-short-url" -Method Post -Body (@{ long_url="https://example.com/very/long/path"; user_id="your-user-id" } | ConvertTo-Json) -ContentType "application/json"
```

The API will return a JSON response containing the shortened URL, e.g. `http://localhost:9808/abcd1234`.

6. Open the short URL in a browser or request via curl to get redirected:

```bash
curl -v http://localhost:9808/abcd1234
```

## Redis and ports explained

- Redis runs (by default) on port `6379`. The app connects to `localhost:6379` inside the host environment.
- The Go server listens on `:9808` (HTTP). When you run `go run main.go` it exposes port `9808` on localhost.
- If you run the Go app inside a Docker container, be sure to map the container port `9808` to the host, e.g. `-p 9808:9808`, and ensure the container can reach the Redis container (bridge network or link them).

## Troubleshooting

- "invalid character" JSON errors when using `curl` from PowerShell: PowerShell interprets quotes and braces. Use the `curl.exe` binary, use `curl --%` (stop parsing) or use `Invoke-RestMethod` as shown above.
- Redis connection errors: ensure Redis container is running and reachable at `localhost:6379`. You can check with `docker ps` and `docker exec -it redis redis-cli PING`.

## Development notes (how code interacts)

- `main.go` registers two routes and calls `store.InitializeStore()` early on. The order matters: `InitializeStore()` creates and pings a Redis client that is used by the store functions.
- `CreateShortUrl` in [handler/handlers.go](handler/handlers.go) uses:
  - `shortener.GenerateShortLink(longUrl, userId)` to create a stable short token
  - `store.SaveUrlMapping(shortUrl, longUrl, userId)` to persist the mapping in Redis
- `HandleShortUrlRedirect` in [handler/handlers.go](handler/handlers.go) uses `store.RetrieveInitialUrl(shortUrl)` and performs an HTTP redirect to the original URL.

## Files to inspect

- [main.go](main.go)
- [handler/handlers.go](handler/handlers.go)
- [shortener/shorturl_generator.go](shortener/shorturl_generator.go)
- [store/store_service.go](store/store_service.go)

## Next steps / Optional

- Add a `.gitignore` to ignore build artifacts and editor settings.
- Add a `.gitattributes` to normalize line endings if collaborating across OSes.
- Consider adding Dockerfiles / docker-compose to containerize both the service and Redis for easier deployment.