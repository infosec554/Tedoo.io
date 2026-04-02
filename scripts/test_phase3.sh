#!/bin/bash

# ====================================
# PHASE 3 - INTEGRATION & OBSERVABILITY TEST
# ====================================

set -e

API_URL="http://localhost:8085"
COLOR_GREEN='\033[0;32m'
COLOR_RED='\033[0;31m'
COLOR_BLUE='\033[0;34m'
COLOR_YELLOW='\033[1;33m'
COLOR_RESET='\033[0m'

echo -e "${COLOR_BLUE}🧪 Phase 3 - Distribution, Interaction & Analytics Test...${COLOR_RESET}\n"

# 0. SETUP: Create Profile
echo -e "${COLOR_YELLOW}📝 SETUP: Creating profile...${COLOR_RESET}"
PROFILE_ID=$(curl -s -X POST "${API_URL}/api/v1/profiles" \
  -H "Content-Type: application/json" \
  -d '{"external_id":"phase3-test-user","name":"Phase3 Tester","email":"p3@test.com"}' | jq -r '.data.id')
echo -e "✅ Profile: ${PROFILE_ID}"

# ====================================
# FLOW 1: Omnichannel Distribution
# ====================================
echo -e "\n${COLOR_BLUE}═══════════════════════════════════════${COLOR_RESET}"
echo -e "${COLOR_BLUE}  FLOW 1: Omnichannel Distribution${COLOR_RESET}"
echo -e "${COLOR_BLUE}═══════════════════════════════════════${COLOR_RESET}"

echo -e "📝 Publishing content to Twitter..."
PUB_RESP=$(curl -s -X POST "${API_URL}/api/v1/distribution/publish" \
  -H "Content-Type: application/json" \
  -d "{\"content\": \"Hello Phase 3! Testing Distributed Tracing.\", \"platform\": \"twitter\"}")
echo "$PUB_RESP" | jq '.'
JOB_ID=$(echo "$PUB_RESP" | jq -r '.data.id')

echo -e "\n📝 Checking status for job ${JOB_ID}..."
curl -s "${API_URL}/api/v1/distribution/status/${JOB_ID}" | jq '.'

# ====================================
# FLOW 2: Live Interaction
# ====================================
echo -e "\n${COLOR_BLUE}═══════════════════════════════════════${COLOR_RESET}"
echo -e "${COLOR_BLUE}  FLOW 2: Live Interaction Engine${COLOR_RESET}"
echo -e "${COLOR_BLUE}═══════════════════════════════════════${COLOR_RESET}"

USER_ID=$(uuidgen)
echo -e "📝 Sending message for user ${USER_ID}..."
curl -s -X POST "${API_URL}/api/v1/interaction/message" \
  -H "Content-Type: application/json" \
  -d "{\"user_id\": \"${USER_ID}\", \"message\": \"How does tracing work in Go?\"}" | jq '.'

echo -e "\n📝 Checking interaction history..."
curl -s "${API_URL}/api/v1/interaction/history/${USER_ID}" | jq '.'

# ====================================
# FLOW 3: Growth Analytics
# ====================================
echo -e "\n${COLOR_BLUE}═══════════════════════════════════════${COLOR_RESET}"
echo -e "${COLOR_BLUE}  FLOW 3: Growth Analytics Backend${COLOR_RESET}"
echo -e "${COLOR_BLUE}═══════════════════════════════════════${COLOR_RESET}"

echo -e "📝 Tracking growth metrics..."
curl -s -X POST "${API_URL}/api/v1/analytics/webhook" \
  -H "Content-Type: application/json" \
  -d "{\"profile_id\": \"${PROFILE_ID}\", \"metric_name\": \"user_engagement\", \"metric_value\": 85.5}" | jq '.'

echo -e "\n📝 Fetching profile metrics..."
curl -s "${API_URL}/api/v1/analytics/profile/${PROFILE_ID}" | jq '.'

# ====================================
# OBSERVABILITY CHECK
# ====================================
echo -e "\n${COLOR_BLUE}═══════════════════════════════════════${COLOR_RESET}"
echo -e "${COLOR_BLUE}  📊 OBSERVABILITY CHECK${COLOR_RESET}"
echo -e "${COLOR_BLUE}═══════════════════════════════════════${COLOR_RESET}"

echo -e "📝 Checking Prometheus Metrics (http_requests_total)..."
curl -s "${API_URL}/metrics" | grep "http_requests_total" | grep -v "#" | tail -5

echo -e "\n📝 Checking Tracing Integration (Service.PublishContent)..."
# We check the log to see if tracing was initialized
tail -n 20 api.log | grep -i "tracer" || echo "Check Jaeger UI at http://localhost:16686"

echo -e "\n${COLOR_GREEN}🎉 Phase 3 Test Completed!${COLOR_RESET}"
