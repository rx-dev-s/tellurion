#!/usr/bin/env bash
# second-state-smoke.sh — TE-X1-02 第二态回环真栈可执行矩阵。
#
# 用法（在 core 仓根）：
#   export E2E_FULL_AUTH_URL=http://127.0.0.1:9085   # 第 1 态全闸栈
#   export E2E_VIEWER_TOKEN=<viewer access token>     # 同一 JWT_SECRET 签发
#   bash deploy/scripts/second-state-smoke.sh
#
# 它做什么：
#   1. 从 core 仓构建 ./cmd/analysis 二进制；
#   2. 以「无 JWT_SECRET、无 AUTH_INSECURE、SERVER_HOST=127.0.0.1」在
#      127.0.0.1:18085（可用 SECOND_STATE_PORT 覆盖）起第二态进程；
#   3. 跑 TE-X1-02 的 503/200/401/403 矩阵，逐条输出 PASS/FAIL/BLOCKED 与
#      真实退出码；
#   4. 缺 token、缺服务、缺依赖命令一律非零退出，BLOCKED 不计 PASS。
#   5. 矩阵 4（second_state_read_stocks_count）依赖开放态上游 data-service
#      （docs/STACK-TEST-PREREQ.md §4.8）：无 token GET /stocks 非 200 时仅该格
#      记 BLOCKED（不冒充 FAIL 也不计 PASS），其余格照常实测。
#
# 不改 auth 实现；若实测行为与文档不符，脚本 FAIL 并如实输出实际状态/响应。
# Windows 无 bash 时按 docs/STACK-TEST-PREREQ.md §4.8 手工执行同样命令。
set -u -o pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
SECOND_STATE_HOST="${SECOND_STATE_HOST:-127.0.0.1}"
SECOND_STATE_PORT="${SECOND_STATE_PORT:-18085}"
SECOND_STATE_URL="http://${SECOND_STATE_HOST}:${SECOND_STATE_PORT}"
E2E_FULL_AUTH_URL="${E2E_FULL_AUTH_URL:-}"
E2E_VIEWER_TOKEN="${E2E_VIEWER_TOKEN:-}"
CONFIG_PATH="${CONFIG_PATH:-$ROOT/config/analysis-service.yaml}"
DATABASE_HOST="${DATABASE_HOST:-127.0.0.1}"
DATABASE_PORT="${DATABASE_PORT:-15432}"
DATABASE_USER="${DATABASE_USER:-postgres}"
DATABASE_PASSWORD="${DATABASE_PASSWORD:-postgres}"
DATABASE_DATABASE="${DATABASE_DATABASE:-tellurion}"
SECOND_STATE_DATABASE_URL="${SECOND_STATE_DATABASE_URL:-}"
DATA_SERVICE_URL="${DATA_SERVICE_URL:-http://127.0.0.1:8081}"
RISK_SERVICE_RESOLVE_ENABLED="${RISK_SERVICE_RESOLVE_ENABLED:-true}"
RISK_SERVICE_RESOLVE_URL="${RISK_SERVICE_RESOLVE_URL:-http://127.0.0.1:8089}"
RISK_SERVICE_RESOLVE_TOKEN="${RISK_SERVICE_RESOLVE_TOKEN:-}"
STRATEGY_ASSET_RESOLVE_URL="${STRATEGY_ASSET_RESOLVE_URL:-http://127.0.0.1:8090}"
BROKER_URL="${BROKER_URL:-http://127.0.0.1:8091}"
BROKER_CHANNEL="${BROKER_CHANNEL:-mock}"
BROKER_ALLOW_MOCK="${BROKER_ALLOW_MOCK:-true}"
BROKER_SERVICE_TOKEN="${BROKER_SERVICE_TOKEN:-dev-only-mock-token}"
BROKER_ACCOUNT_ID="${BROKER_ACCOUNT_ID:-mock}"
RATE_LIMIT_PER_MINUTE="${RATE_LIMIT_PER_MINUTE:-100000}"
STARTUP_TIMEOUT_SECONDS="${STARTUP_TIMEOUT_SECONDS:-60}"

PASS_COUNT=0
FAIL_COUNT=0
BLOCKED_COUNT=0

record() { # status name detail
  local status="$1" name="$2" detail="$3"
  case "$status" in
    PASS) PASS_COUNT=$((PASS_COUNT + 1)) ;;
    FAIL) FAIL_COUNT=$((FAIL_COUNT + 1)) ;;
    BLOCKED) BLOCKED_COUNT=$((BLOCKED_COUNT + 1)) ;;
  esac
  printf '[%s] %s: %s\n' "$status" "$name" "$detail"
}

