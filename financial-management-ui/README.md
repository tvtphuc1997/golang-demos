# financial-management-ui

The Angular web app of the Finance app. It talks to
[financial-management-service](../financial-management-service/README.md) over HTTP.

## Run

```bash
npm install
npm start            # http://localhost:4200, also reachable from your phone on the same Wi-Fi
```

The app calls the API at `/api/v1`. In development the dev server forwards those calls to
`http://localhost:8080` ([`proxy.conf.json`](proxy.conf.json)), so it works from any device without CORS
settings. For a production build, set the API address in `src/environments/environment.prod.ts`.

| Command | What it does |
|---|---|
| `npm start` | Dev server with live reload |
| `npm run build` | Production build into `dist/` |
| `npm test -- --watch=false` | Unit tests (Vitest) |

> `.npmrc` sets `legacy-peer-deps=true` to avoid an npm 10.9 crash ("reading 'edgesOut'").

## Stack

Angular 21 (standalone components, Signals, zoneless), Angular Material 3, SCSS with CSS variables
(light/dark theme), Chart.js via ng2-charts (loaded only with the dashboard), Reactive Forms.

## Code layout

```
src/
  environments/          apiUrl per build
  styles/                design tokens, Material theme colors, base styles, fm-* utility classes
  app/
    app.config.ts        providers: router, HttpClient + interceptors, Material defaults
    app.routes.ts        public pages + lazy-loaded feature routes inside the shell
    core/                app-wide singletons
      http/              ApiService (base URL, unwraps { data }), auth, language and error interceptors
      auth/              AuthService (session signal), guards, TokenStorage
      i18n/              I18nService, `t` pipe, translations/en.ts + vi.ts, page titles, paginator texts
      layout/            shell (sidebar, top bar, "+" button), media-query (PHONE / COMPACT screen sizes)
      theme/ notification/ models/
    shared/              reusable, feature-agnostic pieces
      components/        amount, brand-mark, color-picker, confirm-dialog, empty-state, icon-bubble,
                         language-switcher, month-picker, progress-bar, skeleton
      directives/        money-input: amount field with thousands separators of the currency
      pipes/money.pipe   minor units → "50.000 ₫"
      utils/             money and date helpers (with unit tests)
    features/
      auth/ dashboard/ accounts/ categories/ transactions/ budgets/
```

Every feature folder has the same shape:

| File | Job |
|---|---|
| `x.model.ts` | Types that mirror the backend DTOs |
| `x.api.ts` | HTTP calls only (through `ApiService`) |
| `x.store.ts` | State as signals; calls the api |
| `x.routes.ts` | Lazy routes of the feature |
| `pages/` | Smart components: inject stores, handle user actions |
| `components/` | Presentational components: `input()` / `output()` only |

`page → store → api → ApiService → financial-management-service`

Rules:

- Components never use `HttpClient` directly.
- A feature may read another feature's **store and model** (e.g. transactions shows account names),
  but never imports its pages or components. Anything shared visually goes to `shared/`.
- Form dialogs receive a `save` callback in their data; they close when it resolves and stay open on error.
- Errors are shown once, by the error interceptor. A 401 logs the user out.
- Amounts are integers in minor units everywhere; only `shared/utils/money.ts` converts them.
  Amount inputs use `appMoneyInput`, which formats with the separators of the currency
  (`1.500.000` for VND, `1,234.56` for USD).
- Every text goes through a translation key (`{{ 'nav.dashboard' | t }}`). `en.ts` defines the keys,
  and the build fails if `vi.ts` misses one. Stores that show server-translated names (categories,
  dashboard) reload when the language changes.

## On a phone

- Under 600px wide: the transaction dialog opens full-screen with a grid of category icons, and the
  Transactions filters hide behind a **Filters** button that shows how many filters are active.
- Under 960px wide: the sidebar becomes a menu; the logo in the top bar goes to the dashboard.
- Only one variation of the icon font is loaded (about 0.4 MB instead of 3 MB).
