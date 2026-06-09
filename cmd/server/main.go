package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"

	_ "github.com/lib/pq"

	"github.com/s-iijima0113/mimamori/internal/handler"
	"github.com/s-iijima0113/mimamori/internal/repository"
	"github.com/s-iijima0113/mimamori/internal/service"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	db, err := sql.Open("postgres", os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		log.Fatal("failed to connect to database:", err)
	}

	memberRepo := repository.NewMemberRepository(db)
	logRepo := repository.NewLogRepository(db)
	activitySvc := service.NewActivityService(memberRepo, logRepo)
	activityHandler := handler.NewActivityHandler(activitySvc)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /activity", activityHandler.Handle)
	// TODO: mux.HandleFunc("POST /webhook", webhookHandler.Handle)
	// TODO: mux.HandleFunc("GET /health", healthHandler.Handle)

	log.Printf("server starting on :%s", port)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatal(err)
	}
}
