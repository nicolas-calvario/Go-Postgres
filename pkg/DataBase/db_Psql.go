package database

import (
	"database/sql"
	"fmt"
	"log"
	"sync"

	_ "github.com/lib/pq"
)

var (
	db   *sql.DB
	once sync.Once
)

func ConnectPsql() *sql.DB{

	once.Do((func() {
		var err error
		db, err = sql.Open("postgres", "postgres://admin:root@localhost:15433/testGolang?sslmode=disable")
		if err != nil {
			log.Fatalf("No se puede relizar la conexion a la bd: %v", err)
		}
		if err := db.Ping(); err != nil {
			log.Fatalf("No se puede relizar ping a la bd: %v", err)
		}
		fmt.Println("Se a conectado correctamente a la bd")
	}))
	return db
}

func Pool() *sql.DB {
	return db
}
