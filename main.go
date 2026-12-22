package main

import (
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"strings"

	_ "modernc.org/sqlite"
)

var db *sql.DB

const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

func generateCode() string {
	b := make([]byte, 5)
	for i := range b {
		n, _ := rand.Int(rand.Reader, big.NewInt(int64(len(charset))))
		b[i] = charset[n.Int64()]
	}
	return string(b)
}

func main() {
	var err error
	db, err = sql.Open("sqlite", "data.db")
	if err != nil {
		panic(err)
	}
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS links (code TEXT PRIMARY KEY, url TEXT)`)
	if err != nil {
		panic(err)
	}

	http.HandleFunc("/shorten", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		var body struct {
			URL  string `json:"url"`
			Code string `json:"code"`
		}
		json.NewDecoder(r.Body).Decode(&body)

		code := body.Code
		if code == "" {
			code = generateCode()
		}

		_, err := db.Exec(`INSERT INTO links (code, url) VALUES (?, ?)`, code, body.URL)
		if err != nil {
			http.Error(w, "code sudah dipakai", http.StatusConflict)
			return
		}

		json.NewEncoder(w).Encode(map[string]string{
			"short": "http://localhost:8080/r/" + code,
		})
	})

	http.HandleFunc("/r/", func(w http.ResponseWriter, r *http.Request) {
		code := strings.TrimPrefix(r.URL.Path, "/r/")
		var url string
		err := db.QueryRow(`SELECT url FROM links WHERE code = ?`, code).Scan(&url)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		http.Redirect(w, r, url, http.StatusFound)
	})

	http.HandleFunc("/api/links", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		rows, err := db.Query(`SELECT code, url FROM links ORDER BY rowid DESC`)
		if err != nil {
			http.Error(w, "gagal ambil data", http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		type Link struct {
			Code string `json:"code"`
			URL  string `json:"url"`
		}
		var links []Link
		for rows.Next() {
			var l Link
			rows.Scan(&l.Code, &l.URL)
			links = append(links, l)
		}
		json.NewEncoder(w).Encode(links)
	})

	http.HandleFunc("/api/links/", func(w http.ResponseWriter, r *http.Request) {
		code := strings.TrimPrefix(r.URL.Path, "/api/links/")

		switch r.Method {
		case http.MethodDelete:
			_, err := db.Exec(`DELETE FROM links WHERE code = ?`, code)
			if err != nil {
				http.Error(w, "gagal hapus", http.StatusInternalServerError)
				return
			}
			w.WriteHeader(http.StatusNoContent)

		case http.MethodPut:
			var body struct {
				URL  string `json:"url"`
				Code string `json:"code"`
			}
			json.NewDecoder(r.Body).Decode(&body)
			_, err := db.Exec(`UPDATE links SET url = ?, code = ? WHERE code = ?`, body.URL, body.Code, code)
			if err != nil {
				http.Error(w, "gagal update (code mungkin sudah dipakai)", http.StatusConflict)
				return
			}
			json.NewEncoder(w).Encode(map[string]string{"status": "ok"})

		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})

	http.Handle("/", http.FileServer(http.Dir("static")))

	fmt.Println("server jalan di :8080")
	http.ListenAndServe(":8080", nil)
}