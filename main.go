// @title           Ontas API - CRUD Products
// @version         1.0
// @description     API CRUD en Go
// @BasePath        /

package main

import (
	"log"
	"net/http"

	docs "github.com/nicolas-calvario/Go-Postgres/docs"
	productApp "github.com/nicolas-calvario/Go-Postgres/internal/application/services"
	productHandler "github.com/nicolas-calvario/Go-Postgres/internal/handler"
	productInfra "github.com/nicolas-calvario/Go-Postgres/internal/infrastructure"
	database "github.com/nicolas-calvario/Go-Postgres/pkg/DataBase"
	httpSwagger "github.com/swaggo/http-swagger"
)

func main() {
	docs.SwaggerInfo.Title = "Ontas API - CRUD Products"
	docs.SwaggerInfo.Version = "1.0"
	docs.SwaggerInfo.BasePath = "/"

	db := database.ConnectPsql()

	repo := productInfra.NewPostgresRepository(db)
	service := productApp.NewProductService(repo)
	ph := productHandler.NewProductHandler(service)

	mux := http.NewServeMux()
	productHandler.RegisterProductRoutes(mux, ph)

	mux.Handle("/swagger/", httpSwagger.WrapHandler)

	log.Println("Server escuchando en :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
