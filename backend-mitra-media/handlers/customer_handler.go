package handlers

import (
	"backend-mitra-media/models"
	"backend-mitra-media/services"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type CustomerHandler struct {
	service        *services.CustomerService
	packageService *services.PackageService
	notifService   *services.NotificationService
}

func NewCustomerHandler() *CustomerHandler {
	return &CustomerHandler{
		service:        services.NewCustomerService(),
		packageService: services.NewPackageService(),
		notifService:   services.NewNotificationService(),
	}
}

func (h *CustomerHandler) resolvePackageFromDB(rawInput string, fallbackPrice int, activeOnly bool) (string, string, int) {
	pkgID, pkgName, price := rawInput, rawInput, fallbackPrice
	var pkgs []models.Package
	var err error
	if activeOnly {
		pkgs, err = h.packageService.GetActivePackages()
	} else {
		pkgs, err = h.packageService.GetAllPackages()
	}
	if err != nil {
		return pkgID, pkgName, price
	}

	lowerInput := strings.ToLower(rawInput)
	for _, pkg := range pkgs {
		if strings.EqualFold(pkg.ID, rawInput) ||
			strings.EqualFold(pkg.Name, rawInput) ||
			strings.Contains(lowerInput, strings.ToLower(pkg.Name)) {
			pkgID = pkg.ID
			if strings.EqualFold(pkg.ID, rawInput) {
				pkgName = pkg.Name
			}
			if price <= 0 {
				price = pkg.Price
			}
			break
		}
	}
	return pkgID, pkgName, price
}

func handleCustomerUpdateError(c *fiber.Ctx, action string, err error) error {
	log.Printf("[ERROR] %s: %v", action, err)
	if status.Code(err) == codes.NotFound {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{
			"status":  "error",
			"success": false,
			"message": "Data pelanggan tidak ditemukan",
			"error":   "Data pelanggan tidak ditemukan",
		})
	}
	return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
		"status":  "error",
		"success": false,
		"message": "Gagal menyimpan data pelanggan. Silakan coba lagi.",
		"error":   "Gagal menyimpan data pelanggan. Silakan coba lagi.",
	})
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

func (h *CustomerHandler) getActiveCustomerOrError(ctx context.Context, c *fiber.Ctx, id string) (*models.Customer, error) {
	cust, err := h.service.GetCustomerById(ctx, id)
	if err != nil {
		return nil, handleCustomerUpdateError(c, "GetCustomerById", err)
	}
	if cust.IsDeleted {
		return nil, c.Status(http.StatusNotFound).JSON(fiber.Map{
			"status":  "error",
			"success": false,
			"message": "Data pelanggan tidak ditemukan atau sudah dihapus",
			"error":   "Data pelanggan tidak ditemukan atau sudah dihapus",
		})
	}
	return cust, nil
}

// getActorLabel mengambil identitas staf yang login dari context middleware
func getActorLabel(c *fiber.Ctx) string {
	name, _ := c.Locals("actorName").(string)
	username, _ := c.Locals("actorUsername").(string)
	if name != "" && username != "" {
		return fmt.Sprintf("%s (%s)", name, username)
	}
	if name != "" {
		return name
	}
	if username != "" {
		return username
	}
	return "system"
}

func cleanZeroTime(t *time.Time) *time.Time {
	if t == nil || t.IsZero() || t.Year() <= 1 {
		return nil
	}
	return t
}

