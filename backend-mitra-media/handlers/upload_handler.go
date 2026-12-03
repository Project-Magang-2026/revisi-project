package handlers

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
)

type UploadHandler struct{}

func NewUploadHandler() *UploadHandler {
	return &UploadHandler{}
}

func getUploadRoot() string {
	root := strings.TrimSpace(os.Getenv("UPLOAD_DIR"))
	if root == "" {
		root = "./uploads"
	}
	return root
}

func getPublicBaseURL() string {
	baseURL := strings.TrimSpace(os.Getenv("PUBLIC_BASE_URL"))
	if baseURL == "" {
		baseURL = "http://localhost:8080"
	}

	return strings.TrimRight(baseURL, "/")
}

// POST /api/uploads/installation-photo
func (h *UploadHandler) UploadInstallationPhoto(c *fiber.Ctx) error {
	fileHeader, err := c.FormFile("photo")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "File foto tidak ditemukan. Gunakan field 'photo'.",
		})
	}

	// Batas ukuran maksimal 3 MB
	maxSize := int64(3 * 1024 * 1024)
	if fileHeader.Size > maxSize {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "Ukuran foto terlalu besar. Maksimal 3 MB.",
		})
	}

	ext := strings.ToLower(filepath.Ext(fileHeader.Filename))

	allowedExt := map[string]bool{
		".jpg":  true,
		".jpeg": true,
		".png":  true,
		".webp": true,
	}

	if !allowedExt[ext] {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "Format foto tidak didukung. Gunakan JPG, JPEG, PNG, atau WEBP.",
		})
	}

	uploadRoot := getUploadRoot()
	uploadDir := filepath.Join(uploadRoot, "installation")

	if err := os.MkdirAll(uploadDir, 0o755); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   "Gagal menyiapkan folder upload.",
		})
	}

	// Nama file dibuat unik, jangan pakai nama asli dari client
	filename := fmt.Sprintf("%d%s", time.Now().UnixNano(), ext)
	filePath := filepath.Join(uploadDir, filename)

	if err := c.SaveFile(fileHeader, filePath); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   "Gagal menyimpan file foto.",
		})
	}

	publicURL := fmt.Sprintf(
		"%s/uploads/installation/%s",
		getPublicBaseURL(),
		filename,
	)

	return c.JSON(fiber.Map{
		"success": true,
		"url":     publicURL,
	})
}
