package main

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	"github.com/gofiber/fiber/v2/middleware/logger"

	"backend-mitra-media/config"
	"backend-mitra-media/handlers"
	"backend-mitra-media/services"
)

// authMiddleware memvalidasi Bearer Token (utama) atau X-API-Key (kompatibilitas mundur)
func authMiddleware(authService *services.AuthService, fallbackAPIKey string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		authHeader := strings.TrimSpace(c.Get("Authorization"))
		if strings.HasPrefix(strings.ToLower(authHeader), "bearer ") {
			token := strings.TrimSpace(authHeader[7:])
			claims, err := authService.VerifyToken(token)
			if err != nil {
				return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
					"success": false,
					"error":   "Unauthorized: " + err.Error(),
				})
			}

			checkCtx, cancel := context.WithTimeout(c.UserContext(), 5*time.Second)
			user, userErr := authService.GetUserByID(checkCtx, claims.UserID)
			cancel()
			if userErr != nil || !user.IsActive {
				return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
					"success": false,
					"error":   "Unauthorized: Akun tidak aktif atau telah dihapus",
				})
			}

			c.Locals("userClaims", claims)
			c.Locals("userRole", string(claims.Role))
			c.Locals("actorName", claims.FullName)
			c.Locals("actorUsername", claims.Username)
			return c.Next()
		}

		apiKey := c.Get("X-API-Key")
		if apiKey != "" && subtle.ConstantTimeCompare([]byte(apiKey), []byte(fallbackAPIKey)) == 1 {
			c.Locals("userRole", "legacy_admin")
			c.Locals("actorName", "System API Key")
			c.Locals("actorUsername", "api_key")
			return c.Next()
		}

		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"success": false,
			"error":   "Unauthorized: Bearer token atau API key tidak valid",
		})
	}
}

// requireRoles membatasi akses endpoint hanya untuk peran yang diizinkan
func requireRoles(allowedRoles ...string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		role, _ := c.Locals("userRole").(string)
		if role == "legacy_admin" {
			return c.Next()
		}
		for _, allowed := range allowedRoles {
			if role == allowed {
				return c.Next()
			}
		}
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"success": false,
			"error":   "Forbidden: Peran Anda tidak memiliki hak akses untuk tindakan ini",
		})
	}
}

// normalizeOrigins memastikan daftar origin dipisah koma tanpa spasi berlebih
func normalizeOrigins(raw string) string {
	parts := strings.Split(raw, ",")
	cleaned := make([]string, 0, len(parts))
	for _, p := range parts {
		trimmed := strings.TrimRight(strings.TrimSpace(p), "/")
		if trimmed != "" {
			cleaned = append(cleaned, trimmed)
		}
	}
	return strings.Join(cleaned, ",")
}

func isOriginAllowed(origin string, allowedList []string) bool {
	if origin == "" {
		return false
	}
	for _, allowed := range allowedList {
		if origin == allowed {
			return true
		}
	}
	parsed, err := url.Parse(origin)
	if err != nil || parsed.Scheme != "https" || parsed.Host == "" || parsed.Path != "" || parsed.RawQuery != "" {
		return false
	}
	host := strings.ToLower(parsed.Hostname())
	if strings.HasSuffix(host, ".trycloudflare.com") {
		subdomain := strings.TrimSuffix(host, ".trycloudflare.com")
		if subdomain != "" && !strings.Contains(subdomain, ".") {
			return true
		}
	}
	if strings.HasSuffix(host, ".pages.dev") {
		subdomain := strings.TrimSuffix(host, ".pages.dev")
		if subdomain != "" && !strings.HasPrefix(subdomain, ".") && !strings.HasSuffix(subdomain, ".") {
			return true
		}
	}
	return false
}