func normalizeCustomerForResponse(cust *models.Customer) {
	if cust == nil {
		return
	}
	cust.PaymentDate = cleanZeroTime(cust.PaymentDate)
	cust.ScheduledDate = cleanZeroTime(cust.ScheduledDate)
	cust.ReportSubmittedAt = cleanZeroTime(cust.ReportSubmittedAt)
	cust.CompletedAt = cleanZeroTime(cust.CompletedAt)
	cust.DeletedAt = cleanZeroTime(cust.DeletedAt)

	if cust.SelectedPackage == "" && cust.SelectedPackageName != "" {
		cust.SelectedPackage = cust.SelectedPackageName
	}
	if cust.RevisionReason == "" && cust.NeedsRevision && cust.AdminFeedback != "" {
		cust.RevisionReason = cust.AdminFeedback
	}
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

	req.PaketID = strings.TrimSpace(req.PaketID)
	req.Paket = sanitizeText(req.Paket)

	if req.PaketID == "" && (req.Paket == "" || len(req.Paket) > 120) {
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
	if err1 != nil || err2 != nil || math.IsNaN(lat) || math.IsInf(lat, 0) || math.IsNaN(lng) || math.IsInf(lng, 0) {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"status": "error", "message": "Koordinat tidak valid",
		})
	}

	if lat < -11.0 || lat > 6.0 || lng < 95.0 || lng > 141.0 {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"status": "error", "message": "Koordinat di luar wilayah Indonesia",
		})
	}

	var selectedPkg *models.Package
	var pkgErr error

	if req.PaketID != "" {
		selectedPkg, pkgErr = h.packageService.GetPackageByID(req.PaketID, true)
	} else {
		selectedPkg, pkgErr = h.packageService.GetPackageByName(req.Paket, true)
	}

	if pkgErr != nil || selectedPkg == nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "Paket tidak valid atau tidak aktif",
		})
	}

	if selectedPkg.Price <= 0 {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "Paket tidak memiliki harga valid",
		})
	}

	selectedPkgID := selectedPkg.ID
	selectedPkgName := selectedPkg.Name
	price := selectedPkg.Price
	ctx, cancel := context.WithTimeout(c.UserContext(), 10*time.Second)
	defer cancel()

	id := fmt.Sprintf("REG-%d", time.Now().UnixNano())

	fullAddress := req.Alamat
	if req.DetailAlamat != "" {
		fullAddress = fullAddress + ", " + req.DetailAlamat
	}

	nearestODP, distMeter := h.service.FindNearestODP(ctx, lat, lng)

	customer := models.Customer{
		ID:                  id,
		FullName:            req.Nama,
		PhoneNumber:         req.NoHP,
		Address:             fullAddress,
		DetailAlamat:        req.DetailAlamat,
		Latitude:            lat,
		Longitude:           lng,
		SelectedPackageId:   selectedPkgID,
		SelectedPackageName: selectedPkgName,
		SelectedPackage:     selectedPkgName,
		PackagePrice:        price,
		NearestOdpCode:      nearestODP,
		DistanceToOdpMeter:  float64(distMeter),
		Status:              models.StatusMenungguJadwal,
		PaymentStatus:       models.PaymentBelumBayar,
		IsPackageVerified:   false,
		RevisionCount:       0,
		RevisionHistory:     []models.RevisionLog{},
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
	h.notifService.SendToTopic("role-admin", "📋 Pendaftar Baru",
		fmt.Sprintf("%s mendaftar paket %s", req.Nama, selectedPkgName),
		map[string]string{
			"type":       "new_registration",
			"role":       "admin",
			"customerId": id,
		})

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
	ctx, cancel := context.WithTimeout(c.UserContext(), 10*time.Second)
	defer cancel()

	customer, err := h.service.GetCustomerByRegistrationCode(ctx, code)
	if err != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{
			"status": "error", "message": "Kode registrasi tidak ditemukan",
		})
	}
	return c.JSON(fiber.Map{"status": "success", "data": formatCustomerResponse(customer)})
}

func (h *CustomerHandler) GetStatusByPhone(c *fiber.Ctx) error {
	rawPhone, err := url.PathUnescape(c.Params("phone"))
	if err != nil {
		rawPhone = c.Params("phone")
	}
	phone := normalizePhoneID(rawPhone)
	if phone == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"status": "error", "message": "Nomor HP tidak valid",
		})
	}
	ctx, cancel := context.WithTimeout(c.UserContext(), 10*time.Second)
	defer cancel()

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

	for i := range customers {
		normalizeCustomerForResponse(&customers[i])
	}

	return c.JSON(fiber.Map{"success": true, "data": customers, "count": len(customers)})
}

func (h *CustomerHandler) GetCustomerById(c *fiber.Ctx) error {
	id := strings.TrimSpace(c.Params("id"))
	ctx, cancel := context.WithTimeout(c.UserContext(), 10*time.Second)
	defer cancel()

	customer, err := h.service.GetCustomerById(ctx, id)
	if err != nil || customer.IsDeleted {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{
			"success": false, "error": "Customer tidak ditemukan",
		})
	}
	normalizeCustomerForResponse(customer)
	return c.JSON(fiber.Map{"success": true, "data": customer})
}

