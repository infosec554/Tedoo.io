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
log_info "TEST BLOCK 05: AGENTS (100% COVERAGE)"
echo "=================================================="

# 1. Global Agent List & Metadata
log_info "Listing all Agents..."
curl -s -X GET "$API_URL/api/v1/agents" -H "Authorization: Bearer $ACCESS_TOKEN" | grep -q "list" && log_success "Agent List passed."

log_info "Getting specific Agent details (vision_forensic_agent)..."
curl -s -X GET "$API_URL/api/v1/agents/vision_forensic_agent" -H "Authorization: Bearer $ACCESS_TOKEN" | grep -q "vision_forensic_agent" && log_success "Agent Detail passed."

# 2. Agent Tasks (Orchestration)
function test_agent_group() {
  local name=$1; local path=$2; local body=$3;
  log_info "--- Agent Group: $name ---"
  
  # Start
  RES=$(curl -s -X POST "$API_URL/api/v1/agents/$path/start" \
    -H "Authorization: Bearer $ACCESS_TOKEN" -H "Content-Type: application/json" -d "$body")
  ID=$(echo $RES | grep -o '"id":"[^"]*' | cut -d'"' -f4)
  if [ -z "$ID" ]; then log_error "$name Start failed" noexit; else log_success "$name Started. ID: $ID"; fi

  # History
  curl -s -X GET "$API_URL/api/v1/agents/$path/history" -H "Authorization: Bearer $ACCESS_TOKEN" | grep -q "$ID" && log_success "$name History passed."

  # GetByID
  curl -s -X GET "$API_URL/api/v1/agents/$path/$ID" -H "Authorization: Bearer $ACCESS_TOKEN" | grep -q "$ID" && log_success "$name GetByID passed."
}

test_agent_group "Vision Forensic" "vision-forensic" "{ \"brand_url\": \"google.com\" }"
test_agent_group "Semantic Auditor" "semantic-auditor" "{ \"brand_url\": \"google.com\" }"
test_agent_group "OSINT Tracker" "osint-tracker" "{ \"brand_url\": \"google.com\", \"keywords\":[\"news\"] }"
test_agent_group "Gov Liaison" "gov-liaison" "{ \"brand_url\": \"google.com\" }"
test_agent_group "Predictive Coord" "predictive-coord" "{ \"brand_url\": \"google.com\" }"
test_agent_group "AI Ambassadors" "ai-ambassadors" "{ \"brand_url\": \"google.com\" }"
test_agent_group "MAAP" "maap-agents" "{ \"brand_url\": \"google.com\" }"
test_agent_group "Hallucination Forensic" "hallucination-forensic" "{ \"brand_url\": \"google.com\" }"
test_agent_group "Legal AI Guard" "legal-ai-guard" "{ \"brand_url\": \"google.com\" }"

# 3. Agent Runs & Controls
log_info "--- Agent Runs & Controls ---"
log_info "Generic Agent Start (Legacy/Simple)..."
GEN_RES=$(curl -s -X POST "$API_URL/api/v1/agents/start" \
  -H "Authorization: Bearer $ACCESS_TOKEN" -H "Content-Type: application/json" \
  -d "{ \"agent_slug\": \"vision_forensic_agent\", \"input_data\": {} }")
RUN_ID=$(echo $GEN_RES | grep -o '"run_id":"[^"]*' | cut -d'"' -f4)
if [ -z "$RUN_ID" ]; then log_warn "Generic agent start returned unexpected: $GEN_RES"; else log_success "Generic Agent Run: $RUN_ID"; fi

log_info "Listing all Runs..."
curl -s -X GET "$API_URL/api/v1/agents/runs" -H "Authorization: Bearer $ACCESS_TOKEN" | grep -q "list" && log_success "Runs List passed."

if [ ! -z "$RUN_ID" ]; then
  log_info "Getting specific Run details..."
  curl -s -X GET "$API_URL/api/v1/agents/runs/$RUN_ID" -H "Authorization: Bearer $ACCESS_TOKEN" | grep -q "$RUN_ID" && log_success "Run Detail passed."

  log_info "Stopping active Run..."
  curl -s -X POST "$API_URL/api/v1/agents/runs/$RUN_ID/stop" -H "Authorization: Bearer $ACCESS_TOKEN" | grep -q "success" && log_success "Stop Run passed."
fi

echo "=================================================="
log_success "BLOCK 05 COMPLETED (100% COVERED)"
echo "=================================================="