json_tool=""
if command -v jq >/dev/null 2>&1; then
  json_tool="jq"
elif command -v python3 >/dev/null 2>&1; then
  json_tool="python3"
fi

json_get() { # file key -> value (objects/arrays as JSON; null/missing as empty)
  local file="$1" key="$2"
  if [ "$json_tool" = "jq" ]; then
    jq -r --arg k "$key" '.[$k] // empty' "$file" 2>/dev/null || true
  else
    python3 - "$file" "$key" <<'PY' 2>/dev/null || true
import json
import sys

try:
    with open(sys.argv[1], encoding="utf-8") as fh:
        data = json.load(fh)
except Exception:
    sys.exit(0)
if not isinstance(data, dict):
    sys.exit(0)
value = data.get(sys.argv[2])
if value is None:
    sys.exit(0)
if isinstance(value, (dict, list)):
    print(json.dumps(value, ensure_ascii=False))
else:
    print(value)
PY
  fi
}

json_has_key() { # file key -> exit 0 if top-level key exists
  local file="$1" key="$2"
  if [ "$json_tool" = "jq" ]; then
    jq -e --arg k "$key" 'has($k)' "$file" >/dev/null 2>&1
  else
    python3 - "$file" "$key" <<'PY' >/dev/null 2>&1
import json
import sys

try:
    with open(sys.argv[1], encoding="utf-8") as fh:
        data = json.load(fh)
except Exception:
    sys.exit(1)
sys.exit(0 if isinstance(data, dict) and sys.argv[2] in data else 1)
PY
  fi
}

http_probe() { # url -> "<http_code>:<curl_exit>"
  local code
  code=$(curl -sS --max-time 5 -o /dev/null -w '%{http_code}' "$1" 2>/dev/null)
  local rc=$?
  printf '%s:%s' "${code:-000}" "$rc"
}

TMP_DIR="$(mktemp -d "${TMPDIR:-/tmp}/second-state-smoke.XXXXXX")" || {
  echo "[BLOCKED] prerequisites: mktemp failed (exit=2)"
  exit 2
}
BIN="$TMP_DIR/analysis-second-state"
case "$(uname -s 2>/dev/null || true)" in
  MINGW*|MSYS*|CYGWIN*) BIN="$BIN.exe" ;;
esac
LOG="$TMP_DIR/analysis-second-state.log"
BODY="$TMP_DIR/body.json"
CURL_ERR="$TMP_DIR/curl.err"
BIN_PID=""

cleanup() {
  if [ -n "${BIN_PID:-}" ] && kill -0 "$BIN_PID" 2>/dev/null; then
    kill "$BIN_PID" 2>/dev/null || true
    wait "$BIN_PID" 2>/dev/null || true
  fi
  rm -rf "$TMP_DIR" 2>/dev/null || true
}
trap cleanup EXIT INT TERM

# ── 依赖命令 ────────────────────────────────────────────────────────────
missing_cmds=""
for c in curl go; do
  command -v "$c" >/dev/null 2>&1 || missing_cmds="$missing_cmds $c"
done
[ -n "$json_tool" ] || missing_cmds="$missing_cmds jq-or-python3"
if [ -n "$missing_cmds" ]; then
  reason="missing commands:$missing_cmds"
  record BLOCKED second_state_write_backtest "expected=503 auth_unavailable; $reason (exit=2)"
  record BLOCKED second_state_write_orders "expected=503 auth_unavailable; $reason (exit=2)"
  record BLOCKED second_state_read_healthz "expected=200; $reason (exit=2)"
  record BLOCKED second_state_read_stocks_count "expected=200; $reason (exit=2)"
  record BLOCKED full_auth_write_no_token "expected=401; $reason (exit=2)"
  record BLOCKED full_auth_viewer_admin "expected=403; $reason (exit=2)"
  printf 'summary: passed=%d failed=%d blocked=%d\noverall_exit=2\n' "$PASS_COUNT" "$FAIL_COUNT" "$BLOCKED_COUNT"
  exit 2
fi

# ── 全闸栈前置（缺 URL / token / 服务一律 BLOCKED + 非零）──────────────
FULL_AUTH_BLOCK=""
FULL_AUTH_BLOCK_EXIT=2
if [ -z "$E2E_FULL_AUTH_URL" ]; then
  FULL_AUTH_BLOCK="E2E_FULL_AUTH_URL is empty (set it to the full-auth stack URL)"
