# Camble URL Shortener Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build a URL shortener that redirects `camble.io/xxxx` to long URLs and serves an analytics dashboard at `camble.online`, all from a single Go binary with an embedded React frontend.

**Architecture:** Single Go binary monolith using `net/http` standard library with host-based routing. SQLite via `modernc.org/sqlite` (pure Go, no CGO). React SPA built with Vite and embedded via `go:embed`.

**Tech Stack:** Go 1.22+, SQLite (modernc.org/sqlite), React 18, Vite, plain CSS

---

## File Map

| File | Responsibility |
|------|---------------|
| `go.mod` | Go module definition and dependencies |
| `model.go` | Link and Click structs, JSON tags |
| `db.go` | SQLite connection, migrations, all query functions |
| `db_test.go` | Tests for all database operations |
| `handler_redirect.go` | GET /:code redirect handler with click logging |
| `handler_redirect_test.go` | Tests for redirect behavior |
| `handler_api.go` | CRUD API handlers for /api/links |
| `handler_api_test.go` | Tests for API endpoints |
| `main.go` | Entry point, host-based mux, static file serving, config |
| `main_test.go` | Integration tests for host routing |
| `frontend/package.json` | Node dependencies (react, react-dom, react-router-dom, vite) |
| `frontend/vite.config.js` | Vite build config |
| `frontend/index.html` | SPA entry HTML |
| `frontend/src/main.jsx` | React mount point |
| `frontend/src/App.jsx` | Router setup with two routes |
| `frontend/src/pages/LinksList.jsx` | Home page: create form + links table |
| `frontend/src/pages/LinkDetail.jsx` | Detail page: stats + clicks table + delete |
| `frontend/src/style.css` | All styles |

---

## Task 1: Go Module + Models

**Files:**
- Create: `go.mod`
- Create: `model.go`

- [ ] **Step 1: Initialize Go module**

```bash
cd /Users/matthew/Desktop/Projects/CambleShortener
go mod init camble-shortener
```

- [ ] **Step 2: Create model.go**

```go
package main

import "time"

type Link struct {
	ID         int64     `json:"id"`
	Code       string    `json:"code"`
	URL        string    `json:"url"`
	CreatedAt  time.Time `json:"created_at"`
	ClickCount int       `json:"click_count,omitempty"`
}

type Click struct {
	ID        int64     `json:"id"`
	LinkID    int64     `json:"link_id"`
	Referrer  string    `json:"referrer"`
	ClickedAt time.Time `json:"clicked_at"`
}

type CreateLinkRequest struct {
	URL string `json:"url"`
}
```

- [ ] **Step 3: Verify it compiles**

Run: `go build ./...`
Expected: no errors (won't produce binary yet since there's no main)

Actually, it will error because there's no `main` func. Just verify syntax:
Run: `go vet ./...`
Expected: no errors

- [ ] **Step 4: Commit**

```bash
git add go.mod model.go
git commit -m "feat: init go module and define Link/Click models"
```

---

## Task 2: Database Layer

**Files:**
- Create: `db.go`
- Create: `db_test.go`

- [ ] **Step 1: Install SQLite dependency**

```bash
go get modernc.org/sqlite
```

- [ ] **Step 2: Write db_test.go with tests for all DB operations**

```go
package main

import (
	"os"
	"testing"
)

func setupTestDB(t *testing.T) *DB {
	t.Helper()
	path := t.TempDir() + "/test.db"
	db, err := NewDB(path)
	if err != nil {
		t.Fatalf("failed to create test db: %v", err)
	}
	t.Cleanup(func() {
		db.Close()
		os.Remove(path)
	})
	return db
}

func TestCreateLink(t *testing.T) {
	db := setupTestDB(t)

	link, err := db.CreateLink("https://example.com/very-long-url?utm_source=test&utm_medium=email")
	if err != nil {
		t.Fatalf("CreateLink failed: %v", err)
	}
	if link.ID == 0 {
		t.Error("expected non-zero ID")
	}
	if len(link.Code) != 6 {
		t.Errorf("expected 6-char code, got %q", link.Code)
	}
	if link.URL != "https://example.com/very-long-url?utm_source=test&utm_medium=email" {
		t.Errorf("URL mismatch: %s", link.URL)
	}
}

func TestGetLinkByCode(t *testing.T) {
	db := setupTestDB(t)

	created, _ := db.CreateLink("https://example.com")
	found, err := db.GetLinkByCode(created.Code)
	if err != nil {
		t.Fatalf("GetLinkByCode failed: %v", err)
	}
	if found.ID != created.ID {
		t.Errorf("expected ID %d, got %d", created.ID, found.ID)
	}
}

func TestGetLinkByCodeNotFound(t *testing.T) {
	db := setupTestDB(t)

	_, err := db.GetLinkByCode("nope42")
	if err != ErrNotFound {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestRecordClick(t *testing.T) {
	db := setupTestDB(t)

	link, _ := db.CreateLink("https://example.com")
	err := db.RecordClick(link.ID, "https://google.com")
	if err != nil {
		t.Fatalf("RecordClick failed: %v", err)
	}

	detail, _ := db.GetLinkByID(link.ID)
	if detail.ClickCount != 1 {
		t.Errorf("expected 1 click, got %d", detail.ClickCount)
	}
}

func TestListLinks(t *testing.T) {
	db := setupTestDB(t)

	db.CreateLink("https://a.com")
	db.CreateLink("https://b.com")
	db.CreateLink("https://c.com")

	links, total, err := db.ListLinks(1, 2)
	if err != nil {
		t.Fatalf("ListLinks failed: %v", err)
	}
	if len(links) != 2 {
		t.Errorf("expected 2 links, got %d", len(links))
	}
	if total != 3 {
		t.Errorf("expected total 3, got %d", total)
	}
	// newest first
	if links[0].URL != "https://c.com" {
		t.Errorf("expected newest first, got %s", links[0].URL)
	}
}

func TestGetClicksForLink(t *testing.T) {
	db := setupTestDB(t)

	link, _ := db.CreateLink("https://example.com")
	db.RecordClick(link.ID, "https://ref1.com")
	db.RecordClick(link.ID, "")

	clicks, err := db.GetClicksForLink(link.ID)
	if err != nil {
		t.Fatalf("GetClicksForLink failed: %v", err)
	}
	if len(clicks) != 2 {
		t.Errorf("expected 2 clicks, got %d", len(clicks))
	}
}

func TestDeleteLink(t *testing.T) {
	db := setupTestDB(t)

	link, _ := db.CreateLink("https://example.com")
	db.RecordClick(link.ID, "")

	err := db.DeleteLink(link.ID)
	if err != nil {
		t.Fatalf("DeleteLink failed: %v", err)
	}

	_, err = db.GetLinkByCode(link.Code)
	if err != ErrNotFound {
		t.Errorf("expected link to be deleted")
	}

	clicks, _ := db.GetClicksForLink(link.ID)
	if len(clicks) != 0 {
		t.Errorf("expected clicks to be deleted")
	}
}
```

