# Go-Postgres
Manejo de base de datos con Go y postgrest


#Creacion de ded base de dato en un contenedor de Dockers
docker run --name bdTestGolang -e POSTGRES_USER=admin -e POSTGRES_PASSWORD=root -e POSTGRES_DB=testGolang -p 15433:5432  -d postgres 
-- con esto tenemos 
    Bd:testGolang
    User: admin
    Password:root
    puerto: 15433
    ruta: localhost

    Nota: puedes usar DBeaver para gestion de la base de datos

#Creacion de Tablas
-- Opcional, por orden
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
  update_date   TIMESTAMPTZ );


