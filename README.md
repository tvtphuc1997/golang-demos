# Finance – personal money manager

A personal finance web app: accounts, income and expense tracking, monthly budgets and a dashboard.

| Folder | What it is | Tech | Runs on |
|---|---|---|---|
| [`financial-management-service/`](financial-management-service/README.md) | Backend REST API | Go, Gin, MongoDB | http://localhost:8080 |
| [`financial-management-ui/`](financial-management-ui/README.md) | Frontend web app | Angular 21, Angular Material | http://localhost:4200 |

The two apps share no code. The UI calls the API over HTTP (JSON, `Authorization: Bearer <token>`).
The full design is in [FINANCE_APP_PLAN.md](FINANCE_APP_PLAN.md).

## Requirements

- Go 1.26+
- Node.js 22.12+ (or 24+) and npm
- MongoDB 7+: either installed locally, or run with Docker (`docker compose up -d`)

## Run everything (3 terminals)

```bash
docker compose up -d                 # 1. MongoDB (or start your local one)

cd financial-management-service      # 2. Backend → http://localhost:8080
cp .env.example .env                 #    then set JWT_SECRET
go run ./cmd/api

cd financial-management-ui           # 3. Frontend → http://localhost:4200
npm install
npm start
```

Open http://localhost:4200, create an account and start adding transactions.
New users get a set of default categories automatically.

Want data to look at right away? `go run ./cmd/seed` (in `financial-management-service`) creates
**demo@example.com / password123** with about 30 months of transactions and budgets.

## Open it on your phone

`npm start` listens on your network, so a phone on the same Wi-Fi can open `http://<your-PC-IP>:4200`
(find the IP with `ipconfig`). The UI calls the API at `/api/v1`, and the dev server forwards those calls
to the backend (`financial-management-ui/proxy.conf.json`), so no extra setup is needed.
If the page does not open, allow Node.js through the Windows firewall on private networks.

## Languages (English / Tiếng Việt)

Switch with the EN | VI toggle in the top bar or on the login page. The choice is saved in the browser.

- **UI texts**: `financial-management-ui/src/app/core/i18n/translations/en.ts` and `vi.ts`.
  `en.ts` defines the keys, and the build fails if `vi.ts` misses one or a template uses an unknown key.
  Use them with the `t` pipe: `{{ 'nav.dashboard' | t }}`, or `I18nService.t()` in code.
- **Dates and money** follow the language automatically (`5.000.000 ₫`, `Tháng 12 năm 2026`).
- **Backend texts** live in YAML files: `financial-management-service/internal/platform/i18n/locales/en.yaml`
  and `vi.yaml` (error messages and default category names). They are built into the binary.
  The UI sends `Accept-Language`, and the API answers in that language.
- **Default categories** are stored with a key (`food_drinks`), not a translated name, so they show
  "Ăn uống" or "Food & Drinks" depending on the language.
- **Your own categories** can have a name per language (stored as `names: {en, vi}`). If one is left
  empty, the other name is shown in both languages. Renaming a default category turns it into your own.
  Account names and notes are shown as typed.
  At startup, older default categories (stored with a name only) get their key automatically.

To add a language: add `locales/<code>.yaml` in the backend and a translation file in the UI,
then register it in `LANGUAGES` (`core/i18n/i18n.service.ts`).

## Run from GoLand (one click for both)

The `.run/` folder holds shared run configurations that GoLand loads automatically:

| Configuration | What it runs |
|---|---|
| **Finance - backend + frontend** | Both apps together (compound). Rerun it to restart both. |
| Backend - financial-management-service | `go run ./cmd/api` |
| Frontend - financial-management-ui | `npm start` |

The frontend reloads by itself when you save a file. The backend must be restarted after Go changes:
rerun the compound (Ctrl+F5) or only the backend configuration.

## Tests

```bash
cd financial-management-service && go test ./...                     # unit tests
cd financial-management-service && go test -tags integration ./...   # + tests against MongoDB
cd financial-management-ui && npm test -- --watch=false
```

Integration tests create a temporary `finance_it_*` database and drop it when they finish.
