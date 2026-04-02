#!/bin/bash

# Load environment
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/env.sh"
load_session

# Re-login if needed (previous script logs out)
if [ -z "$ACCESS_TOKEN" ]; then
  # Quick re-login for testing purposes if owner email exists
  # Note: 01_auth.sh must have run at least once to create the user
  log_info "Re-logging in to get fresh token..."
  LOGIN_RES=$(curl -s -X POST "$API_URL/api/v1/auth/login" \
    -H "Content-Type: application/json" \
    -d "{ \"email\": \"$OWNER_EMAIL\", \"password\": \"secret123\" }")
  ACCESS_TOKEN=$(echo $LOGIN_RES | grep -o '"access_token":"[^"]*' | cut -d'"' -f4)
  if [ -z "$ACCESS_TOKEN" ]; then log_error "Re-login failed. Run 01_auth.sh first."; fi
  save_session_var "ACCESS_TOKEN" "$ACCESS_TOKEN"
fi

echo "=================================================="
log_info "TEST BLOCK 02: VISIBILITY (100% COVERAGE)"
echo "=================================================="

BRAND="google.com"

function test_vis_tool() {
  local name=$1
  local path=$2
  local body=$3

  log_info "--- Testing $name ---"
  
  # 1. Analyze
  log_info "1. Analyzing..."
  RES=$(curl -s -X POST "$API_URL/api/v1/functions/$path" \
    -H "Authorization: Bearer $ACCESS_TOKEN" \
    -H "Content-Type: application/json" \
    -d "$body")
  ID=$(echo $RES | grep -o '"id":"[^"]*' | cut -d'"' -f4)
  if [ -z "$ID" ]; then log_error "$name Analysis failed: $RES" noexit; else log_success "$name Analyzed. ID: $ID"; fi

  # 2. History
  log_info "2. Checking History..."
  HIST=$(curl -s -X GET "$API_URL/api/v1/functions/$path/history" -H "Authorization: Bearer $ACCESS_TOKEN")
  if [ -n "$ID" ] && [[ "$HIST" == *"$ID"* ]]; then log_success "$name History passed."; else log_error "$name History missing ID $ID: $HIST" noexit; fi

  # 3. Get by ID
  log_info "3. Getting By ID..."
  if [ -n "$ID" ]; then
    GET_RES=$(curl -s -X GET "$API_URL/api/v1/functions/$path/$ID" -H "Authorization: Bearer $ACCESS_TOKEN")
    if [[ "$GET_RES" == *"$ID"* ]]; then log_success "$name GetByID passed."; else log_error "$name GetByID failed: $GET_RES" noexit; fi
  else
    log_warn "$name GetByID skipped (no ID from analyze step)."
  fi
}

# Run tests for all tools
test_vis_tool "Flash Index" "flash-index" "{ \"brand_url\": \"$BRAND\", \"platforms\": [\"chatgpt\"] }"
test_vis_tool "Geo-Grid Map" "geo-grid-map" "{ \"brand_url\": \"$BRAND\", \"regions\": [\"US\"] }"
test_vis_tool "AI Profile" "ai-profile" "{ \"brand_url\": \"$BRAND\", \"platforms\": [\"chatgpt\"] }"
test_vis_tool "Semantic Auditor" "semantic-auditor" "{ \"brand_url\": \"$BRAND\" }"
test_vis_tool "Visibility Map" "visibility-map" "{ \"brand_url\": \"$BRAND\" }"
test_vis_tool "Competitor Void" "competitor-void" "{ \"brand_url\": \"$BRAND\", \"competitors\": [\"apple.com\"] }"
test_vis_tool "Cultural Adaptation" "cultural-adaptation" "{ \"brand_url\": \"$BRAND\", \"target_regions\": [\"EU\"] }"

echo "=================================================="
log_success "BLOCK 02 COMPLETED (100% COVERED)"
echo "=================================================="
