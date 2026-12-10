package handlers

import (
	"backend-mitra-media/models"
	"backend-mitra-media/services"
	"context"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
)

type AuthHandler struct {
	authService *services.AuthService
}

func NewAuthHandler(authService *services.AuthService) *AuthHandler {
	return &AuthHandler{
		authService: authService,
	}
}

func isValidRole(role models.UserRole) bool {
	return role == models.RoleAdmin || role == models.RoleLeader || role == models.RoleTechnician
}

// POST /api/auth/login
func (h *AuthHandler) Login(c *fiber.Ctx) error {
	var req models.LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "Format permintaan login tidak valid",
		})
	}

	username := strings.TrimSpace(req.Username)
	if username == "" {
		username = strings.TrimSpace(req.UserID)
	}

	ctx, cancel := context.WithTimeout(c.UserContext(), 10*time.Second)
	defer cancel()

	user, token, err := h.authService.Authenticate(ctx, username, req.Password)
	if err != nil {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{
			"success": false,
			"error":   err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"token":   token,
		"user":    user,
	})
}

// POST /api/auth/register - Endpoint publik untuk registrasi mandiri dari aplikasi Flutter
func (h *AuthHandler) Register(c *fiber.Ctx) error {
	var req models.RegisterRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "Format data registrasi tidak valid",
		})
	}

	req.FullName = sanitizeText(req.FullName)
	req.Username = sanitizeText(req.Username)
	req.Email = sanitizeText(req.Email)
	req.TechnicianTeam = sanitizeText(req.TechnicianTeam)

	// Validasi nama lengkap
	if len(req.FullName) < 3 || len(req.FullName) > 100 {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "Nama lengkap harus 3-100 karakter",
		})
	}

	// Validasi username
	if len(req.Username) < 3 || len(req.Username) > 40 {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "Username harus 3-40 karakter",
		})
	}

	if strings.Contains(req.Username, " ") {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "Username tidak boleh mengandung spasi",
		})
	}

	// Validasi password
	if len(req.Password) < 6 {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "Kata sandi minimal 6 karakter",
		})
	}

	// Validasi role
	if req.Role != "" && !isValidRole(req.Role) {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "Peran tidak valid",
		})
	}

	// Default role ke technician untuk self-registration
	if req.Role == "" {
		req.Role = models.RoleTechnician
	}

	// Jika role technician, wajib ada team
	if req.Role == models.RoleTechnician && req.TechnicianTeam == "" {
		// Auto assign ke Tim Alpha sebagai default jika teknisi tidak memilih
		req.TechnicianTeam = "Tim Alpha (Budi & Doni)"
	}

	ctx, cancel := context.WithTimeout(c.UserContext(), 10*time.Second)
	defer cancel()

	user, err := h.authService.CreateUser(ctx, models.CreateUserRequest{
		Username:       req.Username,
		Password:       req.Password,
		FullName:       req.FullName,
		Role:           req.Role,
		TechnicianTeam: req.TechnicianTeam,
		Email:          req.Email,
		IsActive:       nil, // default aktif
	})

	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   err.Error(),
		})
	}

	return c.Status(http.StatusCreated).JSON(fiber.Map{
		"success": true,
		"message": "Registrasi berhasil. Silakan login dengan akun baru Anda.",
		"data": fiber.Map{
			"username": user.Username,
			"fullName": user.FullName,
			"role":     user.Role,
		},
	})
}

// GET /api/auth/me
func (h *AuthHandler) Me(c *fiber.Ctx) error {
	claims, ok := c.Locals("userClaims").(*services.AuthClaims)
	if !ok || claims == nil {
		return c.JSON(fiber.Map{
			"success": true,
			"user": fiber.Map{
				"username": c.Locals("actorUsername"),
				"fullName": c.Locals("actorName"),
				"role":     c.Locals("userRole"),
			},
		})
	}

	ctx, cancel := context.WithTimeout(c.UserContext(), 10*time.Second)
	defer cancel()

	user, err := h.authService.GetUserByID(ctx, claims.UserID)
	if err != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{
			"success": false,
			"error":   "Profil pengguna tidak ditemukan",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"user":    user,
	})
}

