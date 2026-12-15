# myKonjo

An AI companion application. Go backend, PostgreSQL, React frontend.

Architecture and product decisions live in [`docs/architecture.md`](docs/architecture.md).

## Current status

Phase 1 + the chat prototype (architecture §17.1, step 2):

- Go backend with Chi, pgx, Goose migrations.
- `POST /api/v1/chat` streams a reply over SSE.
- Messages are persisted with an explicit lifecycle (`pending`, `streaming`,
  `complete`, `failed`, `cancelled`).
- Two providers: a local `mock` and an OpenAI-compatible adapter (used for
  Gemini).
- No authentication yet. That is the next phase.

## Requirements

- Go 1.23+
- PostgreSQL 14+
- Node 20+ (frontend, not yet scaffolded)

## Database

Create the database once:

```sh
createdb mykonjo
```

The server applies migrations on startup when `AUTO_MIGRATE=true`.

## Run the backend

```sh
cd backend
cp .env.example .env        # edit DATABASE_URL
set -a; . ./.env; set +a
go mod tidy
go run ./cmd/api
```

Check it:

```sh
curl -s localhost:8080/healthz
```

## Chat prototype

With `AI_PROVIDER=mock` the reply is generated locally, so the full streaming
and persistence path can be tested without a key:

```sh
curl -N -X POST localhost:8080/api/v1/chat \
  -H 'Content-Type: application/json' \
  -d '{"message":"hey","mode":"romantic"}'
```

The first `meta` event carries `session_id`; pass it back to continue the
conversation.

To use Gemini, set:

```sh
AI_PROVIDER=openai
AI_BASE_URL=https://generativelanguage.googleapis.com/v1beta/openai
AI_API_KEY=...
AI_MODEL=...   # verify against the current Gemini model list
```

## Layout

```text
backend/
├── cmd/api/            entrypoint
├── internal/
│   ├── ai/             provider interface, prompt builder, OpenAI-compatible client
│   ├── config/         environment configuration
│   ├── httpapi/        routes, SSE chat handler
│   └── store/          pgx queries
└── migrations/         goose SQL + embedded FS
```
