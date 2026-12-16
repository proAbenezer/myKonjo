#!/usr/bin/env bash
# End-to-end smoke test for the auth + profile + relationship + chat flow.
#
# Runs the API on port 8081 against the database in backend/.env with the mock
# provider, so it does not touch your running dev server or spend tokens.
#
# Usage:  bash scripts/smoke.sh
set -uo pipefail

PORT=8081
BASE="http://127.0.0.1:$PORT"
COOKIES="$(mktemp)"
LOG="$(mktemp)"
# Build into backend/ rather than /tmp: hardened systems often mount /tmp
# noexec, which would silently break `exec "$BIN"` below.
BINSCRATCH="$(mktemp -d ./smoke-bin.XXXXXX)"
BIN="$BINSCRATCH/api"
EMAIL="smoke-$(date +%s)@example.com"
PASSWORD="smoke-password-123"
SERVER_PID=""

step() { printf 'step  %s\n' "$1"; }
fail() { printf 'FAIL  %s\n' "$1"; exit 1; }
ok()   { printf 'ok    %s\n' "$1"; }

cleanup() {
  [ -n "$SERVER_PID" ] && kill "$SERVER_PID" 2>/dev/null
  rm -f "$COOKIES" "$LOG" "$BIN"
  rm -rf "$BINSCRATCH"
}
trap cleanup EXIT

cd "$(dirname "$0")/.." || exit 1
[ -d backend ] || fail "run from the repository root"

# A foreign server on this port would make every check below pass or fail
# against the wrong process.
if curl -sf "$BASE/healthz" >/dev/null 2>&1; then
  fail "something is already listening on :$PORT; stop it or edit PORT in this script"
fi

# Build once so the server's PID is exact; killing a `go run` wrapper can leave
# the real process holding the port.
step "building"
(cd backend && go build -o "../$BIN" ./cmd/api) || fail "build failed"
[ -x "$BIN" ] || fail "built binary is missing or not executable: $BIN"

# Run from backend/ so the server picks up backend/.env. The environment wins
# over .env, so this forces the mock provider and a scratch port.
step "starting server"
(
  cd backend || exit 1
  APP_ADDR=":$PORT" AI_PROVIDER=mock AUTO_MIGRATE=true exec "$(cd .. && pwd)/$BIN"
) >"$LOG" 2>&1 &
SERVER_PID=$!

healthy=""
for _ in $(seq 1 60); do
  if curl -sf "$BASE/healthz" >/dev/null 2>&1; then healthy=1; break; fi
  if ! kill -0 "$SERVER_PID" 2>/dev/null; then
    echo "--- server log ---"; cat "$LOG"
    fail "server exited during startup (migration error?)"
  fi
  sleep 0.5
done
if [ -z "$healthy" ]; then
  echo "--- server log ---"; cat "$LOG"
  fail "server never became healthy on :$PORT"
fi
ok "server up on :$PORT (migrations applied)"

# --- auth -------------------------------------------------------------------
code=$(curl -s -o /dev/null -w '%{http_code}' "$BASE/api/v1/auth/me")
[ "$code" = "401" ] || fail "GET /auth/me without a cookie returned $code, want 401"
ok "anonymous request rejected with 401"

code=$(curl -s -o /dev/null -w '%{http_code}' -b "$COOKIES" "$BASE/api/v1/profile")
[ "$code" = "401" ] || fail "GET /profile without a cookie returned $code, want 401"
ok "profile requires auth"

code=$(curl -s -o /dev/null -w '%{http_code}' -c "$COOKIES" -X POST "$BASE/api/v1/auth/register" \
  -H 'Content-Type: application/json' \
  -d "{\"email\":\"$EMAIL\",\"password\":\"short\"}")
[ "$code" = "400" ] || fail "weak password returned $code, want 400"
ok "weak password rejected"

code=$(curl -s -o /dev/null -w '%{http_code}' -c "$COOKIES" -X POST "$BASE/api/v1/auth/register" \
  -H 'Content-Type: application/json' \
  -d "{\"email\":\"$EMAIL\",\"password\":\"$PASSWORD\"}")
[ "$code" = "201" ] || fail "register returned $code, want 201"
ok "registered $EMAIL"

code=$(curl -s -o /dev/null -w '%{http_code}' -X POST "$BASE/api/v1/auth/register" \
  -H 'Content-Type: application/json' \
  -d "{\"email\":\"$EMAIL\",\"password\":\"$PASSWORD\"}")
