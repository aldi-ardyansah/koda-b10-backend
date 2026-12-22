package main

import (
	"log"
	"os"

	"github.com/aldi-ardyansah/koda-b10-backend/internal/config"
	"github.com/aldi-ardyansah/koda-b10-backend/internal/router"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatal("Failed to load .env")
	}

	db, err := config.DBConnection()
	if err != nil {
		log.Fatalf("Database connection failed: %v", err)
	}
	defer db.Close()

	r := router.SetupRouter(db)

	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "9000"
	}

	log.Printf("Server running at http://localhost:%s", port)

	if err := r.Run("localhost:" + port); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
