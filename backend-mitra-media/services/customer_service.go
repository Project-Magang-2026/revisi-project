package services

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"backend-mitra-media/config"
	"backend-mitra-media/models"

	"cloud.google.com/go/firestore"
)

type CustomerService struct{}

func NewCustomerService() *CustomerService {
	return &CustomerService{}
}

func (s *CustomerService) GenerateRegistrationCode(ctx context.Context) (string, error) {
	now := time.Now()
	prefix := fmt.Sprintf("MMD-%d%02d", now.Year(), now.Month())
	query := config.FirestoreClient.Collection("customers").
		Where("registrationCode", ">=", prefix).
		Where("registrationCode", "<", prefix+"~"). // ✅ '~' lebih aman dari 'Z'
		OrderBy("registrationCode", firestore.Desc).
		Limit(1)
	iter := query.Documents(ctx)
	defer iter.Stop()

	sequence := 1
	doc, err := iter.Next()
	if err == nil {
		var lastCustomer models.Customer
		if err := doc.DataTo(&lastCustomer); err == nil {
			code := lastCustomer.RegistrationCode
			// ✅ Parsing lebih aman: cari bagian setelah prefix+"-"
			expectedPrefix := prefix + "-"
			if strings.HasPrefix(code, expectedPrefix) {
				seqStr := strings.TrimPrefix(code, expectedPrefix)
				if lastSeq, parseErr := strconv.Atoi(seqStr); parseErr == nil {
					sequence = lastSeq + 1
				}
			}
		}
	}
	return fmt.Sprintf("%s-%03d", prefix, sequence), nil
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

// Ambil jobs untuk teknisi tertentu
func (s *CustomerService) GetCustomersByTechnician(ctx context.Context, technicianName string) ([]models.Customer, error) {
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

		if customer.AssignedTechnician != "" &&
			strings.Contains(strings.ToLower(customer.AssignedTechnician), strings.ToLower(technicianName)) {
			customers = append(customers, customer)
		}
	}

	if customers == nil {
		customers = []models.Customer{}
	}
	return customers, nil
}
