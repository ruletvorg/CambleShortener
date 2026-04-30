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
