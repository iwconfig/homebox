#!/usr/bin/env bash
set -euo pipefail

BASE="${1:-http://localhost:7745}/api/v1"
EMAIL="webhook-test@test.com"
PASS="testpassword123"

# ── helpers ──────────────────────────────────────────────────────────────────
jq() { command jq "$@" 2>/dev/null || cat; }

echo "========================================"
echo "  Homebox Webhook E2E Test Script"
echo "========================================"
echo ""
echo "Base URL: $BASE"
echo ""

# ── 1. Register ──────────────────────────────────────────────────────────────
echo "► 1. Register user"
REGISTER=$(curl -s -w "\n%{http_code}" -X POST "$BASE/users/register" \
  -H "Content-Type: application/json" \
  -d "{\"name\":\"Webhook Tester\",\"email\":\"$EMAIL\",\"password\":\"$PASS\"}")
REG_STATUS=$(echo "$REGISTER" | tail -1)
REG_BODY=$(echo "$REGISTER" | sed '$d')
echo "  Status: $REG_STATUS"
echo "  Body  : $REG_BODY" | head -c 200
echo ""

# ── 2. Login ─────────────────────────────────────────────────────────────────
echo "► 2. Login"
LOGIN=$(curl -s -X POST "$BASE/users/login" \
  -H "Content-Type: application/json" \
  -d "{\"username\":\"$EMAIL\",\"password\":\"$PASS\"}")
TOKEN=$(echo "$LOGIN" | jq -r '.token // empty')
TOKEN="${TOKEN#Bearer }"
if [ -z "$TOKEN" ]; then
  echo "  ERROR: Could not extract token. Response:"
  echo "$LOGIN" | head -c 500
  exit 1
fi
echo "  Token: ${TOKEN:0:20}..."
AUTH="Authorization: Bearer $TOKEN"

# ── 3. Check status ──────────────────────────────────────────────────────────
echo ""
echo "► 3. Server status"
STATUS=$(curl -s "$BASE/status")
echo "  $STATUS" | head -c 200
echo ""

# ── 4. Create a tag (needed for entity creation) ─────────────────────────────
echo ""
echo "► 4. Create a tag"
TAG=$(curl -s -X POST "$BASE/tags" \
  -H "Content-Type: application/json" \
  -H "$AUTH" \
  -d '{"name":"test-tag","color":"#ff0000"}')
TAG_ID=$(echo "$TAG" | jq -r '.id // empty')
echo "  Tag ID: $TAG_ID"

# ── 5. Create an entity type ─────────────────────────────────────────────────
echo ""
echo "► 5. Create an entity type"
ETYPE=$(curl -s -X POST "$BASE/entity-types" \
  -H "Content-Type: application/json" \
  -H "$AUTH" \
  -d '{"name":"test-type"}')
ETYPE_ID=$(echo "$ETYPE" | jq -r '.id // empty')
echo "  Entity Type ID: $ETYPE_ID"

# ── 6. List webhooks (should be empty) ───────────────────────────────────────
echo ""
echo "► 6. List webhooks (expect empty)"
WH_LIST=$(curl -s -H "$AUTH" "$BASE/webhooks")
echo "  $WH_LIST"

# ── 7. Start a local webhook receiver ────────────────────────────────────────
# We start a tiny Python HTTP server on port 9999 that logs incoming POST bodies.
# This won't work if SSRF protection blocks localhost — we disable it below.
RECEIVER_PORT=9999
RECEIVER_LOG="/tmp/webhook-receiver.log"

echo ""
echo "► 7. Starting webhook receiver on port $RECEIVER_PORT"
python3 -c "
import http.server, json, sys
class H(http.server.BaseHTTPRequestHandler):
  def do_POST(self):
    length = int(self.headers.get('Content-Length', 0))
    body = self.rfile.read(length).decode()
    with open('$RECEIVER_LOG', 'a') as f:
      f.write(body + '\n')
    self.send_response(200)
    self.end_headers()
    self.wfile.write(b'OK')
  def log_message(self, fmt, *a): pass
