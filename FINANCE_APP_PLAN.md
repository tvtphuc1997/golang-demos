# Personal Finance Manager: plan for version 1 (simple trial)

**Stack:** Go (backend) · Angular (frontend) · MongoDB (database)

**Version 1 principles**
- **One repository, two separate source folders:** `financial-management-service/` (Go) and `financial-management-ui/` (Angular)
- The two apps share no code. They **talk only over HTTP (REST + JSON)**.
- Only **3 moving parts**: the Angular app, the Go API and MongoDB. No Redis, no cloud storage, no background workers.
- Write **clean, readable code that is easy to extend**. Adding a new feature means copying the same module pattern.

---

## 1. Repository structure

```
golang-demos/
├── financial-management-service/   # Backend: Go REST API (its own go.mod, runs on :8080)
├── financial-management-ui/        # Frontend: Angular SPA (its own package.json, runs on :4200)
├── docker-compose.yml              # MongoDB only
├── .gitignore
├── README.md                       # how to run both apps
└── FINANCE_APP_PLAN.md
```

Names used in this document:
- **financial-management-service**: the backend (Go). Go module: `module financial-management-service`.
- **financial-management-ui**: the frontend (Angular). Create it with `ng new financial-management-ui`.

Rules:
- `financial-management-service/` and `financial-management-ui/` can each be built, run and deployed **on its own**.
- The only contract between them is the **HTTP API** in section 4. If an endpoint changes, update both sides.
- Each folder has its own README, `.env` / `environment.ts`, and dependency file.

---

## 2. How the frontend and backend communicate

```
┌─────────────────────────┐  HTTP + JSON   ┌──────────────────────────────┐       ┌──────────┐
│ financial-management-ui │ ─────────────► │ financial-management-service │ ────► │ MongoDB  │
│ (Angular)               │ ◄───────────── │ (Go + Gin)                   │ ◄──── │          │
│ http://localhost:4200   │ Authorization: │ http://localhost:8080        │       │  :27017  │
└─────────────────────────┘ Bearer <JWT>   └──────────────────────────────┘       └──────────┘
```

- **The frontend calls the backend.** The backend never calls the frontend.
- **Base URL:** every request goes to `{apiUrl}/api/v1/...`.
- **Frontend config:** the API URL is set in `financial-management-ui/src/environments/environment.ts` and never hard-coded in a service:
  ```ts
  export const environment = {
    apiUrl: 'http://localhost:8080/api/v1',
  };
  ```
- **Backend CORS:** allows the origin set in `CORS_ORIGIN` (`http://localhost:4200` in development). It allows the `Authorization` and `Content-Type` headers.
- **Auth:** after login, Angular stores the JWT. An HTTP interceptor adds `Authorization: Bearer <token>` to every request.
- **JSON shape:** responses use `camelCase` fields; dates are ISO-8601 strings in UTC; money is an integer in minor units.

### Response format (identical for every endpoint)
```jsonc
// success – a single item
{ "data": { "id": "...", "name": "Cash" } }

// success – a list
{ "data": [ ... ], "meta": { "page": 1, "limit": 20, "total": 134 } }

// error
{ "error": { "code": "VALIDATION_ERROR", "message": "amount must be greater than 0" } }
```

| HTTP status | When |
|---|---|
| 200 / 201 | OK / created |
| 204 | Deleted |
| 400 | Invalid input (`VALIDATION_ERROR`) |
| 401 | Missing or invalid token (`UNAUTHORIZED`) |
| 404 | Not found, or the item belongs to another user (`NOT_FOUND`) |
| 409 | Duplicate, e.g. an email that is already registered (`CONFLICT`) |
| 500 | Unexpected error (`INTERNAL_ERROR`). Internal details are never sent to the client. |

---

## 3. Version 1 features

| Feature | What it does |
|---|---|
| Auth | Register, log in, log out (JWT) |
| Accounts | Cash, bank, credit card or e-wallet, each showing its balance |
| Categories | Default income and expense categories, plus your own (name, icon, color) |
| Transactions | Add, edit or delete income and expenses, with an amount, a date, a category, an account and a note |
| Budgets | A monthly limit per expense category, with a progress bar |
| Dashboard | Total balance, this month's income and expenses, spending by category, recent transactions |
| Filters | By month or date range, account, category and note text |

**Later, not in version 1:** transfers between accounts, recurring transactions, savings goals, CSV import and export, multiple currencies, receipt images, reports, PWA.

---

## 4. HTTP API contract (`/api/v1`)

