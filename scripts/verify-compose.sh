#!/usr/bin/env bash

set -Eeuo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

COMPOSE=(docker compose)
WAIT_TIMEOUT=90
WAIT_INTERVAL=2
TMP_DIR="$(mktemp -d)"
GATEWAY_BASE_URL=""

cleanup() {
    rm -rf "$TMP_DIR"
}

on_error() {
    local exit_code=$?

    echo
    echo "Diagon Compose verification failed."
    echo
    echo "Container status:"
    "${COMPOSE[@]}" ps --all || true
    echo
    echo "Recent container logs:"
    "${COMPOSE[@]}" logs --no-color --tail=100 || true

    exit "$exit_code"
}

trap cleanup EXIT
trap on_error ERR

echo "Starting Diagon Phase 0 verification..."

# Check prerequisites
for cmd in docker curl python3; do
    command -v "$cmd" >/dev/null 2>&1 || {
        echo "Required command not found: $cmd"
        exit 1
    }
done

docker compose version >/dev/null 2>&1 || {
    echo "Docker Compose is unavailable."
    exit 1
}

[[ -f .env ]] || {
    echo ".env does not exist. Create it from .env.example."
    exit 1
}

# Validate Compose configuration
echo "[1/8] Validating Compose configuration..."
"${COMPOSE[@]}" config --quiet

# Start the stack
echo "[2/8] Starting services..."
"${COMPOSE[@]}" up -d --build

wait_for() {
    local description="$1"
    shift
    local elapsed=0

    echo "Waiting for ${description}..."

    until "$@"; do
        if (( elapsed >= WAIT_TIMEOUT )); then
            echo "Timed out waiting for ${description}."
            return 1
        fi

        sleep "$WAIT_INTERVAL"
        elapsed=$((elapsed + WAIT_INTERVAL))
    done

    echo "${description} is ready."
}

check_postgres() {
    "${COMPOSE[@]}" exec -T postgres \
        sh -c 'pg_isready -h 127.0.0.1 -U "$POSTGRES_USER" -d "$POSTGRES_DB"' \
        >/dev/null 2>&1
}

check_redis() {
    [[ "$("${COMPOSE[@]}" exec -T redis redis-cli ping 2>/dev/null)" == "PONG" ]]
}

check_auth_ready() {
    curl -fsS --max-time 5 http://localhost:9091/health/ready >/dev/null 2>&1
}

check_gateway_ready() {
    if [[ -f certs/ca.crt ]] &&
        curl -fsS --cacert certs/ca.crt --max-time 5 \
            https://localhost:8080/health/ready >/dev/null 2>&1; then
        GATEWAY_BASE_URL="https://localhost:8080"
        return 0
    fi

    if curl -fsS --max-time 5 \
        http://localhost:8080/health/ready >/dev/null 2>&1; then
        GATEWAY_BASE_URL="http://localhost:8080"
        return 0
    fi

    return 1
}

check_jaeger() {
    curl -fsS --max-time 5 http://localhost:16686/ >/dev/null 2>&1
}

check_prometheus() {
    curl -fsS --max-time 5 http://localhost:9090/-/ready >/dev/null 2>&1
}

check_grafana() {
    curl -fsS --max-time 5 http://localhost:3000/api/health >/dev/null 2>&1
}

# Check infrastructure and application readiness
echo "[3/8] Checking infrastructure..."
wait_for "PostgreSQL" check_postgres
wait_for "Redis" check_redis

echo "[4/8] Checking application services..."
wait_for "Auth Service" check_auth_ready
wait_for "API Gateway" check_gateway_ready

echo "Gateway URL: ${GATEWAY_BASE_URL}"

# Check observability and metrics
echo "[5/8] Checking observability..."
wait_for "Jaeger" check_jaeger
wait_for "Prometheus" check_prometheus
wait_for "Grafana" check_grafana

curl -fsS http://localhost:9091/metrics >/dev/null
echo "Auth metrics endpoint OK."

curl -fsS http://localhost:9092/metrics >/dev/null
echo "Gateway metrics endpoint OK."

GATEWAY_CURL_ARGS=()

