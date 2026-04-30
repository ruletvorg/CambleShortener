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