- [ ] **Step 3: Run tests to verify they fail**

Run: `go test -v -run TestCreate`
Expected: FAIL — `NewDB` not defined

- [ ] **Step 4: Implement db.go**

```go
package main

import (
	"crypto/rand"
	"database/sql"
	"errors"
	"math/big"
	"time"

	_ "modernc.org/sqlite"
)

var ErrNotFound = errors.New("not found")

const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

type DB struct {
	conn *sql.DB
}

func NewDB(path string) (*DB, error) {
	conn, err := sql.Open("sqlite", path+"?_pragma=journal_mode(wal)&_pragma=foreign_keys(on)")
	if err != nil {
		return nil, err
	}
	if err := conn.Ping(); err != nil {
		return nil, err
	}
	db := &DB{conn: conn}
	if err := db.migrate(); err != nil {
		return nil, err
	}
	return db, nil
}

func (db *DB) Close() error {
	return db.conn.Close()
}

func (db *DB) migrate() error {
	_, err := db.conn.Exec(`
		CREATE TABLE IF NOT EXISTS links (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			code TEXT UNIQUE NOT NULL,
			url TEXT NOT NULL,
			created_at DATETIME NOT NULL DEFAULT (datetime('now'))
		);
		CREATE INDEX IF NOT EXISTS idx_links_code ON links(code);

		CREATE TABLE IF NOT EXISTS clicks (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			link_id INTEGER NOT NULL REFERENCES links(id) ON DELETE CASCADE,
			referrer TEXT NOT NULL DEFAULT '',
			clicked_at DATETIME NOT NULL DEFAULT (datetime('now'))
		);
		CREATE INDEX IF NOT EXISTS idx_clicks_link_id ON clicks(link_id);
	`)
	return err
}

func generateCode() (string, error) {
	code := make([]byte, 6)
	for i := range code {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(charset))))
		if err != nil {
			return "", err
		}
		code[i] = charset[n.Int64()]
	}
	return string(code), nil
}

func (db *DB) CreateLink(url string) (Link, error) {
	for attempts := 0; attempts < 10; attempts++ {
		code, err := generateCode()
		if err != nil {
			return Link{}, err
		}
		now := time.Now().UTC()
		result, err := db.conn.Exec(
			"INSERT INTO links (code, url, created_at) VALUES (?, ?, ?)",
			code, url, now,
		)
		if err != nil {
			continue // collision, retry
		}
		id, _ := result.LastInsertId()
		return Link{ID: id, Code: code, URL: url, CreatedAt: now}, nil
	}
	return Link{}, errors.New("failed to generate unique code after 10 attempts")
}

func (db *DB) GetLinkByCode(code string) (Link, error) {
	var link Link
	err := db.conn.QueryRow(
		"SELECT id, code, url, created_at FROM links WHERE code = ?", code,
	).Scan(&link.ID, &link.Code, &link.URL, &link.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return Link{}, ErrNotFound
	}
	return link, err
}

func (db *DB) GetLinkByID(id int64) (Link, error) {
	var link Link
	err := db.conn.QueryRow(`
		SELECT l.id, l.code, l.url, l.created_at, COUNT(c.id)
		FROM links l
		LEFT JOIN clicks c ON c.link_id = l.id
		WHERE l.id = ?
		GROUP BY l.id
	`, id).Scan(&link.ID, &link.Code, &link.URL, &link.CreatedAt, &link.ClickCount)
	if errors.Is(err, sql.ErrNoRows) {
		return Link{}, ErrNotFound
	}
	return link, err
}

func (db *DB) ListLinks(page, perPage int) ([]Link, int, error) {
	var total int
	err := db.conn.QueryRow("SELECT COUNT(*) FROM links").Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * perPage
	rows, err := db.conn.Query(`
		SELECT l.id, l.code, l.url, l.created_at, COUNT(c.id)
		FROM links l
		LEFT JOIN clicks c ON c.link_id = l.id
		GROUP BY l.id
		ORDER BY l.created_at DESC
		LIMIT ? OFFSET ?
	`, perPage, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var links []Link
	for rows.Next() {
		var link Link
		if err := rows.Scan(&link.ID, &link.Code, &link.URL, &link.CreatedAt, &link.ClickCount); err != nil {
			return nil, 0, err
		}
		links = append(links, link)
	}
	return links, total, rows.Err()
}

func (db *DB) RecordClick(linkID int64, referrer string) error {
	_, err := db.conn.Exec(
		"INSERT INTO clicks (link_id, referrer, clicked_at) VALUES (?, ?, ?)",
		linkID, referrer, time.Now().UTC(),
	)
	return err
}

func (db *DB) GetClicksForLink(linkID int64) ([]Click, error) {
	rows, err := db.conn.Query(
		"SELECT id, link_id, referrer, clicked_at FROM clicks WHERE link_id = ? ORDER BY clicked_at DESC",
		linkID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var clicks []Click
	for rows.Next() {
		var click Click
		if err := rows.Scan(&click.ID, &click.LinkID, &click.Referrer, &click.ClickedAt); err != nil {
			return nil, err
		}
		clicks = append(clicks, click)
	}
	return clicks, rows.Err()
}

func (db *DB) DeleteLink(id int64) error {
	_, err := db.conn.Exec("DELETE FROM links WHERE id = ?", id)
	return err
}
```