// POST /api/auth/logout
func (h *AuthHandler) Logout(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"success": true,
		"message": "Logout berhasil",
	})
}

// PUT /api/auth/change-password
func (h *AuthHandler) ChangePassword(c *fiber.Ctx) error {
	claims, ok := c.Locals("userClaims").(*services.AuthClaims)
	if !ok || claims == nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "Ganti kata sandi hanya tersedia untuk sesi login pengguna",
		})
	}

	var req models.ChangePasswordRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "Format data tidak valid",
		})
	}

	ctx, cancel := context.WithTimeout(c.UserContext(), 10*time.Second)
	defer cancel()

	if _, _, err := h.authService.Authenticate(ctx, claims.UserID, req.OldPassword); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "Kata sandi lama tidak sesuai",
		})
	}

	if err := h.authService.UpdateUser(ctx, claims.UserID, models.UpdateUserRequest{
		Password: req.NewPassword,
	}); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Kata sandi berhasil diperbarui",
	})
}

// GET /api/admin/users
func (h *AuthHandler) GetAllUsers(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(c.UserContext(), 10*time.Second)
	defer cancel()

	users, err := h.authService.GetAllUsers(ctx)
	if err != nil {
		log.Printf("[ERROR] GetAllUsers: %v", err)
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   "Gagal mengambil daftar pengguna",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    users,
	})
}

// POST /api/admin/users
func (h *AuthHandler) CreateUser(c *fiber.Ctx) error {
	var req models.CreateUserRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "Format data tidak valid",
		})
	}

	req.Username = sanitizeText(req.Username)
	req.FullName = sanitizeText(req.FullName)
	req.TechnicianTeam = sanitizeText(req.TechnicianTeam)

	if req.FullName == "" || !isValidRole(req.Role) {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "Nama lengkap dan peran (admin/leader/technician) wajib valid",
		})
	}

	if req.Role == models.RoleTechnician && req.TechnicianTeam == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "Tim teknisi wajib diisi untuk akun dengan peran technician",
		})
	}

	ctx, cancel := context.WithTimeout(c.UserContext(), 10*time.Second)
	defer cancel()

	user, err := h.authService.CreateUser(ctx, req)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   err.Error(),
		})
	}

	return c.Status(http.StatusCreated).JSON(fiber.Map{
		"success": true,
		"data":    user,
		"message": "Akun pengguna berhasil dibuat",
	})
}

// PUT /api/admin/users/:id
func (h *AuthHandler) UpdateUser(c *fiber.Ctx) error {
	id := strings.TrimSpace(c.Params("id"))
	if id == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "ID pengguna tidak valid",
		})
	}

	var req models.UpdateUserRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "Format data tidak valid",
		})
	}

	req.FullName = sanitizeText(req.FullName)
	req.TechnicianTeam = sanitizeText(req.TechnicianTeam)

	if req.Role != "" && !isValidRole(req.Role) {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "Peran tidak valid",
		})
	}

	ctx, cancel := context.WithTimeout(c.UserContext(), 10*time.Second)
	defer cancel()

	if err := h.authService.UpdateUser(ctx, id, req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Data pengguna berhasil diperbarui",
	})
}

// DELETE /api/admin/users/:id
func (h *AuthHandler) DeleteUser(c *fiber.Ctx) error {
	id := strings.TrimSpace(c.Params("id"))
	if id == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "ID pengguna tidak valid",
		})
	}

	ctx, cancel := context.WithTimeout(c.UserContext(), 10*time.Second)
	defer cancel()

	if err := h.authService.DeleteUser(ctx, id); err != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{
			"success": false,
			"error":   "Pengguna tidak ditemukan",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Akun pengguna berhasil dihapus",
	})
}
