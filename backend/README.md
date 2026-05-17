# Developer Tool Directory API

Backend en Go para el indice de herramientas para desarrolladores.

## Stack

- Go
- Chi
- pgx
- PostgreSQL

## Endpoints

```txt
GET /health
GET /api/tools
GET /api/tools/:slug
GET /api/categories
GET /api/categories/:slug/tools
GET /api/tags
GET /api/search?q=
POST /api/submissions
```

## Configuracion

Copia `.env.example` a `.env` y ajusta las variables:

```txt
PORT=8080
DATABASE_URL=postgres://postgres:postgres@localhost:5432/developer_tools?sslmode=disable
```

## Base De Datos

Aplica las migraciones en orden:

```bash
psql "$DATABASE_URL" -f migrations/001_initial_schema.sql
psql "$DATABASE_URL" -f migrations/002_seed.sql
```

## Desarrollo

```bash
go mod tidy
go run ./cmd/api
```

La API queda disponible en:

```txt
http://localhost:8080
```

## Documentacion Swagger

Con la API ejecutandose:

```txt
http://localhost:8080/docs
http://localhost:8080/openapi.yaml
```

## Testing

```bash
go test ./...
```

## Docker

Desde la raiz del repo:

```bash
docker compose up --build
```

En un volumen nuevo, PostgreSQL aplica automaticamente los SQL de `backend/migrations`.

La API usara el servicio `postgres` del compose:

```txt
http://localhost:8080/health
```