[ "$code" = "409" ] || fail "duplicate registration returned $code, want 409"
ok "duplicate registration rejected"

body=$(curl -s -b "$COOKIES" "$BASE/api/v1/auth/me")
echo "$body" | grep -q "$EMAIL" || fail "GET /auth/me did not return the user: $body"
ok "session cookie authenticates /auth/me"

# --- profile ----------------------------------------------------------------
body=$(curl -s -b "$COOKIES" "$BASE/api/v1/profile")
echo "$body" | grep -q '"interests":\[\]' || fail "empty profile should return an empty interests array: $body"
ok "profile defaults to empty with interests:[]"

body=$(curl -s -b "$COOKIES" -X PUT "$BASE/api/v1/profile" \
  -H 'Content-Type: application/json' \
  -d '{"display_name":"Abe","description":"Builds things at night.","interests":["One Piece","math","One Piece"],"preferences":"Short messages."}')
echo "$body" | grep -q '"display_name":"Abe"' || fail "profile update did not persist: $body"
echo "$body" | grep -q '"One Piece","math"' || fail "interests were not deduplicated: $body"
ok "profile saved and interests deduplicated"

body=$(curl -s -b "$COOKIES" "$BASE/api/v1/profile")
echo "$body" | grep -q '"display_name":"Abe"' || fail "profile did not read back: $body"
ok "profile persists across requests"

# --- catalog + relationship -------------------------------------------------
body=$(curl -s -b "$COOKIES" "$BASE/api/v1/catalog")
echo "$body" | grep -q '"playful"' || fail "catalog missing traits: $body"
echo "$body" | grep -q '"gentle"'  || fail "catalog missing dynamics: $body"
ok "catalog served"

body=$(curl -s -b "$COOKIES" "$BASE/api/v1/relationship")
echo "$body" | grep -q '"relationship_type":"girlfriend"' || fail "relationship not auto-created: $body"
ok "relationship created lazily"

code=$(curl -s -o /dev/null -w '%{http_code}' -b "$COOKIES" -X PUT "$BASE/api/v1/relationship" \
  -H 'Content-Type: application/json' \
  -d '{"traits":["not-a-real-trait"],"dynamics":[]}')
[ "$code" = "400" ] || fail "unknown trait returned $code, want 400"
ok "unknown trait rejected"

body=$(curl -s -b "$COOKIES" -X PUT "$BASE/api/v1/relationship" \
  -H 'Content-Type: application/json' \
  -d '{"traits":["playful","confident"],"dynamics":["teasing"],"communication_preferences":"Be blunt.","custom_description":"Always drinks coffee.","custom_instructions":"Never call me buddy."}')
echo "$body" | grep -q '"playful","confident"' || fail "traits not saved: $body"
echo "$body" | grep -q 'Never call me buddy' || fail "custom instructions not saved: $body"
ok "relationship saved"

# --- chat -------------------------------------------------------------------
body=$(curl -s -N -b "$COOKIES" -X POST "$BASE/api/v1/chat" \
  -H 'Content-Type: application/json' \
  -d '{"message":"hey","mode":"playful"}')
echo "$body" | grep -q 'event: meta'  || fail "chat did not emit meta: $body"
echo "$body" | grep -q 'event: delta' || fail "chat did not stream deltas: $body"
echo "$body" | grep -q 'event: done'  || fail "chat did not finish: $body"
ok "chat streamed meta/delta/done"

SESSION=$(echo "$body" | sed -n 's/.*"session_id":"\([^"]*\)".*/\1/p' | head -1)
[ -n "$SESSION" ] || fail "could not extract session_id"
ok "session_id = $SESSION"

body=$(curl -s -b "$COOKIES" "$BASE/api/v1/sessions/$SESSION/messages")
echo "$body" | grep -q '"role":"user"' || fail "history missing the user message: $body"
ok "history persisted"

# --- conversations ----------------------------------------------------------
body=$(curl -s -b "$COOKIES" "$BASE/api/v1/conversations")
echo "$body" | grep -q "$SESSION" || fail "conversation list missing the session: $body"
echo "$body" | grep -q '"title":"hey"' || fail "conversation was not auto-titled from the first message: $body"
ok "conversation listed and auto-titled"