- [ ] **Step 5: Run all tests**

Run: `go test -v ./...`
Expected: All 7 tests PASS

- [ ] **Step 6: Commit**

```bash
git add go.mod go.sum model.go db.go db_test.go
git commit -m "feat: add SQLite database layer with full test coverage"
```

---

## Task 3: Redirect Handler

**Files:**
- Create: `handler_redirect.go`
- Create: `handler_redirect_test.go`

- [ ] **Step 1: Write handler_redirect_test.go**

```go
package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRedirectHandler_ValidCode(t *testing.T) {
	db := setupTestDB(t)
	link, _ := db.CreateLink("https://example.com/long?utm_source=test")

	handler := NewRedirectHandler(db)
	req := httptest.NewRequest("GET", "/"+link.Code, nil)
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	if w.Code != http.StatusFound {
		t.Errorf("expected 302, got %d", w.Code)
	}
	if loc := w.Header().Get("Location"); loc != "https://example.com/long?utm_source=test" {
		t.Errorf("unexpected redirect location: %s", loc)
	}

	// verify click was recorded
	detail, _ := db.GetLinkByID(link.ID)
	if detail.ClickCount != 1 {
		t.Errorf("expected 1 click, got %d", detail.ClickCount)
	}
}

func TestRedirectHandler_NotFound(t *testing.T) {
	db := setupTestDB(t)
	handler := NewRedirectHandler(db)

	req := httptest.NewRequest("GET", "/nonexist", nil)
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", w.Code)
	}
}

func TestRedirectHandler_CapturesReferrer(t *testing.T) {
	db := setupTestDB(t)
	link, _ := db.CreateLink("https://example.com")

	handler := NewRedirectHandler(db)
	req := httptest.NewRequest("GET", "/"+link.Code, nil)
	req.Header.Set("Referer", "https://twitter.com/post/123")
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	clicks, _ := db.GetClicksForLink(link.ID)
	if len(clicks) != 1 {
		t.Fatalf("expected 1 click, got %d", len(clicks))
	}
	if clicks[0].Referrer != "https://twitter.com/post/123" {
		t.Errorf("expected referrer captured, got %q", clicks[0].Referrer)
	}
}
```

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test -v -run TestRedirectHandler`
Expected: FAIL — `NewRedirectHandler` not defined

- [ ] **Step 3: Implement handler_redirect.go**

```go
package main

import (
	"net/http"
	"strings"
)

type RedirectHandler struct {
	db *DB
}

func NewRedirectHandler(db *DB) *RedirectHandler {
	return &RedirectHandler{db: db}
}

func (h *RedirectHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	code := strings.TrimPrefix(r.URL.Path, "/")
	if code == "" {
		http.NotFound(w, r)
		return
	}

	link, err := h.db.GetLinkByCode(code)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	referrer := r.Header.Get("Referer")
	go h.db.RecordClick(link.ID, referrer)

	http.Redirect(w, r, link.URL, http.StatusFound)
}
```

- [ ] **Step 4: Run tests**

Run: `go test -v -run TestRedirectHandler`
Expected: All 3 tests PASS

Note: the referrer test may be flaky because `RecordClick` is async via goroutine. If it fails, add a brief `time.Sleep(50 * time.Millisecond)` before checking clicks in the test. Alternatively, make the handler accept a `sync` option for testing — but for now the sleep is simpler.

- [ ] **Step 5: Commit**

```bash
git add handler_redirect.go handler_redirect_test.go
git commit -m "feat: add redirect handler with click tracking"
```

---

## Task 4: API Handlers

**Files:**
- Create: `handler_api.go`
- Create: `handler_api_test.go`

- [ ] **Step 1: Write handler_api_test.go**

```go
package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
)

