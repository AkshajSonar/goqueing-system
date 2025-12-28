package main

import (
	"log"
	"net/http"

	"smart-queue-backend/internal/config"
	"smart-queue-backend/internal/routes"
)

func main() {
	// Connect MongoDB
	config.ConnectMongo()

	// Register routes
	router := routes.RegisterRoutes()

	log.Println("Server running on :8080")
	log.Fatal(http.ListenAndServe(":8080", router))
}
