package handlers

import (
	"backend-mitra-media/models"
	"backend-mitra-media/services"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
)

type CustomerHandler struct {
	service *services.CustomerService
}

func NewCustomerHandler() *CustomerHandler {
	return &CustomerHandler{
		service: services.NewCustomerService(),
	}
}

func sanitizeText(input string) string {
	trimmed := strings.TrimSpace(input)
	replacer := strings.NewReplacer("<", "", ">", "")
	return replacer.Replace(trimmed)
}

func normalizePhoneID(raw string) string {
	digits := regexp.MustCompile(`\D`).ReplaceAllString(strings.TrimSpace(raw), "")
	if strings.HasPrefix(digits, "628") {
		return "0" + digits[2:]
	}
	return digits
}

// POST /api/customers/register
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
			"status": "error", "message": "Format data tidak valid",
		})
	}

	req.Nama = sanitizeText(req.Nama)
	req.NoHP = normalizePhoneID(req.NoHP)
	req.Paket = sanitizeText(req.Paket)
	req.Alamat = sanitizeText(req.Alamat)
	req.DetailAlamat = sanitizeText(req.DetailAlamat)

	if len(req.Nama) < 3 || len(req.Nama) > 100 {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"status": "error", "message": "Nama harus 3-100 karakter",
		})
	}

	matched, _ := regexp.MatchString(`^08[0-9]{8,11}$`, req.NoHP)
	if !matched {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"status": "error", "message": "Format nomor HP tidak valid (harus 08xxx, 10-13 digit)",
		})
	}

	if req.Paket == "" || len(req.Paket) > 120 {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"status": "error", "message": "Paket layanan tidak valid",
		})
	}

	if len(req.Alamat) < 5 || len(req.Alamat) > 300 || len(req.DetailAlamat) > 200 {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"status": "error", "message": "Panjang alamat tidak valid (5-300 karakter)",
		})
	}

	koordinatParts := strings.Split(req.Koordinat, ",")
	if len(koordinatParts) != 2 {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"status": "error", "message": "Format koordinat tidak valid",
		})
	}

	lat, err1 := strconv.ParseFloat(strings.TrimSpace(koordinatParts[0]), 64)
	lng, err2 := strconv.ParseFloat(strings.TrimSpace(koordinatParts[1]), 64)
	if err1 != nil || err2 != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"status": "error", "message": "Koordinat tidak valid",
		})
	}

	if lat < -11.0 || lat > 6.0 || lng < 95.0 || lng > 141.0 {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"status": "error", "message": "Koordinat di luar wilayah Indonesia",
		})
	}

	_, _, price := parsePaketString(req.Paket)
	ctx, cancel := context.WithTimeout(c.UserContext(), 10*time.Second)
	defer cancel()

	id := fmt.Sprintf("REG-%d", time.Now().UnixNano())

	fullAddress := req.Alamat
	if req.DetailAlamat != "" {
		fullAddress = fullAddress + ", " + req.DetailAlamat
	}

	customer := models.Customer{
		ID:                  id,
		FullName:            req.Nama,
		PhoneNumber:         req.NoHP,
		Address:             fullAddress,
		Latitude:            lat,
		Longitude:           lng,
		SelectedPackageId:   req.Paket,
		SelectedPackageName: req.Paket,
		PackagePrice:        price,
		NearestOdpCode:      "ODP-MANUAL-CHECK",
		DistanceToOdpMeter:  0,
		Status:              models.StatusMenungguJadwal,
		PaymentStatus:       models.PaymentBelumBayar,
		IsPackageVerified:   false,
		NeedsRevision:       false,
		CreatedAt:           time.Now(),
		UpdatedAt:           time.Now(),
	}

	registrationCode, err := h.service.RegisterCustomerWithCode(ctx, &customer)
	if err != nil {
		log.Printf("[ERROR] RegisterCustomer: %v", err)
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"status": "error", "message": "Gagal menyimpan data pelanggan. Silakan coba lagi.",
		})
	}

	return c.Status(http.StatusCreated).JSON(fiber.Map{
		"status":        "success",
		"id_registrasi": registrationCode,
		"message":       "Pendaftaran berhasil",
	})
}

func (h *CustomerHandler) RegisterInfo(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"status":  "info",
		"message": "Endpoint ini menerima POST request untuk registrasi customer",
		"method":  "POST",
	})
}

func (h *CustomerHandler) GetStatusByCode(c *fiber.Ctx) error {
	code := strings.ToUpper(strings.TrimSpace(c.Params("code")))
	ctx := context.Background()
	customer, err := h.service.GetCustomerByRegistrationCode(ctx, code)
	if err != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{
			"status": "error", "message": "Kode registrasi tidak ditemukan",
		})
	}
	return c.JSON(fiber.Map{"status": "success", "data": formatCustomerResponse(customer)})
}

func (h *CustomerHandler) GetStatusByPhone(c *fiber.Ctx) error {
	phone := c.Params("phone")
	ctx := context.Background()
	customer, err := h.service.GetCustomerByPhoneNumber(ctx, phone)
	if err != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{
			"status": "error", "message": "Nomor HP tidak ditemukan",
		})
	}
	return c.JSON(fiber.Map{"status": "success", "data": formatCustomerResponse(customer)})
}

