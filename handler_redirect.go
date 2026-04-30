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
	h.db.RecordClick(link.ID, referrer)

	http.Redirect(w, r, link.URL, http.StatusFound)
}
