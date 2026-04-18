@RTK.md
@README.md

# AGENTS.md - Development Steering

Purpose: keep this repository transport-agnostic, tidy, and stable while adding new features.

Boilerplate scope: this repository is intended as a GitHub organization template. Changes must optimize for repeatable reuse across many downstream repositories.

## Non-Negotiables

1. Hexagonal boundary stays strict.
2. `internal/core` never imports `internal/app`, `internal/adapters`, `internal/platform`.
3. `internal/app` never imports provider DTOs.
4. Provider wire models stay inside adapter-local `dto/` packages.
5. Webhook/API layer stays thin: transform + enqueue only.
6. Main business execution stays async in worker.

## Structure Lock (Do Not Reshape)

Keep this layout as baseline. Extend only by adding focused files/packages under existing domains.

- `cmd/bot-server`
- `cmd/worker`
- `internal/core/{domain,ports}`
- `internal/transport/{event,message}`
- `internal/app/{usecase,workflow,policy,shared}`
- `internal/adapters/primary/http/{webhook,api,health,middleware}`
- `internal/adapters/secondary/{messaging,persistence,queue,ai}`
- `internal/platform/{config,bootstrap,db,cache,observability}`
- `test/{contract,integration,fixtures}`

If a change needs new top-level folder: stop and justify in design note first.

## Feature Development Flow (Required)

For each new feature/usecase:

1. Define/confirm canonical contract in `internal/transport` (if transport-facing).
2. Define/extend domain model in `internal/core/domain` (if business entity).
3. Add or extend interface in `internal/core/ports` only when foundational.
4. Implement orchestration in `internal/app/usecase/<feature>`.
5. Keep provider-specific mapping in edge adapters only.
6. Wire dependencies in `internal/platform/bootstrap`.
7. Add tests:
   - unit tests for usecase/parser/mapper
   - contract tests for adapter compliance
   - integration placeholder or real test for full flow
8. Update `README.md` when behavior/config/flow changes.

## Workflow-Heavy Features Guidance

For multi-step flows (audit/reservation/invoice lifecycle):

1. Keep state in persistence-backed workflow/session store.
2. Use correlation IDs and idempotent handlers.
3. Route expensive/long jobs through queue workers.
4. Keep command parsing separate from execution side effects.

## Naming and Package Hygiene

1. Use explicit, responsibility-based package names.
2. No junk-drawer packages (`utils`, `helpers`, generic `services`).
3. Keep constructors explicit: `NewX(...)`.
4. Keep APIs small and composable.

## Data Backends

Supported backends:

- Postgres
- SQLite

Rules:

1. Keep adapter parity where practical (`postgres/` and `sqlite/`).
2. Schema evolution must preserve existing behavior.
3. Avoid embedding SQL in app/core layers.

## GOWA Adapter Rules

1. GOWA remains replaceable transport adapter.
2. Never leak GOWA DTO types outside `internal/adapters/secondary/messaging/whatsapp/gowa`.
3. Keep endpoint paths configurable via env.
4. For documents/media, map canonical message/document model to provider request at adapter boundary.

## Done Criteria (Before Merge)

1. `make fmt`
2. `make test`
3. `go build ./cmd/bot-server ./cmd/worker`
4. README updated if any external behavior changed.
5. No architecture boundary violations introduced.

## Change Safety

1. Prefer additive changes over structural rewrites.
2. Do not silently move core folders or rename architectural layers.
3. If structure change is unavoidable, submit as separate explicit refactor.

## Template Governance

1. Keep defaults generic and organization-safe (no tenant- or product-specific assumptions).
2. Keep docs/scripts free from machine-local absolute paths.
3. Keep environment/config knobs explicit and documented.
4. If adding optional integrations, keep them behind adapter/config boundaries so template consumers can swap providers.