func (h *CustomerHandler) GetAllCustomers(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(c.UserContext(), 10*time.Second)
	defer cancel()

	customers, err := h.service.GetAllCustomers(ctx)
	if err != nil {
		log.Printf("[ERROR] GetAllCustomers: %v", err)
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"status": "error", "message": "Gagal mengambil data pelanggan. Silakan coba lagi.",
		})
	}

	return c.JSON(fiber.Map{"success": true, "data": customers, "count": len(customers)})
}

func (h *CustomerHandler) GetCustomerById(c *fiber.Ctx) error {
	id := c.Params("id")
	ctx := context.Background()
	customer, err := h.service.GetCustomerById(ctx, id)
	if err != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{
			"success": false, "error": "Customer tidak ditemukan",
		})
	}
	return c.JSON(fiber.Map{"success": true, "data": customer})
}

// PUT /api/admin/customers/:id/verify-payment
// PUT /api/admin/customers/:id/verify-payment
func (h *CustomerHandler) VerifyPayment(c *fiber.Ctx) error {
	id := strings.TrimSpace(c.Params("id"))
	ctx, cancel := context.WithTimeout(c.UserContext(), 10*time.Second)
	defer cancel()

	var req struct {
		PaymentStatus     string `json:"paymentStatus"`
		PaymentMethod     string `json:"paymentMethod"`
		IsPackageVerified bool   `json:"isPackageVerified"`
		UpdatedPackage    string `json:"updatedPackage"`
		UpdatedPrice      int    `json:"updatedPrice"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request"})
	}

	if req.PaymentStatus != string(models.PaymentBelumBayar) && req.PaymentStatus != string(models.PaymentSudahBayar) {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Status pembayaran tidak valid"})
	}

	updates := map[string]interface{}{
		"paymentStatus":     req.PaymentStatus,
		"paymentMethod":     sanitizeText(req.PaymentMethod),
		"isPackageVerified": req.IsPackageVerified,
	}
	if cleanPkg := sanitizeText(req.UpdatedPackage); cleanPkg != "" {
		updates["selectedPackageName"] = cleanPkg
		updates["selectedPackageId"] = cleanPkg
	}
	if req.UpdatedPrice > 0 {
		updates["packagePrice"] = req.UpdatedPrice
	}
	if req.PaymentStatus == "sudahBayar" {
		updates["paymentDate"] = time.Now()
	}

	if err := h.service.UpdateCustomerFields(ctx, id, updates); err != nil {
		log.Printf("[ERROR] VerifyPayment: %v", err) // ✅ Log ke server saja
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"status": "error", "message": "Gagal menyimpan data pelanggan. Silakan coba lagi.", // ✅ Pesan generic
		})
	}
	return c.JSON(fiber.Map{"success": true, "message": "Pembayaran diverifikasi"})
}

// PUT /api/admin/customers/:id/schedule
// PUT /api/admin/customers/:id/schedule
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
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request"})
	}

	// ✅ Validasi format tanggal YYYY-MM-DD
	scheduledDate, err := time.Parse("2006-01-02", req.ScheduledDate)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Format tanggal tidak valid. Gunakan format YYYY-MM-DD",
		})
	}

	// ✅ Validasi field wajib
	if req.ScheduledTimeSlot == "" || req.AssignedTechnician == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Jam pemasangan dan teknisi wajib diisi",
		})
	}

	updates := map[string]interface{}{
		"status":             models.StatusDijadwalkan,
		"scheduledDate":      scheduledDate,
		"scheduledTimeSlot":  req.ScheduledTimeSlot,
		"assignedTechnician": req.AssignedTechnician,
		"adminNotes":         req.AdminNotes,
		"needsRevision":      false,
	}
	if err := h.service.UpdateCustomerFields(ctx, id, updates); err != nil {
		log.Printf("[ERROR] ScheduleTechnician: %v", err) // ✅ Log ke server saja
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"status": "error", "message": "Gagal menyimpan data pelanggan. Silakan coba lagi.", // ✅ Pesan generic
		})
	}
	return c.JSON(fiber.Map{"success": true, "message": "Teknisi dijadwalkan"})
}

// PUT /api/technician/jobs/:id/start
func (h *CustomerHandler) StartInstallation(c *fiber.Ctx) error {
	id := c.Params("id")
	ctx := context.Background()
	updates := map[string]interface{}{
		"status": models.StatusProgresInstalasi,
	}
	if err := h.service.UpdateCustomerFields(ctx, id, updates); err != nil {
		log.Printf("[ERROR] StartInstallation: %v", err) // ✅ Log ke server saja
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"status": "error", "message": "Gagal menyimpan data pelanggan. Silakan coba lagi.", // ✅ Pesan generic
		})
	}
	return c.JSON(fiber.Map{"success": true, "message": "Instalasi dimulai"})
}

// PUT /api/technician/jobs/:id/submit-report
// PUT /api/technician/jobs/:id/submit-report
func (h *CustomerHandler) SubmitTechnicianReport(c *fiber.Ctx) error {
	id := strings.TrimSpace(c.Params("id"))
	ctx, cancel := context.WithTimeout(c.UserContext(), 10*time.Second)
	defer cancel()

	var req struct {
		ModemSerialNumber     string  `json:"modemSerialNumber"`
		OdpPortUsed           string  `json:"odpPortUsed"`
		OpticalAttenuationDbm float64 `json:"opticalAttenuationDbm"`
		InstallationPhotoUrl  string  `json:"installationPhotoUrl"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request"})
	}

	req.ModemSerialNumber = sanitizeText(req.ModemSerialNumber)
	req.OdpPortUsed = sanitizeText(req.OdpPortUsed)
	req.InstallationPhotoUrl = strings.TrimSpace(req.InstallationPhotoUrl)

	if req.ModemSerialNumber == "" || req.OdpPortUsed == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Serial number modem dan port ODP wajib diisi"})
	}

	if req.OpticalAttenuationDbm < -25.5 || req.OpticalAttenuationDbm > -14.0 {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Redaman tidak memenuhi standar"})
	}

	if req.InstallationPhotoUrl != "" &&
		!strings.HasPrefix(req.InstallationPhotoUrl, "https://") &&
		!strings.HasPrefix(req.InstallationPhotoUrl, "http://") {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "URL foto instalasi tidak valid"})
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

	if err := h.service.UpdateCustomerFields(ctx, id, updates); err != nil {
		log.Printf("[ERROR] SubmitTechnicianReport: %v", err) // ✅ Log ke server saja
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"status": "error", "message": "Gagal menyimpan data pelanggan. Silakan coba lagi.", // ✅ Pesan generic
		})
	}
	return c.JSON(fiber.Map{"success": true, "message": "Laporan dikirim ke admin"})
}

