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
