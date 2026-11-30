package services

import (
	"context"
	"fmt"
	"strings" // ← TAMBAHKAN INI
	"time"

	"backend-mitra-media/config"
	"backend-mitra-media/models"

	"cloud.google.com/go/firestore"
)

type CustomerService struct{}

func NewCustomerService() *CustomerService {
	return &CustomerService{}
}

// GenerateRegistrationCode - Generate kode MMD-YYYYMM-XXX
func (s *CustomerService) GenerateRegistrationCode(ctx context.Context) (string, error) {
	now := time.Now()
	prefix := fmt.Sprintf("MMD-%d%02d", now.Year(), now.Month())

	query := config.FirestoreClient.Collection("customers").
		Where("registrationCode", ">=", prefix).
		Where("registrationCode", "<", prefix+"Z").
		OrderBy("registrationCode", firestore.Desc).
		Limit(1)

	iter := query.Documents(ctx)
	defer iter.Stop()

	doc, err := iter.Next()
	var sequence int = 1

	if err == nil {
		var lastCustomer models.Customer
		if err := doc.DataTo(&lastCustomer); err == nil {
			var lastSeq int
			fmt.Sscanf(lastCustomer.RegistrationCode[len(prefix)+1:], "%d", &lastSeq)
			sequence = lastSeq + 1
		}
	}

	return fmt.Sprintf("%s-%03d", prefix, sequence), nil
}

// RegisterCustomer - Simpan customer baru
func (s *CustomerService) RegisterCustomer(ctx context.Context, customer models.Customer) error {
	_, err := config.FirestoreClient.Collection("customers").Doc(customer.ID).Set(ctx, customer)
	return err
}

// GetAllCustomers - Ambil semua customer (admin)
func (s *CustomerService) GetAllCustomers(ctx context.Context) ([]models.Customer, error) {
	iter := config.FirestoreClient.Collection("customers").
		OrderBy("createdAt", firestore.Desc).
		Documents(ctx)
	defer iter.Stop()

	var customers []models.Customer
	for {
		doc, err := iter.Next()
		if err != nil {
			break
		}

		var customer models.Customer
		if err := doc.DataTo(&customer); err != nil {
			continue
		}
		customers = append(customers, customer)
	}

	return customers, nil
}

// GetCustomerById - Ambil detail customer
func (s *CustomerService) GetCustomerById(ctx context.Context, id string) (*models.Customer, error) {
	doc, err := config.FirestoreClient.Collection("customers").Doc(id).Get(ctx)
	if err != nil {
		return nil, err
	}

	var customer models.Customer
	if err := doc.DataTo(&customer); err != nil {
		return nil, err
	}

	return &customer, nil
}

// GetCustomerByRegistrationCode - Cari berdasarkan kode registrasi
func (s *CustomerService) GetCustomerByRegistrationCode(ctx context.Context, code string) (*models.Customer, error) {
	query := config.FirestoreClient.Collection("customers").
		Where("registrationCode", "==", code).
		Limit(1)

	iter := query.Documents(ctx)
	defer iter.Stop()

	doc, err := iter.Next()
	if err != nil {
		return nil, fmt.Errorf("kode registrasi tidak ditemukan")
	}

	var customer models.Customer
	if err := doc.DataTo(&customer); err != nil {
		return nil, err
	}

	return &customer, nil
}

// GetCustomerByPhoneNumber - Cari berdasarkan nomor HP
func (s *CustomerService) GetCustomerByPhoneNumber(ctx context.Context, phone string) (*models.Customer, error) {
	query := config.FirestoreClient.Collection("customers").
		Where("phoneNumber", "==", phone).
		Limit(1)

	iter := query.Documents(ctx)
	defer iter.Stop()

	doc, err := iter.Next()
	if err != nil {
		return nil, fmt.Errorf("nomor HP tidak ditemukan")
	}

	var customer models.Customer
	if err := doc.DataTo(&customer); err != nil {
		return nil, err
	}

	return &customer, nil
}

// UpdateCustomer - Update data customer (untuk workflow admin/teknisi)
func (s *CustomerService) UpdateCustomer(ctx context.Context, id string, updates map[string]interface{}) error {
	updates["updatedAt"] = time.Now()
	_, err := config.FirestoreClient.Collection("customers").Doc(id).Update(ctx, []firestore.Update{
		{Path: "status", Value: updates["status"]},
		{Path: "updatedAt", Value: updates["updatedAt"]},
	})
	// Jika ada field lain yang mau diupdate, bisa ditambahkan logikanya di sini
	return err
}

// UpdateCustomerFields - Update field-field tertentu pada customer
func (s *CustomerService) UpdateCustomerFields(ctx context.Context, id string, updates map[string]interface{}) error {
	updates["updatedAt"] = time.Now()

	// Convert map ke []firestore.Update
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

// GetCustomersByTechnician - Ambil jobs untuk teknisi tertentu
func (s *CustomerService) GetCustomersByTechnician(ctx context.Context, technicianName string) ([]models.Customer, error) {
	// Ambil semua customer dulu, lalu filter di Go (karena Firestore tidak support contains)
	iter := config.FirestoreClient.Collection("customers").
		OrderBy("createdAt", firestore.Desc).
		Documents(ctx)
	defer iter.Stop()

	var customers []models.Customer
	for {
		doc, err := iter.Next()
		if err != nil {
			break
		}
		var customer models.Customer
		if err := doc.DataTo(&customer); err != nil {
			continue
		}

		// Filter: cek apakah assignedTechnician mengandung nama teknisi
		if customer.AssignedTechnician != "" &&
			strings.Contains(strings.ToLower(customer.AssignedTechnician), strings.ToLower(technicianName)) {
			customers = append(customers, customer)
		}
	}

	// Return empty slice, bukan nil
	if customers == nil {
		customers = []models.Customer{}
	}

	return customers, nil
}