func TestAPICreateLink(t *testing.T) {
	db := setupTestDB(t)
	handler := NewAPIHandler(db)

	body := `{"url":"https://example.com/page?utm_source=newsletter&utm_medium=email"}`
	req := httptest.NewRequest("POST", "/api/links", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}
	var link Link
	json.NewDecoder(w.Body).Decode(&link)
	if link.Code == "" {
		t.Error("expected non-empty code")
	}
	if link.URL != "https://example.com/page?utm_source=newsletter&utm_medium=email" {
		t.Errorf("URL mismatch: %s", link.URL)
	}
}

func TestAPICreateLinkInvalidURL(t *testing.T) {
	db := setupTestDB(t)
	handler := NewAPIHandler(db)

	body := `{"url":"not-a-url"}`
	req := httptest.NewRequest("POST", "/api/links", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestAPICreateLinkEmptyURL(t *testing.T) {
	db := setupTestDB(t)
	handler := NewAPIHandler(db)

	body := `{"url":""}`
	req := httptest.NewRequest("POST", "/api/links", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestAPIListLinks(t *testing.T) {
	db := setupTestDB(t)
	handler := NewAPIHandler(db)

	db.CreateLink("https://a.com")
	db.CreateLink("https://b.com")

	req := httptest.NewRequest("GET", "/api/links?page=1&per_page=10", nil)
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	var resp struct {
		Links []Link `json:"links"`
		Total int    `json:"total"`
		Page  int    `json:"page"`
	}
	json.NewDecoder(w.Body).Decode(&resp)
	if len(resp.Links) != 2 {
		t.Errorf("expected 2 links, got %d", len(resp.Links))
	}
	if resp.Total != 2 {
		t.Errorf("expected total 2, got %d", resp.Total)
	}
}

func TestAPIGetLink(t *testing.T) {
	db := setupTestDB(t)
	handler := NewAPIHandler(db)

	link, _ := db.CreateLink("https://example.com")
	db.RecordClick(link.ID, "https://ref.com")

	req := httptest.NewRequest("GET", "/api/links/"+strconv.FormatInt(link.ID, 10), nil)
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	var resp struct {
		Link   Link    `json:"link"`
		Clicks []Click `json:"clicks"`
	}
	json.NewDecoder(w.Body).Decode(&resp)
	if resp.Link.ClickCount != 1 {
		t.Errorf("expected 1 click, got %d", resp.Link.ClickCount)
	}
	if len(resp.Clicks) != 1 {
		t.Errorf("expected 1 click record, got %d", len(resp.Clicks))
	}
}

func TestAPIDeleteLink(t *testing.T) {
	db := setupTestDB(t)
	handler := NewAPIHandler(db)

	link, _ := db.CreateLink("https://example.com")

	req := httptest.NewRequest("DELETE", "/api/links/"+strconv.FormatInt(link.ID, 10), nil)
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	if w.Code != http.StatusNoContent {
		t.Errorf("expected 204, got %d", w.Code)
	}

	_, err := db.GetLinkByCode(link.Code)
	if err != ErrNotFound {
		t.Error("expected link to be deleted")
	}
}
```

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test -v -run TestAPI`
Expected: FAIL — `NewAPIHandler` not defined

- [ ] **Step 3: Implement handler_api.go**

```go
package main

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

type APIHandler struct {
	db  *DB
	mux *http.ServeMux
}

func NewAPIHandler(db *DB) *APIHandler {
	h := &APIHandler{db: db}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/links", h.createLink)
	mux.HandleFunc("GET /api/links", h.listLinks)
	mux.HandleFunc("GET /api/links/{id}", h.getLink)
	mux.HandleFunc("DELETE /api/links/{id}", h.deleteLink)
	h.mux = mux
	return h
}

func (h *APIHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h.mux.ServeHTTP(w, r)
}

func (h *APIHandler) createLink(w http.ResponseWriter, r *http.Request) {
	var req CreateLinkRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid JSON"}`, http.StatusBadRequest)
		return
	}

	req.URL = strings.TrimSpace(req.URL)
	if req.URL == "" {
		http.Error(w, `{"error":"url is required"}`, http.StatusBadRequest)
		return
	}

	parsed, err := url.ParseRequestURI(req.URL)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		http.Error(w, `{"error":"invalid URL, must start with http:// or https://"}`, http.StatusBadRequest)
		return
	}

	link, err := h.db.CreateLink(req.URL)
	if err != nil {
		http.Error(w, `{"error":"failed to create link"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(link)
}

func (h *APIHandler) listLinks(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}
	perPage, _ := strconv.Atoi(r.URL.Query().Get("per_page"))
	if perPage < 1 || perPage > 100 {
		perPage = 20
	}

	links, total, err := h.db.ListLinks(page, perPage)
	if err != nil {
		http.Error(w, `{"error":"failed to list links"}`, http.StatusInternalServerError)
		return
	}

	if links == nil {
		links = []Link{}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"links":    links,
		"total":    total,
		"page":     page,
		"per_page": perPage,
	})
}

func (h *APIHandler) getLink(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, `{"error":"invalid id"}`, http.StatusBadRequest)
		return
	}

	link, err := h.db.GetLinkByID(id)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	clicks, err := h.db.GetClicksForLink(id)
	if err != nil {
		http.Error(w, `{"error":"failed to get clicks"}`, http.StatusInternalServerError)
		return
	}

	if clicks == nil {
		clicks = []Click{}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"link":   link,
		"clicks": clicks,
	})
}

func (h *APIHandler) deleteLink(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, `{"error":"invalid id"}`, http.StatusBadRequest)
		return
	}

	if err := h.db.DeleteLink(id); err != nil {
		http.Error(w, `{"error":"failed to delete link"}`, http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
```

- [ ] **Step 4: Run tests**

Run: `go test -v -run TestAPI`
Expected: All 6 tests PASS

- [ ] **Step 5: Commit**

```bash
git add handler_api.go handler_api_test.go
git commit -m "feat: add CRUD API handlers for links"
```

---

## Task 5: Main Entry Point + Host Routing

**Files:**
- Create: `main.go`
- Create: `main_test.go`

- [ ] **Step 1: Write main_test.go**

```go
package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHostRouting_ShortDomain(t *testing.T) {
	db := setupTestDB(t)
	link, _ := db.CreateLink("https://example.com")

	mux := buildMux(db, "camble.io", nil)
	req := httptest.NewRequest("GET", "/"+link.Code, nil)
	req.Host = "camble.io"
	w := httptest.NewRecorder()

	mux.ServeHTTP(w, req)

	if w.Code != http.StatusFound {
		t.Errorf("expected 302, got %d", w.Code)
	}
}

func TestHostRouting_DashboardDomain_API(t *testing.T) {
	db := setupTestDB(t)

	mux := buildMux(db, "camble.io", nil)
	req := httptest.NewRequest("GET", "/api/links?page=1", nil)
	req.Host = "camble.online"
	w := httptest.NewRecorder()

	mux.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
}
```

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test -v -run TestHostRouting`
Expected: FAIL — `buildMux` not defined

- [ ] **Step 3: Implement main.go**

```go
package main

import (
	"embed"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
)

//go:embed frontend/dist/*
var frontendFS embed.FS

func buildMux(db *DB, shortHost string, staticFS fs.FS) http.Handler {
	redirectHandler := NewRedirectHandler(db)
	apiHandler := NewAPIHandler(db)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host == shortHost {
			redirectHandler.ServeHTTP(w, r)
			return
		}

		// Dashboard domain: API or static files
		if len(r.URL.Path) >= 4 && r.URL.Path[:4] == "/api" {
			apiHandler.ServeHTTP(w, r)
			return
		}

		if staticFS != nil {
			// Try to serve a static file; fall back to index.html for SPA routing
			filePath := r.URL.Path[1:] // strip leading /
			if filePath == "" {
				filePath = "index.html"
			}
			if _, err := fs.Stat(staticFS, filePath); err == nil {
				http.FileServerFS(staticFS).ServeHTTP(w, r)
				return
			}
			// SPA fallback: serve index.html
			r.URL.Path = "/"
			http.FileServerFS(staticFS).ServeHTTP(w, r)
			return
		}

		http.NotFound(w, r)
	})
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "./camble.db"
	}
	shortHost := os.Getenv("SHORT_HOST")
	if shortHost == "" {
		shortHost = "camble.io"
	}

	db, err := NewDB(dbPath)
	if err != nil {
		log.Fatalf("failed to open database: %v", err)
	}
	defer db.Close()

	var staticFS fs.FS
	sub, err := fs.Sub(frontendFS, "frontend/dist")
	if err != nil {
		log.Printf("warning: no embedded frontend found, serving API only: %v", err)
	} else {
		staticFS = sub
	}

	mux := buildMux(db, shortHost, staticFS)

	log.Printf("starting server on :%s (short domain: %s)", port, shortHost)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatalf("server failed: %v", err)
	}
	_ = fmt.Sprintf // avoid unused import
}
```

- [ ] **Step 4: Run tests**

Run: `go test -v -run TestHostRouting`
Expected: All 2 tests PASS

- [ ] **Step 5: Run full test suite**

Run: `go test -v ./...`
Expected: All tests PASS (12 total)

- [ ] **Step 6: Commit**

```bash
git add main.go main_test.go
git commit -m "feat: add main entry point with host-based routing"
```

---

## Task 6: React Frontend — Project Setup

**Files:**
- Create: `frontend/package.json`
- Create: `frontend/vite.config.js`
- Create: `frontend/index.html`
- Create: `frontend/src/main.jsx`
- Create: `frontend/src/App.jsx`

- [ ] **Step 1: Initialize frontend project**

```bash
cd /Users/matthew/Desktop/Projects/CambleShortener
mkdir -p frontend/src/pages
cd frontend
npm init -y
npm install react react-dom react-router-dom
npm install -D vite @vitejs/plugin-react
```

- [ ] **Step 2: Create vite.config.js**

```js
import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";

