package handler

import "time"

type ProductCreateRequest struct {
	Name         string  `json:"name"`
	Observations *string `json:"observations"`
	Price        float32 `json:"price"`
}

type ProductUpdateRequest = ProductCreateRequest

type ProductResponse struct {
	ID           uint      `json:"id"`
	Name         string    `json:"name"`
	Observations *string   `json:"observations"`
	Price        float32   `json:"price"`
	CreateDate   time.Time `json:"createDate"`
	UpdateDate   time.Time `json:"updateDate"`
}

type IDResponse struct {
	ID uint `json:"id"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}