elif [ -z "$E2E_VIEWER_TOKEN" ]; then
  FULL_AUTH_BLOCK="E2E_VIEWER_TOKEN is empty (missing viewer token)"
else
  probe="$(http_probe "${E2E_FULL_AUTH_URL%/}/healthz")"
  code="${probe%:*}"
  rc="${probe##*:}"
  FULL_AUTH_BLOCK_EXIT="$rc"
  if [ "$rc" -ne 0 ] || [ "$code" != "200" ]; then
    FULL_AUTH_BLOCK="full-auth stack unreachable: GET ${E2E_FULL_AUTH_URL%/}/healthz -> HTTP ${code} curl_exit=${rc}"
  fi
fi

# ── 第二态依赖前置（隔离栈 PG + data / risk / broker）──────────────────
SECOND_BLOCK=""
SECOND_BLOCK_EXIT=2
DATA_STOCKS_OPEN_BLOCK=""

pre_code=$(curl -s --max-time 1 -o /dev/null -w '%{http_code}' "$SECOND_STATE_URL/healthz" 2>/dev/null)
pre_rc=$?
if [ "$pre_rc" -eq 0 ]; then
  SECOND_BLOCK="port ${SECOND_STATE_HOST}:${SECOND_STATE_PORT} already serving HTTP (HTTP ${pre_code}) — stop the existing service or set SECOND_STATE_PORT"
  SECOND_BLOCK_EXIT=2
elif [ "$pre_rc" -ne 7 ]; then
  SECOND_BLOCK="port ${SECOND_STATE_HOST}:${SECOND_STATE_PORT} preflight failed (curl_exit=${pre_rc}, HTTP ${pre_code:-000})"
  SECOND_BLOCK_EXIT="$pre_rc"
fi

if [ -z "$SECOND_BLOCK" ]; then
  probe="$(http_probe "${DATA_SERVICE_URL%/}/healthz")"
  code="${probe%:*}"
  rc="${probe##*:}"
  if [ "$rc" -ne 0 ] || [ "$code" != "200" ]; then
    SECOND_BLOCK="data-service unreachable: GET ${DATA_SERVICE_URL%/}/healthz -> HTTP ${code} curl_exit=${rc}"
    SECOND_BLOCK_EXIT="$rc"
  fi
fi

# /api/stocks/count 由 data-service GET /stocks 派生（handlers_proxy.go），§4.8 要求上游开放态。
# 非开放态只影响矩阵 4，不放进 SECOND_BLOCK（避免误阻塞矩阵 1/2/3）。
if [ -z "$SECOND_BLOCK" ]; then
  probe="$(http_probe "${DATA_SERVICE_URL%/}/stocks")"
  ds_code="${probe%:*}"
  ds_rc="${probe##*:}"
  if [ "$ds_rc" -ne 0 ] || [ "$ds_code" != "200" ]; then
    DATA_STOCKS_OPEN_BLOCK="data-service GET /stocks open-read precondition unmet (docs/STACK-TEST-PREREQ.md §4.8 requires open-posture data-service): GET ${DATA_SERVICE_URL%/}/stocks -> HTTP ${ds_code} curl_exit=${ds_rc}"
  fi
fi

risk_needed=0
case "$(printf '%s' "$RISK_SERVICE_RESOLVE_ENABLED" | tr '[:upper:]' '[:lower:]')" in
  true|1|yes|on) risk_needed=1 ;;
esac
if [ -z "$SECOND_BLOCK" ] && [ "$risk_needed" -eq 1 ]; then
  probe="$(http_probe "${RISK_SERVICE_RESOLVE_URL%/}/healthz")"
  code="${probe%:*}"
  rc="${probe##*:}"
  if [ "$rc" -ne 0 ] || [ "$code" != "200" ]; then
    SECOND_BLOCK="risk service unreachable: GET ${RISK_SERVICE_RESOLVE_URL%/}/healthz -> HTTP ${code} curl_exit=${rc}"
    SECOND_BLOCK_EXIT="$rc"
  fi
fi

if [ -z "$SECOND_BLOCK" ]; then
  probe="$(http_probe "${BROKER_URL%/}/healthz")"
  code="${probe%:*}"
  rc="${probe##*:}"
  if [ "$rc" -ne 0 ] || [ "$code" != "200" ]; then
    SECOND_BLOCK="broker unreachable: GET ${BROKER_URL%/}/healthz -> HTTP ${code} curl_exit=${rc}"
    SECOND_BLOCK_EXIT="$rc"
  fi
