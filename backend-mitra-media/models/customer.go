package models

import (
	"time"

	"cloud.google.com/go/firestore"
)

type CustomerStatus string

const (
	StatusMenungguJadwal     CustomerStatus = "menungguJadwal"
	StatusDijadwalkan        CustomerStatus = "dijadwalkan"
	StatusProgresInstalasi   CustomerStatus = "progresInstalasi"
	StatusMenungguVerifikasi CustomerStatus = "menungguVerifikasi"
	StatusSelesai            CustomerStatus = "selesai"
)

type PaymentStatus string

const (
	PaymentBelumBayar PaymentStatus = "belumBayar"
	PaymentSudahBayar PaymentStatus = "sudahBayar"
)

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

	// Smart Coverage
	NearestOdpCode     string  `json:"nearestOdpCode" firestore:"nearestOdpCode"`
	DistanceToOdpMeter float64 `json:"distanceToOdpMeter" firestore:"distanceToOdpMeter"`

	// Status
	Status        CustomerStatus `json:"status" firestore:"status"`
	PaymentStatus PaymentStatus  `json:"paymentStatus" firestore:"paymentStatus"`

	// Verifikasi Admin
	IsPackageVerified bool      `json:"isPackageVerified" firestore:"isPackageVerified"`
	PaymentMethod     string    `json:"paymentMethod,omitempty" firestore:"paymentMethod"`
	PaymentDate       time.Time `json:"paymentDate,omitempty" firestore:"paymentDate"`

	// Penjadwalan
	AssignedTechnician string    `json:"assignedTechnician,omitempty" firestore:"assignedTechnician"`
	ScheduledDate      time.Time `json:"scheduledDate,omitempty" firestore:"scheduledDate"`
	ScheduledTimeSlot  string    `json:"scheduledTimeSlot,omitempty" firestore:"scheduledTimeSlot"`
	AdminNotes         string    `json:"adminNotes,omitempty" firestore:"adminNotes"`

	// Eksekusi Teknis
	ModemSerialNumber     string    `json:"modemSerialNumber,omitempty" firestore:"modemSerialNumber"`
	OdpPortUsed           string    `json:"odpPortUsed,omitempty" firestore:"odpPortUsed"`
	OpticalAttenuationDbm float64   `json:"opticalAttenuationDbm,omitempty" firestore:"opticalAttenuationDbm"`
	InstallationPhotoUrl  string    `json:"installationPhotoUrl,omitempty" firestore:"installationPhotoUrl"`
	ReportSubmittedAt     time.Time `json:"reportSubmittedAt,omitempty" firestore:"reportSubmittedAt"`

	// Verifikasi Akhir
	AdminFeedback string    `json:"adminFeedback,omitempty" firestore:"adminFeedback"`
	NeedsRevision bool      `json:"needsRevision" firestore:"needsRevision"`
	CompletedAt   time.Time `json:"completedAt,omitempty" firestore:"completedAt"`

	CreatedAt time.Time `json:"createdAt" firestore:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt" firestore:"updatedAt"`
}

type RegisterCustomerRequest struct {
	Nama         string `json:"nama"`
	NoHP         string `json:"no_hp"`
	Paket        string `json:"paket"`
	Koordinat    string `json:"koordinat"`
	Alamat       string `json:"alamat"`
	DetailAlamat string `json:"detail_alamat"`
}

var _ = firestore.DocumentRef{}
