# Product API

REST API for managing products, built with Go, Gin and PostgreSQL.

## Run

Requires Docker with Compose, and `make`.

```bash
make run
```

This builds the API image, applies the database migrations, starts the app and
prints the Swagger UI address, <http://localhost:8080/swagger/>, where you can try every
endpoint. It is safe to run again after changing the code.

No configuration is needed. To change the port or the database credentials, copy
`.env.example` to `.env` and edit it before the first run.

| Command             | What it does                                 |
| ------------------- | -------------------------------------------- |
| `make run`          | Build, migrate and start                     |
| `make smoke`        | Check every endpoint of the running app      |
| `make test`         | Run unit tests (needs Go)                    |
| `make logs`         | Follow the API logs                          |
| `make migrate`      | Apply pending migrations                     |
| `make migrate-down` | Roll back the last migration                 |
| `make stop`         | Stop the app, keep the data                  |
| `make clean`        | Stop the app and delete the data             |

## API

| Method | Path                     | Description                                    | Success |
| ------ | ------------------------ | ---------------------------------------------- | ------- |
| GET    | `/health`                | Liveness check                                 | 200     |
| GET    | `/swagger/`              | Swagger UI                                     | 200     |
| POST   | `/products`              | Create a product                               | 201     |
| GET    | `/products?keyword=lamp` | List products, paginated and optionally filtered by name or description | 200 |
| GET    | `/products/:id`          | Get a product                                  | 200     |
| PUT    | `/products/:id`          | Replace a product                              | 200     |
| DELETE | `/products/:id`          | Delete a product                               | 200     |

```bash
curl -X POST http://localhost:8080/products \
  -H 'Content-Type: application/json' \
  -d '{"name": "Desk Lamp", "description": "Warm LED", "price": 19.99, "quantity": 5}'
```

`GET /products` takes `limit` (1 to 100, default 20) and `offset` (default 0), and wraps
the results: `{"items": [...], "total": 41, "limit": 20, "offset": 0}`.

Rules for create and update:

- `name`: required, 3 to 255 characters
- `price`: required, greater than 0, at most 2 decimal places
- `quantity`: required, 0 or more

Errors use one shape, `{"message": "..."}`, with status 400 (invalid input),
404 (not found) or 500 (unexpected; details are only logged).

## Structure

```
cmd/api             entry point: configuration, wiring, graceful shutdown
internal/config     environment variables
internal/server     router, OpenAPI spec, Swagger UI
internal/pagination limit/offset parsing and page wrapper, reusable by any list
internal/product    handler -> service -> repository
migrations          versioned SQL, applied with golang-migrate
```
