package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"strings"

	_ "github.com/lib/pq"
)

var db *sql.DB

// init database
func initDB() {
	dst := os.Getenv("DATABASE_URL")
	if dst == "" {
		dst = "host=localhost user=postgres password=12345 dbname=shorturl sslmode=disable"
	}

	var err error
	db, err = sql.Open("postgres", dst)
	if err != nil {
		log.Fatal("db open error: ", err)
	}
	if err = db.Ping(); err != nil {
		log.Fatal("db ping error: ", err)
	}

	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS links(
    						short_url TEXT PRIMARY KEY,
    						long_url TEXT NOT NULL,
    						created_at TIMESTAMPTZ DEFAULT now(),
    						hits BIGINT DEFAULT 0
					)						
	`)
	if err != nil {
		log.Fatal("db migrate error: ", err)
	}
	slog.Info("DB ready!")
}

// Helper

func jsonError(w http.ResponseWriter, msg string, code int) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})

}

// Handlers
// POST
func handlerShortURL(w http.ResponseWriter, r *http.Request) {

	var req struct {
		LongURL  string `json:"long_url"`
		ShortURL string `json:"short_url"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonError(w, "invalid json", http.StatusBadRequest)
	}

	req.LongURL = strings.TrimSpace(req.LongURL)
	req.ShortURL = strings.TrimSpace(req.ShortURL)

	if req.LongURL == "" {
		jsonError(w, "invalid long_url", http.StatusBadRequest)
		return
	}

	if !strings.HasPrefix(req.LongURL, "http://") && !strings.HasPrefix(req.LongURL, "https://") {
		jsonError(w, "long_url must starts with http:// or https://", http.StatusBadRequest)
		return
	}

	_, err := db.Exec("INSERT INTO links (short_url, long_url) VALUES ($1, $2)", req.ShortURL, req.LongURL)
	if err != nil {
		if strings.Contains(err.Error(), "duplicate key") || strings.Contains(err.Error(), "unique") {
			jsonError(w, "short_url already taken", http.StatusConflict)
			return
		}
		jsonError(w, "internal error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	json.NewEncoder(w).Encode(map[string]interface{}{"Short URL created successfully!": BaseURL(r) + "/" + req.ShortURL, "Status": http.StatusCreated})
}

func BaseURL(r *http.Request) string {
	scheme := "http"
	if r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https" {
		scheme = "https"
	}
	return scheme + "://" + r.Host
}

func handleRedirect(w http.ResponseWriter, r *http.Request) {
	shortURL := strings.TrimPrefix(r.URL.Path, "/")
	if shortURL == "" {
		http.NotFound(w, r)
		return
	}

	var longURL string
	err := db.QueryRow("UPDATE links SET hits=hits+1 WHERE short_url=$1 RETURNING long_url", shortURL).Scan(&longURL)

	if err == sql.ErrNoRows {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		log.Println("db update error: ", err)
		return
	}
	http.Redirect(w, r, longURL, http.StatusMovedPermanently)
}

func handleStats(w http.ResponseWriter, r *http.Request) {
	shortURL := strings.TrimPrefix(r.URL.Path, "/stats/")
	if shortURL == "" {
		jsonError(w, "short_url required", http.StatusBadRequest)
		return
	}

	var link struct {
		ShortURL  string `json:"short_url"`
		LongURL   string `json:"long_url"`
		CreatedAt string `json:"created_at"`
		Hits      int    `json:"hits"`
	}
	err := db.QueryRow("SELECT short_url, long_url, created_at, hits FROM links WHERE short_url=$1", shortURL).Scan(&link.ShortURL, &link.LongURL, &link.CreatedAt, &link.Hits)
	if err == sql.ErrNoRows {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		log.Println("db update error: ", err)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(link)

}

func main() {
	initDB()

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	http.HandleFunc("/createurl", handlerShortURL)
	http.HandleFunc("/stats/", handleStats)
	http.HandleFunc("/", handleRedirect)
	fmt.Printf("Listening on port %s...", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
