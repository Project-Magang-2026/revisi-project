package services

import (
	"backend-mitra-media/config"
	"backend-mitra-media/models"
	"context"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type PosterService struct{}

func NewPosterService() *PosterService {
	return &PosterService{}
}

const (
	settingsCollection = "settings"
	posterDocID        = "promo_poster"
)

// GetPoster mengambil dokumen poster dari Firestore.
// Jika belum ada, kembalikan Poster kosong dengan isActive=false.
func (s *PosterService) GetPoster(ctx context.Context) (*models.Poster, error) {
	doc, err := config.FirestoreClient.
		Collection(settingsCollection).
		Doc(posterDocID).
		Get(ctx)
	if err != nil {
		if status.Code(err) == codes.NotFound {
			return &models.Poster{
				ImageURL: "",
				Title:    "",
				IsActive: false,
			}, nil
		}
		return nil, err
	}
	var poster models.Poster
	if err := doc.DataTo(&poster); err != nil {
		return nil, err
	}
	return &poster, nil
}

// SavePoster menyimpan / memperbarui dokumen poster.
func (s *PosterService) SavePoster(ctx context.Context, req models.SavePosterRequest, actor string) (*models.Poster, error) {
	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}

	now := time.Now()
	poster := models.Poster{
		ImageURL:  req.ImageURL,
		Title:     req.Title,
		IsActive:  isActive,
		UpdatedAt: now,
		UpdatedBy: actor,
	}

	_, err := config.FirestoreClient.
		Collection(settingsCollection).
		Doc(posterDocID).
		Set(ctx, poster)
	if err != nil {
		return nil, err
	}
	return &poster, nil
}

// DeletePoster menghapus dokumen poster dari Firestore.
func (s *PosterService) DeletePoster(ctx context.Context) error {
	_, err := config.FirestoreClient.
		Collection(settingsCollection).
		Doc(posterDocID).
		Delete(ctx)
	return err
}
