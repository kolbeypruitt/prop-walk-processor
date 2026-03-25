package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

type WebhookPayload struct {
	PhotoID    string `json:"photo_id"`
	PropertyID string `json:"property_id"`
	StoragePath string `json:"storage_path"`
	RoomKey    string `json:"room_key"`
}

type WebhookHandler struct {
	secret string
	jobCh  chan<- WebhookPayload
}

func NewWebhookHandler(secret string, jobCh chan<- WebhookPayload) *WebhookHandler {
	return &WebhookHandler{secret: secret, jobCh: jobCh}
}

func (h *WebhookHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Validate webhook secret
	if h.secret != "" {
		auth := r.Header.Get("Authorization")
		if auth != "Bearer "+h.secret {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
	}

	var payload WebhookPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, "invalid payload", http.StatusBadRequest)
		return
	}

	if payload.PhotoID == "" || payload.StoragePath == "" {
		http.Error(w, "missing required fields", http.StatusBadRequest)
		return
	}

	select {
	case h.jobCh <- payload:
		slog.Info("webhook job queued", "photo_id", payload.PhotoID)
		w.WriteHeader(http.StatusAccepted)
		json.NewEncoder(w).Encode(map[string]string{"status": "queued"})
	default:
		slog.Warn("job queue full, rejecting webhook", "photo_id", payload.PhotoID)
		http.Error(w, "queue full, try again later", http.StatusServiceUnavailable)
	}
}
