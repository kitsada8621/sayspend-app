# CLAUDE.md

Key words MUST, MUST NOT, SHOULD, MAY follow RFC 2119. Part-specific rules: `backend/CLAUDE.md`, `frontend/CLAUDE.md`.

## Repositories

| Folder | Responsibility |
|---|---|
| `../sayspend-ctx/` | Context Hub: docs, requirements, ADRs. Single Source of Truth |
| `../sayspend-app/` | Source code (this repo) |
| `backend/` | Go + Fiber v3 REST API, Hexagonal Architecture, PostgreSQL, goose, JWT |
| `frontend/` | React + Vite + TS, Layered Architecture, MUI, Lucide, ECharts, i18next (th/en), light/dark, PWA |

- MUST treat `sayspend-ctx` as Single Source of Truth; on conflict MUST follow it and report.
- MUST write code only here; MUST NOT write docs here; MUST NOT modify `sayspend-ctx` unless instructed.
- MUST NOT guess requirements, business rules or design; if unsure, MUST stop and ask.
- MUST commit/push per repo.

## Commands (repo root)

```bash
git config core.hooksPath .githooks
docker compose up -d --build
docker compose --profile test up --build --abort-on-container-exit --exit-code-from tests
docker compose down -v
```

- Compose services MUST be `db`, `api`, `web`, `tests` (profile `test`).
- Integration tests MUST run via Docker Compose; before reporting, MUST run CI checks (`.github/workflows/ci.yml`) for every touched part.

## API Response Envelope

```json
{ "status": 200, "code": "SUCCESS", "message": "OK", "data": {}, "meta": {}, "traceId": "..." }
{ "status": 400, "code": "VALIDATION_ERROR", "message": "...", "errors": [{ "field": "amount", "message": "..." }], "traceId": "..." }
```

- Every response MUST use this shape and field order; null fields MUST be omitted.
- `status` = HTTP status; `code` = UPPER_SNAKE_CASE from the catalog; `errors` only on error; `data` only on success; `meta` only for paged lists.
- Lists MUST be paginated (`page`, `pageSize` ≤ 100).
- Catalog: 200 `SUCCESS`, 201 `CREATED`, 400 `VALIDATION_ERROR`/`BAD_REQUEST`, 401 `UNAUTHORIZED`/`TOKEN_EXPIRED`, 403 `FORBIDDEN`, 404 `NOT_FOUND`, 409 `CONFLICT`, 422 `BUSINESS_RULE_VIOLATION`, 429 `RATE_LIMITED`, 500 `INTERNAL_ERROR`.

## Principles

- DRY, KISS, YAGNI, SOLID, Separation of Concerns. MUST NOT add abstractions or features not required by `sayspend-ctx`.
- Layer dependency rules in part CLAUDE.md files MUST NOT be violated.
- Algorithms SHOULD be ≤ O(n log n); worse MUST be justified in a comment. Lookups MUST use hash-based collections, not nested loops.
- Security MUST follow OWASP Top 10: server-side ownership check on every resource, fail closed, no secrets in code (gitleaks), pinned dependencies, no PII/tokens in logs.

## Secrets

- MUST NOT hardcode secrets (keys, passwords, tokens, connection strings) in code, config, tests, Dockerfiles or compose; MUST read them from environment variables only.
- MUST NOT read, write or print `.env*` (except `.env.example`), key/cert files, user-secrets or environment dumps.
- `.env.example` MUST list every required variable with placeholder values only.
- MUST NOT bypass or weaken `.githooks/pre-commit`, `.claude/settings.json`, `.claude/hooks/` or `.gitignore` secret rules.
- If a secret is found in code or history, MUST stop and report it; MUST NOT rewrite history.

## Git

- MUST NOT force push; MUST NOT use `--no-verify`; MUST NOT push to `main`; `main` only via PR.
- MUST push only to the current branch; MUST NOT create branches or open PRs on own initiative.
- MUST ask before push, branch creation or opening a PR.

## Acceptance Criteria

- After implementing a ticket, MUST verify every AC before reporting it as finished.
- MUST tick each verified AC checkbox in the issue body (`- [x]`); MUST NOT tick an AC that fails or was not verified, and MUST report why.
- A ticket with any unticked AC is not done; MUST keep working on it or report what blocks it.
- Ticked AC is not completion: work is done only when the requester confirms it; MUST NOT self-declare done or close the issue before that.
- MUST report results truthfully, including what was not done or not tested.

## Agent skills

### Issue tracker

Issues are tracked in GitHub Issues on `kitsada8621/sayspend-ctx` (always pass `-R kitsada8621/sayspend-ctx` to `gh`). See `../sayspend-ctx/docs/agents/issue-tracker.md`.

### Triage labels

Uses the default labels: `needs-triage`, `needs-info`, `ready-for-agent`, `ready-for-human`, `wontfix`. See `../sayspend-ctx/docs/agents/triage-labels.md`.

### Domain docs

Single-context: `GLOSSARY.md` + `docs/adr/` at the root of `../sayspend-ctx/`. See `../sayspend-ctx/docs/agents/domain.md`.
