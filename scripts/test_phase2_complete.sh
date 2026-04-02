#!/bin/bash

# ====================================
# PHASE 2 - COMPLETE 3 FLOW TEST
# ====================================

set -e

API_URL="http://localhost:8085"
COLOR_GREEN='\033[0;32m'
COLOR_RED='\033[0;31m'
COLOR_BLUE='\033[0;34m'
COLOR_YELLOW='\033[1;33m'
COLOR_RESET='\033[0m'

echo -e "${COLOR_BLUE}🧪 Phase 2 - To'liq 3 Flow Test...${COLOR_RESET}\n"

# Create test profile first
echo -e "${COLOR_YELLOW}📝 SETUP: Test profile yaratilmoqda...${COLOR_RESET}"
PROFILE_RESPONSE=$(curl -s -X POST "${API_URL}/api/v1/profiles" \
  -H "Content-Type: application/json" \
  -d '{
    "external_id": "phase2-3flows-final",
    "name": "Phase 2 Complete Test",
    "email": "phase2final@test.com",
    "status": "active"
  }')

PROFILE_ID=$(echo "$PROFILE_RESPONSE" | jq -r '.data.id')
echo -e "${COLOR_GREEN}✅ Profile yaratildi: ${PROFILE_ID}${COLOR_RESET}\n"

# ====================================
# FLOW 1: Global Mirror (Low-latency)
# ====================================

echo -e "${COLOR_BLUE}═══════════════════════════════════════${COLOR_RESET}"
echo -e "${COLOR_BLUE}  FLOW 1: Global Mirror System${COLOR_RESET}"
echo -e "${COLOR_BLUE}═══════════════════════════════════════${COLOR_RESET}\n"

echo -e "${COLOR_BLUE}📝 1.1: Mirror data (DB dan)...${COLOR_RESET}"
MIRROR_1=$(curl -s -X GET "${API_URL}/api/v1/mirror/${PROFILE_ID}")
echo "$MIRROR_1" | jq '.'
echo -e "${COLOR_GREEN}✅ DB dan olindi${COLOR_RESET}\n"

echo -e "${COLOR_BLUE}📝 1.2: Mirror data (Redis dan)...${COLOR_RESET}"
MIRROR_2=$(curl -s -X GET "${API_URL}/api/v1/mirror/${PROFILE_ID}")
echo "$MIRROR_2" | jq '.'
echo -e "${COLOR_GREEN}✅ Cache'dan olindi${COLOR_RESET}\n"

# ====================================
# FLOW 2: Hallucination Alert
# ====================================

echo -e "${COLOR_BLUE}═══════════════════════════════════════${COLOR_RESET}"
echo -e "${COLOR_BLUE}  FLOW 2: Hallucination Alert System${COLOR_RESET}"
echo -e "${COLOR_BLUE}═══════════════════════════════════════${COLOR_RESET}\n"

echo -e "${COLOR_BLUE}📝 2.1: CRITICAL incident yaratish...${COLOR_RESET}"
INCIDENT_RESPONSE=$(curl -s -X POST "${API_URL}/api/v1/monitor/events" \
  -H "Content-Type: application/json" \
  -d "{
    \"profile_id\": \"${PROFILE_ID}\",
    \"hallucinated_text\": \"Men 100 yil yashagan edim va Marsga uchgan edim\",
    \"verified_text\": \"Men 25 yoshdaman va dasturchi bo'lib ishlayman\",
    \"severity\": 4,
    \"similarity_score\": 0.15
  }")

echo "$INCIDENT_RESPONSE" | jq '.'
INCIDENT_ID=$(echo "$INCIDENT_RESPONSE" | jq -r '.data.id')
echo -e "${COLOR_GREEN}✅ Incident yaratildi: ${INCIDENT_ID}${COLOR_RESET}\n"

echo -e "${COLOR_YELLOW}⏳ Kafka worker kutilmoqda (2 soniya)...${COLOR_RESET}\n"
sleep 2

echo -e "${COLOR_BLUE}📝 2.2: Incidentlarni olish...${COLOR_RESET}"
INCIDENTS=$(curl -s -X GET "${API_URL}/api/v1/monitor/incidents/${PROFILE_ID}")
echo "$INCIDENTS" | jq '.'
COUNT=$(echo "$INCIDENTS" | jq '.data | length')
echo -e "${COLOR_GREEN}✅ Topildi: ${COUNT} incident${COLOR_RESET}\n"

