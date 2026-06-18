#!/usr/bin/env bash
# End-to-end smoke test of the access-code flow using curl.
# Requires: a running server (default http://localhost:8080) and python3 (for JSON parsing).
#
# Usage:
#   BASE_URL=http://localhost:8080 ADMIN_KEY=change-me-admin-key ./scripts/curl_flow.sh
set -euo pipefail

BASE_URL="${BASE_URL:-http://localhost:8080}"
ADMIN_KEY="${ADMIN_KEY:-dev-admin-key}"
PLAN_ID="${PLAN_ID:-00000000-0000-0000-0000-000000000001}" # seeded "30 Day Access"

jqget() { python3 -c "import sys,json;print(json.load(sys.stdin)$1)"; }

echo "==> 1. Health"
curl -fsS "$BASE_URL/healthz"; echo

echo "==> 2. Create a batch of 10 marketplace codes"
BATCH_ID=$(curl -fsS -X POST "$BASE_URL/admin/code-batches" \
  -H "X-Admin-Key: $ADMIN_KEY" -H "Content-Type: application/json" \
  -d "{\"plan_id\":\"$PLAN_ID\",\"quantity\":10,\"source_channel\":\"marketplace\",\"marketplace_name\":\"plati\",\"sku_name\":\"30d\"}" \
  | jqget "['batch_id']")
echo "batch_id=$BATCH_ID"

echo "==> 3. Export plaintext codes (once)"
curl -fsS -X POST "$BASE_URL/admin/code-batches/$BATCH_ID/export" -H "X-Admin-Key: $ADMIN_KEY" -o /tmp/codes.csv
echo "exported $(($(wc -l < /tmp/codes.csv) - 1)) codes to /tmp/codes.csv"
CODE1=$(sed -n '2p' /tmp/codes.csv)
CODE2=$(sed -n '3p' /tmp/codes.csv)
echo "code1=$CODE1  code2=$CODE2"

echo "==> 3b. Second export must fail (409)"
code=$(curl -sS -o /dev/null -w "%{http_code}" -X POST "$BASE_URL/admin/code-batches/$BATCH_ID/export" -H "X-Admin-Key: $ADMIN_KEY")
echo "second export status=$code"

echo "==> 4. Create anonymous user"
TOKEN=$(curl -fsS -X POST "$BASE_URL/auth/anonymous" | jqget "['token']")
echo "token=$TOKEN"

echo "==> 5. Redeem first code"
curl -fsS -X POST "$BASE_URL/codes/redeem" -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" -d "{\"code\":\"$CODE1\"}"; echo

echo "==> 6. Subscription status"
curl -fsS "$BASE_URL/subscription/status" -H "Authorization: Bearer $TOKEN"; echo

echo "==> 7. Redeem the SAME code again (should fail 409)"
curl -sS -w "\nstatus=%{http_code}\n" -X POST "$BASE_URL/codes/redeem" \
  -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" -d "{\"code\":\"$CODE1\"}"

echo "==> 8. Redeem a SECOND code (extends subscription)"
curl -fsS -X POST "$BASE_URL/codes/redeem" -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" -d "{\"code\":\"$CODE2\"}"; echo

echo "==> 9. Admin: list masked codes for the batch"
curl -fsS "$BASE_URL/admin/code-batches/$BATCH_ID/codes" -H "X-Admin-Key: $ADMIN_KEY"; echo

echo "==> DONE"