```
GET    /healthz                    (no auth, outside /api/v1)

POST   /auth/register              { email, password, name, currency }
POST   /auth/login                 { email, password }  -> { token, user }
GET    /auth/me

GET    /accounts                   (each with its computed balance)
POST   /accounts
PUT    /accounts/:id
DELETE /accounts/:id

GET    /categories?type=expense
POST   /categories
PUT    /categories/:id
DELETE /categories/:id

GET    /transactions?from=&to=&accountId=&categoryId=&q=&page=1&limit=20
POST   /transactions
PUT    /transactions/:id
DELETE /transactions/:id

GET    /budgets?month=2026-12      (each with the amount spent so far)
POST   /budgets
PUT    /budgets/:id
DELETE /budgets/:id

GET    /dashboard?month=2026-12    -> totals, spending by category, recent transactions
GET    /dashboard/trend?month=2026-12&period=week|month|year
                                   -> income & expenses per bucket (days of the current week up to today, 12 months or 5 years)
```

Every endpoint except `/healthz`, `/auth/register` and `/auth/login` requires a JWT.

---

## 5. Backend (`financial-management-service/`, Go)

### Tech stack (one choice per job)
| Concern | Choice |
|---|---|
| HTTP framework | **Gin** |
| Database driver | Official **MongoDB Go Driver v2** (`go.mongodb.org/mongo-driver/v2`) |
| Config | Environment variables loaded from a `.env` file (`joho/godotenv`) |
| Validation | Gin's built-in binding (`go-playground/validator`) |
| Passwords | `golang.org/x/crypto/bcrypt` |
| Auth token | `golang-jwt/jwt/v5` |
| Logging | Standard library `log/slog` |
| CORS | `gin-contrib/cors` |
| Hot reload (dev) | `air` (optional) |

### Folder structure
```
financial-management-service/
├── cmd/
│   └── api/
│       └── main.go              # entry point: load config → build app → run
├── internal/
│   ├── app/
│   │   ├── app.go               # wiring: create repos → services → handlers (dependency injection)
│   │   └── router.go            # Gin engine, middleware, register every module's routes
│   ├── config/
│   │   └── config.go            # read env vars into a typed Config struct
│   ├── database/
│   │   ├── mongo.go             # connect / disconnect
│   │   └── indexes.go           # EnsureIndexes() called at startup
│   ├── middleware/
│   │   ├── auth.go              # verify JWT, put userID in context
│   │   ├── cors.go
│   │   ├── logger.go            # one log line per request
│   │   └── recovery.go          # turn panics into 500 JSON
│   ├── platform/                # small shared helpers used by every module
│   │   ├── apperror/            # apperror.Error + NotFound(), Validation(), Conflict()...
│   │   ├── response/            # OK(), Created(), List(), Error() → the JSON format in section 2
│   │   ├── request/             # BindJSON/BindQuery (+ readable messages), UserID(c), PathID(c)
│   │   ├── token/               # JWT sign/parse
│   │   ├── pagination/          # parse page & limit
│   │   ├── dateutil/            # YYYY-MM-DD and YYYY-MM helpers
│   │   └── objectid/            # string → ObjectID with a validation error
│   │
│   ├── auth/                    # ── a feature module ──
│   ├── account/
│   ├── category/
│   ├── transaction/
│   ├── budget/
│   └── dashboard/
├── .env.example
├── .air.toml
├── api.http                     # manual requests for every endpoint
├── Makefile
├── go.mod
└── README.md
```

### Every feature module has the same 6 files
```
internal/transaction/
├── model.go        # Transaction struct as stored in MongoDB (bson tags)
├── dto.go          # SaveRequest, ListFilter, Response (json + binding tags)
├── repository.go   # Repository interface + mongoRepository implementation
├── service.go      # Service interface + service implementation (business rules)
├── handler.go      # Gin handlers: parse request → call service → write response
└── routes.go       # func (h *Handler) RegisterRoutes(rg *gin.RouterGroup)
```
`dashboard/` has no collection of its own, so it has no `model.go` or `repository.go`.