export default defineConfig({
  plugins: [react()],
  server: {
    proxy: {
      "/api": "http://localhost:8080",
    },
  },
});
```

- [ ] **Step 3: Update package.json scripts**

Add to `frontend/package.json` scripts:
```json
{
  "scripts": {
    "dev": "vite",
    "build": "vite build",
    "preview": "vite preview"
  }
}
```

- [ ] **Step 4: Create index.html**

```html
<!DOCTYPE html>
<html lang="en">
  <head>
    <meta charset="UTF-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1.0" />
    <title>Camble Shortener</title>
  </head>
  <body>
    <div id="root"></div>
    <script type="module" src="/src/main.jsx"></script>
  </body>
</html>
```

- [ ] **Step 5: Create main.jsx**

```jsx
import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import App from "./App";
import "./style.css";

createRoot(document.getElementById("root")).render(
  <StrictMode>
    <App />
  </StrictMode>
);
```

- [ ] **Step 6: Create App.jsx**

```jsx
import { BrowserRouter, Routes, Route } from "react-router-dom";
import LinksList from "./pages/LinksList";
import LinkDetail from "./pages/LinkDetail";

export default function App() {
  return (
    <BrowserRouter>
      <div className="app">
        <header>
          <h1>Camble Shortener</h1>
        </header>
        <main>
          <Routes>
            <Route path="/" element={<LinksList />} />
            <Route path="/links/:id" element={<LinkDetail />} />
          </Routes>
        </main>
      </div>
    </BrowserRouter>
  );
}
```

- [ ] **Step 7: Create placeholder pages (so it compiles)**

`frontend/src/pages/LinksList.jsx`:
```jsx
export default function LinksList() {
  return <div>Links list — coming next</div>;
}
```

`frontend/src/pages/LinkDetail.jsx`:
```jsx
export default function LinkDetail() {
  return <div>Link detail — coming next</div>;
}
```

- [ ] **Step 8: Verify frontend builds**

```bash
cd /Users/matthew/Desktop/Projects/CambleShortener/frontend
npm run build
```
Expected: `dist/` directory created with `index.html` and JS assets

- [ ] **Step 9: Commit**

```bash
cd /Users/matthew/Desktop/Projects/CambleShortener
git add frontend/
git commit -m "feat: scaffold React frontend with Vite and router"
```

---

## Task 7: React Frontend — Links List Page

**Files:**
- Modify: `frontend/src/pages/LinksList.jsx`
- Create: `frontend/src/style.css`

- [ ] **Step 1: Implement LinksList.jsx**

```jsx
import { useState, useEffect } from "react";
import { useNavigate } from "react-router-dom";

