package models

import (
	"time"

	"cloud.google.com/go/firestore"
)

// CustomerStatus enum
type CustomerStatus string

const (
	StatusMenungguJadwal     CustomerStatus = "menungguJadwal"
	StatusDijadwalkan        CustomerStatus = "dijadwalkan"
	StatusProgresInstalasi   CustomerStatus = "progresInstalasi"
	StatusMenungguVerifikasi CustomerStatus = "menungguVerifikasi"
	StatusSelesai            CustomerStatus = "selesai"
)

// PaymentStatus enum
type PaymentStatus string

const (
	PaymentBelumBayar PaymentStatus = "belumBayar"
	PaymentSudahBayar PaymentStatus = "sudahBayar"
)

// Customer model
type Customer struct {
	ID               string  `json:"id" firestore:"id"`
	RegistrationCode string  `json:"registrationCode" firestore:"registrationCode"`
	FullName         string  `json:"fullName" firestore:"fullName"`
	PhoneNumber      string  `json:"phoneNumber" firestore:"phoneNumber"`
	Address          string  `json:"address" firestore:"address"`
	Latitude         float64 `json:"latitude" firestore:"latitude"`
	Longitude        float64 `json:"longitude" firestore:"longitude"`

	// Package info
	SelectedPackageId   string `json:"selectedPackageId" firestore:"selectedPackageId"`
	SelectedPackageName string `json:"selectedPackageName" firestore:"selectedPackageName"`
	PackagePrice        int    `json:"packagePrice" firestore:"packagePrice"`

	// Status
	Status        CustomerStatus `json:"status" firestore:"status"`
	PaymentStatus PaymentStatus  `json:"paymentStatus" firestore:"paymentStatus"`

	// Penjadwalan (akan diisi admin)
	AssignedTechnician string    `json:"assignedTechnician,omitempty" firestore:"assignedTechnician"`
	ScheduledDate      time.Time `json:"scheduledDate,omitempty" firestore:"scheduledDate"`
	ScheduledTimeSlot  string    `json:"scheduledTimeSlot,omitempty" firestore:"scheduledTimeSlot"`

	// Feedback
	AdminFeedback string `json:"adminFeedback,omitempty" firestore:"adminFeedback"`

	// Timestamps
	CreatedAt time.Time `json:"createdAt" firestore:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt" firestore:"updatedAt"`
}

// RegisterCustomerRequest - Data dari web form
type RegisterCustomerRequest struct {
	Nama         string `json:"nama"`
	NoHP         string `json:"no_hp"`
	Paket        string `json:"paket"`
	Koordinat    string `json:"koordinat"`
	Alamat       string `json:"alamat"`
	DetailAlamat string `json:"detail_alamat"`
}

// Force import firestore agar tidak ada warning
var _ = firestore.DocumentRef{}
