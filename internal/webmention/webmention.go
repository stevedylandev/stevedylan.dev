// Package webmention implements the W3C webmention receiver, storing
// verified mentions in SQLite.
package webmention

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

type Mention struct {
	Source     string `json:"source"`
	Target     string `json:"target"`
	VerifiedAt string `json:"verifiedAt"`
}

type Store struct {
	db *sql.DB
}

// Open opens (creating if needed) the SQLite database at path.
func Open(path string) (*Store, error) {
	db, err := sql.Open("sqlite", path+"?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, err
	}
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS mentions (
		source      TEXT NOT NULL,
		target      TEXT NOT NULL,
		verified_at TEXT NOT NULL,
		PRIMARY KEY (source, target)
	)`); err != nil {
		db.Close()
		return nil, err
	}
	return &Store{db: db}, nil
}

func (s *Store) Close() error { return s.db.Close() }

// Put upserts a verified mention.
func (s *Store) Put(m Mention) error {
	if m.VerifiedAt == "" {
		m.VerifiedAt = time.Now().UTC().Format(time.RFC3339Nano)
	}
	_, err := s.db.Exec(
		`INSERT INTO mentions (source, target, verified_at) VALUES (?, ?, ?)
		 ON CONFLICT (source, target) DO UPDATE SET verified_at = excluded.verified_at`,
		m.Source, m.Target, m.VerifiedAt)
	return err
}

// Delete removes a mention that no longer verifies.
func (s *Store) Delete(source, target string) error {
	_, err := s.db.Exec(`DELETE FROM mentions WHERE source = ? AND target = ?`, source, target)
	return err
}

// List returns mentions, optionally scoped to one target page.
func (s *Store) List(target string) ([]Mention, error) {
	query := `SELECT source, target, verified_at FROM mentions`
	args := []any{}
	if target != "" {
		query += ` WHERE target = ?`
		args = append(args, target)
	}
	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Mention
	for rows.Next() {
		var m Mention
		if err := rows.Scan(&m.Source, &m.Target, &m.VerifiedAt); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// Handler serves the webmention endpoint: POST /api/webmention (receive)
// and GET /api/webmention?target=… (list).
type Handler struct {
	Store       *Store
	AllowedHost string // targets must be on this host
}

func parseHTTPURL(value string) (raw, host string, ok bool) {
	u, err := url.Parse(value)
	if err != nil || u.Host == "" {
		return "", "", false
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return "", "", false
	}
	return u.String(), u.Host, true
}

// verifyAndStore fetches the source and confirms it links to the target
// per the spec (https://www.w3.org/TR/webmention/#request-verification).
// If it no longer mentions the target, any prior record is removed.
func (h *Handler) verifyAndStore(source, target string) error {
	req, err := http.NewRequest(http.MethodGet, source, nil)
	if err != nil {
		return h.Store.Delete(source, target)
	}
	req.Header.Set("User-Agent", "stevedylan.dev-webmention/1.0")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return h.Store.Delete(source, target)
	}
	defer res.Body.Close()
	body, err := io.ReadAll(io.LimitReader(res.Body, 2<<20))
	if err == nil && res.StatusCode >= 200 && res.StatusCode < 300 && strings.Contains(string(body), target) {
		return h.Store.Put(Mention{
			Source:     source,
			Target:     target,
			VerifiedAt: time.Now().UTC().Format(time.RFC3339Nano),
		})
	}
	return h.Store.Delete(source, target)
}

func (h *Handler) Accept(w http.ResponseWriter, r *http.Request) {
	if ct := r.Header.Get("Content-Type"); !strings.Contains(ct, "application/x-www-form-urlencoded") {
		http.Error(w, "Content-Type must be application/x-www-form-urlencoded", http.StatusBadRequest)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "invalid form body", http.StatusBadRequest)
		return
	}
	source, _, ok := parseHTTPURL(r.PostFormValue("source"))
	if !ok {
		http.Error(w, "source and target must be valid http(s) URLs", http.StatusBadRequest)
		return
	}
	target, targetHost, ok := parseHTTPURL(r.PostFormValue("target"))
	if !ok {
		http.Error(w, "source and target must be valid http(s) URLs", http.StatusBadRequest)
		return
	}
	if source == target {
		http.Error(w, "source and target must differ", http.StatusBadRequest)
		return
	}
	if targetHost != h.AllowedHost {
		http.Error(w, fmt.Sprintf("target must be on %s", h.AllowedHost), http.StatusBadRequest)
		return
	}
	if err := h.verifyAndStore(source, target); err != nil {
		http.Error(w, "verification failed", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusCreated)
	_, _ = w.Write([]byte("Webmention accepted"))
}

func (h *Handler) ListJSON(w http.ResponseWriter, r *http.Request) {
	mentions, err := h.Store.List(r.URL.Query().Get("target"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if mentions == nil {
		mentions = []Mention{}
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(struct {
		Mentions []Mention `json:"mentions"`
	}{Mentions: mentions})
}
