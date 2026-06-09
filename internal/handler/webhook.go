package handler

import (
	"encoding/json"
	"io"
	"log"
	"net/http"

	"github.com/s-iijima0113/mimamori/internal/line"
	"github.com/s-iijima0113/mimamori/internal/service"
)

type WebhookHandler struct {
	lineClient *line.Client
	resolveSvc *service.ResolveService
}

func NewWebhookHandler(lineClient *line.Client, resolveSvc *service.ResolveService) *WebhookHandler {
	return &WebhookHandler{lineClient: lineClient, resolveSvc: resolveSvc}
}

type webhookPayload struct {
	Events []webhookEvent `json:"events"`
}

type webhookEvent struct {
	Type   string        `json:"type"`
	Source webhookSource `json:"source"`
}

type webhookSource struct {
	Type    string `json:"type"`
	GroupID string `json:"groupId"`
}

func (h *WebhookHandler) Handle(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	if !h.lineClient.VerifySignature(body, r.Header.Get("X-Line-Signature")) {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	var payload webhookPayload
	if err := json.Unmarshal(body, &payload); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	for _, event := range payload.Events {
		if event.Type == "message" && event.Source.Type == "group" {
			if err := h.resolveSvc.ResolveByLineGroup(r.Context(), event.Source.GroupID); err != nil {
				log.Printf("webhook: resolve error for group %s: %v", event.Source.GroupID, err)
			}
		}
	}

	// LINEは200以外をリトライするため、処理結果によらず200を返す
	w.WriteHeader(http.StatusOK)
}
