package handlers

import (
	"backend-mitra-media/models"
	"backend-mitra-media/services"
	"net/http"

	"github.com/gofiber/fiber/v2"
)

type PosterHandler struct {
	service *services.PosterService
}

func NewPosterHandler() *PosterHandler {
	return &PosterHandler{
		service: services.NewPosterService(),
	}
}

// GET /api/poster  (Publik — dipakai oleh website frontend)
func (h *PosterHandler) GetPublicPoster(c *fiber.Ctx) error {
	poster, err := h.service.GetPoster(c.UserContext())
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   "Gagal mengambil data poster",
		})
	}
	return c.JSON(fiber.Map{
		"success": true,
		"data":    poster,
	})
}

// GET /api/admin/poster  (Admin — untuk Flutter)
func (h *PosterHandler) GetAdminPoster(c *fiber.Ctx) error {
	poster, err := h.service.GetPoster(c.UserContext())
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   "Gagal mengambil data poster",
		})
	}
	return c.JSON(fiber.Map{
		"success": true,
		"data":    poster,
	})
}

// PUT /api/admin/poster  (Admin — simpan / update)
func (h *PosterHandler) SavePoster(c *fiber.Ctx) error {
	var req models.SavePosterRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "Format data tidak valid",
		})
	}
	req.ImageURL = sanitizeText(req.ImageURL)
	req.Title = sanitizeText(req.Title)

	if req.ImageURL == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "URL gambar brosur wajib diisi",
		})
	}

	actor := getActorLabel(c)
	poster, err := h.service.SavePoster(c.UserContext(), req, actor)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   "Gagal menyimpan poster",
		})
	}
	return c.JSON(fiber.Map{
		"success": true,
		"data":    poster,
		"message": "Poster berhasil disimpan",
	})
}

// DELETE /api/admin/poster  (Admin — hapus)
func (h *PosterHandler) DeletePoster(c *fiber.Ctx) error {
	if err := h.service.DeletePoster(c.UserContext()); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   "Gagal menghapus poster",
		})
	}
	return c.JSON(fiber.Map{
		"success": true,
		"message": "Poster berhasil dihapus",
	})
}
