package main

import (
	"log"
	"net/http"

	"smart-queue-backend/internal/config"
	"smart-queue-backend/internal/routes"
)

func main() {
	// Load environment variables
	config.LoadEnv()

	// Connect MongoDB
	config.ConnectMongo()

	// Register routes
	router := routes.RegisterRoutes()

	port := config.GetEnv("SERVER_PORT")
	log.Println("🚀 Server running on :" + port)

	log.Fatal(http.ListenAndServe(":"+port, router))
}
