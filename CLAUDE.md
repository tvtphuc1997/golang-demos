# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Code style

- Do not add comments to the code (no doc comments, no inline comments), in either the backend or the frontend.

## Tests

- The project has no unit tests. Do not write any unless asked.
- After a change, run the backend lint and integration tests and the frontend build. Update an integration test when the behavior it covers changes on purpose.

## Repository shape

A personal finance app split into two independent projects that share no code:

- `financial-management-service/`: Go (Gin + MongoDB) REST API on :8080. It is its **own Go module** (`module financial-management-service`), so run Go commands from inside that folder. The root `go.mod` (`golang-demos`) is a separate, unrelated module, and `go test ./...` at the root does not reach the service.
- `financial-management-ui/`: Angular 21 frontend on :4200. It calls the API at `/api/v1`. In dev, `proxy.conf.json` forwards those calls to `localhost:8080`.

The full design doc is `FINANCE_APP_PLAN.md`. Each sub-project's `README.md` has the detailed layout and rules. Read it before making non-trivial changes there.

## Commands

MongoDB: `docker compose up -d` (from the repo root).

Backend (`cd financial-management-service`):
- Run: `go run ./cmd/api` (needs `.env`: copy `.env.example` and set `JWT_SECRET`). Hot reload: `make dev` (air).
- Lint: `make lint` (`gofmt -l .` + `go vet ./...`). Format: `make fmt`.
- Integration tests (build tag `integration`, need MongoDB at `MONGO_URI` or `localhost:27017`; they skip if it can't be reached): `go test -tags integration ./...`. Each test creates and drops a temporary `finance_it_*` database.
- Demo data: `go run ./cmd/seed` (demo@example.com / password123; `-reset` to reseed).
- Manual endpoint checks: `api.http`.

Frontend (`cd financial-management-ui`):
- `npm install` (`.npmrc` sets `legacy-peer-deps=true` to avoid an npm 10.9 crash), `npm start`, `npm run build`.

GoLand run configurations live in `.run/` ("Finance - backend + frontend" starts both).

## Backend architecture

`internal/app` wires everything: `app.go` (startup: connect Mongo, ensure indexes, migrate categories), `services.go` (builds repositories and services), and `router.go` (middleware and `RegisterRoutes` per module). Feature modules (`auth account category transaction budget dashboard`) each have `model.go` (bson), `dto.go` (json + validation), `repository.go` (the only file that touches Mongo), `service.go`, `handler.go` and `routes.go`. The flow is `handler → service → repository`.

Cross-module dependencies: a module declares a small interface in its own `service.go` (e.g. `transaction.AccountChecker`), and `internal/app/services.go` passes in the other module's service or repository. Modules never construct each other.

Adding a module requires changes in several places: `internal/database/indexes.go` (collection and indexes; startup also **drops indexes not listed there**), `app/services.go`, `app/app.go`, `app/router.go`, and both `internal/platform/i18n/locales/{en,vi}.yaml` (their keys must match; nothing checks this automatically).

Invariants:
- Money is `int64` minor units, never floats, in both backend and frontend.
- Account balances are computed by aggregation over transactions, not stored.
- Every query filters by `userId` taken from the JWT (`platform/request`), never from the request body.
- A transaction's income/expense type comes from its category.
- Errors are `apperror` values that carry an i18n **key** (`apperror.NotFound("category.not_found")`), never a sentence. `platform/response` writes `{data}` / `{data, meta}` / `{error}` and translates using the `Accept-Language` the `Language` middleware put on the request.
- Default categories are stored with a `key` (e.g. `food_drinks`) and translated when read. User categories store `names: {en, vi}`, and an empty name falls back to the other language. Renaming a default category turns it into the user's own.

## Frontend architecture

Standalone components, Signals, zoneless, Angular Material 3. `core/` holds app-wide singletons: `ApiService` (base URL; unwraps `{data}`), auth/language/error interceptors, `I18nService`, and the shell layout. `shared/` holds feature-agnostic components, pipes and utils. Each `features/<x>/` has `x.model.ts`, `x.api.ts`, `x.store.ts` (signal state), `x.routes.ts` (lazy), `pages/` (smart) and `components/` (presentational, `input()`/`output()` only). The flow is `page → store → api → ApiService`.

Rules:
- Components never use `HttpClient` directly.
- A feature may use another feature's store or model, but never its pages or components. Shared visuals go in `shared/`.
- Errors are shown once, by the error interceptor. A 401 logs the user out.
- Form dialogs get a `save` callback in their data. They close when it resolves and stay open on error.
- Only `shared/utils/money.ts` converts minor units. Amount inputs use the `appMoneyInput` directive.
- All UI text goes through translation keys (`{{ 'key' | t }}` or `I18nService.t()`). `core/i18n/translations/en.ts` defines the keys, and the build fails if `vi.ts` is missing one. Stores that show server-translated names (categories, dashboard) reload when the language changes.
- Adding a language means adding a backend `locales/<code>.yaml`, a UI translation file, and registering it in `LANGUAGES` in `core/i18n/i18n.service.ts`.
