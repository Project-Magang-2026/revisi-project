package main

import (
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"

	"backend-mitra-media/config"
	"backend-mitra-media/handlers"
)

func main() {
	// Initialize Firebase
	log.Println("[*] Menghubungkan ke Firebase...")
	config.InitFirebase()
	defer config.FirestoreClient.Close()
	log.Println("[OK] Firebase Firestore berhasil terhubung!")

	// Initialize Fiber
	app := fiber.New(fiber.Config{
		AppName: "PT Mitra Media Data API",
	})

	// Middleware
	app.Use(logger.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowHeaders: "Origin, Content-Type, Accept, Authorization",
		AllowMethods: "GET, POST, PUT, DELETE, PATCH, OPTIONS",
	}))

	// Initialize handlers
	packageHandler := handlers.NewPackageHandler()
	customerHandler := handlers.NewCustomerHandler()

	// Health check
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":  "OK",
			"message": "API is running!",
		})
	})

	// ============ PUBLIC ROUTES ============

	// Packages (untuk web form)
	app.Get("/api/packages", packageHandler.GetActivePackages)

	// Customer Registration
	app.Post("/api/customers/register", customerHandler.RegisterFromWebForm)
	app.Get("/api/customers/register", customerHandler.RegisterInfo)

	// Customer Status Check (2 endpoint!)
	app.Get("/api/customers/status/:code", customerHandler.GetStatusByCode)
	app.Get("/api/customers/status-by-phone/:phone", customerHandler.GetStatusByPhone)

	// ============ ADMIN ROUTES ============

	app.Get("/api/admin/packages", packageHandler.GetAllPackages)
	app.Post("/api/admin/packages", packageHandler.CreatePackage)
	app.Put("/api/admin/packages/:id", packageHandler.UpdatePackage)
	app.Delete("/api/admin/packages/:id", packageHandler.DeletePackage)
	// Customer Workflow
	app.Put("/api/admin/customers/:id/status", customerHandler.UpdateCustomerStatus)

	app.Get("/api/admin/customers", customerHandler.GetAllCustomers)
	app.Get("/api/admin/customers/:id", customerHandler.GetCustomerById)
	// ============ WORKFLOW ROUTES ============

	// Admin workflow
	app.Put("/api/admin/customers/:id/verify-payment", customerHandler.VerifyPayment)
	app.Put("/api/admin/customers/:id/schedule", customerHandler.ScheduleTechnician)
	app.Put("/api/admin/customers/:id/approve", customerHandler.ApproveReport)
	app.Put("/api/admin/customers/:id/request-revision", customerHandler.RequestRevision)

	// Technician workflow
	app.Get("/api/technician/jobs/:technician", customerHandler.GetJobsForTechnician)
	app.Put("/api/technician/jobs/:id/start", customerHandler.StartInstallation)
	app.Put("/api/technician/jobs/:id/submit-report", customerHandler.SubmitTechnicianReport)

	// Start server
	port := "8080"
	log.Printf("[*] Server running on http://localhost:%s", port)
	log.Println("[*] Endpoints:")
	log.Println("   GET    /health")
	log.Println("   GET    /api/packages")
	log.Println("   POST   /api/customers/register")
	log.Println("   GET    /api/customers/status/:code")
	log.Println("   GET    /api/customers/status-by-phone/:phone")
	log.Println("   GET    /api/admin/packages")
	log.Println("   POST   /api/admin/packages")
	log.Println("   PUT    /api/admin/packages/:id")
	log.Println("   DELETE /api/admin/packages/:id")
	log.Println("   GET    /api/admin/customers")
	log.Println("   GET    /api/admin/customers/:id")

	log.Fatal(app.Listen(":" + port))
}