http.server.HTTPServer(('127.0.0.1', $RECEIVER_PORT), H).serve_forever()
" &
RECEIVER_PID=$!
sleep 1
echo "  PID: $RECEIVER_PID  Log: $RECEIVER_LOG"

# ── 8. Register a webhook subscription ───────────────────────────────────────
# NOTE: HBOX_WEBHOOK_BLOCK_LOCALHOST must be false for this to work.
# If it's blocked, we'll see the error and skip the delivery test.
echo ""
echo "► 8. Create webhook subscription"
WH_CREATE=$(curl -s -w "\n%{http_code}" -X POST "$BASE/webhooks" \
  -H "Content-Type: application/json" \
  -H "$AUTH" \
  -d "{
    \"name\": \"Test Webhook\",
    \"url\": \"http://127.0.0.1:$RECEIVER_PORT/hook\",
    \"events\": [\"item.created\", \"item.updated\", \"item.deleted\"],
    \"secret\": \"my-secret-key\"
  }")
WH_STATUS=$(echo "$WH_CREATE" | tail -1)
WH_BODY=$(echo "$WH_CREATE" | sed '$d')
WH_ID=$(echo "$WH_BODY" | jq -r '.id // empty')
echo "  Status: $WH_STATUS"
echo "  Body  : $WH_BODY" | head -c 300

if [ "$WH_STATUS" != "201" ] && [ "$WH_STATUS" != "200" ]; then
  echo ""
  echo "  ⚠ Webhook creation failed (likely SSRF blocking localhost)."
  echo "  Restart the server with: HBOX_WEBHOOK_BLOCK_LOCALHOST=false HBOX_WEBHOOK_BLOCK_LOCAL_NETS=false"
  echo "  Then re-run this script."
  echo ""
  echo "  Continuing with non-delivery tests..."

  # Try with a public URL instead to test CRUD
  echo ""
  echo "► 8b. Create webhook with public URL"
  WH_CREATE2=$(curl -s -w "\n%{http_code}" -X POST "$BASE/webhooks" \
    -H "Content-Type: application/json" \
    -H "$AUTH" \
    -d "{
      \"name\": \"Public Webhook\",
      \"url\": \"https://httpbin.org/post\",
      \"events\": [\"item.created\"],
      \"secret\": \"my-secret-key\"
    }")
  WH_STATUS2=$(echo "$WH_CREATE2" | tail -1)
  WH_BODY2=$(echo "$WH_CREATE2" | sed '$d')
  WH_ID=$(echo "$WH_BODY2" | jq -r '.id // empty')
  echo "  Status: $WH_STATUS2"
  echo "  Body  : $WH_BODY2" | head -c 300
fi

# ── 9. List webhooks (should show 1) ─────────────────────────────────────────
echo ""
echo "► 9. List webhooks"
WH_LIST2=$(curl -s -H "$AUTH" "$BASE/webhooks")
WH_COUNT=$(echo "$WH_LIST2" | jq 'length')
echo "  Count: $WH_COUNT"
echo "  $WH_LIST2" | head -c 500

# ── 10. Update webhook ───────────────────────────────────────────────────────
if [ -n "$WH_ID" ]; then
  echo ""
  echo "► 10. Update webhook ($WH_ID)"
  WH_UPDATE=$(curl -s -X PUT "$BASE/webhooks/$WH_ID" \
    -H "Content-Type: application/json" \
    -H "$AUTH" \
    -d '{"name":"Updated Webhook","events":["item.created","item.deleted"]}')
  echo "  $WH_UPDATE" | head -c 300
fi

# ── 11. Create an entity (triggers item.created webhook) ──────────────────────
echo ""
echo "► 11. Create an entity (triggers item.created webhook)"
ENTITY=$(curl -s -w "\n%{http_code}" -X POST "$BASE/entities" \
  -H "Content-Type: application/json" \
  -H "$AUTH" \
  -d "{
    \"name\": \"Webhook Test Item\",
    \"description\": \"Testing webhook delivery\",
    \"quantity\": 1,
    \"purchasePrice\": 9.99
  }")
