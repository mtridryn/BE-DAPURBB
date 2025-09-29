package main

import (
	"log"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"

	"be-dapurbundabahagia/config"
	"be-dapurbundabahagia/database/seeders"
	"be-dapurbundabahagia/migrations"
	"be-dapurbundabahagia/routes"
)

func main() {
	// Load .env file
	if err := godotenv.Load(); err != nil {
		log.Println("⚠️  No .env file found, using system environment")
	}

	// Load config
	cfg := config.LoadConfig()

	// Debug DSN
	log.Println("Using DSN:", cfg.DB.DSN)

	// Init DB
	db, err := migrations.InitDB(cfg.DB.DSN)
	if err != nil {
		log.Fatal("init db:", err)
	}

	// Run migrations
	if err := migrations.RunMigrations(db, "./database/migrations"); err != nil {
		log.Println("⚠️ migrate warning:", err)
	}

	// Run seeder if enabled
	if os.Getenv("RUN_SEEDER") == "true" {
		if err := seeders.RunSeeder(db); err != nil {
			log.Fatal("seeder:", err)
		}
		log.Println("✅ Seeder executed")
	}

	// Setup Fiber
	app := fiber.New()
	routes.RegisterRoutes(app, db, cfg)

	// Run server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8001"
	}
	log.Println("🚀 Server running at http://localhost:" + port)
	log.Fatal(app.Listen(":" + port))
}
