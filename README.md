# Bot Platform Template (Transport-Agnostic)

This repository is a production-minded Go boilerplate for a multi-channel bot platform using Hexagonal architecture.

It is designed to be used as a GitHub organization template, so defaults and structure prioritize reuse across teams.

It is not a WhatsApp-specific bot codebase. WhatsApp (`aldinokemal/go-whatsapp-web-multidevice`) is integrated as one replaceable transport gateway adapter.

## Why GOWA Is Adapter-Only

`internal/adapters/secondary/messaging/whatsapp/gowa` is an anti-corruption boundary:
- GOWA DTOs stay local in `gowa/dto`
- mapping layer converts provider payloads to canonical `internal/transport` contracts
- app/core logic never imports provider DTOs

This keeps transport integrations replaceable and allows later Discord/Slack adapters.

## Architecture Overview

- `internal/core/domain`: business entities/value objects
- `internal/core/ports`: foundational interfaces consumed by app/core
- `internal/transport`: canonical inbound/outbound contracts
- `internal/app/usecase`: orchestration and execution logic
- `internal/app/workflow`: stateful flow skeletons
- `internal/app/policy`: auth/rate-limit/feature flags
- `internal/adapters/primary/http`: webhook/API/health HTTP edges
- `internal/adapters/secondary`: messaging, queue, persistence, AI implementations
- `internal/platform`: config/bootstrap/db/cache/observability wiring

Dependency direction:
- core <- app <- adapters/platform/wiring
- provider-specific DTOs and HTTP payloads remain at adapter edge

## Execution Model

Inbound flow:
1. HTTP webhook receives provider payload
2. webhook handler transforms payload to canonical inbound event
3. event enqueued to async queue

Worker flow:
1. worker consumes queued canonical event
2. app use case orchestrates policy + message handling
3. optional AI hook can be used
4. messenger port sends outbound message

## Implemented Vertical Slice: Ping -> Pong

1. GOWA webhook payload mapped to canonical event
2. canonical event enqueued in queue adapter (`asynq` package)
3. worker ingests event via `ingest_event`
4. message path parses command text
5. if inbound text is `ping`, worker replies `pong` through `core/ports.Messenger`
6. GOWA sender adapter sends outbound payload

## Implemented Vertical Slice: Invoice PDF (`inv`)

1. User sends command prefix: `inv customer=<name> item=<name> qty=<int> price=<number> [currency=<code>]`
2. Worker parses command and runs `generate_invoice_document` use case
3. Use case builds a PDF invoice and stores it through `InvoiceRepository`
4. Messenger sends the generated PDF back through GOWA `/send/file` endpoint

## Folder Responsibilities

- `cmd/bot-server`: thin HTTP ingress process
- `cmd/worker`: async business execution process
- `internal/transport/event`: canonical inbound event model
- `internal/transport/message`: canonical outbound model + capability model
- `test/contract`: interface contract tests
- `test/integration`: integration placeholders and future E2E tests

## Coding Conventions

- explicit constructors (`New...`)
- interfaces are explicit and minimal
- no junk-drawer `utils/helpers/services` packages
- app/core never depend on provider DTOs
- keep webhook layer thin and async-first

## Template Governance

- preserve architecture boundaries; avoid structural churn
- keep defaults generic, configurable, and provider-replaceable
- avoid machine-local or organization-private paths in committed docs/scripts
- treat new capabilities as modular additions, not repo-shape rewrites

## Local Development

Requirements:
- Go 1.22+
- Docker + Docker Compose

Commands:
- `make tidy`
- `make fmt`
- `make test`
- `make up`
- `make down`

Run server and worker locally without dockerized Go runtime:
- `make run-server`
- `make run-worker`

## Docker Compose

`docker-compose.yml` includes:
- `bot-server`
- `worker`
- `gowa`
- `redis`
- `postgres`

Environment knobs:
- `APP_DB_BACKEND=postgres|sqlite`
- `APP_POSTGRES_DSN=...` (postgres mode)
- `APP_SQLITE_PATH=./data/bot.db` (sqlite mode)
- `APP_GOWA_SEND_MESSAGE_PATH=/send/message`
- `APP_GOWA_SEND_FILE_PATH=/send/file`

## Extension Guide (Discord/Slack)

1. Add adapter under `internal/adapters/secondary/messaging/<provider>`
2. keep provider DTOs local to adapter package
3. implement `core/ports.Messenger`
4. map provider inbound payload to canonical `transport/event`
5. map canonical outbound message to provider wire DTO
6. register provider-specific webhook route at HTTP edge

## Rules To Preserve

- keep provider DTOs at adapter edge
- keep canonical contracts in `internal/transport`
- keep business flow in worker by default
- avoid direct app/core imports of provider-specific packages

## Roadmap

- real Postgres persistence implementations
- delivery status reconciliation worker path
- richer workflow engine and session lifecycle
- observability metrics/tracing and dashboards
- multi-tenant authorization and feature flags
- Discord/Slack transport adapters
