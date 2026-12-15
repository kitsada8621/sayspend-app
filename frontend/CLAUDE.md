# Frontend (React + Vite + TypeScript, MUI, Lucide, ECharts, i18next, PWA)

## Commands

```bash
npx tsc --noEmit
npx vitest run <path>
```

## Structure (Layered)

```
frontend/src/
├── app/          # Entry, providers, router, MUI theme (light/dark), i18n setup, PWA registration
├── locales/      # Translation JSON: th/<namespace>.json, en/<namespace>.json
├── pages/        # Route-level screens; compose components, call hooks
├── components/   # Reusable presentational UI (MUI-based, incl. the single ECharts wrapper), no data fetching
├── hooks/        # UI-facing state/data hooks; call services
├── services/     # Use cases / business logic; call api
├── api/          # Single HTTP client, endpoint functions, envelope unwrapping, token handling
├── types/        # Shared types, API contracts (mirror ApiResponse<T>)
└── utils/        # Pure helpers, constants
```

- `pages` and `components` MUST NOT import `api` directly.
- All HTTP MUST go through the client in `api/`.
- Tests MUST be colocated: `Foo.tsx` + `Foo.test.tsx`.

## Conventions

- `strict: true`; MUST NOT use `any`; ESLint and `tsc` MUST pass.
- PascalCase: components, component files, types. camelCase: functions, variables, other files. `useX`: hooks. UPPER_SNAKE_CASE: constants.
- MUST use function components and named exports (default export only for lazy route pages); MUST NOT use `React.FC`.
- Styling MUST use MUI theme tokens (`sx`, `styled`); MUST NOT hardcode colors/spacing.
- Icons MUST use `lucide-react` only; MUST NOT add `@mui/icons-material` or other icon sets.
- Charts MUST use ECharts through one wrapper component in `components/` built on `echarts/core` with tree-shaken imports; chart colors MUST come from the MUI theme.
- Server state MUST use TanStack Query; MUST NOT copy it into global stores or derived state.
- Forms MUST validate client-side and still handle server `VALIDATION_ERROR`.
- Money and dates MUST be formatted with `Intl` using the current language.

## Theme (Light / Dark)

- MUST support light and dark mode via MUI `colorSchemes`; default follows the OS (`prefers-color-scheme`), user MAY override and the choice is persisted.
- Every screen and chart MUST be checked in both modes.
- Font MUST be Noto Sans Thai (Google Fonts), self-hosted so the PWA works offline.
- The MUI theme palette MUST match the color palette in `../../sayspend-ctx/docs/product/ui-prototype.md` section 9 (both modes); MUST NOT duplicate the values here.
- Before building or changing a screen, MUST read that section and its referenced mockup in `../../sayspend-ctx/ui-design/`.

## i18n (Thai / English)

- MUST use `i18next` + `react-i18next`; translations MUST live in `src/locales/{th,en}/<namespace>.json`.
- MUST NOT hardcode user-facing text (labels, messages, placeholders, aria-labels) in code; MUST use `t('namespace:key')`.
- Keys MUST be stable, dot-separated, camelCase (`expense.form.amountLabel`); MUST NOT use the Thai/English sentence as the key.
- `th` and `en` files MUST have identical key sets; a test MUST fail on missing keys.
- Default language follows the browser (`th` if Thai, otherwise `en`); user MAY switch and the choice is persisted in `localStorage`.
- The `api/` client MUST send `Accept-Language` with the current language; server errors MUST be shown using the envelope's localized `message` / `errors[].message` as-is.

## Error Handling

- `api/` client MUST convert non-2xx envelopes to `ApiError { status, code, message, errors }`.
- On `401 TOKEN_EXPIRED` MUST refresh once, then log out on failure.
- MUST have a root `ErrorBoundary`; user-facing errors MUST use MUI `Snackbar`/`Alert` showing the server's localized message.

## Security

- `VITE_*` variables are public (bundled to client); MUST NOT put secrets in them or anywhere in frontend code.
- Env access MUST go through one typed module in `app/` (`import.meta.env`); MUST NOT hardcode API URLs or keys.
- Access token MUST be in memory only; MUST NOT store tokens in `localStorage` / `sessionStorage`.
- MUST NOT use `dangerouslySetInnerHTML`.
- Service worker MUST NOT cache authenticated API responses; cache static assets only.

## Performance

- Routes MUST be lazy-loaded; long lists SHOULD be virtualized.
