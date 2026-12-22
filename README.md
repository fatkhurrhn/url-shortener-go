# URL Shortener

Simple URL shortener built with Go, SQLite, and vanilla JS.

## Features
- Shorten URL with random or custom code
- Redirect via `/r/{code}`
- List, edit (URL + code), delete links
- Simple frontend (Tailwind CDN)

## Tech
- Go (net/http)
- SQLite (modernc.org/sqlite)
- HTML + Tailwind + Remixicon

## Run locally
```bash
go mod download
go run main.go
```
Open http://localhost:8080

## API
- `POST /shorten` — body: `{"url": "...", "code": "optional"}`
- `GET /r/{code}` — redirect
- `GET /api/links` — list all
- `PUT /api/links/{code}` — body: `{"url": "...", "code": "new"}`
- `DELETE /api/links/{code}` — delete