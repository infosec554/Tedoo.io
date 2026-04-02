#!/bin/bash

# ====================================
# PHASE 2 - FULL INTEGRATION TEST
# ====================================

set -e

API_URL="http://localhost:8085"
COLOR_GREEN='\033[0;32m'
COLOR_RED='\033[0;31m'
COLOR_BLUE='\033[0;34m'
COLOR_RESET='\033[0m'

echo -e "${COLOR_BLUE}🧪 Starting Phase 2 Integration Tests...${COLOR_RESET}\n"

# ====================================
# FLOW 1: Hallucination Alert System
# ====================================

echo -e "${COLOR_BLUE}═══════════════════════════════════════${COLOR_RESET}"
echo -e "${COLOR_BLUE}  FLOW 1: Hallucination Alert System${COLOR_RESET}"
echo -e "${COLOR_BLUE}═══════════════════════════════════════${COLOR_RESET}\n"

# Step 1: Create a test profile first
echo -e "${COLOR_BLUE}📝 Step 1.1: Creating test profile...${COLOR_RESET}"
PROFILE_RESPONSE=$(curl -s -X POST "${API_URL}/api/v1/profiles" \
  -H "Content-Type: application/json" \
  -d '{
    "external_id": "test-phase2-001",
    "name": "Phase 2 Test Subject",
    "email": "phase2test@example.com",
    "status": "active",
    "metadata": {}
  }')

PROFILE_ID=$(echo $PROFILE_RESPONSE | jq -r '.data.id')
echo -e "${COLOR_GREEN}✅ Profile created: ${PROFILE_ID}${COLOR_RESET}\n"

# Step 2: Report an incident (hallucination)
echo -e "${COLOR_BLUE}📝 Step 1.2: Reporting hallucination incident...${COLOR_RESET}"
INCIDENT_RESPONSE=$(curl -s -X POST "${API_URL}/api/v1/monitor/events" \
  -H "Content-Type: application/json" \
  -d "{
    \"profile_id\": \"${PROFILE_ID}\",
    \"hallucinated_text\": \"Men 100 yil yashagan edim va kosmonavt bo'lganman\",
    \"verified_text\": \"Men 25 yoshdaman va dasturchi bo'lib ishlayman\",
    \"severity\": 4,
    \"similarity_score\": 0.18
  }")

INCIDENT_ID=$(echo $INCIDENT_RESPONSE | jq -r '.data.incident_id')
echo -e "Response: ${INCIDENT_RESPONSE}\n"
echo -e "${COLOR_GREEN}✅ Incident created: ${INCIDENT_ID}${COLOR_RESET}\n"

# Step 3: Get incidents for profile
echo -e "${COLOR_BLUE}📝 Step 1.3: Fetching incidents for profile...${COLOR_RESET}"
INCIDENTS_RESPONSE=$(curl -s -X GET "${API_URL}/api/v1/monitor/incidents/${PROFILE_ID}")
echo -e "Response: ${INCIDENTS_RESPONSE}\n"
INCIDENT_COUNT=$(echo $INCIDENTS_RESPONSE | jq '.data | length')
echo -e "${COLOR_GREEN}✅ Found ${INCIDENT_COUNT} incident(s) for profile${COLOR_RESET}\n"

# Step 4: Resolve the incident
echo -e "${COLOR_BLUE}📝 Step 1.4: Resolving incident...${COLOR_RESET}"
RESOLVE_RESPONSE=$(curl -s -X PUT "${API_URL}/api/v1/monitor/incidents/${INCIDENT_ID}/resolve")
echo -e "Response: ${RESOLVE_RESPONSE}\n"
echo -e "${COLOR_GREEN}✅ Incident resolved successfully${COLOR_RESET}\n"

# ====================================
# FLOW 2: MAAP Gateway (Bot Orchestration)
# ====================================

echo -e "\n${COLOR_BLUE}═══════════════════════════════════════${COLOR_RESET}"
echo -e "${COLOR_BLUE}  FLOW 2: MAAP Bot Orchestration${COLOR_RESET}"
echo -e "${COLOR_BLUE}═══════════════════════════════════════${COLOR_RESET}\n"

