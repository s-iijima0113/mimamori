package scheduler

import (
	"context"
	"log"
	"time"

	"github.com/s-iijima0113/mimamori/internal/service"
)

type Watcher struct {
	alertSvc *service.AlertService
}

func NewWatcher(alertSvc *service.AlertService) *Watcher {
	return &Watcher{alertSvc: alertSvc}
}

// Start runs the watcher loop every hour. Should be called in a goroutine.
func (w *Watcher) Start(ctx context.Context) {
	w.run(ctx)

	ticker := time.NewTicker(time.Hour)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			w.run(ctx)
		case <-ctx.Done():
			return
		}
	}
}

func (w *Watcher) run(ctx context.Context) {
	if err := w.alertSvc.CheckAndSendAlerts(ctx); err != nil {
		log.Printf("watcher: alert check error: %v", err)
	}
	// TODO: monthly summary check (service/summary.go)
}
