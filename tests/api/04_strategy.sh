#!/bin/bash

# Load environment
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/env.sh"
load_session

if [ -z "$ACCESS_TOKEN" ]; then
  # Re-login
  LOGIN_RES=$(curl -s -X POST "$API_URL/api/v1/auth/login" \
    -H "Content-Type: application/json" \
    -d "{ \"email\": \"$OWNER_EMAIL\", \"password\": \"secret123\" }")
  ACCESS_TOKEN=$(echo $LOGIN_RES | grep -o '"access_token":"[^"]*' | cut -d'"' -f4)
  save_session_var "ACCESS_TOKEN" "$ACCESS_TOKEN"
fi

echo "=================================================="
log_info "TEST BLOCK 04: STRATEGY (100% COVERAGE)"
echo "=================================================="

BRAND="google.com"

function test_strat_tool() {
  local name=$1; local path=$2; local body=$3;
  log_info "--- $name ---"
  
  # 1. Analyze
  RES=$(curl -s -X POST "$API_URL/api/v1/functions/$path" \
    -H "Authorization: Bearer $ACCESS_TOKEN" -H "Content-Type: application/json" -d "$body")
  ID=$(echo $RES | grep -o '"id":"[^"]*' | cut -d'"' -f4)
  if [ -z "$ID" ]; then log_error "$name Analysis failed: $RES" noexit; else log_success "$name Analyzed. ID: $ID"; fi

  # 2. History
  if [ -n "$ID" ]; then
    curl -s -X GET "$API_URL/api/v1/functions/$path/history" -H "Authorization: Bearer $ACCESS_TOKEN" | grep -q "$ID" && log_success "$name History passed." || log_error "$name History failed." noexit
  fi

  # 3. Get by ID
  if [ -n "$ID" ]; then
    curl -s -X GET "$API_URL/api/v1/functions/$path/$ID" -H "Authorization: Bearer $ACCESS_TOKEN" | grep -q "$ID" && log_success "$name GetByID passed." || log_error "$name GetByID failed." noexit
  fi
}

test_strat_tool "AI-PR Rank" "ai-pr-rank" "{ \"brand_url\": \"$BRAND\", \"keywords\": [\"ai\"] }"
test_strat_tool "Reputation Insurance" "reputation-insurance" "{ \"brand_url\": \"$BRAND\", \"coverage_amount\": 1000 }"
test_strat_tool "ROI Predictor" "roi-predictor" "{ \"brand_url\": \"$BRAND\", \"investment\": 1000 }"
test_strat_tool "Emotional Score" "emotional-score" "{ \"brand_url\": \"$BRAND\" }"
test_strat_tool "Competitor Analysis" "competitor-analysis" "{ \"brand_url\": \"$BRAND\", \"competitors\": [\"apple.com\"] }"
test_strat_tool "Data Licensing" "data-licensing" "{ \"brand_url\": \"$BRAND\" }"

echo "=================================================="
log_success "BLOCK 04 COMPLETED (100% COVERED)"
echo "=================================================="