fi

if [ -n "$SECOND_BLOCK" ]; then
  record BLOCKED second_state_write_backtest "expected=503 auth_unavailable; $SECOND_BLOCK (exit=${SECOND_BLOCK_EXIT})"
  record BLOCKED second_state_write_orders "expected=503 auth_unavailable; $SECOND_BLOCK (exit=${SECOND_BLOCK_EXIT})"
  record BLOCKED second_state_read_healthz "expected=200; $SECOND_BLOCK (exit=${SECOND_BLOCK_EXIT})"
  record BLOCKED second_state_read_stocks_count "expected=200; $SECOND_BLOCK (exit=${SECOND_BLOCK_EXIT})"
else
  # ── 构建二进制 ────────────────────────────────────────────────────────
  (cd "$ROOT" && go build -o "$BIN" ./cmd/analysis) >"$TMP_DIR/build.log" 2>&1
  build_rc=$?
  if [ "$build_rc" -ne 0 ] || [ ! -x "$BIN" ]; then
    reason="go build ./cmd/analysis failed (exit=${build_rc})"
    record BLOCKED second_state_write_backtest "expected=503 auth_unavailable; $reason"
    record BLOCKED second_state_write_orders "expected=503 auth_unavailable; $reason"
    record BLOCKED second_state_read_healthz "expected=200; $reason"
    record BLOCKED second_state_read_stocks_count "expected=200; $reason"
    echo "---- build.log (tail) ----"
    tail -n 30 "$TMP_DIR/build.log" 2>/dev/null || true
    SECOND_BLOCK="$reason"
    SECOND_BLOCK_EXIT="$build_rc"
  else
    # ── 起第二态进程：显式剔除 JWT_SECRET / AUTH_INSECURE 及两个别名 ──
    env -u JWT_SECRET -u AUTH_JWT_SECRET -u AUTH_INSECURE -u AUTH_INSECURE_EXPOSURE \
      CONFIG_PATH="$CONFIG_PATH" \
      DATABASE_URL="$SECOND_STATE_DATABASE_URL" \
      DATABASE_HOST="$DATABASE_HOST" \
      DATABASE_PORT="$DATABASE_PORT" \
      DATABASE_USER="$DATABASE_USER" \
      DATABASE_PASSWORD="$DATABASE_PASSWORD" \
      DATABASE_DATABASE="$DATABASE_DATABASE" \
      DATA_SERVICE_URL="$DATA_SERVICE_URL" \
      RISK_SERVICE_RESOLVE_ENABLED="$RISK_SERVICE_RESOLVE_ENABLED" \
      RISK_SERVICE_RESOLVE_URL="$RISK_SERVICE_RESOLVE_URL" \
      RISK_SERVICE_RESOLVE_TOKEN="$RISK_SERVICE_RESOLVE_TOKEN" \
      STRATEGY_ASSET_RESOLVE_URL="$STRATEGY_ASSET_RESOLVE_URL" \
      BROKER_URL="$BROKER_URL" \
      BROKER_CHANNEL="$BROKER_CHANNEL" \
      BROKER_ALLOW_MOCK="$BROKER_ALLOW_MOCK" \
      BROKER_SERVICE_TOKEN="$BROKER_SERVICE_TOKEN" \
      BROKER_ACCOUNT_ID="$BROKER_ACCOUNT_ID" \
      SERVER_HOST="$SECOND_STATE_HOST" \
      SERVER_PORT="$SECOND_STATE_PORT" \
      RATE_LIMIT_PER_MINUTE="$RATE_LIMIT_PER_MINUTE" \
      "$BIN" >"$LOG" 2>&1 &
    BIN_PID=$!

    started=0
    waited=0
    while [ "$waited" -lt "$STARTUP_TIMEOUT_SECONDS" ]; do
      if ! kill -0 "$BIN_PID" 2>/dev/null; then
        wait "$BIN_PID" 2>/dev/null
        start_rc=$?
        BIN_PID=""
        break
      fi
      code=$(curl -s --max-time 2 -o /dev/null -w '%{http_code}' "$SECOND_STATE_URL/healthz" 2>/dev/null)
      if [ "$code" = "200" ]; then
        started=1
        break
      fi
      sleep 1
      waited=$((waited + 1))
    done

    if [ "$started" -ne 1 ]; then
      if [ -n "${BIN_PID:-}" ]; then
        kill "$BIN_PID" 2>/dev/null || true
        wait "$BIN_PID" 2>/dev/null
        start_rc=$?
        BIN_PID=""
      fi
      reason="second-state process did not become healthy on ${SECOND_STATE_URL}/healthz within ${STARTUP_TIMEOUT_SECONDS}s (exit=${start_rc:-unknown})"
      record BLOCKED second_state_write_backtest "expected=503 auth_unavailable; $reason"
      record BLOCKED second_state_write_orders "expected=503 auth_unavailable; $reason"
      record BLOCKED second_state_read_healthz "expected=200; $reason"
      record BLOCKED second_state_read_stocks_count "expected=200; $reason"
      echo "---- analysis log (tail) ----"
      tail -n 40 "$LOG" 2>/dev/null || true
      SECOND_BLOCK="$reason"
      SECOND_BLOCK_EXIT="${start_rc:-1}"
    else
      printf '[INFO] second_state_startup: %s/healthz HTTP 200 (exit=0)\n' "$SECOND_STATE_URL"
      posture_ok=1
      if ! grep -q 'starting DEGRADED' "$LOG" 2>/dev/null; then
        posture_ok=0
      fi
      if grep -q 'INSECURE open-access' "$LOG" 2>/dev/null || grep -q 'JWT enabled' "$LOG" 2>/dev/null; then
        posture_ok=0
      fi
      if [ "$posture_ok" -eq 1 ]; then
        printf '[INFO] second_state_posture: log confirms degraded posture (no JWT, no open-access WARN) (exit=0)\n'
      else
        printf '[FAIL] second_state_posture: log does not confirm degraded posture — expected "starting DEGRADED" and no JWT/open-access line (exit=1)\n'
        FAIL_COUNT=$((FAIL_COUNT + 1))
      fi

      # ── 矩阵 1：第二态写面 → 503 auth_unavailable ───────────────────
      status=$(curl -sS --max-time 15 -o "$BODY" -w '%{http_code}' \
        -X POST "$SECOND_STATE_URL/api/backtest" \
        -H 'Content-Type: application/json' -d '{}' 2>"$CURL_ERR")
      rc=$?
      code_val="$(json_get "$BODY" code)"
      err_val="$(json_get "$BODY" error)"
      detail="expected=503 code=auth_unavailable; actual=HTTP ${status:-000} code=${code_val:-<none>} curl_exit=${rc}"
      if [ "$rc" -eq 0 ] && [ "$status" = "503" ] && [ "$code_val" = "auth_unavailable" ] && [ -n "$err_val" ]; then
        record PASS second_state_write_backtest "$detail"
      else
        [ -n "$err_val" ] && detail="$detail error=$(printf '%s' "$err_val" | head -c 160)"
        record FAIL second_state_write_backtest "$detail"
      fi

      # ── 矩阵 2：第二态写面（订单）→ 503 auth_unavailable ────────────
      status=$(curl -sS --max-time 15 -o "$BODY" -w '%{http_code}' \
        -X POST "$SECOND_STATE_URL/api/execution/orders" \
        -H 'Content-Type: application/json' -d '{}' 2>"$CURL_ERR")
      rc=$?
      code_val="$(json_get "$BODY" code)"
      err_val="$(json_get "$BODY" error)"
      detail="expected=503 code=auth_unavailable; actual=HTTP ${status:-000} code=${code_val:-<none>} curl_exit=${rc}"
      if [ "$rc" -eq 0 ] && [ "$status" = "503" ] && [ "$code_val" = "auth_unavailable" ] && [ -n "$err_val" ]; then
        record PASS second_state_write_orders "$detail"
      else
        [ -n "$err_val" ] && detail="$detail error=$(printf '%s' "$err_val" | head -c 160)"
        record FAIL second_state_write_orders "$detail"
      fi

      # ── 矩阵 3：第二态公开读面 /healthz → 200 ────────────────────────
      status=$(curl -sS --max-time 15 -o "$BODY" -w '%{http_code}' \
        "$SECOND_STATE_URL/healthz" 2>"$CURL_ERR")
      rc=$?
      health_status="$(json_get "$BODY" status)"
      service_val="$(json_get "$BODY" service)"
      detail="expected=200 status=healthy service=analysis-service; actual=HTTP ${status:-000} status=${health_status:-<none>} service=${service_val:-<none>} curl_exit=${rc}"
      if [ "$rc" -eq 0 ] && [ "$status" = "200" ] && [ "$health_status" = "healthy" ] && [ "$service_val" = "analysis-service" ]; then
        record PASS second_state_read_healthz "$detail"
      else
        record FAIL second_state_read_healthz "$detail"
      fi

      # ── 矩阵 4：第二态公开读面 /api/stocks/count → 200 ───────────────
      if [ -n "$DATA_STOCKS_OPEN_BLOCK" ]; then
        record BLOCKED second_state_read_stocks_count "expected=200 with count/by_status/latest_date; $DATA_STOCKS_OPEN_BLOCK"
      else
        status=$(curl -sS --max-time 15 -o "$BODY" -w '%{http_code}' \
          "$SECOND_STATE_URL/api/stocks/count" 2>"$CURL_ERR")
        rc=$?
        count_val="$(json_get "$BODY" count)"
        has_count=0; has_by=0; has_latest=0
        json_has_key "$BODY" count && has_count=1
        json_has_key "$BODY" by_status && has_by=1
        json_has_key "$BODY" latest_date && has_latest=1
        detail="expected=200 with count/by_status/latest_date; actual=HTTP ${status:-000} count=${count_val:-<none>} keys=${has_count}${has_by}${has_latest} curl_exit=${rc}"
        if [ "$rc" -eq 0 ] && [ "$status" = "200" ] && [ "$has_count" -eq 1 ] && [ "$has_by" -eq 1 ] && [ "$has_latest" -eq 1 ] && printf '%s' "$count_val" | grep -Eq '^[0-9]+$'; then
          record PASS second_state_read_stocks_count "$detail"
        else
          record FAIL second_state_read_stocks_count "$detail"
        fi
      fi
    fi
  fi
