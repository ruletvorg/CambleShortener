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
