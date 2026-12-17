package main

import (
	"log"

	"github.com/aldi-ardyansah/koda-b10-backend/internal/config"
	"github.com/aldi-ardyansah/koda-b10-backend/internal/routes"
)

func main() {
	db := config.ConnectDB()
	defer db.Close()

	r := routes.SetupRoutes(db)

	if err := r.Run("localhost:9000"); err != nil {
		log.Fatal(err)
	}
}
