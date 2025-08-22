Go-Postgres

CRUD de Products en Go (net/http) con DDD, PostgreSQL y Swagger UI.

Requisitos

Go ≥ 1.21

Docker (y opcionalmente Docker Compose)

DBeaver
 (opcional, para administrar la BD)

Swagger CLI:

go install github.com/swaggo/swag/cmd/swag@latest

Levantar PostgreSQL con Docker
docker run --name bdTestGolang \
  -e POSTGRES_USER=admin \
  -e POSTGRES_PASSWORD=root \
  -e POSTGRES_DB=testGolang \
  -p 15433:5432 \
  -d postgres


Conexión:

Host: localhost

Puerto: 15433

DB: testGolang

Usuario: admin

Password: root

Tip: Puedes usar DBeaver para conectarte y administrar la base de datos.

Esquema de tablas
BEGIN;

-- =========================================================
-- Tabla: products
-- =========================================================
CREATE TABLE IF NOT EXISTS products (
  id            BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  name          TEXT NOT NULL,
  observations  TEXT,
  price         NUMERIC(12,2) NOT NULL CHECK (price >= 0),
  create_date   TIMESTAMPTZ NOT NULL DEFAULT now(),
  update_date   TIMESTAMPTZ
);

COMMIT;


Si prefieres que las fechas las controle exclusivamente el backend (según la zona horaria del usuario), elimina el DEFAULT now() y envíalas desde la API.

Configuración de conexión en la app

Ejemplo de cadena de conexión que debe usar tu código Go:

postgres://admin:root@localhost:15433/testGolang?sslmode=disable

Generar la documentación Swagger

Desde la raíz del proyecto:

# Regenerar docs (si cambiaste handlers/anotaciones)
swag init --parseDependency --parseInternal -g ./main.go -o ./docs

Ejecutar la aplicación
go mod tidy
go run main.go

Swagger UI

Una vez corriendo el server:

UI: http://localhost:8080/swagger/index.html

Spec (JSON): http://localhost:8080/swagger/doc.json

Si configuraste la apertura automática del navegador, se abrirá solo cuando el servidor esté listo.

Endpoints (Products)

GET /products — Listar productos

GET /products/{id} — Obtener por ID

POST /products — Crear

PUT /products/{id} — Actualizar

DELETE /products/{id} — Eliminar

Ejemplos rápidos (cURL)
# Crear
curl -X POST http://localhost:8080/products \
  -H "Content-Type: application/json" \
  -d '{
        "name":"Laptop",
        "observations":"16GB RAM",
        "price":18999.90,
        "timezone":"America/Mexico_City"
      }'

# Listar
curl http://localhost:8080/products

# Obtener por ID
curl http://localhost:8080/products/1

# Actualizar
curl -X PUT http://localhost:8080/products/1 \
  -H "Content-Type: application/json" \
  -d '{
        "name":"Laptop Pro",
        "observations":"32GB RAM",
        "price":25999.99,
        "timezone":"America/Mexico_City"
      }'

# Eliminar
curl -X DELETE http://localhost:8080/products/1

Estructura (resumen)
.
├── main.go
├── docs/                         # swagger.json / docs.go (autogenerado)
├── internal/
│   ├── application/services/     # casos de uso (servicio)
│   ├── domain/models/            # entidades de dominio
│   ├── handler/                  # HTTP handlers + rutas + DTOs
│   └── infrastructure/           # repositorio Postgres (database/sql)
└── pkg/
    └── DataBase/                 # conexión PostgreSQL (singleton)

Notas

Arquitectura por capas y DDD (domain, application, infrastructure, handler).

observations es opcional (puede ser NULL).

Validaciones: name obligatorio, price >= 0.

Las fechas pueden venir desde el backend con la zona horaria indicada en la petición.