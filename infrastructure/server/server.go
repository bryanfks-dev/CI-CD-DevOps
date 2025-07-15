package server

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
)

// Server is a struct that holds the HTTP server configuration.
type Server struct {
	// Mux is the HTTP request multiplexer.
	Mux *http.ServeMux
}

// NewServer is a constructor function that initializes a new Server
// instance. Returns a pointer to a Server instance with a new ServeMux.
func NewServer() *Server {
	mux := http.NewServeMux()

	instance := &Server{
		Mux: mux,
	}
	return instance
}

// Start is a method that starts the HTTP server on the specified port.
// It returns an error if the port number is less than or equal to 1024.
func (s *Server) Start(port int) error {
	if port <= 1024 {
		return errors.New("port number must be greater than 1024")
	}

	portStr := ":" + strconv.Itoa(port)
	fmt.Println("Starting server and listen to " + portStr)

	return http.ListenAndServe(portStr, s.Mux)
}
