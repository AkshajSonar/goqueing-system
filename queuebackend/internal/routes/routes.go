package routes

import (
	"smart-queue-backend/internal/controllers"

	"github.com/gorilla/mux"
)

func RegisterRoutes() *mux.Router {
	r := mux.NewRouter()

	r.HandleFunc("/health", controllers.HealthCheck).Methods("GET")

	return r
}
