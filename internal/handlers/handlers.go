package handlers

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

func findIndexFile() (string, error) {
	// Define the possible paths to the index.html file
	if _, err := os.Stat("index.html"); err == nil {
		return "index.html", nil
	}
	candidatePath := filepath.Join("..", "index.html")
	if _, err := os.Stat(candidatePath); err == nil {
		return candidatePath, nil
	}
	return "", fmt.Errorf("index.html not found")
}
func RootHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	indexPath, err := findIndexFile()
	if err != nil {
		log.Printf("Error finding index.html: %v", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	data, err := os.ReadFile(indexPath)
	if err != nil {
		log.Printf("Error reading index.html: %v", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, err = w.Write(data)
	if err != nil {
		log.Printf("Error writing response: %v", err)
	}
}
func UploadHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	file, header, err := r.FormFile("myFile")
	if err != nil {
		http.Error(w, "Failed to read file", http.StatusInternalServerError)
		return
	}
	defer file.Close()
	// Generate a safe filename based on the current timestamp
	data, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, "Failed to read file content", http.StatusInternalServerError)
		return
	}
	inputText := string(data)
	convertedText, err := service.Conversation(inputText)
	if err != nil {
		http.Error(w, "Failed to convert text", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/plain")
	timestamp := time.Now().Format("20060102_150405")
	ext := filepath.Ext(header.Filename)
	if ext == "" {
		ext = ".txt" // Default to .txt if no extension is provided
	}
	filename := timestamp + ext
	// Create a temporary file to save the uploaded content
	err = os.WriteFile(filename, []byte(convertedText), 0755)
	if err != nil {
		log.Printf("Error saving file: %v", err)
		http.Error(w, "Failed to save file", http.StatusInternalServerError)
		return
	}
	log.Printf("File saved as: %s", filename)
	_, err = w.Write([]byte(convertedText))
	if err != nil {
		log.Printf("Error writing response: %v", err)
	}
}