// PUT /api/admin/customers/:id/approve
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

	if err := h.service.UpdateCustomerFields(ctx, id, updates); err != nil {
		log.Printf("[ERROR] ApproveReport: %v", err) // ✅ Log ke server saja
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"status": "error", "message": "Gagal menyimpan data pelanggan. Silakan coba lagi.", // ✅ Pesan generic
		})
	}
	return c.JSON(fiber.Map{"success": true, "message": "Laporan disetujui"})
}

// PUT /api/admin/customers/:id/request-revision
func (h *CustomerHandler) RequestRevision(c *fiber.Ctx) error {
	id := c.Params("id")
	ctx := context.Background()

	var req struct {
		RevisionReason string `json:"revisionReason"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request"})
	}

	updates := map[string]interface{}{
		"status":        models.StatusProgresInstalasi,
		"adminFeedback": req.RevisionReason,
		"needsRevision": true,
	}

	if err := h.service.UpdateCustomerFields(ctx, id, updates); err != nil {
		log.Printf("[ERROR] RequestRevision: %v", err) // ✅ Log ke server saja
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"status": "error", "message": "Gagal menyimpan data pelanggan. Silakan coba lagi.", // ✅ Pesan generic
		})
	}
	return c.JSON(fiber.Map{"success": true, "message": "Laporan dikembalikan ke teknisi"})
}

// GET /api/technician/jobs/:technician
func (h *CustomerHandler) GetJobsForTechnician(c *fiber.Ctx) error {
	technician, err := url.PathUnescape(c.Params("technician"))
	if err != nil {
		technician = c.Params("technician")
	}
	ctx := context.Background()
	jobs, err := h.service.GetCustomersByTechnician(ctx, technician)
	if err != nil {
		log.Printf("[ERROR] GetJobsForTechnician: %v", err)
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"status": "error", "message": "Gagal mengambil data tugas teknisi.",
		})
	}
	return c.JSON(fiber.Map{"success": true, "data": jobs, "count": len(jobs)})
}

func formatCustomerResponse(customer *models.Customer) fiber.Map {
	formatDate := func(t time.Time) interface{} {
		if t.IsZero() {
			return nil
		}
		return t.Format(time.RFC3339)
	}

	return fiber.Map{
		"registrationCode":      customer.RegistrationCode,
		"fullName":              customer.FullName,
		"address":               customer.Address,
		"latitude":              customer.Latitude,
		"longitude":             customer.Longitude,
		"selectedPackageName":   customer.SelectedPackageName,
		"packagePrice":          customer.PackagePrice,
		"status":                customer.Status,
		"paymentStatus":         customer.PaymentStatus,
		"assignedTechnician":    customer.AssignedTechnician,
		"scheduledDate":         formatDate(customer.ScheduledDate),
		"scheduledTimeSlot":     customer.ScheduledTimeSlot,
		"odpPortUsed":           customer.OdpPortUsed,
		"opticalAttenuationDbm": customer.OpticalAttenuationDbm,
		"adminNotes":            customer.AdminNotes,
		"adminFeedback":         customer.AdminFeedback,
		"needsRevision":         customer.NeedsRevision,
		"completedAt":           formatDate(customer.CompletedAt),
		"createdAt":             formatDate(customer.CreatedAt),
		"updatedAt":             formatDate(customer.UpdatedAt),
	}
}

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
