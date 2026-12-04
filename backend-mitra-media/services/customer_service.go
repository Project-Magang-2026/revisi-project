package services

import (
	"context"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"backend-mitra-media/config"
	"backend-mitra-media/models"

	"cloud.google.com/go/firestore"
	"google.golang.org/api/iterator"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type CustomerService struct{}

func NewCustomerService() *CustomerService {
	return &CustomerService{}
}

func (s *CustomerService) RegisterCustomerWithCode(ctx context.Context, customer *models.Customer) (string, error) {
	now := time.Now()
	counterDocID := fmt.Sprintf("reg_%d%02d", now.Year(), now.Month())
	prefix := fmt.Sprintf("MMD-%d%02d", now.Year(), now.Month())

	err := config.FirestoreClient.RunTransaction(ctx, func(ctx context.Context, tx *firestore.Transaction) error {
		counterRef := config.FirestoreClient.Collection("counters").Doc(counterDocID)
		doc, err := tx.Get(counterRef)

		var sequence int64 = 1
		if err != nil {
			if status.Code(err) != codes.NotFound {
				return err
			}
		} else if val, err := doc.DataAt("lastSeq"); err == nil {
			if lastSeq, ok := val.(int64); ok {
				sequence = lastSeq + 1
			}
		}

		customer.RegistrationCode = fmt.Sprintf("%s-%03d", prefix, sequence)

		if err := tx.Set(counterRef, map[string]interface{}{
			"lastSeq":   sequence,
			"updatedAt": now,
		}, firestore.MergeAll); err != nil {
			return err
		}

		customerRef := config.FirestoreClient.Collection("customers").Doc(customer.ID)
		return tx.Set(customerRef, customer)
	})

	if err != nil {
		return "", err
	}
	return customer.RegistrationCode, nil
}

func (s *CustomerService) RegisterCustomer(ctx context.Context, customer models.Customer) error {
	_, err := config.FirestoreClient.Collection("customers").Doc(customer.ID).Set(ctx, customer)
	return err
}

func (s *CustomerService) GetAllCustomers(ctx context.Context) ([]models.Customer, error) {
	iter := config.FirestoreClient.Collection("customers").
		OrderBy("createdAt", firestore.Desc).
		Documents(ctx)
	defer iter.Stop()

	customers := []models.Customer{}
	for {
		doc, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, err
		}
		var customer models.Customer
		if err := doc.DataTo(&customer); err != nil {
			continue
		}

		if customer.IsDeleted {
			continue
		}

		if customer.ID == "" {
			customer.ID = doc.Ref.ID
		}

		customers = append(customers, customer)
	}
	return customers, nil
}

func (s *CustomerService) GetCustomerById(ctx context.Context, id string) (*models.Customer, error) {
	doc, err := config.FirestoreClient.Collection("customers").Doc(id).Get(ctx)
	if err != nil {
		return nil, err
	}
	var customer models.Customer
	if err := doc.DataTo(&customer); err != nil {
		return nil, err
	}
	if customer.ID == "" {
		customer.ID = doc.Ref.ID
	}
	return &customer, nil
}

func (s *CustomerService) GetCustomerByRegistrationCode(ctx context.Context, code string) (*models.Customer, error) {
	query := config.FirestoreClient.Collection("customers").
		Where("registrationCode", "==", strings.TrimSpace(code)).
		Limit(1)
	iter := query.Documents(ctx)
	defer iter.Stop()

	doc, err := iter.Next()
	if err == iterator.Done {
		return nil, fmt.Errorf("kode registrasi tidak ditemukan")
	}
	if err != nil {
		return nil, err
	}

	var customer models.Customer
	if err := doc.DataTo(&customer); err != nil {
		return nil, err
	}

	if customer.IsDeleted {
		return nil, fmt.Errorf("kode registrasi tidak ditemukan")
	}

	if customer.ID == "" {
		customer.ID = doc.Ref.ID
	}

	return &customer, nil
}

func (s *CustomerService) GetCustomerByPhoneNumber(ctx context.Context, phone string) (*models.Customer, error) {
	cleanPhone := strings.TrimSpace(phone)
	variants := []string{cleanPhone}
	if strings.HasPrefix(cleanPhone, "08") {
		variants = append(variants, "62"+cleanPhone[1:], "+62"+cleanPhone[1:])
	}

	query := config.FirestoreClient.Collection("customers").
		Where("phoneNumber", "in", variants)
	iter := query.Documents(ctx)
	defer iter.Stop()

	customers := []models.Customer{}
	for {
		doc, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, err
		}

		var customer models.Customer
		if err := doc.DataTo(&customer); err != nil {
			continue
		}

		if customer.IsDeleted {
			continue
		}

		if customer.ID == "" {
			customer.ID = doc.Ref.ID
		}

		customers = append(customers, customer)
	}

	if len(customers) == 0 {
		return nil, fmt.Errorf("nomor HP tidak ditemukan")
	}

	latest := customers[0]
	for i := 1; i < len(customers); i++ {
		if customers[i].CreatedAt.After(latest.CreatedAt) {
			latest = customers[i]
		}
	}

	return &latest, nil
}

// Update field-field tertentu
func (s *CustomerService) UpdateCustomerFields(ctx context.Context, id string, updates map[string]interface{}) error {
	updates["updatedAt"] = time.Now()

	var firestoreUpdates []firestore.Update
	for key, value := range updates {
		firestoreUpdates = append(firestoreUpdates, firestore.Update{
			Path:  key,
			Value: value,
		})
	}

	_, err := config.FirestoreClient.Collection("customers").Doc(id).Update(ctx, firestoreUpdates)
	return err
}

