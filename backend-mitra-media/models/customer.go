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

type RevisionLog struct {
	Reason           string    `json:"reason" firestore:"reason"`
	PreviousPhotoUrl string    `json:"previousPhotoUrl,omitempty" firestore:"previousPhotoUrl,omitempty"`
	RequestedBy      string    `json:"requestedBy,omitempty" firestore:"requestedBy,omitempty"`
	RequestedAt      time.Time `json:"requestedAt" firestore:"requestedAt"`
}

type Customer struct {
	ID               string  `json:"id" firestore:"id"`
	RegistrationCode string  `json:"registrationCode" firestore:"registrationCode"`
	FullName         string  `json:"fullName" firestore:"fullName"`
	PhoneNumber      string  `json:"phoneNumber" firestore:"phoneNumber"`
	Address          string  `json:"address" firestore:"address"`
	DetailAlamat     string  `json:"detailAlamat,omitempty" firestore:"detailAlamat,omitempty"`
	Latitude         float64 `json:"latitude" firestore:"latitude"`
	Longitude        float64 `json:"longitude" firestore:"longitude"`

	// Package info
	SelectedPackageId   string `json:"selectedPackageId" firestore:"selectedPackageId"`
	SelectedPackageName string `json:"selectedPackageName" firestore:"selectedPackageName"`
	SelectedPackage     string `json:"selectedPackage,omitempty" firestore:"selectedPackage,omitempty"`
	PackagePrice        int    `json:"packagePrice" firestore:"packagePrice"`

	// Smart Coverage
	NearestOdpCode     string  `json:"nearestOdpCode" firestore:"nearestOdpCode"`
	DistanceToOdpMeter float64 `json:"distanceToOdpMeter" firestore:"distanceToOdpMeter"`

	// Status
	Status        CustomerStatus `json:"status" firestore:"status"`
	PaymentStatus PaymentStatus  `json:"paymentStatus" firestore:"paymentStatus"`

	// Verifikasi Admin & Audit Trail
	IsPackageVerified bool       `json:"isPackageVerified" firestore:"isPackageVerified"`
	VerifiedBy        string     `json:"verifiedBy,omitempty" firestore:"verifiedBy,omitempty"`
	PaymentMethod     string     `json:"paymentMethod,omitempty" firestore:"paymentMethod,omitempty"`
	PaymentDate       *time.Time `json:"paymentDate,omitempty" firestore:"paymentDate,omitempty"`

	// Penjadwalan & Audit Trail
	AssignedTechnician string     `json:"assignedTechnician,omitempty" firestore:"assignedTechnician,omitempty"`
	ScheduledDate      *time.Time `json:"scheduledDate,omitempty" firestore:"scheduledDate,omitempty"`
	ScheduledTimeSlot  string     `json:"scheduledTimeSlot,omitempty" firestore:"scheduledTimeSlot,omitempty"`
	ScheduledBy        string     `json:"scheduledBy,omitempty" firestore:"scheduledBy,omitempty"`
	AdminNotes         string     `json:"adminNotes,omitempty" firestore:"adminNotes,omitempty"`

	// Eksekusi Teknis
	ModemSerialNumber            string     `json:"modemSerialNumber,omitempty" firestore:"modemSerialNumber,omitempty"`
	OdpPortUsed                  string     `json:"odpPortUsed,omitempty" firestore:"odpPortUsed,omitempty"`
	OpticalAttenuationDbm        float64    `json:"opticalAttenuationDbm,omitempty" firestore:"opticalAttenuationDbm,omitempty"`
	InstallationPhotoUrl         string     `json:"installationPhotoUrl,omitempty" firestore:"installationPhotoUrl,omitempty"`
	PreviousInstallationPhotoUrl string     `json:"previousInstallationPhotoUrl,omitempty" firestore:"previousInstallationPhotoUrl,omitempty"`
	ReportSubmittedAt            *time.Time `json:"reportSubmittedAt,omitempty" firestore:"reportSubmittedAt,omitempty"`

	// Verifikasi Akhir, Revisi & Audit Trail
	AdminFeedback       string        `json:"adminFeedback,omitempty" firestore:"adminFeedback,omitempty"`
	RevisionReason      string        `json:"revisionReason,omitempty" firestore:"revisionReason,omitempty"`
	RevisionCount       int           `json:"revisionCount" firestore:"revisionCount"`
	RevisionHistory     []RevisionLog `json:"revisionHistory,omitempty" firestore:"revisionHistory,omitempty"`
	RevisionRequestedBy string        `json:"revisionRequestedBy,omitempty" firestore:"revisionRequestedBy,omitempty"`
	NeedsRevision       bool          `json:"needsRevision" firestore:"needsRevision"`
	ApprovedBy          string        `json:"approvedBy,omitempty" firestore:"approvedBy,omitempty"`
	CompletedAt         *time.Time    `json:"completedAt,omitempty" firestore:"completedAt,omitempty"`

	CreatedAt time.Time `json:"createdAt" firestore:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt" firestore:"updatedAt"`

	// Soft delete & Audit Trail
	// Soft delete & Audit Trail
	IsDeleted     bool       `json:"isDeleted" firestore:"isDeleted"`
	DeletedAt     *time.Time `json:"deletedAt,omitempty" firestore:"deletedAt,omitempty"`
	DeletedBy     string     `json:"deletedBy,omitempty" firestore:"deletedBy,omitempty"`
	DeletedReason string     `json:"deletedReason,omitempty" firestore:"deletedReason,omitempty"`
}

type RegisterCustomerRequest struct {
	Nama                string `json:"nama"`
	NoHP                string `json:"no_hp"`
	PaketID             string `json:"packageId"`
	Paket               string `json:"paket"`
	Koordinat           string `json:"koordinat"`
	Alamat              string `json:"alamat"`
	DetailAlamat        string `json:"detail_alamat"`
	TurnstileToken      string `json:"turnstileToken,omitempty"`
	CfTurnstileResponse string `json:"cf-turnstile-response,omitempty"`
}

var _ = firestore.DocumentRef{}
