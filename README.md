# myKonjo

An AI companion application. Go backend, PostgreSQL, React frontend.

Architecture and product decisions live in [`docs/architecture.md`](docs/architecture.md).

## Current status

Phase 1 through Phase 4 (architecture §17.1, steps 1–5):

- Go backend with Chi, pgx, Goose migrations.
- Registration, login, logout, and `GET /api/v1/auth/me` with Argon2id
  password hashing and opaque cookie sessions (token hashed at rest).
- User profiles (`/api/v1/profile`) and relationship configuration
  (`/api/v1/relationship`): personality traits, dynamics, custom description,
  and custom instructions, layered into the system prompt above conversation
  history but below the immutable character definition.
- Conversation management: list, rename, and soft-delete
  (`/api/v1/conversations`). Conversations are auto-titled from their first
  message, and a user-set title is never overwritten.
- `POST /api/v1/chat` streams a reply over SSE. Every chat endpoint requires a
  session, and conversations are scoped to their owner.
- Messages are persisted with an explicit lifecycle (`pending`, `streaming`,
  `complete`, `failed`, `cancelled`).
- Two providers: a local `mock` and an OpenAI-compatible adapter (used for
  Gemini).
- React frontend with a sign-in screen, streaming chat UI, conversation sidebar,
  and a settings screen.

Not yet built: password reset, rate limiting, the conversation search/paging
listed in the architecture's longer-term scope, and the avatar.

## Checks

```sh
cd backend && gofmt -l . && go build ./... && go vet ./... && go test ./...
cd frontend && npx tsc --noEmit && npm run build
bash scripts/smoke.sh          # end-to-end against a real database
```

`scripts/smoke.sh` builds the API, starts it on port 8081 with the `mock`
provider, applies migrations, and exercises auth, profile, relationship,
conversation, and chat flows over HTTP. It uses `backend/.env` for the database
and refuses to run if something is already listening on 8081.

## Requirements

- Go 1.23+
- PostgreSQL 14+
- Node 20+ (frontend)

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

Create an account first. The session cookie is set on register/login and must be
sent with every chat request:

```sh
curl -s -c cookies.txt -X POST localhost:8080/api/v1/auth/register \
  -H 'Content-Type: application/json' \
  -d '{"email":"you@example.com","password":"correct horse battery staple"}'
```

With `AI_PROVIDER=mock` the reply is generated locally, so the full streaming
and persistence path can be tested without a key:

```sh
curl -N -b cookies.txt -X POST localhost:8080/api/v1/chat \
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

## Run the frontend

```sh
cd frontend
npm install
npm run dev
```

Vite serves on port 5173 and proxies `/api` to the backend on 8080.

## Layout

```text
backend/
├── cmd/api/            entrypoint
├── internal/
│   ├── ai/             provider interface, prompt builder, OpenAI-compatible client
│   ├── auth/           password hashing, session issuance, registration/login
│   ├── config/         environment configuration
│   ├── httpapi/        routes, auth middleware, SSE chat handler
│   └── store/          pgx queries
└── migrations/         goose SQL + embedded FS
frontend/
└── src/
    ├── api/            typed fetch wrappers (auth, chat, settings, conversations)
    ├── AuthScreen.tsx  sign in / register
    ├── ConversationList.tsx  sidebar with rename and delete
    ├── SettingsScreen.tsx  profile and relationship customization
    └── App.tsx         chat UI
```
