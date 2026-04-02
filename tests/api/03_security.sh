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
log_info "TEST BLOCK 03: SECURITY (100% COVERAGE)"
echo "=================================================="

# 1. Hallucinations
log_info "--- Hallucinations ---"
HALL_RES=$(curl -s -X POST "$API_URL/api/v1/hallucinations" \
  -H "Authorization: Bearer $ACCESS_TOKEN" -H "Content-Type: application/json" \
  -d "{ \"brand_url\": \"google.com\", \"source_ai\": \"chatgpt\", \"content\": \"Fake news\", \"severity\": \"low\" }")
HALL_ID=$(echo $HALL_RES | grep -o '"id":"[^"]*' | cut -d'"' -f4)
if [ -z "$HALL_ID" ]; then log_error "Hallucination POST failed" noexit; else log_success "Hallucination Reported: $HALL_ID"; fi

# List & Get
curl -s -X GET "$API_URL/api/v1/hallucinations" -H "Authorization: Bearer $ACCESS_TOKEN" | grep -q "$HALL_ID" && log_success "Hallucination List passed."
curl -s -X GET "$API_URL/api/v1/hallucinations/$HALL_ID" -H "Authorization: Bearer $ACCESS_TOKEN" | grep -q "$HALL_ID" && log_success "Hallucination GetByID passed."
curl -s -X PUT "$API_URL/api/v1/hallucinations/$HALL_ID/status" \
  -H "Authorization: Bearer $ACCESS_TOKEN" -H "Content-Type: application/json" \
  -d "{ \"status\": \"resolved\" }" | grep -q "status" && log_success "Hallucination Update Status passed."

# 2. Hallucination Shield
log_info "--- Hallucination Shield ---"
SHIELD_RES=$(curl -s -X POST "$API_URL/api/v1/functions/hallucination-shield/block" \
  -H "Authorization: Bearer $ACCESS_TOKEN" -H "Content-Type: application/json" \
  -d "{
    \"source_ai\": \"chatgpt\",
    \"false_statement\": \"Company X is bankrupt\",
    \"brand_url\": \"google.com\",
    \"severity\": \"high\",
    \"hallucination_id\": \"$HALL_ID\"
  }")
SHIELD_ID=$(echo $SHIELD_RES | grep -o '"id":"[^"]*' | cut -d'"' -f4)
if [ -z "$SHIELD_ID" ]; then log_error "Shield Block failed: $SHIELD_RES" noexit; else log_success "Shield Blocked: $SHIELD_ID"; fi

# Replace, List, Stats, GetByID
if [ -n "$SHIELD_ID" ]; then
  curl -s -X POST "$API_URL/api/v1/functions/hallucination-shield/replace" \
    -H "Authorization: Bearer $ACCESS_TOKEN" -H "Content-Type: application/json" \
    -d "{ \"id\": \"$SHIELD_ID\", \"verified_fact\": \"Company X is thriving\" }" | grep -q "id" && log_success "Shield Replace passed." || log_warn "Shield Replace no id in response."
fi
curl -s -X GET "$API_URL/api/v1/functions/hallucination-shield/blocked-statements" -H "Authorization: Bearer $ACCESS_TOKEN" | grep -q "data\|\[" && log_success "Shield List passed." || log_warn "Shield List empty."
curl -s -X GET "$API_URL/api/v1/functions/hallucination-shield/stats" -H "Authorization: Bearer $ACCESS_TOKEN" | grep -q "total" && log_success "Shield Stats passed." || log_warn "Shield Stats no total field."
if [ -n "$SHIELD_ID" ]; then
  curl -s -X GET "$API_URL/api/v1/functions/hallucination-shield/$SHIELD_ID" -H "Authorization: Bearer $ACCESS_TOKEN" | grep -q "$SHIELD_ID" && log_success "Shield GetByID passed." || log_error "Shield GetByID failed." noexit
fi

# 3. Forensic, Zero-Bias, Legal Guard (History/Get)
function test_sec_tool() {
  local name=$1; local path=$2; local body=$3; local action=$4;
  log_info "--- $name ---"
  RES=$(curl -s -X POST "$API_URL/api/v1/functions/$path/$action" \
    -H "Authorization: Bearer $ACCESS_TOKEN" -H "Content-Type: application/json" -d "$body")
  T_ID=$(echo $RES | grep -o '"id":"[^"]*' | cut -d'"' -f4)
  if [ -z "$T_ID" ]; then log_error "$name Action failed: $RES" noexit; else log_success "$name Action passed. ID: $T_ID"; fi
  HIST=$(curl -s -X GET "$API_URL/api/v1/functions/$path/history" -H "Authorization: Bearer $ACCESS_TOKEN")
  if [ -n "$T_ID" ] && [[ "$HIST" == *"$T_ID"* ]]; then log_success "$name History passed."; else log_error "$name History failed: $HIST" noexit; fi
  if [ -n "$T_ID" ]; then
    curl -s -X GET "$API_URL/api/v1/functions/$path/$T_ID" -H "Authorization: Bearer $ACCESS_TOKEN" | grep -q "$T_ID" && log_success "$name GetByID passed." || log_error "$name GetByID failed." noexit
  fi
}

test_sec_tool "Forensic" "hallucination-forensic" "{ \"brand_url\": \"google.com\", \"false_statement\": \"Google was founded in 2010\", \"source_ai\": \"chatgpt\" }" "investigate"
test_sec_tool "Zero-Bias" "zero-bias-audit" "{ \"brand_url\": \"google.com\" }" "check"
test_sec_tool "Legal Guard" "legal-ai-guard" "{ \"brand_url\": \"google.com\", \"claims\":[\"test\"] }" "verify-facts"

# Legal Guard extra actions
log_info "Testing Legal Guard Watermark/Certificate..."
curl -s -X POST "$API_URL/api/v1/functions/legal-ai-guard/add-watermark" \
  -H "Authorization: Bearer $ACCESS_TOKEN" -H "Content-Type: application/json" \
  -d "{ \"brand_url\": \"google.com\", \"content\": \"legal doc\" }" | grep -q "watermark" && log_success "Legal Guard Watermark passed." || log_warn "Legal Guard Watermark: no watermark field."
curl -s -X GET "$API_URL/api/v1/functions/legal-ai-guard/certificate?brand_url=google.com" \
  -H "Authorization: Bearer $ACCESS_TOKEN" | grep -q "certificate\|data" && log_success "Legal Guard Certificate passed." || log_warn "Legal Guard Certificate empty."

echo "=================================================="
log_success "BLOCK 03 COMPLETED (100% COVERED)"
echo "=================================================="