func parseFlexibleInt(raw interface{}) int {
	switch v := raw.(type) {
	case float64:
		return int(v)
	case int:
		return v
	case string:
		digits := regexp.MustCompile(`\D`).ReplaceAllString(v, "")
		if n, err := strconv.Atoi(digits); err == nil {
			return n
		}
	}
	return 0
}

// PUT /api/admin/customers/:id/verify-payment
func (h *CustomerHandler) VerifyPayment(c *fiber.Ctx) error {
	id := strings.TrimSpace(c.Params("id"))
	ctx, cancel := context.WithTimeout(c.UserContext(), 10*time.Second)
	defer cancel()

	var req struct {
		PaymentStatus       string `json:"paymentStatus"`
		PaymentMethod       string `json:"paymentMethod"`
		IsPackageVerified   *bool  `json:"isPackageVerified"`
		UpdatedPackageID    string `json:"updatedPackageId"`
		SelectedPackageID   string `json:"selectedPackageId"`
		UpdatedPackage      string `json:"updatedPackage"`
		SelectedPackageName string `json:"selectedPackageName"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request"})
	}

	rawPkg := strings.TrimSpace(req.UpdatedPackage)
	if rawPkg == "" {
		rawPkg = strings.TrimSpace(req.SelectedPackageName)
	}

	cleanPkg := sanitizeText(rawPkg)

	pkgID := strings.TrimSpace(req.UpdatedPackageID)
	if pkgID == "" {
		pkgID = strings.TrimSpace(req.SelectedPackageID)
	}

	rawStatus := strings.TrimSpace(req.PaymentStatus)
	normalizedStatus := ""

	switch rawStatus {
	case string(models.PaymentBelumBayar), "belum_bayar":
		normalizedStatus = string(models.PaymentBelumBayar)
	case string(models.PaymentSudahBayar), "sudah_bayar":
		normalizedStatus = string(models.PaymentSudahBayar)
	case "":
		if cleanPkg == "" && pkgID == "" {
			return c.Status(http.StatusBadRequest).JSON(fiber.Map{
				"error": "Status pembayaran atau paket baru wajib diisi",
			})
		}
	default:
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Status pembayaran tidak valid",
		})
	}

	updates := map[string]interface{}{
		"verifiedBy": getActorLabel(c),
	}

	if req.IsPackageVerified != nil {
		updates["isPackageVerified"] = *req.IsPackageVerified
	}

	if normalizedStatus != "" {
		updates["paymentStatus"] = normalizedStatus
	}

	if cleanMethod := sanitizeText(req.PaymentMethod); cleanMethod != "" {
		updates["paymentMethod"] = cleanMethod
	}

	if pkgID != "" {
		pkg, err := h.packageService.GetPackageByID(pkgID, false)
		if err != nil {
			return c.Status(http.StatusBadRequest).JSON(fiber.Map{
				"error": "Paket tidak valid atau tidak ditemukan",
			})
		}

		updates["selectedPackageId"] = pkg.ID
		updates["selectedPackageName"] = pkg.Name
		updates["selectedPackage"] = pkg.Name
		updates["packagePrice"] = pkg.Price
	} else if cleanPkg != "" {
		pkg, err := h.packageService.GetPackageByName(cleanPkg, false)
		if err != nil {
			return c.Status(http.StatusBadRequest).JSON(fiber.Map{
				"error": "Paket tidak valid atau tidak ditemukan",
			})
		}

		updates["selectedPackageId"] = pkg.ID
		updates["selectedPackageName"] = pkg.Name
		updates["selectedPackage"] = pkg.Name
		updates["packagePrice"] = pkg.Price
	}

	if _, respErr := h.getActiveCustomerOrError(ctx, c, id); respErr != nil {
		return respErr
	}

	if normalizedStatus == string(models.PaymentSudahBayar) {
		now := time.Now()
		updates["paymentDate"] = &now
	} else if normalizedStatus == string(models.PaymentBelumBayar) {
		updates["paymentDate"] = nil
		updates["paymentMethod"] = ""
	}

	if err := h.service.UpdateCustomerFields(ctx, id, updates); err != nil {
		return handleCustomerUpdateError(c, "VerifyPayment", err)
	}

	if req.IsPackageVerified != nil && *req.IsPackageVerified {
		cust, _ := h.service.GetCustomerById(ctx, id)
		if cust != nil {
			h.notifService.SendToTopic("role-leader", "✅ Pendaftaran Di-ACC",
				fmt.Sprintf("%s siap untuk dijadwalkan teknisi", cust.FullName),
				map[string]string{
					"type":       "ready_schedule",
					"role":       "leader",
					"customerId": id,
				})
		}
	}

	return c.JSON(fiber.Map{"success": true, "message": "Data paket dan pembayaran diperbarui"})
}

// PUT /api/admin/customers/:id/schedule
// PUT /api/admin/customers/:id/schedule
func (h *CustomerHandler) ScheduleTechnician(c *fiber.Ctx) error {
	id := strings.TrimSpace(c.Params("id"))
	if id == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "ID customer tidak valid"})
	}
	ctx, cancel := context.WithTimeout(c.UserContext(), 10*time.Second)
	defer cancel()
	var req struct {
		ScheduledDate      string `json:"scheduledDate"`
		ScheduledTimeSlot  string `json:"scheduledTimeSlot"`
		AssignedTechnician string `json:"assignedTechnician"`
		AdminNotes         string `json:"adminNotes"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request"})
	}
	scheduledDate, err := time.Parse("2006-01-02", strings.TrimSpace(req.ScheduledDate))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Format tanggal tidak valid. Gunakan format YYYY-MM-DD",
		})
	}
	req.ScheduledTimeSlot = sanitizeText(req.ScheduledTimeSlot)
	req.AssignedTechnician = sanitizeText(req.AssignedTechnician)
	req.AdminNotes = sanitizeText(req.AdminNotes)
	if req.ScheduledTimeSlot == "" || req.AssignedTechnician == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Jam pemasangan dan teknisi wajib diisi",
		})
	}
	existing, respErr := h.getActiveCustomerOrError(ctx, c, id)
	if respErr != nil {
		return respErr
	}
	if !existing.IsPackageVerified {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "Pelanggan belum di-ACC oleh Admin",
		})
	}
	if existing.Status != models.StatusMenungguJadwal && existing.Status != models.StatusDijadwalkan {
		return c.Status(http.StatusConflict).JSON(fiber.Map{
			"success": false,
			"error":   "Jadwal hanya dapat diatur saat status menungguJadwal atau dijadwalkan",
		})
	}
	canonicalNames, ok := h.service.ResolveTechnicianNames(ctx, req.AssignedTechnician)
	if !ok {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "Satu atau lebih teknisi tidak terdaftar/aktif di sistem",
		})
	}
	updates := map[string]interface{}{
		"status":             models.StatusDijadwalkan,
		"scheduledDate":      &scheduledDate,
		"scheduledTimeSlot":  req.ScheduledTimeSlot,
		"assignedTechnician": canonicalNames,
		"scheduledBy":        getActorLabel(c),
		"adminNotes":         req.AdminNotes,
		"needsRevision":      false,
	}
	if err := h.service.UpdateCustomerFields(ctx, id, updates); err != nil {
		return handleCustomerUpdateError(c, "ScheduleTechnician", err)
	}
	topics := services.GetTechnicianTopics(canonicalNames)
	cust, _ := h.service.GetCustomerById(ctx, id)
	if cust != nil {
		for _, topic := range topics {
			h.notifService.SendToTopic(topic, "📋🛠️ Tugas Instalasi Baru",
				fmt.Sprintf("Jadwal %s pada %s %s", cust.FullName, req.ScheduledDate, req.ScheduledTimeSlot),
				map[string]string{
					"type":               "new_job",
					"role":               "technician",
					"customerId":         id,
					"assignedTechnician": canonicalNames,
				})
		}
	}
	return c.JSON(fiber.Map{"success": true, "message": "Teknisi dijadwalkan"})
}

