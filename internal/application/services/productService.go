package services

import (
	"errors"
	"time"

	"github.com/nicolas-calvario/Go-Postgres/internal/domain/models"
)

type ProductService struct {
	repo models.IProduct
}

func NewProductService(r models.IProduct) *ProductService {
	return &ProductService{repo: r}
}

func (s *ProductService) Create(name string, observations *string, price float32, tz *time.Location) (uint, error) {
	if name == "" {
		return 0, errors.New("name is required")
	}
	if price <= 0 {
		return 0, errors.New("price must be greater than 0")
	}
	now := time.Now().In(tz)
	product := &models.Product{
		Name:         name,
		Observations: observations,
		Price:        price,
		CreateDate:   now,
	}
	return s.repo.Create(product)
}

func (s *ProductService) GetAll() ([]models.Product, error) {
	return s.repo.GetAll()
}

func (s *ProductService) GetByID(id uint) (*models.Product, error) {
	return s.repo.GetByID(id)
}

func (s *ProductService) Update(id uint, name string, observations *string, price float32, tz *time.Location) error {
	if name == "" {
		return errors.New("name is required")
	}
	if price <= 0 {
		return errors.New("price must be greater than 0")
	}

	existing, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}
	now := time.Now().In(tz)

	existing.Name = name
	existing.Observations = observations
	existing.Price = price
	existing.UpdateDate = &now
	return s.repo.Update(existing)
}

func (s *ProductService) Delete(id uint) error {
	return s.repo.Delete(id)
}
