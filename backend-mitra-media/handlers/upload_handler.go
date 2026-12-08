package handlers

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
	"uuid"

	"cloud.google.com/go/storage"
	"github.com/gofiber/fiber/v2"
	"google.golang.org/api/option"
)

type UploadHandler struct {
	storageClient *storage.Client
	bucketName    string
}

func NewUploadHandler() *UploadHandler {
	ctx := context.Background()

	var opts []option.ClientOption
	if credJSON := strings.TrimSpace(os.Getenv("FIREBASE_CREDENTIALS_JSON")); credJSON != "" {
		opts = append(opts, option.WithCredentialsJSON([]byte(credJSON)))
	} else if _, err := os.Stat("./serviceAccountKey.json"); err == nil {
		opts = append(opts, option.WithCredentialsFile("./serviceAccountKey.json"))
	}

	client, err := storage.NewClient(ctx, opts...)
	if err != nil {
		panic(fmt.Sprintf("Gagal inisialisasi Firebase Storage: %v", err))
	}

	bucketName := strings.TrimSpace(os.Getenv("FIREBASE_STORAGE_BUCKET"))
	if bucketName == "" {
		bucketName = "pendataan-pelanggan-65611.firebasestorage.app"
	}

	return &UploadHandler{
		storageClient: client,
		bucketName:    bucketName,
	}
}

// uploadToFirebaseStorage mengupload file ke Firebase Storage dan return URL publik
func (h *UploadHandler) uploadToFirebaseStorage(
	ctx context.Context,
	file io.Reader,
	folder, filename, contentType string,
) (string, error) {
	bucket := h.storageClient.Bucket(h.bucketName)
	objectPath := fmt.Sprintf("%s/%d_%s", folder, time.Now().UnixNano(), filename)
	object := bucket.Object(objectPath)

	downloadToken := uuid.New().String()

	writer := object.NewWriter(ctx)
	writer.ContentType = contentType
	writer.CacheControl = "public, max-age=31536000"
	writer.Metadata = map[string]string{
		"uploaded_at":                   time.Now().Format(time.RFC3339),
		"folder":                        folder,
		"firebaseStorageDownloadTokens": downloadToken,
	}

	if _, err := io.Copy(writer, file); err != nil {
		_ = writer.Close()
		return "", fmt.Errorf("gagal upload ke Firebase Storage: %w", err)
	}

	if err := writer.Close(); err != nil {
		return "", fmt.Errorf("gagal finalize upload: %w", err)
	}

	publicURL := fmt.Sprintf(
		"https://firebasestorage.googleapis.com/v0/b/%s/o/%s?alt=media&token=%s",
		h.bucketName,
		url.PathEscape(objectPath),
		downloadToken,
	)

	return publicURL, nil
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

	srcFile, err := fileHeader.Open()
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "Gagal membaca file foto yang diunggah.",
		})
	}
	defer srcFile.Close()

	headerBytes := make([]byte, 512)
	n, _ := io.ReadFull(srcFile, headerBytes)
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

	// Reset file pointer ke awal
	// Reset file pointer ke awal
	if _, err := srcFile.Seek(0, 0); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   "Gagal memproses ulang file foto.",
		})
	}

	filename := fmt.Sprintf("installation%s", ext)
	publicURL, err := h.uploadToFirebaseStorage(c.UserContext(), srcFile, "installations", filename, detectedMIME)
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

// POST /api/uploads/poster
func (h *UploadHandler) UploadPoster(c *fiber.Ctx) error {
	fileHeader, err := c.FormFile("photo")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "File foto tidak ditemukan. Gunakan field 'photo'.",
		})
	}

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
	defer srcFile.Close()

	headerBytes := make([]byte, 512)
	n, _ := io.ReadFull(srcFile, headerBytes)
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

	// Reset file pointer ke awal
	// Reset file pointer ke awal
	if _, err := srcFile.Seek(0, 0); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   "Gagal memproses ulang file poster.",
		})
	}

	filename := fmt.Sprintf("poster%s", ext)
	publicURL, err := h.uploadToFirebaseStorage(c.UserContext(), srcFile, "posters", filename, detectedMIME)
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