// PUT /api/technician/jobs/:id/start
// PUT /api/technician/jobs/:id/start
func (h *CustomerHandler) StartInstallation(c *fiber.Ctx) error {
	id := strings.TrimSpace(c.Params("id"))
	if id == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "ID customer tidak valid"})
	}
	ctx, cancel := context.WithTimeout(c.UserContext(), 10*time.Second)
	defer cancel()
	existing, respErr := h.getActiveCustomerOrError(ctx, c, id)
	if respErr != nil {
		return respErr
	}
	if existing.Status != models.StatusDijadwalkan {
		return c.Status(http.StatusConflict).JSON(fiber.Map{
			"success": false,
			"error":   "Instalasi hanya bisa dimulai dari status dijadwalkan",
		})
	}
	if claims, ok := c.Locals("userClaims").(*services.AuthClaims); ok && claims.Role == models.RoleTechnician {
		myFullName := strings.ToLower(strings.TrimSpace(claims.FullName))
		myUsername := strings.ToLower(strings.TrimSpace(claims.Username))
		assignedRaw := strings.ToLower(strings.TrimSpace(existing.AssignedTechnician))
		assignedParts := strings.Split(assignedRaw, ",")
		authorized := false
		for _, part := range assignedParts {
			trimmed := strings.TrimSpace(part)
			if trimmed == "" {
				continue
			}
			if trimmed == myFullName || trimmed == myUsername ||
				strings.Contains(trimmed, myFullName) || strings.Contains(myFullName, trimmed) {
				authorized = true
				break
			}
		}
		if !authorized && assignedRaw != "" {
			return c.Status(http.StatusForbidden).JSON(fiber.Map{
				"success": false,
				"error":   "Tugas ini bukan milik Anda",
			})
		}
	}
	updates := map[string]interface{}{
		"status": models.StatusProgresInstalasi,
	}
	if err := h.service.UpdateCustomerFields(ctx, id, updates); err != nil {
		return handleCustomerUpdateError(c, "StartInstallation", err)
	}
	return c.JSON(fiber.Map{"success": true, "message": "Instalasi dimulai"})
}