const SHORT_DOMAIN = "camble.io";

export default function LinksList() {
  const [links, setLinks] = useState([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [url, setUrl] = useState("");
  const [created, setCreated] = useState(null);
  const [copied, setCopied] = useState(false);
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(true);
  const navigate = useNavigate();
  const perPage = 20;

  useEffect(() => {
    fetchLinks();
  }, [page]);

  async function fetchLinks() {
    setLoading(true);
    const res = await fetch(`/api/links?page=${page}&per_page=${perPage}`);
    const data = await res.json();
    setLinks(data.links);
    setTotal(data.total);
    setLoading(false);
  }

  async function handleSubmit(e) {
    e.preventDefault();
    setError("");
    setCreated(null);
    setCopied(false);

    const res = await fetch("/api/links", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ url }),
    });

    if (!res.ok) {
      const data = await res.json().catch(() => ({}));
      setError(data.error || "Failed to create link");
      return;
    }

    const link = await res.json();
    setCreated(link);
    setUrl("");
    fetchLinks();
  }

  function copyToClipboard(code) {
    navigator.clipboard.writeText(`https://${SHORT_DOMAIN}/${code}`);
    setCopied(true);
    setTimeout(() => setCopied(false), 2000);
  }

  function truncate(str, len) {
    return str.length > len ? str.slice(0, len) + "..." : str;
  }

  const totalPages = Math.ceil(total / perPage);

  return (
    <div>
      <form className="create-form" onSubmit={handleSubmit}>
        <input
          type="text"
          value={url}
          onChange={(e) => setUrl(e.target.value)}
          placeholder="Paste a long URL here..."
          className="url-input"
        />
        <button type="submit" className="btn btn-primary">
          Shorten
        </button>
      </form>

      {error && <div className="error">{error}</div>}

      {created && (
        <div className="created-link">
          <span className="short-url">
            https://{SHORT_DOMAIN}/{created.code}
          </span>
          <button
            className="btn btn-copy"
            onClick={() => copyToClipboard(created.code)}
          >
            {copied ? "Copied!" : "Copy"}
          </button>
        </div>
      )}

      {loading ? (
        <p className="loading">Loading...</p>
      ) : links.length === 0 ? (
        <p className="empty">No links yet. Create your first one above.</p>
      ) : (
        <>
          <table className="links-table">
            <thead>
              <tr>
                <th>Short URL</th>
                <th>Destination</th>
                <th>Clicks</th>
                <th>Created</th>
              </tr>
            </thead>
            <tbody>
              {links.map((link) => (
                <tr key={link.id} onClick={() => navigate(`/links/${link.id}`)}>
                  <td className="mono">
                    {SHORT_DOMAIN}/{link.code}
                  </td>
                  <td title={link.url}>{truncate(link.url, 60)}</td>
                  <td>{link.click_count}</td>
                  <td>{new Date(link.created_at).toLocaleDateString()}</td>
                </tr>
              ))}
            </tbody>
          </table>

          {totalPages > 1 && (
            <div className="pagination">
              <button
                className="btn"
                disabled={page <= 1}
                onClick={() => setPage(page - 1)}
              >
                Prev
              </button>
              <span>
                Page {page} of {totalPages}
              </span>
              <button
                className="btn"
                disabled={page >= totalPages}
                onClick={() => setPage(page + 1)}
              >
                Next
              </button>
            </div>
          )}
        </>
      )}
    </div>
  );
}
```

- [ ] **Step 2: Create style.css**

```css
*,
*::before,
*::after {
  box-sizing: border-box;
  margin: 0;
  padding: 0;
}

