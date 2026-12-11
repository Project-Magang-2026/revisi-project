package handlers

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
)

type UploadHandler struct {
	imgbbAPIKey string
}

func NewUploadHandler() *UploadHandler {
	apiKey := strings.TrimSpace(os.Getenv("IMGBB_API_KEY"))
	if apiKey == "" {
		panic("[FATAL] IMGBB_API_KEY wajib diatur di environment Render! Dapatkan di https://api.imgbb.com/")
	}

	fmt.Printf("[UploadHandler] Initialized with ImgBB API\n")

	return &UploadHandler{
		imgbbAPIKey: apiKey,
	}
}

// uploadToImgBB mengupload base64 image ke ImgBB dan return URL publik
func (h *UploadHandler) uploadToImgBB(imageBase64 string, filename string) (string, error) {
	apiURL := "https://api.imgbb.com/1/upload"

	// Build form data
	formData := url.Values{}
	formData.Set("key", h.imgbbAPIKey)
	formData.Set("image", imageBase64)
	formData.Set("name", strings.TrimSuffix(filename, filepath.Ext(filename)))
	formData.Set("expiration", "0") // 0 = tidak expired

	// HTTP POST
	client := &http.Client{Timeout: 60 * time.Second}
	resp, err := client.PostForm(apiURL, formData)
	if err != nil {
		return "", fmt.Errorf("gagal upload ke ImgBB: %w", err)
	}
	defer resp.Body.Close()

	// Read response
	bodyBytes, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != 200 {
		return "", fmt.Errorf("ImgBB error (HTTP %d): %s", resp.StatusCode, string(bodyBytes))
	}

	// Parse JSON response
	var result struct {
		Success bool `json:"success"`
		Data    struct {
			URL        string `json:"url"`
			DisplayURL string `json:"display_url"`
			DeleteURL  string `json:"delete_url"`
		} `json:"data"`
		Error struct {
			Message string `json:"message"`
		} `json:"error"`
	}

	if err := json.Unmarshal(bodyBytes, &result); err != nil {
		return "", fmt.Errorf("gagal parse response ImgBB: %w", err)
	}

	if !result.Success {
		return "", fmt.Errorf("ImgBB upload gagal: %s", result.Error.Message)
	}

	// Return URL gambar (pakai display_url untuk ukuran optimal)
	if result.Data.DisplayURL != "" {
		return result.Data.DisplayURL, nil
	}
	return result.Data.URL, nil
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

	// Validasi ukuran (max 3 MB)
	maxSize := int64(3 * 1024 * 1024)
	if fileHeader.Size <= 0 || fileHeader.Size > maxSize {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "Ukuran foto tidak valid atau terlalu besar. Maksimal 3 MB.",
		})
	}

	// Validasi extension
	ext := strings.ToLower(filepath.Ext(fileHeader.Filename))
	allowedExt := map[string]bool{
		".jpg": true, ".jpeg": true, ".png": true, ".webp": true,
	}
	if !allowedExt[ext] {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "Format foto tidak didukung. Gunakan JPG, JPEG, PNG, atau WEBP.",
		})
	}

	// Buka file
	srcFile, err := fileHeader.Open()
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "Gagal membaca file foto yang diunggah.",
		})
	}
	defer srcFile.Close()

	// Validasi MIME type
	headerBytes := make([]byte, 512)
	n, _ := io.ReadFull(srcFile, headerBytes)
	detectedMIME := http.DetectContentType(headerBytes[:n])
	allowedMIME := map[string]bool{
		"image/jpeg": true, "image/png": true, "image/webp": true,
	}
	if !allowedMIME[detectedMIME] {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "Isi file bukan gambar yang valid (JPG, PNG, atau WEBP).",
		})
	}

	// Reset file pointer
	if _, err := srcFile.Seek(0, 0); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   "Gagal memproses ulang file foto.",
		})
	}

	// Baca semua bytes
	fileBytes, err := io.ReadAll(srcFile)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   "Gagal membaca isi file foto.",
		})
	}

	// Convert ke base64
	imageBase64 := base64.StdEncoding.EncodeToString(fileBytes)

	// Generate filename unik
	filename := fmt.Sprintf("installation_%d%s", time.Now().UnixNano(), ext)

	// Upload ke ImgBB
	publicURL, err := h.uploadToImgBB(imageBase64, filename)
	if err != nil {
		fmt.Printf("[UploadHandler] ERROR upload to ImgBB: %v\n", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   err.Error(),
		})
	}

	fmt.Printf("[UploadHandler] Success: %s\n", publicURL)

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

	// Validasi ukuran (max 5 MB)
	maxSize := int64(5 * 1024 * 1024)
	if fileHeader.Size <= 0 || fileHeader.Size > maxSize {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "Ukuran poster tidak valid atau terlalu besar. Maksimal 5 MB.",
		})
	}

	// Validasi extension
	ext := strings.ToLower(filepath.Ext(fileHeader.Filename))
	allowedExt := map[string]bool{
		".jpg": true, ".jpeg": true, ".png": true, ".webp": true,
	}
	if !allowedExt[ext] {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "Format poster tidak didukung. Gunakan JPG, JPEG, PNG, atau WEBP.",
		})
	}

	// Buka file
	srcFile, err := fileHeader.Open()
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "Gagal membaca file poster yang diunggah.",
		})
	}
	defer srcFile.Close()

	// Validasi MIME type
	headerBytes := make([]byte, 512)
	n, _ := io.ReadFull(srcFile, headerBytes)
	detectedMIME := http.DetectContentType(headerBytes[:n])
	allowedMIME := map[string]bool{
		"image/jpeg": true, "image/png": true, "image/webp": true,
	}
	if !allowedMIME[detectedMIME] {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "Isi file bukan gambar yang valid (JPG, PNG, atau WEBP).",
		})
	}

	// Reset file pointer
	if _, err := srcFile.Seek(0, 0); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   "Gagal memproses ulang file poster.",
		})
	}

	// Baca semua bytes
	fileBytes, err := io.ReadAll(srcFile)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   "Gagal membaca isi file poster.",
		})
	}

	// Convert ke base64
	imageBase64 := base64.StdEncoding.EncodeToString(fileBytes)

	// Generate filename unik
	filename := fmt.Sprintf("poster_%d%s", time.Now().UnixNano(), ext)

	// Upload ke ImgBB
	publicURL, err := h.uploadToImgBB(imageBase64, filename)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"url":     publicURL,
	})
}