func (s *CustomerService) GetCustomersByTechnician(ctx context.Context, technicianName string) ([]models.Customer, error) {
	cleanName, ok := s.ResolveTechnicianTeam(ctx, technicianName)
	if !ok {
		cleanName = strings.TrimSpace(technicianName)
	}
	iter := config.FirestoreClient.Collection("customers").
		Where("assignedTechnician", "==", cleanName).
		Documents(ctx)
	defer iter.Stop()

	customers := []models.Customer{}
	for {
		doc, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, err
		}

		var customer models.Customer
		if err := doc.DataTo(&customer); err != nil {
			continue
		}

		if customer.IsDeleted {
			continue
		}

		if customer.ID == "" {
			customer.ID = doc.Ref.ID
		}

		customers = append(customers, customer)
	}

	sort.Slice(customers, func(i, j int) bool {
		return customers[i].CreatedAt.After(customers[j].CreatedAt)
	})

	return customers, nil
}

type odpLocation struct {
	Code      string  `firestore:"code"`
	Latitude  float64 `firestore:"latitude"`
	Longitude float64 `firestore:"longitude"`
	IsActive  bool    `firestore:"isActive"`
}

func haversineMeters(lat1, lon1, lat2, lon2 float64) float64 {
	const earthRadiusM = 6371000.0
	dLat := (lat2 - lat1) * math.Pi / 180.0
	dLon := (lon2 - lon1) * math.Pi / 180.0
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1*math.Pi/180.0)*math.Cos(lat2*math.Pi/180.0)*
			math.Sin(dLon/2)*math.Sin(dLon/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	return earthRadiusM * c
}

// FindNearestODP mencari ODP terdekat menggunakan rumus Haversine dari koleksi Firestore "odps"
// dengan fallback ke daftar ODP default jika koleksi kosong atau tidak dapat diakses.
func (s *CustomerService) FindNearestODP(ctx context.Context, lat, lng float64) (string, int) {
	defaultODPs := []odpLocation{
		{Code: "ODP-CKD-01", Latitude: -6.1972, Longitude: 106.3512, IsActive: true},
		{Code: "ODP-CKD-02", Latitude: -6.2015, Longitude: 106.3480, IsActive: true},
		{Code: "ODP-SRG-01", Latitude: -6.1103, Longitude: 106.1640, IsActive: true},
		{Code: "ODP-WRK-01", Latitude: -6.1850, Longitude: 106.2900, IsActive: true},
	}

	var candidates []odpLocation
	iter := config.FirestoreClient.Collection("odps").Documents(ctx)
	defer iter.Stop()
	for {
		doc, err := iter.Next()
		if err != nil {
			break
		}
		var o odpLocation
		if err := doc.DataTo(&o); err != nil {
			continue
		}
		if !o.IsActive || o.Code == "" {
			continue
		}
		candidates = append(candidates, o)
	}

	if len(candidates) == 0 {
		candidates = defaultODPs
	}

	bestCode := candidates[0].Code
	bestDist := haversineMeters(lat, lng, candidates[0].Latitude, candidates[0].Longitude)
	for _, o := range candidates[1:] {
		d := haversineMeters(lat, lng, o.Latitude, o.Longitude)
		if d < bestDist {
			bestDist = d
			bestCode = o.Code
		}
	}

	return bestCode, int(math.Round(bestDist))
}

// ResolveTechnicianTeam memvalidasi dan memetakan alias (mis. "tek_alpha", "Tim Alpha")
// ke nama tim kanonik dari tim standar dan koleksi Firestore "users".
func (s *CustomerService) ResolveTechnicianTeam(ctx context.Context, rawInput string) (string, bool) {
	trimmed := strings.TrimSpace(rawInput)
	if trimmed == "" {
		return "", false
	}
	lower := strings.ToLower(trimmed)

	aliases := map[string]string{
		"tek_alpha":              "Tim Alpha (Budi & Doni)",
		"tim alpha":              "Tim Alpha (Budi & Doni)",
		"alpha":                  "Tim Alpha (Budi & Doni)",
		"tim alpha (budi & doni)": "Tim Alpha (Budi & Doni)",
		"tek_beta":               "Tim Beta (Agus & Rian)",
		"tim beta":               "Tim Beta (Agus & Rian)",
		"beta":                   "Tim Beta (Agus & Rian)",
		"tim beta (agus & rian)":  "Tim Beta (Agus & Rian)",
		"tek_gamma":              "Tim Gamma (Eko & Fajar)",
		"tim gamma":              "Tim Gamma (Eko & Fajar)",
		"gamma":                  "Tim Gamma (Eko & Fajar)",
		"tim gamma (eko & fajar)": "Tim Gamma (Eko & Fajar)",
	}
	if canonical, ok := aliases[lower]; ok {
		return canonical, true
	}

	iter := config.FirestoreClient.Collection("users").
		Where("role", "==", string(models.RoleTechnician)).
		Where("isActive", "==", true).
		Documents(ctx)
	defer iter.Stop()

	for {
		doc, err := iter.Next()
		if err != nil {
			break
		}
		var u models.User
		if err := doc.DataTo(&u); err != nil {
			continue
		}
		team := strings.TrimSpace(u.TechnicianTeam)
		if team == "" {
			team = strings.TrimSpace(u.FullName)
		}
		if team == "" {
			continue
		}
		if strings.EqualFold(trimmed, team) ||
			strings.EqualFold(trimmed, u.Username) ||
			strings.EqualFold(trimmed, u.FullName) {
			return team, true
		}
	}

	return "", false
}