:root {
  --bg: #fafafa;
  --surface: #ffffff;
  --border: #e2e2e2;
  --text: #1a1a1a;
  --text-secondary: #666666;
  --primary: #2563eb;
  --primary-hover: #1d4ed8;
  --danger: #dc2626;
  --danger-hover: #b91c1c;
  --success: #16a34a;
  --radius: 8px;
  --font: "Inter", -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif;
  --mono: "JetBrains Mono", "Fira Code", "SF Mono", monospace;
}

body {
  font-family: var(--font);
  background: var(--bg);
  color: var(--text);
  line-height: 1.6;
  -webkit-font-smoothing: antialiased;
}

.app {
  max-width: 960px;
  margin: 0 auto;
  padding: 2rem 1.5rem;
}

header {
  margin-bottom: 2rem;
  padding-bottom: 1rem;
  border-bottom: 1px solid var(--border);
}

header h1 {
  font-size: 1.5rem;
  font-weight: 600;
  letter-spacing: -0.02em;
}

/* Create form */
.create-form {
  display: flex;
  gap: 0.5rem;
  margin-bottom: 1.5rem;
}

.url-input {
  flex: 1;
  padding: 0.625rem 0.875rem;
  border: 1px solid var(--border);
  border-radius: var(--radius);
  font-size: 0.9375rem;
  font-family: var(--font);
  outline: none;
  transition: border-color 0.15s;
}

.url-input:focus {
  border-color: var(--primary);
}

/* Buttons */
.btn {
  padding: 0.625rem 1rem;
  border: 1px solid var(--border);
  border-radius: var(--radius);
  background: var(--surface);
  font-size: 0.875rem;
  font-family: var(--font);
  cursor: pointer;
  transition: all 0.15s;
}

.btn:hover {
  background: var(--bg);
}

.btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.btn-primary {
  background: var(--primary);
  color: white;
  border-color: var(--primary);
}

.btn-primary:hover {
  background: var(--primary-hover);
  border-color: var(--primary-hover);
}

.btn-copy {
  background: var(--success);
  color: white;
  border-color: var(--success);
}

.btn-danger {
  background: var(--danger);
  color: white;
  border-color: var(--danger);
}

.btn-danger:hover {
  background: var(--danger-hover);
  border-color: var(--danger-hover);
}

/* Created link banner */
.created-link {
  display: flex;
  align-items: center;
  gap: 0.75rem;
  padding: 0.875rem 1rem;
  background: #f0fdf4;
  border: 1px solid #bbf7d0;
  border-radius: var(--radius);
  margin-bottom: 1.5rem;
}

.short-url {
  font-family: var(--mono);
  font-size: 0.9375rem;
  font-weight: 500;
}

/* Error */
.error {
  padding: 0.75rem 1rem;
  background: #fef2f2;
  border: 1px solid #fecaca;
  border-radius: var(--radius);
  color: var(--danger);
  margin-bottom: 1rem;
  font-size: 0.875rem;
}

/* Table */
.links-table {
  width: 100%;
  border-collapse: collapse;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: var(--radius);
  overflow: hidden;
}

.links-table th {
  text-align: left;
  padding: 0.75rem 1rem;
  font-size: 0.75rem;
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.05em;
  color: var(--text-secondary);
  border-bottom: 1px solid var(--border);
  background: var(--bg);
}

.links-table td {
  padding: 0.75rem 1rem;
  font-size: 0.875rem;
  border-bottom: 1px solid var(--border);
}

.links-table tbody tr {
  cursor: pointer;
  transition: background 0.1s;
}

.links-table tbody tr:hover {
  background: #f5f5ff;
}

.links-table tbody tr:last-child td {
  border-bottom: none;
}

.mono {
  font-family: var(--mono);
  font-size: 0.8125rem;
}

/* Pagination */
.pagination {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 1rem;
  margin-top: 1.5rem;
  font-size: 0.875rem;
  color: var(--text-secondary);
}

/* States */
.loading,
.empty {
  text-align: center;
  padding: 3rem 1rem;
  color: var(--text-secondary);
}

/* Link detail */
.back-link {
  display: inline-block;
  margin-bottom: 1.5rem;
  color: var(--primary);
  text-decoration: none;
  font-size: 0.875rem;
}

.back-link:hover {
  text-decoration: underline;
}

.detail-header {
  margin-bottom: 2rem;
}

.detail-header h2 {
  font-size: 1.25rem;
  font-weight: 600;
  margin-bottom: 0.5rem;
  font-family: var(--mono);
}

.detail-url {
  font-size: 0.875rem;
  color: var(--text-secondary);
  word-break: break-all;
  margin-bottom: 0.75rem;
}

.detail-stats {
  display: flex;
  gap: 2rem;
  margin-bottom: 0.75rem;
  font-size: 0.875rem;
}

.stat-label {
  color: var(--text-secondary);
}

.stat-value {
  font-weight: 600;
  margin-left: 0.25rem;
}

.detail-actions {
  margin-top: 1rem;
}

/* Clicks table */
.clicks-section {
  margin-top: 2rem;
}

