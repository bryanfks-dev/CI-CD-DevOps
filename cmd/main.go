package main

import (
	"main/infrastructure/server"
	"main/routes"
)

// main is the entry point of the application.
// It initializes the server and sets up the routes.
func main() {
	server := server.NewServer()
	routes.NewRoutes(server)

	if err := server.Start(3333); err != nil {
		panic("Failed to start server reason: " + err.Error())
	}
}