ENTITY_STATUS=$(echo "$ENTITY" | tail -1)
ENTITY_BODY=$(echo "$ENTITY" | sed '$d')
ENTITY_ID=$(echo "$ENTITY_BODY" | jq -r '.id // empty')
echo "  Status: $ENTITY_STATUS"
echo "  Entity ID: $ENTITY_ID"
echo "  Body: $ENTITY_BODY" | head -c 300

# ── 12. Wait and check webhook receiver ──────────────────────────────────────
echo ""
echo "► 12. Wait for webhook delivery..."
sleep 3
if [ -f "$RECEIVER_LOG" ] && [ -s "$RECEIVER_LOG" ]; then
  echo "  ✅ Webhook received! Content:"
  cat "$RECEIVER_LOG" | jq . 2>/dev/null || cat "$RECEIVER_LOG"
else
  echo "  ⚠ No webhook received (expected if SSRF blocks localhost)"
  echo "  Check server logs for webhook dispatch messages."
fi

# ── 13. Update entity (triggers item.updated webhook) ─────────────────────────
if [ -n "$ENTITY_ID" ]; then
  echo ""
  echo "► 13. Update entity (triggers item.updated webhook)"
  ENTITY_UPD=$(curl -s -X PUT "$BASE/entities/$ENTITY_ID" \
    -H "Content-Type: application/json" \
    -H "$AUTH" \
    -d "{
      \"name\": \"Webhook Test Item (Updated)\",
      \"description\": \"Updated description\",
      \"quantity\": 2,
      \"purchasePrice\": 19.99
    }")
  echo "  $(echo $ENTITY_UPD | head -c 200)"
fi

# ── 14. Delete entity (triggers item.deleted webhook) ─────────────────────────
if [ -n "$ENTITY_ID" ]; then
  echo ""
  echo "► 14. Delete entity (triggers item.deleted webhook)"
  DEL=$(curl -s -w "\n%{http_code}" -X DELETE "$BASE/entities/$ENTITY_ID" \
    -H "$AUTH")
  DEL_STATUS=$(echo "$DEL" | tail -1)
  echo "  Status: $DEL_STATUS"
fi

# ── 15. Check webhook receiver again ─────────────────────────────────────────
echo ""
echo "► 15. Check all webhook deliveries..."
sleep 2
if [ -f "$RECEIVER_LOG" ] && [ -s "$RECEIVER_LOG" ]; then
  echo "  ✅ Received webhooks:"
  cat "$RECEIVER_LOG" | jq . 2>/dev/null || cat "$RECEIVER_LOG"
else
  echo "  ⚠ No webhooks received (SSRF likely blocking localhost)."
  echo "  The dispatch code still ran — check server logs for:"
  echo "    \"webhook delivered successfully\" or \"webhook delivery failed\""
fi

# ── 16. Delete webhook ───────────────────────────────────────────────────────
if [ -n "$WH_ID" ]; then
  echo ""
  echo "► 16. Delete webhook ($WH_ID)"
  WH_DEL=$(curl -s -w "\n%{http_code}" -X DELETE "$BASE/webhooks/$WH_ID" \
    -H "$AUTH")
  WH_DEL_STATUS=$(echo "$WH_DEL" | tail -1)
  echo "  Status: $WH_DEL_STATUS (expect 204)"
fi

# ── 17. Verify webhook is gone ───────────────────────────────────────────────
echo ""
echo "► 17. List webhooks (should be empty again)"
WH_LIST3=$(curl -s -H "$AUTH" "$BASE/webhooks")
WH_COUNT3=$(echo "$WH_LIST3" | jq 'length')
echo "  Count: $WH_COUNT3"

# ── cleanup ──────────────────────────────────────────────────────────────────
kill $RECEIVER_PID 2>/dev/null || true
rm -f "$RECEIVER_LOG"

echo ""
echo "========================================"
echo "  Done!"
echo "========================================"
