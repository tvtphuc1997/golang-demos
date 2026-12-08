# financial-management-service

The Go REST API of the Finance app. It stores everything in MongoDB.

## Run

```bash
cp .env.example .env      # set JWT_SECRET (any long random string)
go run ./cmd/api          # or: make run / make dev (hot reload with air)
```

The service needs a running MongoDB (see `MONGO_URI` in `.env`). On startup it creates the indexes it
needs, removes indexes that are no longer used, and gives older default categories their key.
Check it with `GET http://localhost:8080/healthz`. To try every endpoint by hand, use [`api.http`](api.http).

| Command | What it does |
|---|---|
| `make run` | Run the API |
| `make dev` | Run with hot reload (`go install github.com/air-verse/air@latest`) |
| `make build` | Build `bin/api` |
| `make lint` | `gofmt -l` + `go vet` |
| `go test ./...` | Unit tests (no database needed) |
| `go test -tags integration ./...` | Also run the tests against MongoDB (each uses a temporary database) |

## Configuration (`.env`)

| Variable | Default | Meaning |
|---|---|---|
| `APP_ENV` | `development` | `production` switches Gin to release mode |
| `PORT` | `8080` | HTTP port |
| `MONGO_URI` | `mongodb://localhost:27017` | MongoDB connection string |
| `MONGO_DB` | `finance` | Database name |
| `JWT_SECRET` | – (required) | Secret used to sign login tokens |
| `JWT_TTL` | `24h` | How long a login lasts |
| `CORS_ORIGIN` | `http://localhost:4200` | Allowed browser origins, comma-separated |

## Code layout

```
cmd/
  api/main.go            entry point: load config → build app → run until Ctrl+C
  seed/                  demo data generator (see "Demo data")
internal/
  app/                   app.go (startup), services.go (wiring), router.go (routes + middleware)
  config/                environment variables → Config
  database/              Mongo connection, index definitions, removal of old indexes
  middleware/            auth (JWT), language, CORS, body size limit, panic recovery, request log
  platform/              small helpers shared by every module
    apperror/            errors that are safe to show to clients (HTTP status + message key)
    i18n/                translations: locales/en.yaml and locales/vi.yaml, built into the binary
    response/            writes { data } / { data, meta } / { error } (messages in the user's language)
    request/             bind + validate input, read the user ID and path IDs
    pagination/ dateutil/ objectid/ token/
  auth/ account/ category/ transaction/ budget/ dashboard/   feature modules
```

Every feature module has the same files:

| File | Job |
|---|---|
| `model.go` | The MongoDB document (bson tags) |
| `dto.go` | Request and response shapes (json + validation tags) |
| `repository.go` | `Repository` interface + MongoDB implementation. The only file that talks to MongoDB |
| `service.go` | `Service` interface + business rules |
| `handler.go` | HTTP: bind input → call the service → write the response |
| `routes.go` | `RegisterRoutes` |

`handler → service → repository → MongoDB`. When a module needs another one, it declares a small
interface in its own `service.go` (for example `transaction.AccountChecker`), and
`internal/app/services.go` plugs in the other module's service or repository. Modules never create each other.

### Add a new module

1. Copy an existing module folder (e.g. `budget/`) and rename the types.
2. Add the collection name and its indexes in `internal/database/indexes.go`.
3. Create the repository and service in `internal/app/services.go`, and the handler in `internal/app/app.go`.
4. Add the handler to `handlers` and call `RegisterRoutes` in `internal/app/router.go`.
5. Put its error messages in both `internal/platform/i18n/locales/*.yaml` files (a test checks they match).

## Languages

The UI sends `Accept-Language`; the `Language` middleware puts the language in the request context
(`i18n.FromContext`). Error messages and default category names come from the YAML files:

```yaml
category:
  not_found: Category not found.
  default:
    food_drinks: Food & Drinks
```

Use a key in code (`apperror.NotFound("category.not_found")`), never a sentence. To add a language,
add `locales/<code>.yaml` with the same keys.

**Categories:** default categories are stored with a `key` (`food_drinks`) and translated when they
are read. A category the user creates has `names: {en, vi}`; an empty name falls back to the other one.
Renaming a default category turns it into the user's own.

## Rules worth knowing

- **Money is `int64` in minor units** (cents, đồng). Never `float64`.
- **Balances are computed** from transactions with an aggregation; they are not stored.
- **Every query filters by `userId`**, which comes from the JWT, never from the request body.
- A transaction's type (income/expense) is taken from its category.
- Accounts and categories that are used by transactions cannot be deleted (archive the account instead).
- Requests are limited to 1 MB (`413` above that). Independent queries (dashboard, budgets,
  transaction count + page) run in parallel.

## Demo data

```bash
go run ./cmd/seed            # creates demo@example.com / password123 with ~30 months of data
go run ./cmd/seed -reset     # wipes that user's data and seeds it again
go run ./cmd/seed -months 12 -email me@example.com   # other options: see -h
```

It uses `MONGO_URI` / `MONGO_DB` from `.env` and saves everything through the normal services.
The data is the same on every run (fixed random seed).
