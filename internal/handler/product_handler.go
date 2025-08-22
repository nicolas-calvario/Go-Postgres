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

// @Summary      Listar productos
// @Description  Retorna todos los productos
// @Tags         products
// @Produce      json
// @Success      200 {array}  ProductResponse
// @Failure      500 {object} ErrorResponse
// @Router       /products [get]
func (h *ProductHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	products, err := h.service.GetAll()
	if err != nil {
		respondJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
		return
	}
	respondJSON(w, http.StatusOK, products)
}

// @Summary      Obtener producto por ID
// @Tags         products
// @Produce      json
// @Param        id   path      int  true  "Product ID"
// @Success      200  {object}  models.Product
// @Failure      400  {object}  ErrorResponse
// @Failure      404  {object}  ErrorResponse
// @Router       /products/{id} [get]
func (h *ProductHandler) GetByID(w http.ResponseWriter, r *http.Request, id uint) {
	product, err := h.service.GetByID(id)
	if err != nil {
		respondJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
		return
	}
	respondJSON(w, http.StatusOK, product)
}


// @Summary      Crear producto
// @Tags         products
// @Accept       json
// @Produce      json
// @Param        body body      ProductCreateRequest true "Nuevo producto"
// @Success      201  {object}  IDResponse
// @Failure      400  {object}  ErrorResponse
// @Router       /products [post]
func (h *ProductHandler) Create(w http.ResponseWriter, r *http.Request) {
	type req struct {
		Name         string  `json:"name"`
		Observations *string `json:"observations"`
		Price        float32 `json:"price"`
	}
	var body req
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		respondJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}


	id, err := h.service.Create(body.Name, body.Observations, body.Price)
	if err != nil {
		respondJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	respondJSON(w, http.StatusCreated, map[string]uint{"id": id})
}


// @Summary      Actualizar producto
// @Tags         products
// @Accept       json
// @Param        id   path  int true "Product ID"
// @Param        body body  ProductUpdateRequest true "Producto actualizado"
// @Success      204  {string} string "No Content"
// @Failure      400  {object} ErrorResponse
// @Router       /products/{id} [put]
func (h *ProductHandler) Update(w http.ResponseWriter, r *http.Request, id uint) {
	type req struct {
		Name         string  `json:"name"`
		Observations *string `json:"observations"`
		Price        float32 `json:"price"`
		Timezone     string  `json:"timezone"`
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


// @Summary      Eliminar producto
// @Tags         products
// @Param        id   path  int true "Product ID"
// @Success      204  {string} string "No Content"
// @Failure      404  {object} ErrorResponse
// @Router       /products/{id} [delete]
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
