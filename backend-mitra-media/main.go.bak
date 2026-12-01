package main

import (
	"log"
	"os"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	"github.com/gofiber/fiber/v2/middleware/logger"

	"backend-mitra-media/config"
	"backend-mitra-media/handlers"
)

// apiKeyAuth adalah middleware untuk memvalidasi API Key
func apiKeyAuth(requiredKey string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		apiKey := c.Get("X-API-Key")
		if apiKey == "" || apiKey != requiredKey {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "Unauthorized: API key invalid or missing",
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
	})

	app.Use(logger.New())

	// ✅ 1. CORS yang lebih aman (Whitelist domain)
	allowedOrigins := os.Getenv("ALLOWED_ORIGINS")
	if allowedOrigins == "" {
		allowedOrigins = "https://revisi-project.onrender.com,http://localhost:8080"
	}
	app.Use(cors.New(cors.Config{
		AllowOrigins:     allowedOrigins,
		AllowHeaders:     "Origin, Content-Type, Accept, Authorization, X-API-Key",
		AllowMethods:     "GET, POST, PUT, DELETE, OPTIONS",
		AllowCredentials: true,
	}))

	app.Use(func(c *fiber.Ctx) error {
		c.Set("X-Content-Type-Options", "nosniff")
		c.Set("X-Frame-Options", "DENY")
		c.Set("X-XSS-Protection", "1; mode=block")
		c.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		c.Set("Permissions-Policy", "geolocation=(self), camera=(), microphone=()")
		return c.Next()
	})

	// ✅ 2. Rate Limiter Global (Mencegah spam/brute force)
	app.Use(limiter.New(limiter.Config{
		Max:        100, // Maksimal 100 request per menit per IP
		Expiration: 1 * time.Minute,
		KeyGenerator: func(c *fiber.Ctx) string {
			return c.IP()
		},
	}))

	// ✅ 3. Inisialisasi Handler (PASTIKAN BARIS INI ADA)
	packageHandler := handlers.NewPackageHandler()
	customerHandler := handlers.NewCustomerHandler()

	// ✅ 4. Setup API Key untuk proteksi route Admin/Teknisi
	adminAPIKey := os.Getenv("ADMIN_API_KEY")
	if adminAPIKey == "" {
		adminAPIKey = "change-this-in-production-32chars!" // Fallback untuk development
	}

	// Simpan hasil fungsi ke variabel 'adminAuth' agar bisa dipakai di route
	adminAuth := apiKeyAuth(adminAPIKey)

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "OK", "message": "API is running!"})
	})

	// PUBLIC ROUTES (Tidak butuh auth)
	app.Get("/api/packages", packageHandler.GetActivePackages)
	app.Post("/api/customers/register", customerHandler.RegisterFromWebForm)
	app.Get("/api/customers/register", customerHandler.RegisterInfo)
	app.Get("/api/customers/status/:code", customerHandler.GetStatusByCode)
	app.Get("/api/customers/status-by-phone/:phone", customerHandler.GetStatusByPhone)

	// ✅ ADMIN ROUTES (Diproteksi oleh adminAuth)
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

	// ✅ TECHNICIAN ROUTES (Diproteksi oleh adminAuth)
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
