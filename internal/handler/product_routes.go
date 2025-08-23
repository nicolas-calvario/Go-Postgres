package handler

import (
	"net/http"
	"strconv"
	"strings"
)

func RegisterProductRoutes(mux *http.ServeMux, h *ProductHandler) {
	// Healthcheck
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	// Colección
	mux.HandleFunc("/products", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			h.GetAll(w, r)
		case http.MethodPost:
			h.Create(w, r)
		default:
			respondJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		}
	})

	// Recurso por ID
	mux.HandleFunc("/products/", func(w http.ResponseWriter, r *http.Request) {
		idStr := strings.TrimPrefix(r.URL.Path, "/products/")
		id, err := strconv.Atoi(idStr)
		if err != nil || id <= 0 {
			respondJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"})
			return
		}
		switch r.Method {
		case http.MethodGet:
			h.GetByID(w, r, uint(id))
		case http.MethodPut:
			h.Update(w, r, uint(id))
		case http.MethodDelete:
			h.Delete(w, r, uint(id))
		default:
			respondJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		}
	})
}