// PUT /api/technician/jobs/:id/submit-report
// PUT /api/technician/jobs/:id/submit-report
func (h *CustomerHandler) SubmitTechnicianReport(c *fiber.Ctx) error {
	id := strings.TrimSpace(c.Params("id"))
	if id == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "ID customer tidak valid"})
	}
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
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Serial number modem dan port ODP wajib diisi",
		})
	}
	if req.OdpPortUsed == "-" || len(req.OdpPortUsed) < 3 || len(req.OdpPortUsed) > 80 {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Port ODP tidak valid. Isi contoh: ODP-MMD-PST-01 / Port 3",
		})
	}
	if req.OpticalAttenuationDbm < -25.5 || req.OpticalAttenuationDbm > -14.0 {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Redaman tidak memenuhi standar"})
	}
	if req.InstallationPhotoUrl == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Foto instalasi wajib dilampirkan",
		})
	}
	isHTTPURL := strings.HasPrefix(req.InstallationPhotoUrl, "https://") ||
		strings.HasPrefix(req.InstallationPhotoUrl, "http://")
	isBase64Image := strings.HasPrefix(req.InstallationPhotoUrl, "data:image/jpeg;base64,") ||
		strings.HasPrefix(req.InstallationPhotoUrl, "data:image/jpg;base64,") ||
		strings.HasPrefix(req.InstallationPhotoUrl, "data:image/png;base64,") ||
		strings.HasPrefix(req.InstallationPhotoUrl, "data:image/webp;base64,")
	if !isHTTPURL && !isBase64Image {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Format foto instalasi tidak valid. Gunakan URL http/https atau gambar Base64 yang valid.",
		})
	}
	if isBase64Image && len(req.InstallationPhotoUrl) > 900000 {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Ukuran foto Base64 terlalu besar untuk disimpan langsung. Gunakan upload file foto.",
		})
	}
	existing, respErr := h.getActiveCustomerOrError(ctx, c, id)
	if respErr != nil {
		return respErr
	}
	if existing.Status != models.StatusProgresInstalasi {
		return c.Status(http.StatusConflict).JSON(fiber.Map{
			"success": false,
			"error":   "Laporan hanya dapat dikirim saat status progresInstalasi",
		})
	}
	if claims, ok := c.Locals("userClaims").(*services.AuthClaims); ok && claims.Role == models.RoleTechnician {
		myFullName := strings.ToLower(strings.TrimSpace(claims.FullName))
		myUsername := strings.ToLower(strings.TrimSpace(claims.Username))
		assignedRaw := strings.ToLower(strings.TrimSpace(existing.AssignedTechnician))
		assignedParts := strings.Split(assignedRaw, ",")
		authorized := false
		for _, part := range assignedParts {
			trimmed := strings.TrimSpace(part)
			if trimmed == "" {
				continue
			}
			if trimmed == myFullName || trimmed == myUsername ||
				strings.Contains(trimmed, myFullName) || strings.Contains(myFullName, trimmed) {
				authorized = true
				break
			}
		}
		if !authorized && assignedRaw != "" {
			return c.Status(http.StatusForbidden).JSON(fiber.Map{
				"success": false,
				"error":   "Tugas ini bukan milik Anda",
			})
		}
	}
	if existing.NeedsRevision &&
		existing.PreviousInstallationPhotoUrl != "" &&
		req.InstallationPhotoUrl == existing.PreviousInstallationPhotoUrl {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Tugas berstatus revisi: wajib melampirkan foto bukti baru yang berbeda dari foto sebelumnya",
		})
	}
	now := time.Now()
	updates := map[string]interface{}{
		"status":                models.StatusMenungguVerifikasi,
		"modemSerialNumber":     req.ModemSerialNumber,
		"odpPortUsed":           req.OdpPortUsed,
		"opticalAttenuationDbm": req.OpticalAttenuationDbm,
		"installationPhotoUrl":  req.InstallationPhotoUrl,
		"reportSubmittedAt":     &now,
		"revisionReason":        "",
		"needsRevision":         false,
	}
	if err := h.service.UpdateCustomerFields(ctx, id, updates); err != nil {
		return handleCustomerUpdateError(c, "SubmitTechnicianReport", err)
	}
	h.notifService.SendToTopic("role-leader", "📋📸 Laporan Instalasi Masuk",
		fmt.Sprintf("%s telah menyelesaikan instalasi, perlu verifikasi SOP", existing.FullName),
		map[string]string{
			"type":       "verify_report",
			"role":       "leader",
			"customerId": id,
		})
	return c.JSON(fiber.Map{"success": true, "message": "Laporan dikirim ke admin"})
}

