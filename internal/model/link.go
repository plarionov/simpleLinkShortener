package model

import "time"

type Link struct {
	ID          int       `json:"id" db:"id"`
	ShortCode   string    `json:"short_code" db:"short_code"`
	OriginalURL string    `json:"url" db:"original_url"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	Visits      int       `json:"visits" db:"visits"`
}

type CreateLinkRequest struct {
	OriginalURL string `json:"url"`
}

type CreateLinkResponse struct {
	ShortCode string `json:"short_code"`
}

type GetLinkResponse struct {
	URL    string `json:"url"`
	Visits int    `json:"visits"`
}

type GetLinkStatsResponse struct {
	ShortCode   string    `json:"short_code"`
	OriginalURL string    `json:"url"`
	CreatedAt   time.Time `json:"created_at"`
	Visits      int       `json:"visits"`
}
