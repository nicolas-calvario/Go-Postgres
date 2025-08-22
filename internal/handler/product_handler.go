package handler

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/nicolas-calvario/Go-Postgres/internal/application/services"
)

type ProductHandler struct {
	service *services.ProductService
}

func NewProductHandler(s *services.ProductService) *ProductHandler {
	return &ProductHandler{service: s}
}

// ===== Handlers de negocio =====
func (h *ProductHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	products, err := h.service.GetAll()
	if err != nil {
		respondJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
		return
	}
	respondJSON(w, http.StatusOK, products)
}

func (h *ProductHandler) GetByID(w http.ResponseWriter, r *http.Request, id uint) {
	product, err := h.service.GetByID(id)
	if err != nil {
		respondJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
		return
	}
	respondJSON(w, http.StatusOK, product)
}

func (h *ProductHandler) Create(w http.ResponseWriter, r *http.Request) {
	type req struct {
		Name         string   `json:"name"`
		Observations *string  `json:"observations"`
		Price        float32  `json:"price"`
		Timezone     string   `json:"timezone"`
	}
	var body req
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		respondJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}
	tz, err := time.LoadLocation(body.Timezone)
	if err != nil {
		respondJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid timezone"})
		return
	}
	id, err := h.service.Create(body.Name, body.Observations, body.Price, tz)
	if err != nil {
		respondJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	respondJSON(w, http.StatusCreated, map[string]uint{"id": id})
}

func (h *ProductHandler) Update(w http.ResponseWriter, r *http.Request, id uint) {
	type req struct {
		Name         string   `json:"name"`
		Observations *string  `json:"observations"`
		Price        float32  `json:"price"`
		Timezone     string   `json:"timezone"`
	}
	var body req
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		respondJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}
	tz, err := time.LoadLocation(body.Timezone)
	if err != nil {
		respondJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid timezone"})
		return
	}
	if err := h.service.Update(id, body.Name, body.Observations, body.Price, tz); err != nil {
		respondJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *ProductHandler) Delete(w http.ResponseWriter, r *http.Request, id uint) {
	if err := h.service.Delete(id); err != nil {
		respondJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ===== Utilidades de respuesta =====
func respondJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