body=$(curl -s -b "$COOKIES" -X PATCH "$BASE/api/v1/conversations/$SESSION" \
  -H 'Content-Type: application/json' \
  -d '{"title":"Renamed by test"}')
echo "$body" | grep -q 'Renamed by test' || fail "rename failed: $body"
ok "conversation renamed"

code=$(curl -s -o /dev/null -w '%{http_code}' -b "$COOKIES" -X PATCH "$BASE/api/v1/conversations/$SESSION" \
  -H 'Content-Type: application/json' -d '{"title":""}')
[ "$code" = "400" ] || fail "empty title returned $code, want 400"
ok "empty title rejected"

# The auto-title must not overwrite a title the user chose.
curl -s -o /dev/null -b "$COOKIES" -X POST "$BASE/api/v1/chat" \
  -H 'Content-Type: application/json' \
  -d "{\"session_id\":\"$SESSION\",\"message\":\"second message\",\"mode\":\"playful\"}"
body=$(curl -s -b "$COOKIES" "$BASE/api/v1/conversations")
echo "$body" | grep -q 'Renamed by test' || fail "a follow-up message overwrote the user's title: $body"
ok "user title survives new messages"

# --- authorization on conversations -----------------------------------------
COOKIES3="$(mktemp)"
curl -s -o /dev/null -c "$COOKIES3" -X POST "$BASE/api/v1/auth/register" \
  -H 'Content-Type: application/json' \
  -d "{\"email\":\"third-$EMAIL\",\"password\":\"$PASSWORD\"}"
body=$(curl -s -b "$COOKIES3" "$BASE/api/v1/conversations")
echo "$body" | grep -q "$SESSION" && fail "another user sees this conversation in their list"
code=$(curl -s -o /dev/null -w '%{http_code}' -b "$COOKIES3" -X DELETE "$BASE/api/v1/conversations/$SESSION")
[ "$code" = "404" ] || fail "another user could delete the conversation (got $code, want 404)"
ok "conversations are isolated per user"

# --- delete -----------------------------------------------------------------
code=$(curl -s -o /dev/null -w '%{http_code}' -b "$COOKIES" -X DELETE "$BASE/api/v1/conversations/$SESSION")
[ "$code" = "200" ] || fail "delete returned $code, want 200"
body=$(curl -s -b "$COOKIES" "$BASE/api/v1/conversations")
echo "$body" | grep -q "$SESSION" && fail "deleted conversation still listed"
code=$(curl -s -o /dev/null -w '%{http_code}' -b "$COOKIES" "$BASE/api/v1/sessions/$SESSION/messages")
[ "$code" = "404" ] || fail "deleted conversation still readable (got $code, want 404)"
ok "conversation deleted and no longer accessible"

# A deleted session must not be resumable through the chat endpoint.
code=$(curl -s -o /dev/null -w '%{http_code}' -b "$COOKIES" -X POST "$BASE/api/v1/chat" \
  -H 'Content-Type: application/json' \
  -d "{\"session_id\":\"$SESSION\",\"message\":\"hello again\",\"mode\":\"playful\"}")
[ "$code" = "404" ] || fail "deleted session was resumed via chat (got $code, want 404)"
ok "deleted session cannot be resumed"

rm -f "$COOKIES3"

# Authorization: a second account must not read the first account's session.
COOKIES2="$(mktemp)"
curl -s -o /dev/null -c "$COOKIES2" -X POST "$BASE/api/v1/auth/register" \
  -H 'Content-Type: application/json' \
  -d "{\"email\":\"other-$EMAIL\",\"password\":\"$PASSWORD\"}"
code=$(curl -s -o /dev/null -w '%{http_code}' -b "$COOKIES2" "$BASE/api/v1/sessions/$SESSION/messages")
rm -f "$COOKIES2"
[ "$code" = "404" ] || fail "another user could read the session (got $code, want 404)"
ok "sessions are scoped to their owner"

# --- logout -----------------------------------------------------------------
code=$(curl -s -o /dev/null -w '%{http_code}' -b "$COOKIES" -X POST "$BASE/api/v1/auth/logout")
[ "$code" = "200" ] || fail "logout returned $code, want 200"
code=$(curl -s -o /dev/null -w '%{http_code}' -b "$COOKIES" "$BASE/api/v1/auth/me")
[ "$code" = "401" ] || fail "session still valid after logout (got $code, want 401)"
ok "logout revokes the session"

printf '\nALL CHECKS PASSED\n'