**Layers and who may call whom:**
```
handler  ──►  service  ──►  repository  ──►  MongoDB
 (HTTP)      (rules)        (data access)
```
- **Handler:** HTTP only. Binds and validates the DTO, reads `userID` from the context, calls the service and maps the result to a response. **No business logic and no database code.**
- **Service:** business rules, e.g. "category type must match transaction type" or "account must belong to this user". Depends on repository **interfaces**, so it is easy to unit test with fakes.
- **Repository:** the only place that imports the Mongo driver. Every query filters on `userId`.
- **Model vs DTO:** `model.go` is the database shape and `dto.go` is the API shape. Never return a model directly; e.g. `passwordHash` must never leak.
- **Cross-module needs:** a module that needs another one declares a **small interface in its own `service.go`** (e.g. `transaction.AccountChecker`, `account.TransactionStats`). `internal/app/app.go` plugs in the other module's service or repository. Modules never create each other, and this avoids import and construction cycles.
- **A transaction's type comes from its category**, so the client does not send it.

### Example: how the layers look
```go
// repository.go
type Repository interface {
    Create(ctx context.Context, t *Transaction) error
    FindByID(ctx context.Context, userID, id bson.ObjectID) (*Transaction, error)
    List(ctx context.Context, q Query) ([]Transaction, int64, error)
    Update(ctx context.Context, t *Transaction) error
    Delete(ctx context.Context, userID, id bson.ObjectID) error
}

// service.go
type Service interface {
    Create(ctx context.Context, userID bson.ObjectID, req SaveRequest) (*Response, error)
    // ...
}

// Small interfaces this module needs from others; app.go plugs them in.
type AccountChecker interface {
    EnsureExists(ctx context.Context, userID, accountID bson.ObjectID) error
}

func NewService(repo Repository, accounts AccountChecker, categories CategoryFinder) Service {
    return &service{repo: repo, accounts: accounts, categories: categories}
}

// handler.go
func (h *Handler) Create(c *gin.Context) {
    var req SaveRequest
    if err := request.BindJSON(c, &req); err != nil {  // → 400 "amount must be greater than 0"
        response.Error(c, err)
        return
    }
    res, err := h.service.Create(c.Request.Context(), request.UserID(c), req)
    if err != nil {
        response.Error(c, err)
        return
    }
    response.Created(c, res)
}
```

### Clean code rules (backend)
- **Dependency injection in one place:** `internal/app/app.go` builds everything. No global variables and no `init()` magic.
- **Accept interfaces, return structs.** Use constructors named `NewXxx(...)`.
- **Errors:** services return `*apperror.Error` (with a code and an HTTP status) or wrap with `fmt.Errorf("...: %w", err)`. Only `response.Error` turns errors into JSON. Log internal errors once, at the handler boundary.
- **Context:** pass `ctx` as the first argument all the way down to MongoDB. Every DB operation has a 5s timeout (set once on the Mongo client).
- Keep functions small, use clear names, and comment only where the *why* is not obvious.
- Run `gofmt` + `go vet` before every commit (`make lint`).

### Money rule (important)
- **Never use `float64` for money.** Store amounts as **`int64` in minor units**: $12.34 is stored as `1234`. For VND, which has no cents, 50,000₫ is stored as `50000`.
- Version 1 has **one currency per user**, kept in `users.currency`.
- Convert between the stored number and what the user sees **only in the frontend**.

### Balances: compute them, don't store them
- An account's balance is `openingBalance + sum(income) - sum(expense)`, calculated with a MongoDB **aggregation**.
- This avoids MongoDB multi-document transactions, which need a replica set. It also means a balance can never drift out of sync with its transactions.

### MongoDB collections

Every document except `users` has a `userId` field. **Every query filters on `userId`**, so users can only see their own data.

```js
// users
{ _id: ObjectId, email: "a@b.com", passwordHash: "...", name: "Alex",
  currency: "VND", createdAt: ISODate }

// accounts
{ _id, userId, name: "Vietcombank", type: "bank",   // cash | bank | credit | ewallet
  openingBalance: NumberLong(0), color: "#4F46E5", icon: "bank",
  archived: false, createdAt, updatedAt }

// categories
{ _id, userId, name: "Food", type: "expense",        // income | expense
  icon: "utensils", color: "#F97316", createdAt }

// transactions
{ _id, userId, accountId, categoryId, type: "expense",   // income | expense
  amount: NumberLong(50000), date: ISODate, note: "Lunch",
  createdAt, updatedAt }

// budgets
{ _id, userId, categoryId, month: "2026-12", amount: NumberLong(3000000),
  createdAt, updatedAt }
```

Default categories are **copied into the user's own categories when they register**, so every category query stays simple.

### Indexes (created when the app starts)
```
users:        { email: 1 } unique
accounts:     { userId: 1 }
categories:   { userId: 1, type: 1 }
transactions: { userId: 1, date: -1 }
              { userId: 1, accountId: 1 }
              { userId: 1, categoryId: 1, date: -1 }
budgets:      { userId: 1, month: 1, categoryId: 1 } unique
```

