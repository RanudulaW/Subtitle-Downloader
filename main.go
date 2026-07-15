package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// Define the structure of our JSON responses
type SearchResponse struct {
	Message string `json:"message"`
	Film    string `json:"film"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

func main() {
	// 1. The Default Route: Serve the frontend files
	// This tells Go to serve the files inside your 'public' directory
	fs := http.FileServer(http.Dir("./public"))
	http.Handle("/", fs)

	// 2. The API Endpoint: Handle the film search
	http.HandleFunc("/api/search", func(w http.ResponseWriter, r *http.Request) {
		// Tell the browser we are sending JSON back
		w.Header().Set("Content-Type", "application/json")

		// Capture the film name sent from the frontend URL (?title=...)
		filmName := r.URL.Query().Get("title")

		if filmName == "" {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(ErrorResponse{Error: "Please provide a film name."})
			return
		}

		// Print to the VS Code terminal to prove it worked
		fmt.Printf("SUCCESS! Backend received a search for: %s\n", filmName)

		// Create the success message and send it back to the frontend
		response := SearchResponse{
			Message: fmt.Sprintf("Successfully searched for %s", filmName),
			Film:    filmName,
		}

		// Encode the Go struct into JSON and send it
		json.NewEncoder(w).Encode(response)
	})

	// Start the server
	port := "3000"
	fmt.Printf("Server is running at http://localhost:%s\n", port)

	err := http.ListenAndServe(":"+port, nil)
	if err != nil {
		fmt.Println("Server failed to start:", err)
	}
}
