package models

import "time"

// Poster adalah dokumen tunggal di collection "settings" dengan ID "promo_poster"
type Poster struct {
	ImageURL  string    `json:"imageUrl" firestore:"imageUrl"`
	Title     string    `json:"title" firestore:"title"`
	IsActive  bool      `json:"isActive" firestore:"isActive"`
	UpdatedAt time.Time `json:"updatedAt" firestore:"updatedAt"`
	UpdatedBy string    `json:"updatedBy,omitempty" firestore:"updatedBy,omitempty"`
}

type SavePosterRequest struct {
	ImageURL string `json:"imageUrl"`
	Title    string `json:"title"`
	IsActive *bool  `json:"isActive"`
}
