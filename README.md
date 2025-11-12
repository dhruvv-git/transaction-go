# Internal Transfers Service

Go backend that models internal account transfers with a Postgres backend, layered around domain/service/infrastructure boundaries and versioned HTTP handlers under `pkg/application/httpserver`.

## Quickstart (clone + run)

1. Clone the repo and enter the directory:
   ```bash
   git clone https://github.com/user/internal-transfers.git
   cd internal-transfers
   ```
2. Copy the env template and fill in credentials:
   ```bash
   cp .env.example .env
   # edit .env to match your Postgres setup
   ```
3. Install Go 1.21+, ensure Postgres is running, create the database and run migrations:
   ```bash
   createdb internal_transfers
   psql -U postgres -d internal_transfers -f db/migrations.sql
   ```
4. Build and run:
   ```bash
   go build -o internal-transfers ./cmd
   ./internal-transfers
   ```

## Environment variables

These are required and sourced from `.env` (no defaults):

| Key | Purpose |
| --- | ------- |
| `DB_HOST` | Postgres host |
| `DB_PORT` | Postgres port |
| `DB_USER` | Postgres user |
| `DB_PASSWORD` | Postgres password |
| `DB_NAME` | Name of the service database |
| `DB_SSLMODE` | SSL mode (e.g., `disable`) |
| `SERVER_ADDR` | Address the Gin server listens on (e.g., `:8080`) |

## Architecture overview

- **pkg/domain/** – aggregates entities and domain errors for accounts/transactions.
- **pkg/service/** – exposes `AccountUseCase` to enforce transfer rules, validation, and transaction logging.
- **pkg/infrastructure/postgres/** – implements repository persistence, locking, and transaction recording.
- **pkg/application/httpserver/** – hosts the router (`router/router.go`), DTOs, and the versioned handler package `v1/`.  
- **pkg/logic/** – encapsulates the HTTP-facing business decisions per handler (one file per endpoint) so the handlers stay thin.
- **cmd/** – program entrypoint that loads the `.env` file, validates config, and boots the router.

## API

- `POST /accounts` – create a new account (`201` on success with no response body).
- `GET /accounts/{id}` – fetch the current balance.
- `POST /transactions` – move funds between two different accounts; responds with `201` and no body on success.

Payload DTOs are defined in `pkg/application/httpserver/dto/`.

## Generating mocks

Run `go generate ./pkg/service` to refresh `mocks/mock_account_usecase.go` after changing `AccountUseCase`. The transport tests rely on those generated mocks.

## Tests

- Unit tests (handlers) live under `tests/transport`. Run `go test ./tests/transport`.
- To execute everything: `go test ./...`.

## Deployment notes

- Keep `.env` out of source control (`.gitignore` already covers it); in production, populate the same keys via your secrets manager instead.
- Make sure the Postgres migration file (`db/migrations.sql`) is applied before the service starts.