// PUT /api/admin/customers/:id/approve
func (h *CustomerHandler) ApproveReport(c *fiber.Ctx) error {
	id := strings.TrimSpace(c.Params("id"))
	if id == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "ID customer tidak valid"})
	}
	ctx, cancel := context.WithTimeout(c.UserContext(), 10*time.Second)
	defer cancel()
	var req struct {
		AdminFeedback string `json:"adminFeedback"`
	}
	_ = c.BodyParser(&req)
	feedback := sanitizeText(req.AdminFeedback)
	if feedback == "" {
		feedback = "Laporan disetujui admin. Layanan aktif."
	}
	existing, respErr := h.getActiveCustomerOrError(ctx, c, id)
	if respErr != nil {
		return respErr
	}
	if existing.Status != models.StatusMenungguVerifikasi {
		return c.Status(http.StatusConflict).JSON(fiber.Map{
			"success": false,
			"error":   "Laporan hanya dapat disetujui saat status menungguVerifikasi",
		})
	}
	now := time.Now()
	updates := map[string]interface{}{
		"status":         models.StatusSelesai,
		"adminFeedback":  feedback,
		"revisionReason": "",
		"needsRevision":  false,
		"approvedBy":     getActorLabel(c),
		"completedAt":    &now,
	}
	if err := h.service.UpdateCustomerFields(ctx, id, updates); err != nil {
		return handleCustomerUpdateError(c, "ApproveReport", err)
	}
	topics := services.GetTechnicianTopics(existing.AssignedTechnician)
	for _, topic := range topics {
		h.notifService.SendToTopic(topic, "✅ Instalasi Disetujui",
			fmt.Sprintf("Laporan %s telah disetujui. Layanan aktif!", existing.FullName),
			map[string]string{
				"type":               "job_approved",
				"role":               "technician",
				"customerId":         id,
				"assignedTechnician": existing.AssignedTechnician,
			})
	}
	return c.JSON(fiber.Map{"success": true, "message": "Laporan disetujui"})
}

