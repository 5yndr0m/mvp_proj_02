package main

import (
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/limiter"
	"github.com/gofiber/fiber/v3/middleware/logger"
	recoverer "github.com/gofiber/fiber/v3/middleware/recover"
	"github.com/joho/godotenv"
	_ "github.com/syetalabs/CMS-Backend/docs"

	"github.com/syetalabs/CMS-Backend/database"
	"github.com/syetalabs/CMS-Backend/routes"
	"github.com/syetalabs/CMS-Backend/scheduler"
	"github.com/syetalabs/CMS-Backend/utils"
)

// @title           International College of Business and Technology CMS API
// @version         1.0
// @description     Backend API for International College of Business and Technology Class Management System. Handles students, teachers, classes, schedules, attendance, invoicing and financial reporting.
// @contact.name    International College of Business and Technology
// @contact.email   admin@nsapa.lk
// @host            cms-backend-icni.onrender.com
// @BasePath        /api
// @schemes         http https

// @securityDefinitions.apikey BearerAuth
// @in                         header
// @name                       Authorization
// @description                Enter your JWT token as: Bearer <token>
func main() {

	err := godotenv.Load()
	if err != nil {
		log.Println("Warning: No .env file found. Relying on system environment variables.")
	}

	// Validate required environment variables before starting
	required := []string{"JWT_SECRET", "RESEND_API_KEY", "RESEND_FROM_EMAIL", "DB_HOST", "DB_USER", "DB_NAME", "DB_PORT"}
	for _, key := range required {
		if os.Getenv(key) == "" {
			log.Fatalf("Required environment variable %s is not set", key)
		}
	}

	database.ConnectDB()
	database.MigrateDB()
	database.SeedAdmin()

	// Initialize session automation scheduler
	sessionScheduler, err := scheduler.NewScheduler()
	if err != nil {
		log.Fatal("Failed to initialize session automation scheduler: ", err)
	}
	sessionScheduler.Start()

	// Create a new Fiber instance
	app := fiber.New(fiber.Config{
		ErrorHandler: func(c fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			if e, ok := err.(*fiber.Error); ok {
				code = e.Code
			}
			return c.Status(code).JSON(fiber.Map{
				"status":  "error",
				"message": err.Error(),
			})
		},
	})

	corsOrigins := []string{"*"}
	if frontendURL := os.Getenv("FRONTEND_URL"); frontendURL != "" {
		// Supports comma-separated origins, e.g. "https://app.vercel.app,https://preview.vercel.app"
		parts := strings.Split(frontendURL, ",")
		origins := make([]string, 0, len(parts))
		for _, p := range parts {
			if t := strings.TrimSpace(p); t != "" {
				origins = append(origins, t)
			}
		}
		corsOrigins = origins
	} else {
		log.Println("Warning: FRONTEND_URL is not set — CORS is open to all origins. Set FRONTEND_URL in production.")
	}
	app.Use(cors.New(cors.Config{
		AllowOrigins: corsOrigins,
		AllowHeaders: []string{"Origin", "Content-Type", "Accept", "Authorization"},
		AllowMethods: []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
	}))

	app.Use(limiter.New(limiter.Config{
		Max:        200,
		Expiration: 1 * time.Minute,
		LimitReached: func(c fiber.Ctx) error {
			return c.Status(429).JSON(fiber.Map{"error": "Too many requests, slow down!"})
		},
	}))

	// attach middleware
	app.Use(logger.New())
	app.Use(recoverer.New())

	routes.SetupRoutes(app)

	// Serve the generated swagger.json
	app.Get("/swagger/swagger.json", func(c fiber.Ctx) error {
		return c.SendFile("./docs/swagger.json")
	})

	// Serve Swagger UI via CDN — no extra package needed
	app.Get("/swagger", func(c fiber.Ctx) error {
		html := `<!DOCTYPE html>
<html>
<head>
    <title>International College of Business and Technology CMS API</title>
    <meta charset="utf-8"/>
    <meta name="viewport" content="width=device-width, initial-scale=1">
    <link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@5/swagger-ui.css">
</head>
<body>
<div id="swagger-ui"></div>
<script src="https://unpkg.com/swagger-ui-dist@5/swagger-ui-bundle.js"></script>
<script>
    SwaggerUIBundle({
        url: "/swagger/swagger.json",
        dom_id: '#swagger-ui',
        presets: [SwaggerUIBundle.presets.apis, SwaggerUIBundle.SwaggerUIStandalonePreset],
        layout: "BaseLayout",
        deepLinking: true
    })
</script>
</body>
</html>`
		c.Set("Content-Type", "text/html")
		return c.SendString(html)
	})

	// health check route
	app.Get("/api/health", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":  "success",
			"message": utils.AcademyName() + " API is up and running!",
		})
	})

	// start the server
	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	log.Printf("Server starting on port %s...", port)
	log.Printf("Swagger UI available at http://localhost:%s/swagger", port)
	log.Printf("Session automation scheduler is running...")

	// Graceful shutdown handling
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-c
		log.Println("Gracefully shutting down...")
		sessionScheduler.Stop()
		app.Shutdown()
		os.Exit(0)
	}()

	log.Fatal(app.Listen(":" + port))

}
