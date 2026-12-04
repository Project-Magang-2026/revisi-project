package handlers

import (
	"fmt"
	"io"
	"net/http"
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

func resolvePublicBaseURL(c *fiber.Ctx) string {
	baseURL := strings.TrimSpace(os.Getenv("PUBLIC_BASE_URL"))
	if baseURL != "" {
		return strings.TrimRight(baseURL, "/")
	}

	proto := strings.TrimSpace(c.Get("X-Forwarded-Proto"))
	if proto == "" {
		proto = c.Protocol()
	}

	host := strings.TrimSpace(c.Get("X-Forwarded-Host"))
	if host == "" {
		host = c.Hostname()
	}

	if host != "" {
		return fmt.Sprintf("%s://%s", proto, host)
	}

	return "http://localhost:8080"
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

	// Batas ukuran file > 0 byte dan maksimal 3 MB
	maxSize := int64(3 * 1024 * 1024)
	if fileHeader.Size <= 0 || fileHeader.Size > maxSize {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "Ukuran foto tidak valid atau terlalu besar. Maksimal 3 MB.",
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

	// Validasi MIME type asli dari 512 byte pertama isi file
	srcFile, err := fileHeader.Open()
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "Gagal membaca file foto yang diunggah.",
		})
	}
	headerBytes := make([]byte, 512)
	n, _ := io.ReadFull(srcFile, headerBytes)
	_ = srcFile.Close()

	detectedMIME := http.DetectContentType(headerBytes[:n])
	allowedMIME := map[string]bool{
		"image/jpeg": true,
		"image/png":  true,
		"image/webp": true,
	}
	if !allowedMIME[detectedMIME] {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "Isi file bukan gambar yang valid (JPG, PNG, atau WEBP).",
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

	// Nama file dibuat unik di server, tidak memakai nama asli client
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
		resolvePublicBaseURL(c),
		filename,
	)
	return c.JSON(fiber.Map{
		"success": true,
		"url":     publicURL,
	})
}

// POST /api/uploads/poster
func (h *UploadHandler) UploadPoster(c *fiber.Ctx) error {
	fileHeader, err := c.FormFile("photo")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "File foto tidak ditemukan. Gunakan field 'photo'.",
		})
	}

	// Batas ukuran maksimal 5 MB (poster biasanya lebih besar dari foto instalasi)
	maxSize := int64(5 * 1024 * 1024)
	if fileHeader.Size <= 0 || fileHeader.Size > maxSize {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "Ukuran poster tidak valid atau terlalu besar. Maksimal 5 MB.",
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
			"error":   "Format poster tidak didukung. Gunakan JPG, JPEG, PNG, atau WEBP.",
		})
	}

	srcFile, err := fileHeader.Open()
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "Gagal membaca file poster yang diunggah.",
		})
	}
	headerBytes := make([]byte, 512)
	n, _ := io.ReadFull(srcFile, headerBytes)
	_ = srcFile.Close()
	detectedMIME := http.DetectContentType(headerBytes[:n])
	allowedMIME := map[string]bool{
		"image/jpeg": true,
		"image/png":  true,
		"image/webp": true,
	}
	if !allowedMIME[detectedMIME] {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "Isi file bukan gambar yang valid (JPG, PNG, atau WEBP).",
		})
	}

	uploadRoot := getUploadRoot()
	uploadDir := filepath.Join(uploadRoot, "poster")
	if err := os.MkdirAll(uploadDir, 0o755); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   "Gagal menyiapkan folder upload poster.",
		})
	}

	filename := fmt.Sprintf("%d%s", time.Now().UnixNano(), ext)
	filePath := filepath.Join(uploadDir, filename)
	if err := c.SaveFile(fileHeader, filePath); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   "Gagal menyimpan file poster.",
		})
	}

	publicURL := fmt.Sprintf(
		"%s/uploads/poster/%s",
		resolvePublicBaseURL(c),
		filename,
	)
	return c.JSON(fiber.Map{
		"success": true,
		"url":     publicURL,
	})
}
