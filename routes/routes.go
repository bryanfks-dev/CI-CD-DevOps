package routes

import (
	"main/handler"
	"main/infrastructure/server"
)

// NewRoutes is a function that initializes the routes for the server.
// It takes a pointer to a Server instance and sets up the HTTP handlers.
func NewRoutes(server *server.Server) {
	server.Mux.HandleFunc("/", handler.Get)
}