// turnstileMiddleware memvalidasi token Cloudflare Turnstile dari header X-Turnstile-Token, body JSON (POST), atau query param (GET)
func turnstileMiddleware(secretKey string) fiber.Handler {
	httpClient := &http.Client{Timeout: 8 * time.Second}

	return func(c *fiber.Ctx) error {
		token := strings.TrimSpace(c.Get("X-Turnstile-Token"))

		if token == "" && c.Method() == fiber.MethodPost {
			var bodyMap map[string]interface{}
			if err := json.Unmarshal(c.Body(), &bodyMap); err == nil {
				if rawVal, ok := bodyMap["cf-turnstile-response"].(string); ok && strings.TrimSpace(rawVal) != "" {
					token = strings.TrimSpace(rawVal)
				} else if rawVal, ok := bodyMap["turnstileToken"].(string); ok && strings.TrimSpace(rawVal) != "" {
					token = strings.TrimSpace(rawVal)
				}
			}
		}

		if token == "" && c.Method() == fiber.MethodGet {
			if q := strings.TrimSpace(c.Query("turnstileToken")); q != "" {
				token = q
			} else if q := strings.TrimSpace(c.Query("cf-turnstile-response")); q != "" {
				token = q
			}
		}

		if token == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"status":  "error",
				"success": false,
				"message": "Verifikasi keamanan CAPTCHA wajib diselesaikan.",
				"error":   "Verifikasi keamanan CAPTCHA wajib diselesaikan.",
			})
		}

		formValues := url.Values{}
		formValues.Set("secret", secretKey)
		formValues.Set("response", token)
		if clientIP := strings.TrimSpace(c.IP()); clientIP != "" {
			formValues.Set("remoteip", clientIP)
		}

		req, err := http.NewRequestWithContext(
			c.UserContext(),
			http.MethodPost,
			"https://challenges.cloudflare.com/turnstile/v0/siteverify",
			strings.NewReader(formValues.Encode()),
		)
		if err != nil {
			log.Printf("[ERROR] Gagal membuat request Turnstile: %v", err)
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"status":  "error",
				"success": false,
				"message": "Gagal memproses verifikasi keamanan server.",
				"error":   "Gagal memproses verifikasi keamanan server.",
			})
		}
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

		resp, err := httpClient.Do(req)
		if err != nil {
			log.Printf("[ERROR] Gagal menghubungi server Cloudflare Turnstile: %v", err)
			return c.Status(fiber.StatusBadGateway).JSON(fiber.Map{
				"status":  "error",
				"success": false,
				"message": "Layanan verifikasi keamanan sedang tidak terjangkau. Silakan coba lagi.",
				"error":   "Layanan verifikasi keamanan sedang tidak terjangkau.",
			})
		}
		defer resp.Body.Close()

		var verifyResult struct {
			Success    bool     `json:"success"`
			ErrorCodes []string `json:"error-codes"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&verifyResult); err != nil {
			log.Printf("[ERROR] Gagal membaca respons Cloudflare Turnstile: %v", err)
			return c.Status(fiber.StatusBadGateway).JSON(fiber.Map{
				"status":  "error",
				"success": false,
				"message": "Respons verifikasi keamanan tidak valid.",
				"error":   "Respons verifikasi keamanan tidak valid.",
			})
		}

		if !verifyResult.Success {
			log.Printf("[WARNING] Verifikasi Turnstile ditolak (IP: %s, Codes: %v)", c.IP(), verifyResult.ErrorCodes)
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"status":  "error",
				"success": false,
				"message": "Verifikasi keamanan CAPTCHA tidak valid atau sudah kedaluwarsa. Silakan centang ulang.",
				"error":   "Verifikasi keamanan CAPTCHA tidak valid atau sudah kedaluwarsa.",
			})
		}

		return c.Next()
	}
}

func main() {
	log.Println("[*] Menghubungkan ke Firebase...")
	config.InitFirebase()
	defer config.FirestoreClient.Close()
	log.Println("[OK] Firebase Firestore berhasil terhubung!")

	app := fiber.New(fiber.Config{
		AppName:     "PT Mitra Media Data API",
		ProxyHeader: fiber.HeaderXForwardedFor,
		BodyLimit:   8 * 1024 * 1024, // 8 MB untuk mengakomodasi upload poster maksimal 5 MB + metadata
	})

	app.Use(logger.New())

	// 1. Konfigurasi CORS (Whitelist domain & subdomain Cloudflare Tunnel / Pages)
	allowedOriginsRaw := os.Getenv("ALLOWED_ORIGINS")
	if allowedOriginsRaw == "" {
		allowedOriginsRaw = "http://localhost:8080,http://localhost:3000,http://localhost:5173"
	}
	allowedOriginsList := strings.Split(normalizeOrigins(allowedOriginsRaw), ",")

	app.Use(cors.New(cors.Config{
		AllowOriginsFunc: func(origin string) bool {
			return isOriginAllowed(origin, allowedOriginsList)
		},
		AllowHeaders:     "Origin, Content-Type, Accept, Authorization, X-API-Key, X-Turnstile-Token",
		AllowMethods:     "GET, POST, PUT, DELETE, OPTIONS",
		AllowCredentials: false,
	}))

	// 2. Security headers dasar
	app.Use(func(c *fiber.Ctx) error {
		c.Set("X-Content-Type-Options", "nosniff")
		c.Set("X-Frame-Options", "DENY")
		c.Set("X-XSS-Protection", "1; mode=block")
		c.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		c.Set("Permissions-Policy", "geolocation=(self), camera=(), microphone=()")
		return c.Next()
	})

	// 3. Rate limiter global per IP klien
	app.Use(limiter.New(limiter.Config{
		Max:        100,
		Expiration: 1 * time.Minute,
		KeyGenerator: func(c *fiber.Ctx) string {
			return c.IP()
		},
	}))

	// 4. Inisialisasi service & handler
	authService := services.NewAuthService()
	seedCtx, seedCancel := context.WithTimeout(context.Background(), 15*time.Second)
	if err := authService.SeedDefaultUsers(seedCtx); err != nil {
		log.Printf("[WARNING] Gagal seeding akun default: %v", err)
	}
	seedCancel()

	authHandler := handlers.NewAuthHandler(authService)
	packageHandler := handlers.NewPackageHandler()
	customerHandler := handlers.NewCustomerHandler()
	uploadHandler := handlers.NewUploadHandler()
	posterHandler := handlers.NewPosterHandler()

	// 5. Setup Autentikasi Multi-Peran & Fallback API Key
	adminAPIKey := strings.TrimSpace(os.Getenv("ADMIN_API_KEY"))
	if adminAPIKey == "" {
		if os.Getenv("RENDER") != "" {
			log.Fatal("[FATAL] ADMIN_API_KEY wajib diatur di environment Render!")
		}
		log.Println("[WARNING] ADMIN_API_KEY kosong, menggunakan kunci lokal development.")
		adminAPIKey = "dev-local-only-key-32chars!"
	}

	turnstileSecretKey := strings.TrimSpace(os.Getenv("TURNSTILE_SECRET_KEY"))
	if turnstileSecretKey == "" {
		if os.Getenv("RENDER") != "" {
			log.Fatal("[FATAL] TURNSTILE_SECRET_KEY wajib diatur di environment Render!")
		}
		log.Println("[WARNING] TURNSTILE_SECRET_KEY kosong, menggunakan dummy secret key Cloudflare untuk development lokal.")
		turnstileSecretKey = "0x4AAAAAAGoyWNqek9T26k1wjb6mXsea9fU"
	}

	authenticated := authMiddleware(authService, adminAPIKey)
	verifyTurnstile := turnstileMiddleware(turnstileSecretKey)
	onlyAdmin := requireRoles("admin")
	adminOrLeader := requireRoles("admin", "leader")
	techOrSupervisor := requireRoles("technician", "leader", "admin")

	// Rate limiter khusus endpoint publik & login
	loginLimiter := limiter.New(limiter.Config{
		Max:        10,
		Expiration: 5 * time.Minute,
		KeyGenerator: func(c *fiber.Ctx) string {
			return "login:" + c.IP()
		},
		LimitReached: func(c *fiber.Ctx) error {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"success": false,
				"error":   "Terlalu banyak percobaan login. Silakan coba lagi dalam 5 menit.",
			})
		},
	})

	registerLimiter := limiter.New(limiter.Config{
		Max:        5,
		Expiration: 10 * time.Minute,
		KeyGenerator: func(c *fiber.Ctx) string {
			return "reg:" + c.IP()
		},
		LimitReached: func(c *fiber.Ctx) error {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"status":  "error",
				"message": "Terlalu banyak percobaan pendaftaran. Silakan coba lagi beberapa menit lagi.",
			})
		},
	})

	statusLimiter := limiter.New(limiter.Config{
		Max:        20,
		Expiration: 1 * time.Minute,
		KeyGenerator: func(c *fiber.Ctx) string {
			return "status:" + c.IP()
		},
		LimitReached: func(c *fiber.Ctx) error {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"status":  "error",
				"message": "Terlalu banyak permintaan cek status. Tunggu sebentar lalu coba lagi.",
			})
		},
	})

	// Health check
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":  "OK",
			"message": "API is running!",
		})
	})

	// Public routes
	app.Get("/api/packages", packageHandler.GetActivePackages)
	app.Post("/api/customers/register", registerLimiter, verifyTurnstile, customerHandler.RegisterFromWebForm)
	app.Get("/api/customers/register", customerHandler.RegisterInfo)
	app.Get("/api/customers/status/:code", statusLimiter, verifyTurnstile, customerHandler.GetStatusByCode)
	app.Get("/api/customers/status-by-phone/:phone", statusLimiter, verifyTurnstile, customerHandler.GetStatusByPhone)

	// Auth routes
	app.Post("/api/auth/login", loginLimiter, authHandler.Login)
	app.Post("/api/auth/register", registerLimiter, authHandler.Register)
	app.Get("/api/auth/me", authenticated, authHandler.Me)
	app.Post("/api/auth/logout", authenticated, authHandler.Logout)
	app.Put("/api/auth/change-password", authenticated, authHandler.ChangePassword)

	// User management routes (Khusus Admin)
	// User management routes (Baca: Admin & Leader | Tulis/Hapus: Khusus Admin)
	app.Get("/api/admin/users", authenticated, adminOrLeader, authHandler.GetAllUsers)
	app.Post("/api/admin/users", authenticated, onlyAdmin, authHandler.CreateUser)
	app.Put("/api/admin/users/:id", authenticated, onlyAdmin, authHandler.UpdateUser)
	app.Delete("/api/admin/users/:id", authenticated, onlyAdmin, authHandler.DeleteUser)

	// Package management routes (Baca: Admin & Leader | Tulis/Hapus: Khusus Admin)
	app.Get("/api/admin/packages", authenticated, adminOrLeader, packageHandler.GetAllPackages)
	app.Post("/api/admin/packages", authenticated, onlyAdmin, packageHandler.CreatePackage)
	app.Put("/api/admin/packages/:id", authenticated, onlyAdmin, packageHandler.UpdatePackage)
	app.Delete("/api/admin/packages/:id", authenticated, onlyAdmin, packageHandler.DeletePackage)

	// Customer operational routes (Pemisahan izin Admin vs Leader)
	app.Get("/api/admin/customers", authenticated, adminOrLeader, customerHandler.GetAllCustomers)
	app.Get("/api/admin/customers/:id", authenticated, adminOrLeader, customerHandler.GetCustomerById)
	app.Delete("/api/admin/customers/:id", authenticated, onlyAdmin, customerHandler.DeleteCustomer)
	app.Put("/api/admin/customers/:id/verify-payment", authenticated, onlyAdmin, customerHandler.VerifyPayment)
	app.Put("/api/admin/customers/:id/schedule", authenticated, adminOrLeader, customerHandler.ScheduleTechnician)
	app.Put("/api/admin/customers/:id/approve", authenticated, adminOrLeader, customerHandler.ApproveReport)
	app.Put("/api/admin/customers/:id/request-revision", authenticated, adminOrLeader, customerHandler.RequestRevision)

	// Technician & Upload routes
	app.Post("/api/uploads/installation-photo", authenticated, techOrSupervisor, uploadHandler.UploadInstallationPhoto)
	app.Post("/api/uploads/poster", authenticated, onlyAdmin, uploadHandler.UploadPoster)
	app.Get("/api/technician/jobs/:technician", authenticated, techOrSupervisor, customerHandler.GetJobsForTechnician)
	app.Put("/api/technician/jobs/:id/start", authenticated, techOrSupervisor, customerHandler.StartInstallation)
	app.Put("/api/technician/jobs/:id/submit-report", authenticated, techOrSupervisor, customerHandler.SubmitTechnicianReport)

	// Poster / Brosur routes
	app.Get("/api/poster", posterHandler.GetPublicPoster)                                // Publik (untuk website)
	app.Get("/api/admin/poster", authenticated, onlyAdmin, posterHandler.GetAdminPoster) // Admin (Flutter)
	app.Put("/api/admin/poster", authenticated, onlyAdmin, posterHandler.SavePoster)
	app.Delete("/api/admin/poster", authenticated, onlyAdmin, posterHandler.DeletePoster)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("[*] Server running on port %s", port)
	log.Fatal(app.Listen(":" + port))
}
