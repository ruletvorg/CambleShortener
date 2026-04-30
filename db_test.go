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
