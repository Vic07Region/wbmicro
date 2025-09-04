package http

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"

	"wbmicrotw/internal/entity"
)

type Handler struct {
	svc entity.OrderService
}

func NewHandler(svc entity.OrderService) *Handler { return &Handler{svc: svc} }

func (h *Handler) GetOrder(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/order/")
	if id == "" {
		http.Error(w, "missing id", http.StatusBadRequest)
		return
	}

	o, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	err = json.NewEncoder(w).Encode(o)
	if err != nil {
		log.Println("failed json encoding orders", err)
	}
}

func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write([]byte(`{"status":"ok"}`)); err != nil {
		log.Println("failed to write response error:", err)
	}
}
