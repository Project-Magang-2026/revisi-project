package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"

	"backend-mitra-media/models"
	"backend-mitra-media/services"
)

type CustomerHandler struct {
	service *services.CustomerService
}

func NewCustomerHandler() *CustomerHandler {
	return &CustomerHandler{
		service: services.NewCustomerService(),
	}
}

// POST /api/customers/register - Registrasi dari web form
func (h *CustomerHandler) RegisterFromWebForm(c *fiber.Ctx) error {
	var req models.RegisterCustomerRequest

	contentType := c.Get("Content-Type")
	var err error
	if strings.Contains(contentType, "application/json") {
		err = c.BodyParser(&req)
	} else {
		body := string(c.Body())
		err = json.Unmarshal([]byte(body), &req)
	}

	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "Format data tidak valid: " + err.Error(),
		})
	}

	// Validasi
	if req.Nama == "" || req.NoHP == "" || req.Paket == "" || req.Koordinat == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "Semua field wajib diisi",
		})
	}

	// Parse koordinat
	koordinatParts := strings.Split(req.Koordinat, ",")
	if len(koordinatParts) != 2 {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "Format koordinat tidak valid",
		})
	}

	lat, err1 := strconv.ParseFloat(strings.TrimSpace(koordinatParts[0]), 64)
	lng, err2 := strconv.ParseFloat(strings.TrimSpace(koordinatParts[1]), 64)

	if err1 != nil || err2 != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "Koordinat tidak valid",
		})
	}

	_, _, price := parsePaketString(req.Paket)

	ctx := context.Background()
	id := fmt.Sprintf("REG-%d", time.Now().UnixNano())
	registrationCode, err := h.service.GenerateRegistrationCode(ctx)
	if err != nil {
		registrationCode = fmt.Sprintf("MMD-%s", time.Now().Format("200601-001"))
	}

	fullAddress := req.Alamat
	if req.DetailAlamat != "" {
		fullAddress = fullAddress + ", " + req.DetailAlamat
	}

	customer := models.Customer{
		ID:                  id,
		RegistrationCode:    registrationCode,
		FullName:            req.Nama,
		PhoneNumber:         req.NoHP,
		Address:             fullAddress,
		Latitude:            lat,
		Longitude:           lng,
		SelectedPackageId:   req.Paket,
		SelectedPackageName: req.Paket,
		PackagePrice:        price,
		Status:              models.StatusMenungguJadwal,
		PaymentStatus:       models.PaymentBelumBayar,
		CreatedAt:           time.Now(),
		UpdatedAt:           time.Now(),
	}

	err = h.service.RegisterCustomer(ctx, customer)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"status":  "error",
			"message": "Gagal menyimpan data: " + err.Error(),
		})
	}

	return c.Status(http.StatusCreated).JSON(fiber.Map{
		"status":        "success",
		"id_registrasi": registrationCode,
		"message":       "Pendaftaran berhasil",
	})
}

// GET /api/customers/register - Info endpoint
func (h *CustomerHandler) RegisterInfo(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"status":  "info",
		"message": "Endpoint ini menerima POST request untuk registrasi customer",
		"method":  "POST",
	})
}

// GET /api/customers/status/:code - Cek status berdasarkan kode registrasi
func (h *CustomerHandler) GetStatusByCode(c *fiber.Ctx) error {
	code := c.Params("code")
	ctx := context.Background()

	customer, err := h.service.GetCustomerByRegistrationCode(ctx, code)
	if err != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{
			"status":  "error",
			"message": "Kode registrasi tidak ditemukan",
		})
	}

	return c.JSON(fiber.Map{
		"status": "success",
		"data":   formatCustomerResponse(customer),
	})
}

// GET /api/customers/status-by-phone/:phone - Cek status berdasarkan nomor HP
func (h *CustomerHandler) GetStatusByPhone(c *fiber.Ctx) error {
	phone := c.Params("phone")
	ctx := context.Background()

	customer, err := h.service.GetCustomerByPhoneNumber(ctx, phone)
	if err != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{
			"status":  "error",
			"message": "Nomor HP tidak ditemukan",
		})
	}

	return c.JSON(fiber.Map{
		"status": "success",
		"data":   formatCustomerResponse(customer),
	})
}

// GET /api/admin/customers - Ambil semua customer (admin)
func (h *CustomerHandler) GetAllCustomers(c *fiber.Ctx) error {
	ctx := context.Background()
	customers, err := h.service.GetAllCustomers(ctx)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    customers,
		"count":   len(customers),
	})
}

