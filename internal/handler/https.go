package handler

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"order-service/internal/cache"
	"order-service/internal/database"
	"path/filepath"
	"strings"
)

type Handler struct {
	cache *cache.Cache
	db    *database.PostgresDB
}

func NewHandler(cache *cache.Cache, db *database.PostgresDB) *Handler {
	return &Handler{
		cache: cache,
		db:    db,
	}
}

func (h *Handler) GetOrder(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/orders/")
	orderUID := strings.TrimSpace(path)

	if orderUID == "" {
		http.Error(w, "Order ID is required", http.StatusBadRequest)
		return
	}

	order, exists := h.cache.Get(orderUID)
	if !exists {
		http.Error(w, "Order not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	json.NewEncoder(w).Encode(order)
}

func (h *Handler) GetAllOrderIDs(w http.ResponseWriter, r *http.Request) {
	orders := h.cache.GetAll()

	ids := []string{}
	for id := range orders {
		ids = append(ids, id)
	}

	response := map[string]interface{}{
		"count": len(ids),
		"ids":   ids,
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("Error encoding JSON: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
}

func (h *Handler) ShowIndexPage(w http.ResponseWriter, r *http.Request) {
	// Отдаем index.html
	http.ServeFile(w, r, "static/index.html")
}

func (h *Handler) ServeStatic(w http.ResponseWriter, r *http.Request) {
	// Отдаем статические файлы (css, js)
	staticPath := filepath.Join("static", strings.TrimPrefix(r.URL.Path, "/static/"))

	if strings.Contains(staticPath, "..") {
		http.NotFound(w, r)
		return
	}

	http.ServeFile(w, r, staticPath)
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if strings.HasPrefix(r.URL.Path, "/api/") {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}
	}

	switch {
	case r.URL.Path == "/" && r.Method == "GET":
		h.ShowIndexPage(w, r)
	case r.URL.Path == "/api/orders" && r.Method == "GET":
		h.GetAllOrderIDs(w, r)
	case strings.HasPrefix(r.URL.Path, "/api/orders/") && r.Method == "GET":
		h.GetOrder(w, r)
	case strings.HasPrefix(r.URL.Path, "/static/") && r.Method == "GET":
		h.ServeStatic(w, r)
	default:
		if strings.HasPrefix(r.URL.Path, "/") && !strings.Contains(r.URL.Path, ".") {
			h.ShowIndexPage(w, r)
		} else {
			http.NotFound(w, r)
		}
	}
}

func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, `{"status":"ok"}`)
}