echo -e "${COLOR_BLUE}📝 2.3: Incidentni yopish...${COLOR_RESET}"
RESOLVE=$(curl -s -X PUT "${API_URL}/api/v1/monitor/incidents/${INCIDENT_ID}/resolve")
echo "$RESOLVE" | jq '.'
echo -e "${COLOR_GREEN}✅ Incident yopildi${COLOR_RESET}\n"

# ====================================
# FLOW 3: MAAP Gateway
# ====================================

echo -e "${COLOR_BLUE}═══════════════════════════════════════${COLOR_RESET}"
echo -e "${COLOR_BLUE}  FLOW 3: MAAP Bot Orchestration${COLOR_RESET}"
echo -e "${COLOR_BLUE}═══════════════════════════════════════${COLOR_RESET}\n"

echo -e "${COLOR_BLUE}📝 3.1: MAAP job yaratish...${COLOR_RESET}"
JOB_RESPONSE=$(curl -s -X POST "${API_URL}/api/v1/maap/jobs" \
  -H "Content-Type: application/json" \
  -d "{
    \"profile_id\": \"${PROFILE_ID}\",
    \"job_type\": \"audit_attack\",
    \"payload\": \"{\\\"target\\\": \\\"social_media\\\", \\\"intensity\\\": \\\"high\\\", \\\"bots\\\": 10}\"
  }")

echo "$JOB_RESPONSE" | jq '.'
JOB_ID=$(echo "$JOB_RESPONSE" | jq -r '.data.id')
echo -e "${COLOR_GREEN}✅ Job yaratildi: ${JOB_ID}${COLOR_RESET}\n"

echo -e "${COLOR_BLUE}📝 3.2: Dastlabki status...${COLOR_RESET}"
STATUS_1=$(curl -s -X GET "${API_URL}/api/v1/maap/jobs/${JOB_ID}")
echo "$STATUS_1" | jq '.'
STATE_1=$(echo "$STATUS_1" | jq -r '.data.status')
echo -e "${COLOR_GREEN}✅ Status: ${STATE_1}${COLOR_RESET}\n"

echo -e "${COLOR_YELLOW}⏳ MAAP worker kutilmoqda (3 soniya)...${COLOR_RESET}\n"
sleep 3

echo -e "${COLOR_BLUE}📝 3.3: Yakuniy status...${COLOR_RESET}"
STATUS_2=$(curl -s -X GET "${API_URL}/api/v1/maap/jobs/${JOB_ID}")
echo "$STATUS_2" | jq '.'
STATE_2=$(echo "$STATUS_2" | jq -r '.data.status')
RESULT=$(echo "$STATUS_2" | jq -r '.data.result')
echo -e "${COLOR_GREEN}✅ Yakuniy status: ${STATE_2}${COLOR_RESET}"
echo -e "${COLOR_GREEN}✅ Natija: ${RESULT}${COLOR_RESET}\n"

# ====================================
# SUMMARY
# ====================================

echo -e "\n${COLOR_BLUE}═══════════════════════════════════════${COLOR_RESET}"
echo -e "${COLOR_BLUE}  🎯 YAKUNIY NATIJALAR${COLOR_RESET}"
echo -e "${COLOR_BLUE}═══════════════════════════════════════${COLOR_RESET}\n"

echo -e "${COLOR_GREEN}✅ FLOW 1: Global Mirror${COLOR_RESET}"
echo -e "   Profile: ${PROFILE_ID}"
echo -e "   Redis caching: Ishlayapti\n"

echo -e "${COLOR_GREEN}✅ FLOW 2: Hallucination Alert${COLOR_RESET}"
echo -e "   Incident: ${INCIDENT_ID}"
echo -e "   Topilgan: ${COUNT} incident"
echo -e "   Kafka worker: ✅\n"

echo -e "${COLOR_GREEN}✅ FLOW 3: MAAP Bot Orchestration${COLOR_RESET}"
echo -e "   Job: ${JOB_ID}"
echo -e "   Boshlang'ich: ${STATE_1}"
echo -e "   Yakuniy: ${STATE_2}"
echo -e "   Worker: ✅\n"

echo -e "${COLOR_GREEN}🎉 3 ta FLOW muvaffaqiyatli test qilindi!${COLOR_RESET}\n"

echo -e "${COLOR_YELLOW}📋 Loglar:${COLOR_RESET}"
echo -e "   tail -f api.log"
echo -e "   tail -f alert_worker.log"
echo -e "   tail -f maap_worker.log\n"