### Auth and minimum security
- Hash passwords with bcrypt. Login returns **one JWT** that expires after 24 hours.
- `userID` always comes from the JWT, **never from the request body**.
- Validate all input: amount > 0, `type` must be an allowed value, IDs must be valid ObjectIDs.
- Keep `JWT_SECRET` and `MONGO_URI` in `.env`, and add `.env` to `.gitignore`.

### `financial-management-service/.env`
```
PORT=8080
MONGO_URI=mongodb://localhost:27017
MONGO_DB=finance
JWT_SECRET=change-me
JWT_TTL=24h
CORS_ORIGIN=http://localhost:4200
```

---

## 6. Frontend (`financial-management-ui/`, Angular)

### Tech stack (one choice per job)
| Concern | Choice |
|---|---|
| Framework | **Angular 21** (standalone components, **Signals**, zoneless). Angular 22 needs Node ≥ 22.22.3; upgrade with `ng update` after updating Node |
| UI components | **Angular Material** |
| Styling | SCSS with CSS variables (light and dark theme) |
| Charts | **ng2-charts** (Chart.js) |
| Forms | Reactive Forms (typed) |
| HTTP | `HttpClient` + interceptors |
| State | A small Signal-based store per feature (no NgRx in version 1) |

### Folder structure
```
financial-management-ui/src/
├── environments/
│   ├── environment.ts              # apiUrl for development
│   └── environment.prod.ts
├── styles/                         # _tokens.scss (colors, spacing), _themes.scss (light/dark)
└── app/
    ├── app.config.ts               # providers: router, HttpClient + interceptors, animations
    ├── app.routes.ts               # top-level lazy routes
    ├── core/                       # singletons, loaded once
    │   ├── http/
    │   │   ├── api.service.ts      # thin wrapper: get/post/put/delete with apiUrl prefix, unwraps { data }
    │   │   ├── auth.interceptor.ts # add Bearer token
    │   │   └── error.interceptor.ts# 401 → logout & redirect, show snackbar for other errors
    │   ├── auth/
    │   │   ├── auth.service.ts     # login, register, logout, currentUser signal
    │   │   ├── auth.guard.ts
    │   │   └── token.storage.ts
    │   ├── layout/                 # shell, sidebar, topbar
    │   └── models/                 # shared types: ApiResponse<T>, Paginated<T>, ApiError
    ├── shared/                     # reusable, "dumb" UI pieces
    │   ├── components/             # amount, icon-bubble, month-picker, progress-bar, color-picker,
    │   │                           # empty-state, skeleton, confirm-dialog
    │   └── pipes/                  # money.pipe.ts (minor units → "50.000 ₫")
    └── features/
        ├── auth/
        ├── dashboard/
        ├── accounts/
        ├── categories/
        ├── transactions/
        └── budgets/
```

### Every feature folder has the same shape
```
features/transactions/
├── transaction.model.ts          # TypeScript interfaces matching the backend DTOs
├── transactions.api.ts           # HTTP calls only (uses core ApiService)
├── transactions.store.ts         # state with signals: items, loading, filters; calls the api
├── transactions.routes.ts        # lazy routes for this feature
├── pages/
│   └── transaction-list/         # "smart" page: injects the store, owns the layout
└── components/
    ├── transaction-form/         # "dumb": @Input / @Output only, no services
    └── transaction-item/
```

**Layers and who may call whom:**
```
page component  ──►  store  ──►  api  ──►  ApiService (HttpClient)  ──►  Go backend
      │
      └── dumb components (inputs/outputs only)
```

### Example: API + store
```ts
// transactions.api.ts
@Injectable({ providedIn: 'root' })
export class TransactionsApi {
  private api = inject(ApiService);

  list(filter: TransactionFilter) {
    return this.api.getList<Transaction>('/transactions', filter);
  }
  create(body: CreateTransaction) {
    return this.api.post<Transaction>('/transactions', body);
  }
}

// transactions.store.ts
@Injectable({ providedIn: 'root' })
export class TransactionsStore {
  private api = inject(TransactionsApi);

  readonly items   = signal<Transaction[]>([]);
  readonly loading = signal(false);
  readonly total   = computed(() => this.items().reduce((s, t) => s + t.amount, 0));

  load(filter: TransactionFilter) {
    this.loading.set(true);
    this.api.list(filter)
      .pipe(finalize(() => this.loading.set(false)))
      .subscribe(res => this.items.set(res.data));
  }
}
```

