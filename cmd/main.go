package main

import (
	"net/http"

	"github.com/sirupsen/logrus"
	"github.com/dr3vv5/morse/internal/server"
)

func main() {
    logrus.SetLevel(logrus.DebugLevel) // Set the log level to Debug for detailed output
    logrus.Info("Starting server...") // Log an informational message indicating that the server is starting

    serverInstance := server.CreateServer(logrus.StandardLogger()) // Create a new server instance using the standard logger from logrus
    logrus.Infof("Server is running on %s", serverInstance.Srv.Addr)

    if err := serverInstance.Srv.ListenAndServe(); err != nil { // Start the server and listen for incoming requests
        if err == http.ErrServerClosed { // Check if the error is due to the server being closed gracefully
            logrus.Info("Server stopped gracefully")
        }
		// Log the error and exit if the server fails to start
        logrus.Fatalf("Could not listen on %s: %v", serverInstance.Srv.Addr, err)
    }
} 