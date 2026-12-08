package models

import "time"

type Package struct {
	ID             string    `json:"id" firestore:"id"`
	Name           string    `json:"name" firestore:"name"`
	Speed          int       `json:"speed" firestore:"speed"`
	SpeedMbps      int       `json:"speedMbps" firestore:"speedMbps"`
	SpeedLabel     string    `json:"speedLabel" firestore:"speedLabel"`
	Price          int       `json:"price" firestore:"price"`
	FormattedPrice string    `json:"formattedPrice,omitempty" firestore:"-"`
	Description    string    `json:"description" firestore:"description"`
	Features       []string  `json:"features" firestore:"features"`
	IsPopular      bool      `json:"isPopular" firestore:"isPopular"`
	IsPromo        bool      `json:"isPromo" firestore:"isPromo"`
	IsActive       bool      `json:"isActive" firestore:"isActive"`
	SortOrder      int       `json:"sortOrder" firestore:"sortOrder"`
	CreatedAt      time.Time `json:"createdAt" firestore:"createdAt"`
	UpdatedAt      time.Time `json:"updatedAt" firestore:"updatedAt"`
}

type CreatePackageRequest struct {
	Name        string      `json:"name"`
	Speed       interface{} `json:"speed"`
	SpeedMbps   interface{} `json:"speedMbps"`
	SpeedLabel  string      `json:"speedLabel"`
	Price       int         `json:"price"`
	Description string      `json:"description"`
	Features    []string    `json:"features"`
	IsPopular   *bool       `json:"isPopular"`
	IsPromo     *bool       `json:"isPromo"`
	IsActive    *bool       `json:"isActive"`
	SortOrder   *int        `json:"sortOrder"`
}

type UpdatePackageRequest = CreatePackageRequest