fi

# ── 全闸栈对照：无 token 401 / viewer 调 admin 面 403 ───────────────────
if [ -n "$FULL_AUTH_BLOCK" ]; then
  record BLOCKED full_auth_write_no_token "expected=401 missing Authorization header; $FULL_AUTH_BLOCK (exit=${FULL_AUTH_BLOCK_EXIT})"
  record BLOCKED full_auth_viewer_admin "expected=403 insufficient role; $FULL_AUTH_BLOCK (exit=${FULL_AUTH_BLOCK_EXIT})"
else
  full_url="${E2E_FULL_AUTH_URL%/}"

  status=$(curl -sS --max-time 15 -o "$BODY" -w '%{http_code}' \
    -X POST "$full_url/api/backtest" \
    -H 'Content-Type: application/json' -d '{}' 2>"$CURL_ERR")
  rc=$?
  err_val="$(json_get "$BODY" error)"
  detail="expected=401 missing Authorization header; actual=HTTP ${status:-000} error=${err_val:-<none>} curl_exit=${rc}"
  if [ "$rc" -eq 0 ] && [ "$status" = "401" ] && printf '%s' "$err_val" | grep -q 'missing Authorization header'; then
    record PASS full_auth_write_no_token "$detail"
  else
    record FAIL full_auth_write_no_token "$detail"
  fi

  status=$(curl -sS --max-time 15 -o "$BODY" -w '%{http_code}' \
    "$full_url/api/auth/admin/users" \
    -H "Authorization: Bearer ${E2E_VIEWER_TOKEN}" 2>"$CURL_ERR")
  rc=$?
  err_val="$(json_get "$BODY" error)"
  have_val="$(json_get "$BODY" have)"
  need_val="$(json_get "$BODY" need)"
  detail="expected=403 insufficient role have=viewer need=[admin]; actual=HTTP ${status:-000} error=${err_val:-<none>} have=${have_val:-<none>} need=${need_val:-<none>} curl_exit=${rc}"
  if [ "$rc" -eq 0 ] && [ "$status" = "403" ] && [ "$err_val" = "insufficient role" ] && [ "$have_val" = "viewer" ] && printf '%s' "$need_val" | grep -q 'admin'; then
    record PASS full_auth_viewer_admin "$detail"
  else
    record FAIL full_auth_viewer_admin "$detail"
  fi
fi

final=0
if [ "$FAIL_COUNT" -ne 0 ]; then
  final=1
elif [ "$BLOCKED_COUNT" -ne 0 ]; then
  final=2
fi
printf 'summary: passed=%d failed=%d blocked=%d\noverall_exit=%d\n' "$PASS_COUNT" "$FAIL_COUNT" "$BLOCKED_COUNT" "$final"
exit "$final"
