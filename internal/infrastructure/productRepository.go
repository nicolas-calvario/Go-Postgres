package infrastructure

import (
	"database/sql"

	"github.com/nicolas-calvario/Go-Postgres/internal/domain/models"
)

type PostgresRepository struct {
	db *sql.DB
}

func NewPostgresRepository(db *sql.DB) *PostgresRepository {
	return &PostgresRepository{db: db}
}

func (r *PostgresRepository) Create(p *models.Product) (uint, error) {
	query := `INSERT INTO products (name, observations, price, create_date, update_date)
VALUES ($1, $2, $3, $4, $5) RETURNING id`
	var id uint
	err := r.db.QueryRow(query, p.Name, p.Observations, p.Price, p.CreateDate, p.UpdateDate).Scan(&id)
	return id, err
}

func (r *PostgresRepository) GetAll() ([]models.Product, error) {
	rows, err := r.db.Query("SELECT id, name, observations, price, create_date, update_date FROM products")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []models.Product
	for rows.Next() {
		var p models.Product
		err := rows.Scan(&p.ID, &p.Name, &p.Observations, &p.Price, &p.CreateDate, &p.UpdateDate)
		if err != nil {
			return nil, err
		}
		products = append(products, p)
	}
	return products, nil
}

func (r *PostgresRepository) GetByID(id uint) (*models.Product, error) {
	query := "SELECT id, name, observations, price, create_date, update_date FROM products WHERE id=$1"
	var p models.Product
	err := r.db.QueryRow(query, id).Scan(&p.ID, &p.Name, &p.Observations, &p.Price, &p.CreateDate, &p.UpdateDate)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *PostgresRepository) Update(p *models.Product) error {
	query := `UPDATE products SET name=$1, observations=$2, price=$3, update_date=$4 WHERE id=$5`
	_, err := r.db.Exec(query, p.Name, p.Observations, p.Price, p.UpdateDate, p.ID)
	return err
}

func (r *PostgresRepository) Delete(id uint) error {
	_, err := r.db.Exec("DELETE FROM products WHERE id=$1", id)
	return err
}