if [[ "$GATEWAY_BASE_URL" == https://* ]]; then
    GATEWAY_CURL_ARGS=(--cacert "$ROOT_DIR/certs/ca.crt")
fi

# Run authentication smoke tests
echo "[6/8] Running authentication smoke tests..."

EMAIL="diagon-smoke-$(date +%s)-$$@example.test"
PASSWORD="Diagon-Smoke-${RANDOM}-${RANDOM}-Aa1!"

REGISTER_RESPONSE="$TMP_DIR/register.json"
LOGIN_RESPONSE="$TMP_DIR/login.json"
REFRESH_RESPONSE="$TMP_DIR/refresh.json"

curl -fsS --max-time 10 "${GATEWAY_CURL_ARGS[@]}" \
    -X POST "${GATEWAY_BASE_URL}/api/v1/auth/register" \
    -H "Content-Type: application/json" \
    -d "{\"email\":\"${EMAIL}\",\"password\":\"${PASSWORD}\"}" \
    -o "$REGISTER_RESPONSE"

echo "Registration OK."

curl -fsS --max-time 10 "${GATEWAY_CURL_ARGS[@]}" \
    -X POST "${GATEWAY_BASE_URL}/api/v1/auth/login" \
    -H "Content-Type: application/json" \
    -d "{\"email\":\"${EMAIL}\",\"password\":\"${PASSWORD}\"}" \
    -o "$LOGIN_RESPONSE"

read_token() {
    local file="$1"
    local field="$2"

    python3 - "$file" "$field" <<'PY'
import json
import sys

with open(sys.argv[1], encoding="utf-8") as file:
    response = json.load(file)

value = response
for key in sys.argv[2].split("."):
    value = value[key]

if not isinstance(value, str) or not value:
    raise SystemExit(f"Missing token: {sys.argv[2]}")

print(value)
PY
}

ACCESS_TOKEN="$(read_token "$LOGIN_RESPONSE" "data.tokens.access_token")"
REFRESH_TOKEN="$(read_token "$LOGIN_RESPONSE" "data.tokens.refresh_token")"

echo "Login OK."

curl -fsS --max-time 10 "${GATEWAY_CURL_ARGS[@]}" \
    "${GATEWAY_BASE_URL}/api/v1/auth/me" \
    -H "Authorization: Bearer ${ACCESS_TOKEN}" \
    >/dev/null

echo "Current-user authentication OK."

curl -fsS --max-time 10 "${GATEWAY_CURL_ARGS[@]}" \
    -X POST "${GATEWAY_BASE_URL}/api/v1/auth/refresh" \
    -H "Content-Type: application/json" \
    -d "{\"refresh_token\":\"${REFRESH_TOKEN}\"}" \
    -o "$REFRESH_RESPONSE"

NEW_ACCESS_TOKEN="$(read_token "$REFRESH_RESPONSE" "data.access_token")"

curl -fsS --max-time 10 "${GATEWAY_CURL_ARGS[@]}" \
    "${GATEWAY_BASE_URL}/api/v1/auth/me" \
    -H "Authorization: Bearer ${NEW_ACCESS_TOKEN}" \
    >/dev/null


echo "Refresh-token rotation OK."

NEW_REFRESH_TOKEN="$(read_token "$REFRESH_RESPONSE" "data.refresh_token")"
curl -fsS --max-time 10 "${GATEWAY_CURL_ARGS[@]}" \
    -X POST "${GATEWAY_BASE_URL}/api/v1/auth/logout" \
    -H "Authorization: Bearer ${NEW_ACCESS_TOKEN}" \
    -H "Content-Type: application/json" \
    -d "{\"refresh_token\":\"${NEW_REFRESH_TOKEN}\"}" \
    >/dev/null

REVOKED_REFRESH_STATUS="$(curl -sS --max-time 10 "${GATEWAY_CURL_ARGS[@]}" \
    -o /dev/null -w "%{http_code}" \
    -X POST "${GATEWAY_BASE_URL}/api/v1/auth/refresh" \
    -H "Content-Type: application/json" \
    -d "{\"refresh_token\":\"${NEW_REFRESH_TOKEN}\"}")"
if [[ "$REVOKED_REFRESH_STATUS" != "401" ]]; then
    echo "Expected revoked refresh token to return 401, got $REVOKED_REFRESH_STATUS" >&2
    exit 1
fi

echo "Logout revocation OK."

# Final status
echo "[7/8] Checking container status..."
"${COMPOSE[@]}" ps

echo "[8/8] Verification complete."
echo "DIAGON VERIFICATION SUCCESSFUL"
echo "Containers are still running. Stop them with: docker compose down"