// PUT /api/admin/customers/:id/request-revision
// PUT /api/admin/customers/:id/request-revision
func (h *CustomerHandler) RequestRevision(c *fiber.Ctx) error {
	id := strings.TrimSpace(c.Params("id"))
	if id == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "ID customer tidak valid"})
	}
	ctx, cancel := context.WithTimeout(c.UserContext(), 10*time.Second)
	defer cancel()
	var req struct {
		RevisionReason string `json:"revisionReason"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request"})
	}
	reason := sanitizeText(req.RevisionReason)
	if reason == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Alasan revisi wajib diisi"})
	}
	existing, respErr := h.getActiveCustomerOrError(ctx, c, id)
	if respErr != nil {
		return respErr
	}
	if existing.Status != models.StatusMenungguVerifikasi {
		return c.Status(http.StatusConflict).JSON(fiber.Map{
			"success": false,
			"error":   "Revisi hanya dapat diminta saat status menungguVerifikasi",
		})
	}
	actor := getActorLabel(c)
	revisionCount := existing.RevisionCount + 1
	history := append(existing.RevisionHistory, models.RevisionLog{
		Reason:           reason,
		PreviousPhotoUrl: existing.InstallationPhotoUrl,
		RequestedBy:      actor,
		RequestedAt:      time.Now(),
	})
	updates := map[string]interface{}{
		"status":                       models.StatusProgresInstalasi,
		"adminFeedback":                reason,
		"revisionReason":               reason,
		"revisionCount":                revisionCount,
		"revisionHistory":              history,
		"revisionRequestedBy":          actor,
		"previousInstallationPhotoUrl": existing.InstallationPhotoUrl,
		"needsRevision":                true,
	}
	if err := h.service.UpdateCustomerFields(ctx, id, updates); err != nil {
		return handleCustomerUpdateError(c, "RequestRevision", err)
	}
	topics := services.GetTechnicianTopics(existing.AssignedTechnician)
	for _, topic := range topics {
		h.notifService.SendToTopic(topic, "⚠️📸 Laporan Perlu Revisi",
			fmt.Sprintf("Laporan %s dikembalikan. Alasan: %s", existing.FullName, reason),
			map[string]string{
				"type":               "revision_needed",
				"role":               "technician",
				"customerId":         id,
				"assignedTechnician": existing.AssignedTechnician,
			})
	}
	return c.JSON(fiber.Map{"success": true, "message": "Laporan dikembalikan ke teknisi"})
}

// DELETE /api/admin/customers/:id
func (h *CustomerHandler) DeleteCustomer(c *fiber.Ctx) error {
	id := strings.TrimSpace(c.Params("id"))
	if id == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "ID customer tidak valid",
		})
	}

	ctx, cancel := context.WithTimeout(c.UserContext(), 10*time.Second)
	defer cancel()

	now := time.Now()
	updates := map[string]interface{}{
		"isDeleted":     true,
		"deletedAt":     &now,
		"deletedBy":     getActorLabel(c),
		"deletedReason": "rejected_or_deleted_by_admin",
	}

	if err := h.service.UpdateCustomerFields(ctx, id, updates); err != nil {
		return handleCustomerUpdateError(c, "DeleteCustomer", err)
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Data pelanggan ditandai sebagai dihapus/ditolak",
	})
}

// GET /api/technician/jobs/:technician
func (h *CustomerHandler) GetJobsForTechnician(c *fiber.Ctx) error {
	technician, err := url.PathUnescape(c.Params("technician"))
	if err != nil {
		technician = c.Params("technician")
	}
	technician = strings.TrimSpace(technician)
	if technician == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"status": "error", "message": "Nama teknisi tidak valid",
		})
	}

	ctx, cancel := context.WithTimeout(c.UserContext(), 10*time.Second)
	defer cancel()

	jobs, err := h.service.GetCustomersByTechnician(ctx, technician)
	if err != nil {
		log.Printf("[ERROR] GetJobsForTechnician: %v", err)
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"status": "error", "message": "Gagal mengambil data tugas teknisi.",
		})
	}

	for i := range jobs {
		normalizeCustomerForResponse(&jobs[i])
	}

	return c.JSON(fiber.Map{"success": true, "data": jobs, "count": len(jobs)})
}

func formatCustomerResponse(customer *models.Customer) fiber.Map {
	formatPtrDate := func(t *time.Time) interface{} {
		if t == nil || t.IsZero() || t.Year() <= 1 {
			return nil
		}
		return t.Format(time.RFC3339)
	}
	formatDate := func(t time.Time) interface{} {
		if t.IsZero() || t.Year() <= 1 {
			return nil
		}
		return t.Format(time.RFC3339)
	}

	return fiber.Map{
		"registrationCode":             customer.RegistrationCode,
		"fullName":                     customer.FullName,
		"address":                      customer.Address,
		"detailAlamat":                 customer.DetailAlamat,
		"latitude":                     customer.Latitude,
		"longitude":                    customer.Longitude,
		"selectedPackageName":          customer.SelectedPackageName,
		"selectedPackage":              customer.SelectedPackageName,
		"packagePrice":                 customer.PackagePrice,
		"status":                       customer.Status,
		"paymentStatus":                customer.PaymentStatus,
		"assignedTechnician":           customer.AssignedTechnician,
		"scheduledDate":                formatPtrDate(customer.ScheduledDate),
		"scheduledTimeSlot":            customer.ScheduledTimeSlot,
		"odpPortUsed":                  customer.OdpPortUsed,
		"opticalAttenuationDbm":        customer.OpticalAttenuationDbm,
		"previousInstallationPhotoUrl": customer.PreviousInstallationPhotoUrl,
		"adminNotes":                   customer.AdminNotes,
		"adminFeedback":                customer.AdminFeedback,
		"revisionReason":               customer.RevisionReason,
		"revisionCount":                customer.RevisionCount,
		"needsRevision":                customer.NeedsRevision,
		"completedAt":                  formatPtrDate(customer.CompletedAt),
		"createdAt":                    formatDate(customer.CreatedAt),
		"updatedAt":                    formatDate(customer.UpdatedAt),
	}
}

func parsePaketString(paket string) (name string, speed int, price int) {
	name = strings.TrimSpace(paket)
	speed = 0
	price = 0

	reSpeed := regexp.MustCompile(`(?i)(\d+(?:[.,]\d+)?)\s*(gbps|mbps)`)
	if m := reSpeed.FindStringSubmatch(paket); len(m) >= 3 {
		numStr := strings.ReplaceAll(m[1], ",", ".")
		if val, err := strconv.ParseFloat(numStr, 64); err == nil {
			if strings.ToLower(m[2]) == "gbps" {
				speed = int(math.Round(val * 1000))
			} else {
				speed = int(math.Round(val))
			}
		}
	}

	rePrice := regexp.MustCompile(`(?i)(?:rp\.?\s*(\d+(?:[.,]\d+)*)\s*(rb|ribu|k|jt|juta)?|(\d+(?:[.,]\d+)*)\s*(rb|ribu|k|jt|juta)\b)`)
	if m := rePrice.FindStringSubmatch(paket); len(m) > 0 {
		rawNum := m[1]
		unit := strings.ToLower(m[2])
		if rawNum == "" {
			rawNum = m[3]
			unit = strings.ToLower(m[4])
		}
		switch unit {
		case "rb", "ribu", "k":
			if val, err := strconv.ParseFloat(strings.ReplaceAll(rawNum, ",", "."), 64); err == nil {
				price = int(math.Round(val * 1000))
			}
		case "jt", "juta":
			if val, err := strconv.ParseFloat(strings.ReplaceAll(rawNum, ",", "."), 64); err == nil {
				price = int(math.Round(val * 1000000))
			}
		default:
			cleanDigits := strings.NewReplacer(".", "", ",", "").Replace(rawNum)
			if p, err := strconv.Atoi(cleanDigits); err == nil {
				price = p
			}
		}
	}
	return name, speed, price
}
