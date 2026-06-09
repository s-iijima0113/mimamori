package main

import (
	"log"
	"net/http"
	"os"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	mux := http.NewServeMux()
	// TODO: mux.HandleFunc("POST /activity", activityHandler.Handle)
	// TODO: mux.HandleFunc("POST /webhook", webhookHandler.Handle)
	// TODO: mux.HandleFunc("GET /health", healthHandler.Handle)

	log.Printf("server starting on :%s", port)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatal(err)
	}
}
