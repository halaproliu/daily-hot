#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."
relang_root="$PWD"
: "${RELANG_TEST_MYSQL_DSN:?Set a DSN for daily_hot on the isolated integration MySQL instance}"
: "${RELANG_BROWSER_MYSQL_DSN:?Set a DSN for daily_hot on a separate browser-test MySQL instance}"
relang_api_port="${RELANG_TEST_API_PORT:-18080}"
relang_web_port="${RELANG_TEST_WEB_PORT:-13000}"
relang_run_dir="$(mktemp -d "${TMPDIR:-/tmp}/relang-stack.XXXXXX")"
relang_api_pid=""
relang_web_pid=""
cleanup() {
  if [[ -n "$relang_web_pid" ]]; then kill "$relang_web_pid" 2>/dev/null || true; fi
  if [[ -n "$relang_api_pid" ]]; then kill "$relang_api_pid" 2>/dev/null || true; fi
}
trap cleanup EXIT

wait_for_http() {
  local url="$1" log="$2"
  for ((attempt=0; attempt<60; attempt++)); do
    if curl --max-time 1 -fsS "$url" >/dev/null 2>&1; then return; fi
    sleep 0.5
  done
  cat "$log"
  return 1
}

cd "$relang_root/backend"
go test -count=1 -run '^TestBrowserMySQLTarget$' ./cmd/hotspots
go test -count=1 -run '^TestSnapshotValidation$' ./hotspots
go test -count=1 -run '^TestMySQLSnapshotE2E$' ./hotspots
go test -count=1 -run '^TestSnapshotHTTP$' ./hotspots
go test -count=1 -run '^TestHTTPMySQLE2E$' ./hotspots
go build -o "$relang_run_dir/hotspots" ./cmd/hotspots
MYSQL_DSN="$RELANG_BROWSER_MYSQL_DSN" "$relang_run_dir/hotspots" migrate
MYSQL_DSN="$RELANG_BROWSER_MYSQL_DSN" "$relang_run_dir/hotspots" seed
MYSQL_DSN="$RELANG_BROWSER_MYSQL_DSN" HTTP_ADDR="127.0.0.1:$relang_api_port" \
  "$relang_run_dir/hotspots" serve >"$relang_run_dir/api.log" 2>&1 &
relang_api_pid=$!
wait_for_http "http://127.0.0.1:$relang_api_port/api/health" "$relang_run_dir/api.log"

cd "$relang_root/frontend"
node --test "tests/board.test.js"
NEXT_TELEMETRY_DISABLED=1 node "node_modules/next/dist/bin/next" build --webpack
HOTSPOTS_API_URL="http://127.0.0.1:$relang_api_port" NEXT_TELEMETRY_DISABLED=1 \
  node "node_modules/next/dist/bin/next" start --hostname 127.0.0.1 --port "$relang_web_port" >"$relang_run_dir/web.log" 2>&1 &
relang_web_pid=$!
wait_for_http "http://127.0.0.1:$relang_web_port/api/snapshots" "$relang_run_dir/web.log"
RELANG_E2E_URL="http://127.0.0.1:$relang_web_port" node "node_modules/@playwright/test/cli.js" test

cd "$relang_root/backend"
go test -count=1 -run '^Test(BeijingSchedule|FeedParsing|OfficialFeedConfiguration|GoogleRSSParsing|DouyinTokenCache|AdditionalFeedConfig|TikTokTrendsRequest|DataXTrendsRequest|RecentReelsRequest)$' ./hotspots
go test -count=1 -run '^Test(Collection|OfficialFeeds|AdditionalFeeds)MySQLE2E$' ./hotspots

go test -count=1 -run '^TestParseCommand$' ./cmd/hotspots
RELANG_TEST_BINARY="$relang_run_dir/hotspots" go test -count=1 -run '^TestCollectOnePlatformMySQLE2E$' ./cmd/hotspots

go test -count=1 ./internal/config
RELANG_TEST_BINARY="$relang_run_dir/hotspots" go test -count=1 -run '^TestEnvironmentFileMySQLE2E$' ./cmd/hotspots
