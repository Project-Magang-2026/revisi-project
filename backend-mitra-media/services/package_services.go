package services

import (
	"context"
	"fmt"
	"sort"
	"time"

	"backend-mitra-media/config"
	"backend-mitra-media/models"

	"cloud.google.com/go/firestore"
	"google.golang.org/api/iterator"
)

type PackageService struct{}

func NewPackageService() *PackageService {
	return &PackageService{}
}

// CREATE - Tambah paket baru
func (s *PackageService) CreatePackage(req models.CreatePackageRequest) (*models.Package, error) {
	ctx := context.Background()

	// Generate ID unik
	id := fmt.Sprintf("pkg_%d", time.Now().UnixNano())

	speedVal, _ := req.Speed.(int)
	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}

	pkg := models.Package{
		ID:          id,
		Name:        req.Name,
		Speed:       speedVal,
		Price:       req.Price,
		Description: req.Description,
		IsPopular:   req.IsPopular,
		IsActive:    isActive,
		SortOrder:   999,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	// Simpan ke Firestore
	_, err := config.FirestoreClient.Collection("packages").Doc(id).Set(ctx, pkg)
	if err != nil {
		return nil, fmt.Errorf("gagal simpan paket: %v", err)
	}

	return &pkg, nil
}

// READ - Ambil semua paket
// READ - Ambil semua paket
func (s *PackageService) GetAllPackages() ([]models.Package, error) {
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
		packages = append(packages, pkg)
	}

	return packages, nil
}

// READ - Ambil paket aktif saja (untuk frontend)
func (s *PackageService) GetActivePackages() ([]models.Package, error) {
	ctx := context.Background()

	query := config.FirestoreClient.Collection("packages").Where("isActive", "==", true)
	iter := query.Documents(ctx)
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
		packages = append(packages, pkg)
	}

	sort.Slice(packages, func(i, j int) bool {
		return packages[i].Speed < packages[j].Speed
	})

	return packages, nil
}

// UPDATE - Edit paket
func (s *PackageService) UpdatePackage(id string, req models.CreatePackageRequest) (*models.Package, error) {
	ctx := context.Background()

	docRef := config.FirestoreClient.Collection("packages").Doc(id)

	speedVal, _ := req.Speed.(int)
	firestoreUpdates := []firestore.Update{
		{Path: "name", Value: req.Name},
		{Path: "speed", Value: speedVal},
		{Path: "price", Value: req.Price},
		{Path: "description", Value: req.Description},
		{Path: "isPopular", Value: req.IsPopular},
		{Path: "updatedAt", Value: time.Now()},
	}
	if req.IsActive != nil {
		firestoreUpdates = append(firestoreUpdates, firestore.Update{
			Path:  "isActive",
			Value: *req.IsActive,
		})
	}

	_, err := docRef.Update(ctx, firestoreUpdates)

	if err != nil {
		return nil, fmt.Errorf("gagal update paket: %v", err)
	}

	// Ambil data terbaru
	doc, err := docRef.Get(ctx)
	if err != nil {
		return nil, err
	}

	var pkg models.Package
	doc.DataTo(&pkg)

	return &pkg, nil
}

// DELETE - Hapus paket (soft delete: set isActive = false)
func (s *PackageService) DeletePackage(id string) error {
	ctx := context.Background()

	_, err := config.FirestoreClient.Collection("packages").Doc(id).Update(ctx, []firestore.Update{
		{Path: "isActive", Value: false},
		{Path: "updatedAt", Value: time.Now()},
	})

	return err
}