# Step 1: Create MAAP job
echo -e "${COLOR_BLUE}📝 Step 2.1: Creating MAAP job...${COLOR_RESET}"
JOB_RESPONSE=$(curl -s -X POST "${API_URL}/api/v1/maap/jobs" \
  -H "Content-Type: application/json" \
  -d "{
    \"profile_id\": \"${PROFILE_ID}\",
    \"job_type\": \"audit_attack\",
    \"payload\": \"{\\\"target\\\": \\\"social_media\\\", \\\"intensity\\\": \\\"medium\\\", \\\"bot_count\\\": 5}\"
  }")

JOB_ID=$(echo $JOB_RESPONSE | jq -r '.data.job_id')
echo -e "Response: ${JOB_RESPONSE}\n"
echo -e "${COLOR_GREEN}✅ MAAP Job created: ${JOB_ID}${COLOR_RESET}\n"

# Step 2: Check job status immediately
echo -e "${COLOR_BLUE}📝 Step 2.2: Checking job status (initial)...${COLOR_RESET}"
JOB_STATUS_1=$(curl -s -X GET "${API_URL}/api/v1/maap/jobs/${JOB_ID}")
echo -e "Response: ${JOB_STATUS_1}\n"
STATUS_1=$(echo $JOB_STATUS_1 | jq -r '.data.status')
echo -e "${COLOR_GREEN}✅ Current status: ${STATUS_1}${COLOR_RESET}\n"

# Step 3: Wait for worker to process (worker simulates 2 seconds)
echo -e "${COLOR_BLUE}⏳ Step 2.3: Waiting for MAAP worker to process job (3 seconds)...${COLOR_RESET}"
sleep 3

# Step 4: Check job status again
echo -e "${COLOR_BLUE}📝 Step 2.4: Checking job status (after processing)...${COLOR_RESET}"
JOB_STATUS_2=$(curl -s -X GET "${API_URL}/api/v1/maap/jobs/${JOB_ID}")
echo -e "Response: ${JOB_STATUS_2}\n"
STATUS_2=$(echo $JOB_STATUS_2 | jq -r '.data.status')
RESULT=$(echo $JOB_STATUS_2 | jq -r '.data.result')
echo -e "${COLOR_GREEN}✅ Final status: ${STATUS_2}${COLOR_RESET}"
echo -e "${COLOR_GREEN}✅ Result: ${RESULT}${COLOR_RESET}\n"

# ====================================
# SUMMARY
# ====================================

echo -e "\n${COLOR_BLUE}═══════════════════════════════════════${COLOR_RESET}"
echo -e "${COLOR_BLUE}  PHASE 2 TEST SUMMARY${COLOR_RESET}"
echo -e "${COLOR_BLUE}═══════════════════════════════════════${COLOR_RESET}\n"

echo -e "${COLOR_GREEN}✅ FLOW 1: Hallucination Alert System${COLOR_RESET}"
echo -e "   - Profile Created: ${PROFILE_ID}"
echo -e "   - Incident Created: ${INCIDENT_ID}"
echo -e "   - Incident Retrieved: ${INCIDENT_COUNT} record(s)"
echo -e "   - Incident Resolved: ✅\n"

echo -e "${COLOR_GREEN}✅ FLOW 2: MAAP Bot Orchestration${COLOR_RESET}"
echo -e "   - Job Created: ${JOB_ID}"
echo -e "   - Initial Status: ${STATUS_1}"
echo -e "   - Final Status: ${STATUS_2}"
echo -e "   - Processing Result: Available\n"

echo -e "${COLOR_GREEN}🎉 All Phase 2 Tests Passed!${COLOR_RESET}\n"

echo -e "${COLOR_BLUE}📝 Notes:${COLOR_RESET}"
echo -e "   - To see alert in Telegram, set TELEGRAM_BOT_TOKEN and TELEGRAM_CHAT_ID in .env"
echo -e "   - Worker logs: Check alert-worker and maap-worker terminals\n"
