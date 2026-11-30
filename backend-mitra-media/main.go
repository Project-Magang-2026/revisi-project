package main

import (
	"log"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"

	"backend-mitra-media/config"
	"backend-mitra-media/handlers"
)

func main() {
	log.Println("[*] Menghubungkan ke Firebase...")
	config.InitFirebase()
	defer config.FirestoreClient.Close()
	log.Println("[OK] Firebase Firestore berhasil terhubung!")

	app := fiber.New(fiber.Config{
		AppName: "PT Mitra Media Data API",
	})

	app.Use(logger.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowHeaders: "Origin, Content-Type, Accept, Authorization",
		AllowMethods: "GET, POST, PUT, DELETE, PATCH, OPTIONS",
	}))

	packageHandler := handlers.NewPackageHandler()
	customerHandler := handlers.NewCustomerHandler()

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "OK", "message": "API is running!"})
	})

	// PUBLIC ROUTES
	app.Get("/api/packages", packageHandler.GetActivePackages)
	app.Post("/api/customers/register", customerHandler.RegisterFromWebForm)
	app.Get("/api/customers/register", customerHandler.RegisterInfo)
	app.Get("/api/customers/status/:code", customerHandler.GetStatusByCode)
	app.Get("/api/customers/status-by-phone/:phone", customerHandler.GetStatusByPhone)

	// ADMIN ROUTES
	app.Get("/api/admin/packages", packageHandler.GetAllPackages)
	app.Post("/api/admin/packages", packageHandler.CreatePackage)
	app.Put("/api/admin/packages/:id", packageHandler.UpdatePackage)
	app.Delete("/api/admin/packages/:id", packageHandler.DeletePackage)
	app.Get("/api/admin/customers", customerHandler.GetAllCustomers)
	app.Get("/api/admin/customers/:id", customerHandler.GetCustomerById)
	app.Put("/api/admin/customers/:id/verify-payment", customerHandler.VerifyPayment)
	app.Put("/api/admin/customers/:id/schedule", customerHandler.ScheduleTechnician)
	app.Put("/api/admin/customers/:id/approve", customerHandler.ApproveReport)
	app.Put("/api/admin/customers/:id/request-revision", customerHandler.RequestRevision)

	// TECHNICIAN ROUTES
	app.Get("/api/technician/jobs/:technician", customerHandler.GetJobsForTechnician)
	app.Put("/api/technician/jobs/:id/start", customerHandler.StartInstallation)
	app.Put("/api/technician/jobs/:id/submit-report", customerHandler.SubmitTechnicianReport)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("[*] Server running on port %s", port)
	log.Println("[*] Endpoints:")
	log.Println("   POST   /api/customers/register")
	log.Println("   GET    /api/customers/status/:code")
	log.Println("   GET    /api/customers/status-by-phone/:phone")
	log.Println("   GET    /api/admin/customers")
	log.Println("   PUT    /api/admin/customers/:id/verify-payment")
	log.Println("   PUT    /api/admin/customers/:id/schedule")
	log.Println("   PUT    /api/admin/customers/:id/approve")
	log.Println("   PUT    /api/admin/customers/:id/request-revision")
	log.Println("   GET    /api/technician/jobs/:technician")
	log.Println("   PUT    /api/technician/jobs/:id/start")
	log.Println("   PUT    /api/technician/jobs/:id/submit-report")

	log.Fatal(app.Listen(":" + port))
}
