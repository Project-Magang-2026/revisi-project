package main

import (
	"crypto/subtle"
	"log"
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
)

// apiKeyAuth memvalidasi API Key pada route admin dan teknisi secara constant-time
func apiKeyAuth(requiredKey string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		apiKey := c.Get("X-API-Key")
		if apiKey == "" || subtle.ConstantTimeCompare([]byte(apiKey), []byte(requiredKey)) != 1 {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "Unauthorized: API key invalid or missing",
			})
		}
		return c.Next()
	}
}

// normalizeOrigins memastikan daftar origin dipisah koma tanpa spasi berlebih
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

func main() {
	log.Println("[*] Menghubungkan ke Firebase...")
	config.InitFirebase()
	defer config.FirestoreClient.Close()
	log.Println("[OK] Firebase Firestore berhasil terhubung!")

	app := fiber.New(fiber.Config{
		AppName:     "PT Mitra Media Data API",
		ProxyHeader: fiber.HeaderXForwardedFor,
		BodyLimit:   4 * 1024 * 1024, // 4 MB
	})
	
	app.Use(logger.New())

// Serve file upload
uploadRoot := os.Getenv("UPLOAD_DIR")
if strings.TrimSpace(uploadRoot) == "" {
	uploadRoot = "./uploads"
}

app.Static("/uploads", uploadRoot)

	// 1. Konfigurasi CORS (Whitelist domain & subdomain Cloudflare Tunnel)
	allowedOriginsRaw := os.Getenv("ALLOWED_ORIGINS")
	if allowedOriginsRaw == "" {
		allowedOriginsRaw = "http://localhost:8080,http://localhost:3000,http://localhost:5173"
	}
	allowedOriginsList := strings.Split(normalizeOrigins(allowedOriginsRaw), ",")

	app.Use(cors.New(cors.Config{
		AllowOriginsFunc: func(origin string) bool {
			return isOriginAllowed(origin, allowedOriginsList)
		},
		AllowHeaders:     "Origin, Content-Type, Accept, Authorization, X-API-Key",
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

	// 4. Inisialisasi handler
// 4. Inisialisasi handler
	packageHandler := handlers.NewPackageHandler()
	customerHandler := handlers.NewCustomerHandler()
	uploadHandler := handlers.NewUploadHandler()

	// 5. Setup API Key untuk route admin dan teknisi
	adminAPIKey := strings.TrimSpace(os.Getenv("ADMIN_API_KEY"))
	if adminAPIKey == "" {
		if os.Getenv("RENDER") != "" {
			log.Fatal("[FATAL] ADMIN_API_KEY wajib diatur di environment Render!")
		}
		log.Println("[WARNING] ADMIN_API_KEY kosong, menggunakan kunci lokal development.")
		adminAPIKey = "dev-local-only-key-32chars!"
	}
	adminAuth := apiKeyAuth(adminAPIKey)

	// Rate limiter khusus endpoint publik sensitif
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
	// Public routes
	app.Get("/api/packages", packageHandler.GetActivePackages)
	app.Post("/api/customers/register", registerLimiter, customerHandler.RegisterFromWebForm)
	app.Get("/api/customers/register", customerHandler.RegisterInfo)
	app.Get("/api/customers/status/:code", statusLimiter, customerHandler.GetStatusByCode)
	app.Get("/api/customers/status-by-phone/:phone", statusLimiter, customerHandler.GetStatusByPhone)

	// Admin routes
	app.Get("/api/admin/packages", adminAuth, packageHandler.GetAllPackages)
	app.Post("/api/admin/packages", adminAuth, packageHandler.CreatePackage)
	app.Put("/api/admin/packages/:id", adminAuth, packageHandler.UpdatePackage)
	app.Delete("/api/admin/packages/:id", adminAuth, packageHandler.DeletePackage)

	app.Get("/api/admin/customers", adminAuth, customerHandler.GetAllCustomers)
	app.Get("/api/admin/customers/:id", adminAuth, customerHandler.GetCustomerById)
	app.Put("/api/admin/customers/:id/verify-payment", adminAuth, customerHandler.VerifyPayment)
	app.Put("/api/admin/customers/:id/schedule", adminAuth, customerHandler.ScheduleTechnician)
	app.Put("/api/admin/customers/:id/approve", adminAuth, customerHandler.ApproveReport)
	app.Put("/api/admin/customers/:id/request-revision", adminAuth, customerHandler.RequestRevision)
// Upload routes
	app.Post("/api/uploads/installation-photo", adminAuth, uploadHandler.UploadInstallationPhoto)
	
	// Technician routes
	app.Get("/api/technician/jobs/:technician", adminAuth, customerHandler.GetJobsForTechnician)
	app.Put("/api/technician/jobs/:id/start", adminAuth, customerHandler.StartInstallation)
	app.Put("/api/technician/jobs/:id/submit-report", adminAuth, customerHandler.SubmitTechnicianReport)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("[*] Server running on port %s", port)
	log.Fatal(app.Listen(":" + port))
}
