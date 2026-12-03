package services

import (
	"context"
	"fmt"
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
	if customer.ID == "" {
		customer.ID = doc.Ref.ID
	}
	return &customer, nil
}

func (s *CustomerService) GetCustomerByPhoneNumber(ctx context.Context, phone string) (*models.Customer, error) {
	variants := []string{phone}
	if strings.HasPrefix(phone, "08") {
		variants = append(variants, "62"+phone[1:], "+62"+phone[1:])
	}

	query := config.FirestoreClient.Collection("customers").
		Where("phoneNumber", "in", variants)
	iter := query.Documents(ctx)
	defer iter.Stop()

	var latest *models.Customer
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
		if customer.ID == "" {
			customer.ID = doc.Ref.ID
		}
		if latest == nil || customer.CreatedAt.After(latest.CreatedAt) {
			c := customer
			latest = &c
		}
	}

	if latest == nil {
		return nil, fmt.Errorf("nomor HP tidak ditemukan")
	}
	return latest, nil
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
	cleanName := strings.TrimSpace(technicianName)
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
		if customer.ID == "" {
			customer.ID = doc.Ref.ID
		}
		customers = append(customers, customer)
	}

	return customers, nil
}
