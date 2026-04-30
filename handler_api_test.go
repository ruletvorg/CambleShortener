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
