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
