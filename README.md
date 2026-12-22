<div align="center">

# 🔗 URL Shortener

**Simple, fast, and self-hosted URL shortener built with Go.**

[![Go](https://img.shields.io/badge/Go-1.27+-00ADD8?style=flat&logo=go&logoColor=white)](https://go.dev)
[![SQLite](https://img.shields.io/badge/SQLite-003B57?style=flat&logo=sqlite&logoColor=white)](https://sqlite.org)
[![License](https://img.shields.io/badge/License-MIT-green?style=flat)](LICENSE)

</div>

---

## ✨ Features

- 🔗 **Shorten URLs** — random 5-character code or your own custom code
- ⚡ **Instant redirect** — via `/r/{code}`
- 📋 **Manage links** — list, edit (URL + code), delete
- 🎨 **Clean UI** — Tailwind CSS + Remixicon
- 💾 **Persistent** — SQLite, data survives restart
- 🪶 **Zero dependencies** — pure Go, no CGO

## 🛠 Tech Stack

| Layer | Tech |
|-------|------|
| Backend | Go (`net/http`) |
| Database | SQLite (`modernc.org/sqlite`) |
| Frontend | HTML + Tailwind CDN + Remixicon |

## 🚀 Run Locally

```bash
# Clone
git clone https://github.com/MastayY/url-shortener.git
cd url-shortener

# Install deps
go mod download

# Run
go run main.go
```

Open **http://localhost:8080**

## 📡 API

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
List all links.

### `PUT /api/links/{code}`
Update URL and/or code.

```json
{
  "url": "https://new-url.com",
  "code": "new-code"
}
```

### `DELETE /api/links/{code}`
Delete a link.

## 📁 Project Structure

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

## 📝 License

MIT