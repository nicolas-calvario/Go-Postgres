package models

import (
	"time"
)

type Product struct {
	ID           uint
	Name         string
	Observations *string
	Price        float32
	CreateDate   time.Time
	UpdateDate   *time.Time
}

type Products []*Product

type IProduct interface {
	Create(product *Product) (uint, error)
	GetAll() ([]Product, error)
	GetByID(id uint) (*Product, error)
	Update(product *Product) error
	Delete(id uint) error
}
