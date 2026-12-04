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
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func sanitizeFeatures(features []string) []string {
	cleaned := make([]string, 0, len(features))

	for _, feature := range features {
		feature = sanitizeText(feature)

		if len(feature) > 120 {
			feature = feature[:120]
		}

		if feature != "" {
			cleaned = append(cleaned, feature)
		}
	}

	return cleaned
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

func resolveRawSpeedInput(req models.CreatePackageRequest) interface{} {
	if req.Speed != nil && fmt.Sprintf("%v", req.Speed) != "" && fmt.Sprintf("%v", req.Speed) != "0" {
		return req.Speed
	}
	return req.SpeedMbps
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

	req.Name = sanitizeText(req.Name)
	req.Description = sanitizeText(req.Description)
	req.SpeedLabel = sanitizeText(req.SpeedLabel)
	req.Features = sanitizeFeatures(req.Features)

	if len(req.Features) > 10 {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"error":   "Features maksimal 10 poin",
		})
	}

	speedInt, parsedLabel := parsePackageSpeed(resolveRawSpeedInput(req))
	req.Speed = speedInt
	if req.SpeedLabel == "" {
		req.SpeedLabel = parsedLabel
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

	req.Name = sanitizeText(req.Name)
	req.Description = sanitizeText(req.Description)
	req.SpeedLabel = sanitizeText(req.SpeedLabel)
	req.Features = sanitizeFeatures(req.Features)

	if len(req.Features) > 10 {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"error":   "Features maksimal 10 poin",
		})
	}

	speedInt, parsedLabel := parsePackageSpeed(resolveRawSpeedInput(req))
	req.Speed = speedInt
	if req.SpeedLabel == "" {
		req.SpeedLabel = parsedLabel
	}

	if req.Name == "" || len(req.Name) > 100 || len(req.Description) > 300 || speedInt <= 0 || req.Price <= 0 {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"error":   "Name, speed, dan price wajib diisi dengan benar",
		})
	}

	err := h.service.UpdatePackage(id, req)
	if err != nil {
		log.Printf("[ERROR] UpdatePackage: %v", err)
		if status.Code(err) == codes.NotFound {
			return c.Status(404).JSON(fiber.Map{
				"success": false,
				"error":   "Paket tidak ditemukan",
			})
		}
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"error":   "Terjadi kesalahan pada server",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Paket berhasil diperbarui",
	})
}

// DELETE /api/admin/packages/:id - Hapus paket permanen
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
		if status.Code(err) == codes.NotFound {
			return c.Status(404).JSON(fiber.Map{
				"success": false,
				"error":   "Paket tidak ditemukan",
			})
		}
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