// GET /api/admin/customers/:id - Ambil detail customer (admin)
func (h *CustomerHandler) GetCustomerById(c *fiber.Ctx) error {
	id := c.Params("id")
	ctx := context.Background()

	customer, err := h.service.GetCustomerById(ctx, id)
	if err != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{
			"success": false,
			"error":   "Customer tidak ditemukan",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    customer,
	})
}

// Helper: Format response customer untuk frontend
func formatCustomerResponse(customer *models.Customer) fiber.Map {
	scheduledDate := ""
	if !customer.ScheduledDate.IsZero() {
		scheduledDate = customer.ScheduledDate.Format("2006-01-02")
	}

	return fiber.Map{
		"id_registrasi":       customer.RegistrationCode,
		"nama":                customer.FullName,
		"no_hp":               customer.PhoneNumber,
		"paket":               customer.SelectedPackageName,
		"alamat":              customer.Address,
		"status":              customer.Status,
		"payment_status":      customer.PaymentStatus,
		"assigned_technician": customer.AssignedTechnician,
		"scheduled_date":      scheduledDate,
		"scheduled_time_slot": customer.ScheduledTimeSlot,
		"admin_feedback":      customer.AdminFeedback,
		"created_at":          customer.CreatedAt.Format("2006-01-02 15:04:05"),
	}
}

// PUT /api/admin/customers/:id/verify-payment - Verifikasi pembayaran
func (h *CustomerHandler) VerifyPayment(c *fiber.Ctx) error {
	id := c.Params("id")
	ctx := context.Background()

	var req struct {
		PaymentStatus     string `json:"paymentStatus"`
		PaymentMethod     string `json:"paymentMethod"`
		IsPackageVerified bool   `json:"isPackageVerified"`
		UpdatedPackage    string `json:"updatedPackage"`
		UpdatedPrice      int    `json:"updatedPrice"`
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request"})
	}

	updates := map[string]interface{}{
		"paymentStatus":     req.PaymentStatus,
		"paymentMethod":     req.PaymentMethod,
		"isPackageVerified": req.IsPackageVerified,
		"selectedPackage":   req.UpdatedPackage,
		"packagePrice":      req.UpdatedPrice,
	}

	if req.PaymentStatus == "sudahBayar" {
		updates["paymentDate"] = time.Now()
	}

	err := h.service.UpdateCustomerFields(ctx, id, updates)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"success": true, "message": "Pembayaran diverifikasi"})
}

// PUT /api/admin/customers/:id/schedule - Jadwalkan teknisi
func (h *CustomerHandler) ScheduleTechnician(c *fiber.Ctx) error {
	id := c.Params("id")
	ctx := context.Background()

	var req struct {
		ScheduledDate      string `json:"scheduledDate"`
		ScheduledTimeSlot  string `json:"scheduledTimeSlot"`
		AssignedTechnician string `json:"assignedTechnician"`
		AdminNotes         string `json:"adminNotes"`
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request"})
	}

	scheduledDate, _ := time.Parse("2006-01-02", req.ScheduledDate)

	updates := map[string]interface{}{
		"status":             models.StatusDijadwalkan,
		"scheduledDate":      scheduledDate,
		"scheduledTimeSlot":  req.ScheduledTimeSlot,
		"assignedTechnician": req.AssignedTechnician,
		"adminNotes":         req.AdminNotes,
		"needsRevision":      false,
	}

	err := h.service.UpdateCustomerFields(ctx, id, updates)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"success": true, "message": "Teknisi dijadwalkan"})
}

// PUT /api/technician/jobs/:id/start - Teknisi mulai instalasi
func (h *CustomerHandler) StartInstallation(c *fiber.Ctx) error {
	id := c.Params("id")
	ctx := context.Background()

	updates := map[string]interface{}{
		"status": models.StatusProgresInstalasi,
	}

	err := h.service.UpdateCustomerFields(ctx, id, updates)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"success": true, "message": "Instalasi dimulai"})
}

