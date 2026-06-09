package main

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"os"

	_ "github.com/lib/pq"

	"github.com/s-iijima0113/mimamori/internal/handler"
	lineClient "github.com/s-iijima0113/mimamori/internal/line"
	"github.com/s-iijima0113/mimamori/internal/repository"
	"github.com/s-iijima0113/mimamori/internal/scheduler"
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

	line := lineClient.NewClient(
		os.Getenv("LINE_CHANNEL_SECRET"),
		os.Getenv("LINE_CHANNEL_ACCESS_TOKEN"),
	)

	memberRepo := repository.NewMemberRepository(db)
	logRepo := repository.NewLogRepository(db)
	familyRepo := repository.NewFamilyRepository(db)

	activitySvc := service.NewActivityService(memberRepo, logRepo)
	resolveSvc := service.NewResolveService(familyRepo, memberRepo, line)
	alertSvc := service.NewAlertService(memberRepo, line)

	watcher := scheduler.NewWatcher(alertSvc)
	go watcher.Start(context.Background())

	activityHandler := handler.NewActivityHandler(activitySvc)
	webhookHandler := handler.NewWebhookHandler(line, resolveSvc)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /activity", activityHandler.Handle)
	mux.HandleFunc("POST /webhook", webhookHandler.Handle)
	mux.HandleFunc("GET /health", handler.HandleHealth)

	log.Printf("server starting on :%s", port)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatal(err)
	}
}
