package services

import (
	"backend-mitra-media/config"
	"backend-mitra-media/models"
	"context"
	"fmt"
	"sort"
	"time"

	"cloud.google.com/go/firestore"
	"google.golang.org/api/iterator"
)

type PackageService struct{}

func NewPackageService() *PackageService {
	return &PackageService{}
}

func formatDefaultSpeedLabel(speedMbps int) string {
	if speedMbps >= 1000 {
		gbps := float64(speedMbps) / 1000.0
		return fmt.Sprintf("%g Gbps", gbps)
	}
	if speedMbps > 0 {
		return fmt.Sprintf("%d Mbps", speedMbps)
	}
	return ""
}

// GET PUBLIC - Ambil hanya paket yang aktif untuk website pelanggan
func (s *PackageService) GetActivePackages() ([]models.Package, error) {
	ctx := context.Background()
	iter := config.FirestoreClient.Collection("packages").Documents(ctx)
	defer iter.Stop()

	packages := []models.Package{}
	for {
		doc, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, err
		}

		var pkg models.Package
		if err := doc.DataTo(&pkg); err != nil {
			continue
		}
		if pkg.ID == "" {
			pkg.ID = doc.Ref.ID
		}
		if pkg.SpeedLabel == "" {
			pkg.SpeedLabel = formatDefaultSpeedLabel(pkg.Speed)
		}
		if pkg.IsActive {
			packages = append(packages, pkg)
		}
	}

	sort.Slice(packages, func(i, j int) bool {
		if packages[i].Speed != packages[j].Speed {
			return packages[i].Speed < packages[j].Speed
		}
		return packages[i].Price < packages[j].Price
	})

	return packages, nil
}

// GET ADMIN - Ambil semua paket (aktif & nonaktif) untuk aplikasi admin
// GET ADMIN - Ambil semua paket (aktif & nonaktif) untuk aplikasi admin
func (s *PackageService) GetAllPackages() ([]models.Package, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	iter := config.FirestoreClient.Collection("packages").Documents(ctx)
	defer iter.Stop()

	packages := []models.Package{}
	for {
		doc, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, err
		}

		var pkg models.Package
		if err := doc.DataTo(&pkg); err != nil {
			continue
		}
		if pkg.ID == "" {
			pkg.ID = doc.Ref.ID
		}
		if pkg.SpeedLabel == "" {
			pkg.SpeedLabel = formatDefaultSpeedLabel(pkg.Speed)
		}
		packages = append(packages, pkg)
	}

	sort.Slice(packages, func(i, j int) bool {
		if packages[i].Speed != packages[j].Speed {
			return packages[i].Speed < packages[j].Speed
		}
		return packages[i].Price < packages[j].Price
	})

	return packages, nil
}

// CREATE - Tambah paket baru
func (s *PackageService) CreatePackage(req models.CreatePackageRequest) (*models.Package, error) {
	ctx := context.Background()
	id := fmt.Sprintf("PKG-%d", time.Now().UnixNano())

	speedVal, _ := req.Speed.(int)
	speedLabel := req.SpeedLabel
	if speedLabel == "" {
		speedLabel = formatDefaultSpeedLabel(speedVal)
	}

	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}
	
	features := req.Features
	if features == nil {
		features = []string{}
	}
	
	pkg := models.Package{
		ID:          id,
		Name:        req.Name,
		Speed:       speedVal,
		SpeedLabel:  speedLabel,
		Price:       req.Price,
		Description: req.Description,
		Features:    features,
		IsPopular:   req.IsPopular,
		IsPromo:     req.IsPromo,
		IsActive:    isActive,
		SortOrder:   speedVal,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	_, err := config.FirestoreClient.Collection("packages").Doc(id).Set(ctx, pkg)
	if err != nil {
		return nil, err
	}

	return &pkg, nil
}

// UPDATE - Perbarui paket
func (s *PackageService) UpdatePackage(id string, req models.CreatePackageRequest) error {
	ctx := context.Background()
	docRef := config.FirestoreClient.Collection("packages").Doc(id)

	speedVal, _ := req.Speed.(int)
	speedLabel := req.SpeedLabel
	if speedLabel == "" {
		speedLabel = formatDefaultSpeedLabel(speedVal)
	}
	features := req.Features
	if features == nil {
		features = []string{}
	}
	
	firestoreUpdates := []firestore.Update{
		{Path: "name", Value: req.Name},
		{Path: "speed", Value: speedVal},
		{Path: "speedLabel", Value: speedLabel},
		{Path: "price", Value: req.Price},
		{Path: "description", Value: req.Description},
		{Path: "features", Value: features},
		{Path: "isPopular", Value: req.IsPopular},
		{Path: "isPromo", Value: req.IsPromo},
		{Path: "sortOrder", Value: speedVal},
		{Path: "updatedAt", Value: time.Now()},
	}
	if req.IsActive != nil {
		firestoreUpdates = append(firestoreUpdates, firestore.Update{
			Path:  "isActive",
			Value: *req.IsActive,
		})
	}

	_, err := docRef.Update(ctx, firestoreUpdates)
	return err
}

// DELETE - Hapus paket secara permanen dari Firestore
func (s *PackageService) DeletePackage(id string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	docRef := config.FirestoreClient.Collection("packages").Doc(id)
	if _, err := docRef.Get(ctx); err != nil {
		return err
	}
	_, err := docRef.Delete(ctx)
	return err
}
