# Project README

This project uses `make` commands and Docker Compose to streamline development, database migrations, seeding, and API documentation generation.

## Prerequisites

- [Go](https://golang.org/dl/) installed  
- [migrate CLI](https://github.com/golang-migrate/migrate/tree/master/cmd/migrate) installed  
- [swag CLI](https://github.com/swaggo/swag) installed (for API docs)  
- [Docker](https://docs.docker.com/get-docker/) and [Docker Compose](https://docs.docker.com/compose/) installed  
- `.envrc` file with necessary environment variables (e.g. `DB_DSN`)  

Example `.envrc`:
```bash
export DB_DSN="postgres://admin:adminpassword@localhost:5433/socialnetwork?sslmode=disable"
```

---

## Local Infrastructure

The project includes a `docker-compose.yml` that runs all required services for local development:

Services:
- **PostgreSQL** (port `5433` on host → `5432` in container)  
- **Kafka** (ports `9094` and `9095`)  
- **Redis Stack** (port `6380` for Redis, `8002` for RedisInsight UI)  

### Start Services
```bash
docker-compose up -d
```

### Stop Services
```bash
docker-compose down
```

### View Logs
```bash
docker-compose logs -f
```

---

## Make Commands

### 1. Run Tests
```bash
make test
```
Runs all Go tests with verbose output.

---

### 2. Create a New Migration
```bash
make migration <name>
```
Creates a new sequential SQL migration in `./cmd/migrate/migrations`.

Example:
```bash
make migration add_users_table
```

---

### 3. Apply Migrations
```bash
make migrate-up
```
Applies all pending database migrations using the `DB_DSN` from `.envrc`.

---

### 4. Roll Back Migrations
```bash
make migrate-down <steps>
```
Rolls back the last `<steps>` migrations.  
Example:
```bash
make migrate-down 1
```

---

### 5. Seed the Database
```bash
make seed
```
Runs the database seeder in `cmd/migrate/seed/main.go`.

---

### 6. Run the API
```bash
make run
```
Starts the API server from `./cmd/api`.

---

### 7. Generate API Documentation
```bash
make gen-docs
```
Generates Swagger documentation from `./api/main.go` scanning `cmd` and `internal` packages.

---

## Notes
- `.envrc` is included automatically by the Makefile. Use [direnv](https://direnv.net/) to load environment variables automatically.
- Ensure `docker-compose up -d` is running before migrations, seeding, or API start.
- Database migrations require `migrate` CLI installed.
- API documentation requires `swag` CLI installed.

