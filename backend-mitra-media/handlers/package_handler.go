package handlers

import (
	"backend-mitra-media/models"
	"backend-mitra-media/services"
	"log"
	"regexp"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"
)

func parsePackageSpeed(raw interface{}) int {
	switch v := raw.(type) {
	case float64:
		return int(v)
	case int:
		return v
	case string:
		digits := regexp.MustCompile(`\d+`).FindString(v)
		if n, err := strconv.Atoi(digits); err == nil {
			return n
		}
	}
	return 0
}

type PackageHandler struct {
	service *services.PackageService
}

func NewPackageHandler() *PackageHandler {
	return &PackageHandler{
		service: services.NewPackageService(),
	}
}

// GET /api/packages - Untuk frontend (hanya paket aktif)
func (h *PackageHandler) GetActivePackages(c *fiber.Ctx) error {
	packages, err := h.service.GetActivePackages()
	if err != nil {
		log.Printf("[ERROR] GetActivePackages: %v", err)
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"error":   "Terjadi kesalahan pada server",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    packages,
	})
}

// GET /api/admin/packages - Untuk admin (semua paket)
func (h *PackageHandler) GetAllPackages(c *fiber.Ctx) error {
	packages, err := h.service.GetAllPackages()
	if err != nil {
		log.Printf("[ERROR] GetAllPackages: %v", err)
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"error":   "Terjadi kesalahan pada server",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    packages,
	})
}

// POST /api/admin/packages - Tambah paket baru
func (h *PackageHandler) CreatePackage(c *fiber.Ctx) error {
	var req models.CreatePackageRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"error":   "Invalid request body",
		})
	}

	// Sanitasi & validasi input
	req.Name = sanitizeText(req.Name)
	req.Description = sanitizeText(req.Description)
	speedInt := parsePackageSpeed(req.Speed)
	req.Speed = speedInt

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
			"error":   "Terjadi kesalahan pada server",
		})
	}

	return c.Status(201).JSON(fiber.Map{
		"success": true,
		"data":    pkg,
		"message": "Paket berhasil ditambahkan",
	})
}

// PUT /api/admin/packages/:id - Edit paket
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
			"error":   "Invalid request body",
		})
	}

	// Sanitasi & validasi input
	req.Name = sanitizeText(req.Name)
	req.Description = sanitizeText(req.Description)
	speedInt := parsePackageSpeed(req.Speed)
	req.Speed = speedInt

	if req.Name == "" || len(req.Name) > 100 || len(req.Description) > 300 || speedInt <= 0 || req.Price <= 0 {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"error":   "Name, speed, dan price wajib diisi dengan benar",
		})
	}

	pkg, err := h.service.UpdatePackage(id, req)
	if err != nil {
		log.Printf("[ERROR] UpdatePackage: %v", err)
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"error":   "Terjadi kesalahan pada server",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    pkg,
		"message": "Paket berhasil diperbarui",
	})
}

// DELETE /api/admin/packages/:id - Hapus paket (soft delete)
func (h *PackageHandler) DeletePackage(c *fiber.Ctx) error {
	id := strings.TrimSpace(c.Params("id"))
	if id == "" {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"error":   "ID paket tidak valid",
		})
	}

	err := h.service.DeletePackage(id)
	if err != nil {
		log.Printf("[ERROR] DeletePackage: %v", err)
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"error":   "Terjadi kesalahan pada server",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Paket berhasil dihapus",
	})
}
