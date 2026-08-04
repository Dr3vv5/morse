package server

import (
	"log"
	"net/http"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/handlers"
)

type Server struct {
	Logger *log.Logger
	Srv    *http.Server
}

func StartServer(logger *log.Logger) http.Handler {
	mux := http.NewServeMux()
	// Register your handlers here
	mux.HandleFunc("/", handlers.RootHandler)
	mux.HandleFunc("/upload", handlers.UploadHandler)
	return mux
}

func CreateServer(logger *log.Logger) *Server {
	// Create a new HTTP server with the specified logger and handlers
	handler := StartServer(logger)
	srv := &http.Server{
		Addr:         ":8080",
		Handler:      handler,
		ErrorLog:     logger,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  120 * time.Second,
	}
	return &Server{ // Return a pointer to the Server struct
		Logger: logger,
		Srv:    srv,
	}
}