### Clean code rules (frontend)
- **Components never call `HttpClient` directly.** They go through store → api.
- **Smart vs dumb components:** pages inject stores; components only use `input()` / `output()`.
- **Features stay separate:** a feature may read another feature's **store and model** (e.g. transactions shows account names from `AccountsStore`), but never imports its pages or components. Shared UI goes to `shared/`.
- **Form dialogs** receive a `save` callback in their data: they close when it resolves and stay open on error.
- **Errors are shown once**, by the error interceptor (a 401 logs the user out).
- Use `ChangeDetectionStrategy.OnPush` and standalone components everywhere.
- Strict TypeScript (`"strict": true`), no `any`. Models mirror the backend DTOs.
- Prettier + ESLint (`ng lint`).

### Modern, smooth feel
- Clean cards, rounded corners, soft shadows, one accent color
- **Green** for income and **red** for expenses; `tabular-nums` so numbers line up
- Dark mode toggle using CSS variables
- **Skeleton loaders** while data loads
- Router **view transitions** (`withViewTransitions()`) for smooth page changes
- A floating **"+" button** that opens the quick-add transaction dialog
- Animated progress bars on budgets
- Responsive: sidebar on desktop, collapsed menu on mobile

### Screens
1. **Login / Register**
2. **Dashboard**: total balance, income and expense for the month, an expenses line chart (each day of the current week / 12 months / 5 years), spending donut chart, the 5 most recent transactions
3. **Transactions**: month picker, filters, list grouped by day, add/edit dialog
4. **Accounts**: cards showing balances, add/edit dialog
5. **Categories**: income and expense tabs
6. **Budgets**: month picker, progress for each category

---

## 7. How to add a new feature (e.g. "Goals")

Because every module follows the same pattern, the steps are always the same:

**Backend**
1. Create `financial-management-service/internal/goal/` with `model.go`, `dto.go`, `repository.go`, `service.go`, `handler.go`, `routes.go`. Copying an existing module is the easiest way.
2. Add its indexes in `database/indexes.go`.
3. Wire it in `app/app.go` (repo → service → handler) and register its routes in `app/router.go`.
4. Add the endpoints to the API contract (section 4).

**Frontend**
1. Create `financial-management-ui/src/app/features/goals/` with `goal.model.ts`, `goals.api.ts`, `goals.store.ts`, `goals.routes.ts`, `pages/` and `components/`.
2. Add a lazy route in `app.routes.ts` and a link in the sidebar.

No existing module has to change, unless the new feature depends on one.

---

## 8. Local development

`docker-compose.yml` (root):
```yaml
services:
  mongo:
    image: mongo:8
    ports: ["27017:27017"]
    volumes: [mongo-data:/data/db]
volumes:
  mongo-data:
```

Run everything (3 terminals):
```bash
# 1. database
docker compose up -d

# 2. backend  → http://localhost:8080
cd financial-management-service
cp .env.example .env
go run ./cmd/api

# 3. frontend → http://localhost:4200
cd financial-management-ui
npm install
ng serve
```

To look at the data, use **MongoDB Compass**, which is a free desktop app. To test the API without the UI, use a `financial-management-service/api.http` file (VS Code REST Client) or Postman.

---

## 9. Build order

| Step | Goal |
|---|---|
| 1 | Repo layout; backend skeleton: config, Mongo connection, indexes, `platform/` helpers, `/healthz`; Angular project with core/, layout shell and environment config |
| 2 | Auth: API (register/login/me) and Angular login/register pages, guard and interceptors |
| 3 | Accounts + Categories: API and UI (default categories created at registration) |
| 4 | Transactions: API with filters and pagination, plus the list and add/edit dialog |
| 5 | Account balances (aggregation) and the Dashboard API with charts |
| 6 | Budgets: API and UI |
| 7 | Polish: dark mode, skeletons, transitions, responsive layout, empty states |

---

## 10. Upgrades after the trial

- Refresh tokens + httpOnly cookies
- Transfers between accounts (would use MongoDB transactions, which need a replica set)
- Recurring transactions (background job)
- Receipt images (GridFS first, cloud storage later)
- CSV import/export, multiple currencies, reports, PWA
- Tests (Go `testing` with fake repositories, Angular unit tests, Playwright end-to-end) and CI
- Deployment (a Docker image for `financial-management-service/` and one for `financial-management-ui/`)