// PUT /api/technician/jobs/:id/submit-report - Submit laporan teknisi
func (h *CustomerHandler) SubmitTechnicianReport(c *fiber.Ctx) error {
	id := c.Params("id")
	ctx := context.Background()

	var req struct {
		ModemSerialNumber     string  `json:"modemSerialNumber"`
		OdpPortUsed           string  `json:"odpPortUsed"`
		OpticalAttenuationDbm float64 `json:"opticalAttenuationDbm"`
		InstallationPhotoUrl  string  `json:"installationPhotoUrl"`
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request"})
	}

	// Validasi redaman
	if req.OpticalAttenuationDbm < -25.5 || req.OpticalAttenuationDbm > -14.0 {
		return c.Status(400).JSON(fiber.Map{"error": "Redaman tidak memenuhi standar"})
	}

	updates := map[string]interface{}{
		"status":                models.StatusMenungguVerifikasi,
		"modemSerialNumber":     req.ModemSerialNumber,
		"odpPortUsed":           req.OdpPortUsed,
		"opticalAttenuationDbm": req.OpticalAttenuationDbm,
		"installationPhotoUrl":  req.InstallationPhotoUrl,
		"reportSubmittedAt":     time.Now(),
		"needsRevision":         false,
	}

	err := h.service.UpdateCustomerFields(ctx, id, updates)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"success": true, "message": "Laporan dikirim ke admin"})
}

// PUT /api/admin/customers/:id/approve - Admin approve laporan
func (h *CustomerHandler) ApproveReport(c *fiber.Ctx) error {
	id := c.Params("id")
	ctx := context.Background()

	var req struct {
		AdminFeedback string `json:"adminFeedback"`
	}
	c.BodyParser(&req)

	feedback := req.AdminFeedback
	if feedback == "" {
		feedback = "Laporan disetujui admin. Layanan aktif."
	}

	updates := map[string]interface{}{
		"status":        models.StatusSelesai,
		"adminFeedback": feedback,
		"needsRevision": false,
		"completedAt":   time.Now(),
	}

	err := h.service.UpdateCustomerFields(ctx, id, updates)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"success": true, "message": "Laporan disetujui"})
}

// PUT /api/admin/customers/:id/request-revision - Admin minta revisi
func (h *CustomerHandler) RequestRevision(c *fiber.Ctx) error {
	id := c.Params("id")
	ctx := context.Background()

	var req struct {
		RevisionReason string `json:"revisionReason"`
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request"})
	}

	updates := map[string]interface{}{
		"status":        models.StatusProgresInstalasi,
		"adminFeedback": req.RevisionReason,
		"needsRevision": true,
	}

	err := h.service.UpdateCustomerFields(ctx, id, updates)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"success": true, "message": "Laporan dikembalikan ke teknisi"})
}

// GET /api/technician/jobs/:technician - Ambil jobs teknisi tertentu
func (h *CustomerHandler) GetJobsForTechnician(c *fiber.Ctx) error {
	technician := c.Params("technician")
	ctx := context.Background()

	jobs, err := h.service.GetCustomersByTechnician(ctx, technician)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    jobs,
		"count":   len(jobs),
	})
}

// Helper: Parse "Paket 50 Mbps - Rp 275.000/bln"
func parsePaketString(paket string) (name string, speed int, price int) {
	name = paket
	speed = 0
	price = 0

	if strings.Contains(paket, "Mbps") {
		parts := strings.Split(paket, " ")
		for i, part := range parts {
			if strings.Contains(part, "Mbps") && i > 0 {
				if s, err := strconv.Atoi(parts[i-1]); err == nil {
					speed = s
				}
				break
			}
		}
	}

	if strings.Contains(paket, "Rp") {
		priceStart := strings.Index(paket, "Rp ")
		if priceStart != -1 {
			priceStr := paket[priceStart+3:]
			priceEnd := strings.Index(priceStr, "/")
			if priceEnd == -1 {
				priceEnd = len(priceStr)
			}
			priceStr = priceStr[:priceEnd]
			priceStr = strings.ReplaceAll(priceStr, ".", "")
			priceStr = strings.TrimSpace(priceStr)

			if p, err := strconv.Atoi(priceStr); err == nil {
				price = p
			}
		}
	}

	return name, speed, price
}

// PUT /api/admin/customers/:id/status - Update status customer
func (h *CustomerHandler) UpdateCustomerStatus(c *fiber.Ctx) error {
	id := c.Params("id")
	ctx := context.Background()

	var req struct {
		Status string `json:"status"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request"})
	}

	updates := map[string]interface{}{
		"status": req.Status,
	}

	err := h.service.UpdateCustomer(ctx, id, updates)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Status berhasil diupdate",
	})
}
