package services

import (
	"backend-mitra-media/config"
	"backend-mitra-media/models"
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"cloud.google.com/go/firestore"
	"google.golang.org/api/iterator"
)

type PackageService struct{}

func NewPackageService() *PackageService {
	return &PackageService{}
}

func formatThousands(n int) string {
	s := strconv.Itoa(n)
	if len(s) <= 3 {
		return s
	}
	var parts []string
	for len(s) > 3 {
		parts = append([]string{s[len(s)-3:]}, parts...)
		s = s[:len(s)-3]
	}
	if s != "" {
		parts = append([]string{s}, parts...)
	}
	return strings.Join(parts, ".")
}

func formatRupiahID(amount int) string {
	if amount < 0 {
		return fmt.Sprintf("-Rp %s", formatThousands(-amount))
	}
	return fmt.Sprintf("Rp %s", formatThousands(amount))
}

func enrichPackageFields(pkg *models.Package) {
	if pkg == nil {
		return
	}
	if pkg.SpeedMbps == 0 && pkg.Speed > 0 {
		pkg.SpeedMbps = pkg.Speed
	}
	if pkg.Speed == 0 && pkg.SpeedMbps > 0 {
		pkg.Speed = pkg.SpeedMbps
	}
	if pkg.SpeedLabel == "" {
		pkg.SpeedLabel = formatDefaultSpeedLabel(pkg.Speed)
	}
	if pkg.Features == nil {
		pkg.Features = []string{}
	}
	pkg.FormattedPrice = formatRupiahID(pkg.Price)
}

func sortPackages(packages []models.Package) {
	sort.Slice(packages, func(i, j int) bool {
		orderI := packages[i].SortOrder
		orderJ := packages[j].SortOrder
		if orderI > 0 && orderJ > 0 && orderI != orderJ {
			return orderI < orderJ
		}
		if packages[i].Speed != packages[j].Speed {
			return packages[i].Speed < packages[j].Speed
		}
		return packages[i].Price < packages[j].Price
	})
}

func (s *PackageService) GetPackageByID(id string, activeOnly bool) (*models.Package, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	doc, err := config.FirestoreClient.Collection("packages").Doc(id).Get(ctx)
	if err != nil {
		return nil, err
	}

	var pkg models.Package
	if err := doc.DataTo(&pkg); err != nil {
		return nil, err
	}

	if pkg.ID == "" {
		pkg.ID = doc.Ref.ID
	}
	enrichPackageFields(&pkg)

	if activeOnly && !pkg.IsActive {
		return nil, fmt.Errorf("paket tidak aktif")
	}

	return &pkg, nil
}

func (s *PackageService) GetPackageByName(name string, activeOnly bool) (*models.Package, error) {
	cleanName := strings.TrimSpace(name)
	if cleanName == "" {
		return nil, fmt.Errorf("nama paket kosong")
	}
	var pkgs []models.Package
	var err error
	if activeOnly {
		pkgs, err = s.GetActivePackages()
	} else {
		pkgs, err = s.GetAllPackages()
	}
	if err != nil {
		return nil, err
	}

	// ✅ LEVEL 1: Exact match (prioritas tertinggi)
	for _, pkg := range pkgs {
		if strings.EqualFold(pkg.ID, cleanName) || strings.EqualFold(pkg.Name, cleanName) {
			return &pkg, nil
		}
	}

	// ✅ LEVEL 2: Parse format frontend "Nama Paket (Speed) - Rp Harga/bln"
	//    Contoh: "Mi-Home 50 (50 Mbps) - Rp 250.000/bln" → "Mi-Home 50"
	parsedName := extractPackageName(cleanName)
	if parsedName != "" && parsedName != cleanName {
		for _, pkg := range pkgs {
			if strings.EqualFold(pkg.Name, parsedName) {
				return &pkg, nil
			}
		}
	}

	// ✅ LEVEL 3: Contains match (fallback terakhir)
	lowerInput := strings.ToLower(cleanName)
	for _, pkg := range pkgs {
		lowerPkgName := strings.ToLower(pkg.Name)
		if lowerPkgName != "" && strings.Contains(lowerInput, lowerPkgName) {
			return &pkg, nil
		}
	}

	return nil, fmt.Errorf("paket tidak ditemukan")
}

func extractPackageName(raw string) string {
	// Pola 1: "Nama (Speed) - Rp ..."
	if idx := strings.Index(raw, " ("); idx > 0 {
		return strings.TrimSpace(raw[:idx])
	}
	// Pola 2: "Nama - Rp ..."
	lower := strings.ToLower(raw)
	if idx := strings.Index(lower, " - rp"); idx > 0 {
		return strings.TrimSpace(raw[:idx])
	}
	// Pola 3: "Nama（Speed）..." (kurung siku full-width)
	if idx := strings.Index(raw, "（"); idx > 0 {
		return strings.TrimSpace(raw[:idx])
	}
	return ""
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
		enrichPackageFields(&pkg)

		if pkg.IsActive {
			packages = append(packages, pkg)
		}
	}

	sortPackages(packages)
	return packages, nil
}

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
		enrichPackageFields(&pkg)
		packages = append(packages, pkg)
	}

	sortPackages(packages)
	return packages, nil
}

// CREATE - Tambah paket baru
func (s *PackageService) CreatePackage(req models.CreatePackageRequest) (*models.Package, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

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
	isPopular := false
	if req.IsPopular != nil {
		isPopular = *req.IsPopular
	}
	isPromo := false
	if req.IsPromo != nil {
		isPromo = *req.IsPromo
	}
	sortOrder := speedVal
	if req.SortOrder != nil && *req.SortOrder > 0 {
		sortOrder = *req.SortOrder
	}

	features := req.Features
	if features == nil {
		features = []string{}
	}

	pkg := models.Package{
		ID:          id,
		Name:        req.Name,
		Speed:       speedVal,
		SpeedMbps:   speedVal,
		SpeedLabel:  speedLabel,
		Price:       req.Price,
		Description: req.Description,
		Features:    features,
		IsPopular:   isPopular,
		IsPromo:     isPromo,
		IsActive:    isActive,
		SortOrder:   sortOrder,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if _, err := config.FirestoreClient.Collection("packages").Doc(id).Set(ctx, pkg); err != nil {
		return nil, err
	}

	enrichPackageFields(&pkg)
	return &pkg, nil
}

// UPDATE - Perbarui paket
func (s *PackageService) UpdatePackage(id string, req models.CreatePackageRequest) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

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

	sortOrder := speedVal
	if req.SortOrder != nil && *req.SortOrder > 0 {
		sortOrder = *req.SortOrder
	}

	firestoreUpdates := []firestore.Update{
		{Path: "name", Value: req.Name},
		{Path: "speed", Value: speedVal},
		{Path: "speedMbps", Value: speedVal},
		{Path: "speedLabel", Value: speedLabel},
		{Path: "price", Value: req.Price},
		{Path: "description", Value: req.Description},
		{Path: "features", Value: features},
		{Path: "sortOrder", Value: sortOrder},
		{Path: "updatedAt", Value: time.Now()},
	}
	if req.IsPopular != nil {
		firestoreUpdates = append(firestoreUpdates, firestore.Update{
			Path:  "isPopular",
			Value: *req.IsPopular,
		})
	}
	if req.IsPromo != nil {
		firestoreUpdates = append(firestoreUpdates, firestore.Update{
			Path:  "isPromo",
			Value: *req.IsPromo,
		})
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
