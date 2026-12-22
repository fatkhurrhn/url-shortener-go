<div align="center">

# URL Shortener

A simple, self-hosted URL shortener written in Go.

[![Go](https://img.shields.io/badge/Go-1.27+-00ADD8?style=flat&logo=go&logoColor=white)](https://go.dev)
[![SQLite](https://img.shields.io/badge/SQLite-003B57?style=flat&logo=sqlite&logoColor=white)](https://sqlite.org)
[![License](https://img.shields.io/badge/License-MIT-green?style=flat)](LICENSE)

</div>

---

## Overview

A lightweight URL shortener with a small web interface. Built with Go's standard `net/http`, SQLite for persistence, and a minimal frontend using Tailwind CDN. No external framework, no CGO — just the standard library and one SQLite driver.

## Features

- Shorten URLs with a random 5-character code or a custom code
- Redirect via `/r/{code}`
- View, edit (URL and code), and delete existing links
- Persistent storage with SQLite
- Clean single-page UI

## Tech Stack

| Layer    | Tech                          |
|----------|-------------------------------|
| Backend  | Go (`net/http`)               |
| Database | SQLite (`modernc.org/sqlite`) |
| Frontend | HTML, Tailwind CDN, Remixicon |

## Getting Started

```bash
git clone https://github.com/MastayY/url-shortener.git
cd url-shortener
go mod download
go run main.go
```

Then open [http://localhost:8080](http://localhost:8080).

## API Reference

### `POST /shorten`

Create a short link.

```json
{
  "url": "https://example.com",
  "code": "optional-custom-code"
}
```

### `GET /r/{code}`

Redirect to the original URL.

### `GET /api/links`

Return all links as a JSON array.

### `PUT /api/links/{code}`

Update the URL and/or code of an existing link.

```json
{
  "url": "https://new-url.com",
  "code": "new-code"
}
```

### `DELETE /api/links/{code}`

Delete a link by its code.

## Project Structure

```
url-shortener/
├── main.go
├── go.mod
├── go.sum
├── static/
│   └── index.html
├── .gitignore
└── README.md
```

## License

MIT