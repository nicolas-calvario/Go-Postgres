package main

import (
	"log"
	"net/http"

	"github.com/nicolas-calvario/Go-Postgres/internal/application/services"
	"github.com/nicolas-calvario/Go-Postgres/internal/handler"
	"github.com/nicolas-calvario/Go-Postgres/internal/infrastructure"
	database "github.com/nicolas-calvario/Go-Postgres/pkg/DataBase"
)

func main() {
	database := database.ConnectPsql()

	repo := infrastructure.NewPostgresRepository(database)
	service := services.NewProductService(repo)
	ph := handler.NewProductHandler(service)

	mux := http.NewServeMux()
	handler.RegisterProductRoutes(mux, ph)

	log.Println("Server escuchando en :8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}

}
