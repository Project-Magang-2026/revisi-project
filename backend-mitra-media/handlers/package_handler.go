package handlers

import (
	"backend-mitra-media/models"
	"backend-mitra-media/services"
	"fmt"
	"log"
	"math"
	"regexp"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"
)

type PackageHandler struct {
	service *services.PackageService
}

func NewPackageHandler() *PackageHandler {
	return &PackageHandler{
		service: services.NewPackageService(),
	}
}

func parsePackageSpeed(raw interface{}) (int, string) {
	str := strings.TrimSpace(fmt.Sprintf("%v", raw))
	re := regexp.MustCompile(`(?i)(\d+(?:[.,]\d+)?)\s*(gbps|mbps)?`)
	match := re.FindStringSubmatch(str)
	if len(match) < 2 {
		return 0, ""
	}

	numStr := strings.ReplaceAll(match[1], ",", ".")
	val, err := strconv.ParseFloat(numStr, 64)
	if err != nil || val <= 0 {
		return 0, ""
	}

	unit := ""
	if len(match) >= 3 {
		unit = strings.ToLower(match[2])
	}

	if unit == "gbps" {
		return int(math.Round(val * 1000)), fmt.Sprintf("%g Gbps", val)
	}
	if unit == "" && val >= 1000 {
		return int(math.Round(val)), fmt.Sprintf("%g Gbps", val/1000.0)
	}
	return int(math.Round(val)), fmt.Sprintf("%g Mbps", val)
}

// GET /api/packages (Publik - hanya paket aktif)
func (h *PackageHandler) GetActivePackages(c *fiber.Ctx) error {
	packages, err := h.service.GetActivePackages()
	if err != nil {
		log.Printf("[ERROR] GetActivePackages: %v", err)
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"error":   "Gagal mengambil daftar paket",
		})
	}

	if packages == nil {
		packages = []models.Package{}
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    packages,
		"count":   len(packages),
	})
}

func (h *PackageHandler) GetPublicPackages(c *fiber.Ctx) error {
	return h.GetActivePackages(c)
}

// GET /api/admin/packages (Admin - semua paket)
func (h *PackageHandler) GetAllPackages(c *fiber.Ctx) error {
	packages, err := h.service.GetAllPackages()
	if err != nil {
		log.Printf("[ERROR] GetAllPackages: %v", err)
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"error":   "Gagal mengambil daftar paket",
		})
	}

	if packages == nil {
		packages = []models.Package{}
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    packages,
		"count":   len(packages),
	})
}

func (h *PackageHandler) GetAdminPackages(c *fiber.Ctx) error {
	return h.GetAllPackages(c)
}

// POST /api/admin/packages
func (h *PackageHandler) CreatePackage(c *fiber.Ctx) error {
	var req models.CreatePackageRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"error":   "Format data tidak valid",
		})
	}

	req.Name = sanitizeText(req.Name)
	req.Description = sanitizeText(req.Description)
	speedInt, speedLabel := parsePackageSpeed(req.Speed)
	req.Speed = speedInt
	if strings.TrimSpace(req.SpeedLabel) == "" {
		req.SpeedLabel = speedLabel
	} else {
		req.SpeedLabel = sanitizeText(req.SpeedLabel)
	}

	if req.Name == "" || len(req.Name) > 100 || len(req.Description) > 300 || speedInt <= 0 || req.Price <= 0 {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"error":   "Name, speed, dan price wajib diisi dengan benar",
		})
	}

	pkg, err := h.service.CreatePackage(req)
	if err != nil {
		log.Printf("[ERROR] CreatePackage: %v", err)
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"error":   "Gagal membuat paket baru",
		})
	}

	return c.Status(201).JSON(fiber.Map{
		"success": true,
		"data":    pkg,
		"message": "Paket berhasil ditambahkan",
	})
}

// PUT /api/admin/packages/:id
func (h *PackageHandler) UpdatePackage(c *fiber.Ctx) error {
	id := strings.TrimSpace(c.Params("id"))
	if id == "" {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"error":   "ID paket tidak valid",
		})
	}

	var req models.CreatePackageRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"error":   "Format data tidak valid",
		})
	}

	req.Name = sanitizeText(req.Name)
	req.Description = sanitizeText(req.Description)
	speedInt, speedLabel := parsePackageSpeed(req.Speed)
	req.Speed = speedInt
	if strings.TrimSpace(req.SpeedLabel) == "" {
		req.SpeedLabel = speedLabel
	} else {
		req.SpeedLabel = sanitizeText(req.SpeedLabel)
	}

	if req.Name == "" || len(req.Name) > 100 || len(req.Description) > 300 || speedInt <= 0 || req.Price <= 0 {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"error":   "Name, speed, dan price wajib diisi dengan benar",
		})
	}

	if err := h.service.UpdatePackage(id, req); err != nil {
		log.Printf("[ERROR] UpdatePackage: %v", err)
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"error":   "Gagal memperbarui paket",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Paket berhasil diperbarui",
	})
}

// DELETE /api/admin/packages/:id
func (h *PackageHandler) DeletePackage(c *fiber.Ctx) error {
	id := strings.TrimSpace(c.Params("id"))
	if id == "" {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"error":   "ID paket tidak valid",
		})
	}

	if err := h.service.DeletePackage(id); err != nil {
		log.Printf("[ERROR] DeletePackage: %v", err)
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"error":   "Gagal menghapus paket",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Paket berhasil dihapus",
	})
}
