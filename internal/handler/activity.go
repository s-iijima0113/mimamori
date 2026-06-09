package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/s-iijima0113/mimamori/internal/model"
	"github.com/s-iijima0113/mimamori/internal/repository"
	"github.com/s-iijima0113/mimamori/internal/service"
)

type ActivityHandler struct {
	svc *service.ActivityService
}

func NewActivityHandler(svc *service.ActivityService) *ActivityHandler {
	return &ActivityHandler{svc: svc}
}

type activityRequest struct {
	Event     string    `json:"event"`
	Timestamp time.Time `json:"timestamp"`
}

func (h *ActivityHandler) Handle(w http.ResponseWriter, r *http.Request) {
	token := r.Header.Get("X-Tasker-Token")
	if token == "" {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	var req activityRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	if req.Event != model.EventScreenOn && req.Event != model.EventScreenOff {
		http.Error(w, "invalid event", http.StatusBadRequest)
		return
	}

	if req.Timestamp.IsZero() {
		req.Timestamp = time.Now()
	}

	_, _, err := h.svc.RecordActivity(r.Context(), token, req.Event, req.Timestamp)
	if err != nil {
		if errors.Is(err, repository.ErrMemberNotFound) {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}
