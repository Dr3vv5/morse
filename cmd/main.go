package main

import (
	"log"
	"net/http"
	"os"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

func main() {
	logger := log.New(os.Stdout, "MorseServer: ", log.LstdFlags)

	serverInstance := server.CreateServer(logger) // Create a new server instance using the standard logger from logrus
	logger.Printf("Server is running on %s", serverInstance.Srv.Addr)

	if err := serverInstance.Srv.ListenAndServe(); err != nil { // Start the server and listen for incoming requests
		if err == http.ErrServerClosed { // Check if the error is due to the server being closed gracefully
			logger.Println("Server stopped gracefully")
		}
		// Log the error and exit if the server fails to start
		logger.Fatalf("Could not listen on %s: %v", serverInstance.Srv.Addr, err)
	}
}