.clicks-section h3 {
  font-size: 1rem;
  font-weight: 600;
  margin-bottom: 1rem;
}

.confirm-delete {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  margin-top: 0.5rem;
  font-size: 0.875rem;
}
```

- [ ] **Step 3: Verify it builds**

```bash
cd /Users/matthew/Desktop/Projects/CambleShortener/frontend
npm run build
```
Expected: builds successfully

- [ ] **Step 4: Commit**

```bash
cd /Users/matthew/Desktop/Projects/CambleShortener
git add frontend/
git commit -m "feat: implement links list page with create form and styling"
```

---

## Task 8: React Frontend — Link Detail Page

**Files:**
- Modify: `frontend/src/pages/LinkDetail.jsx`

- [ ] **Step 1: Implement LinkDetail.jsx**

```jsx
import { useState, useEffect } from "react";
import { useParams, useNavigate, Link } from "react-router-dom";

const SHORT_DOMAIN = "camble.io";

export default function LinkDetail() {
  const { id } = useParams();
  const navigate = useNavigate();
  const [link, setLink] = useState(null);
  const [clicks, setClicks] = useState([]);
  const [loading, setLoading] = useState(true);
  const [confirmDelete, setConfirmDelete] = useState(false);

  useEffect(() => {
    fetchDetail();
  }, [id]);

  async function fetchDetail() {
    setLoading(true);
    const res = await fetch(`/api/links/${id}`);
    if (!res.ok) {
      navigate("/");
      return;
    }
    const data = await res.json();
    setLink(data.link);
    setClicks(data.clicks);
    setLoading(false);
  }

  async function handleDelete() {
    await fetch(`/api/links/${id}`, { method: "DELETE" });
    navigate("/");
  }

  if (loading) return <p className="loading">Loading...</p>;
  if (!link) return null;

  return (
    <div>
      <Link to="/" className="back-link">
        &larr; Back to links
      </Link>

      <div className="detail-header">
        <h2>
          {SHORT_DOMAIN}/{link.code}
        </h2>
        <div className="detail-url">{link.url}</div>
        <div className="detail-stats">
          <span>
            <span className="stat-label">Clicks:</span>
            <span className="stat-value">{link.click_count}</span>
          </span>
          <span>
            <span className="stat-label">Created:</span>
            <span className="stat-value">
              {new Date(link.created_at).toLocaleDateString()}
            </span>
          </span>
        </div>
        <div className="detail-actions">
          {!confirmDelete ? (
            <button
              className="btn btn-danger"
              onClick={() => setConfirmDelete(true)}
            >
              Delete
            </button>
          ) : (
            <div className="confirm-delete">
              <span>Are you sure?</span>
              <button className="btn btn-danger" onClick={handleDelete}>
                Yes, delete
              </button>
              <button className="btn" onClick={() => setConfirmDelete(false)}>
                Cancel
              </button>
            </div>
          )}
        </div>
      </div>

      <div className="clicks-section">
        <h3>Recent Clicks</h3>
        {clicks.length === 0 ? (
          <p className="empty">No clicks yet.</p>
        ) : (
          <table className="links-table">
            <thead>
              <tr>
                <th>Time</th>
                <th>Referrer</th>
              </tr>
            </thead>
            <tbody>
              {clicks.map((click) => (
                <tr key={click.id}>
                  <td>{new Date(click.clicked_at).toLocaleString()}</td>
                  <td>{click.referrer || "Direct"}</td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </div>
    </div>
  );
}
```

- [ ] **Step 2: Verify it builds**

```bash
cd /Users/matthew/Desktop/Projects/CambleShortener/frontend
npm run build
```
Expected: builds successfully

- [ ] **Step 3: Commit**

```bash
cd /Users/matthew/Desktop/Projects/CambleShortener
git add frontend/
git commit -m "feat: implement link detail page with click history and delete"
```

---

## Task 9: Build Integration + End-to-End Smoke Test

**Files:**
- Modify: `main.go` (if needed for embed directive)

- [ ] **Step 1: Build the frontend**

```bash
cd /Users/matthew/Desktop/Projects/CambleShortener/frontend
npm run build
```

- [ ] **Step 2: Build the Go binary**

```bash
cd /Users/matthew/Desktop/Projects/CambleShortener
go build -o camble-shortener .
```
Expected: produces `camble-shortener` binary with no errors

- [ ] **Step 3: Run the full test suite**

```bash
go test -v ./...
```
Expected: All tests pass

- [ ] **Step 4: Manual smoke test**

```bash
./camble-shortener &
# Create a link
curl -s -X POST http://localhost:8080/api/links \
  -H "Content-Type: application/json" \
  -d '{"url":"https://example.com/very-long?utm_source=test&utm_medium=email&utm_campaign=launch"}' | jq .
# List links
curl -s http://localhost:8080/api/links | jq .
# Test redirect (use the code from create response)
# curl -s -o /dev/null -w "%{http_code} %{redirect_url}" http://localhost:8080/CODE_HERE
kill %1
```

- [ ] **Step 5: Add .gitignore**

```
# Go
camble-shortener
camble.db
*.db

# Frontend
frontend/node_modules/
frontend/dist/

# OS
.DS_Store
```

- [ ] **Step 6: Commit**

```bash
cd /Users/matthew/Desktop/Projects/CambleShortener
git add .gitignore
git commit -m "chore: add .gitignore and verify full build"
```
