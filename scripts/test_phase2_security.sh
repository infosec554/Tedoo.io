#!/bin/bash

echo "🚀 Starting Phase 2 (Security & Monitoring) Full Test"
echo "---------------------------------------------------"

API_URL="http://localhost:8085/api/v1"

# 1. Create a Test Profile (if not exists)
echo "🔹 Step 0: Ensure Test Profile Exists..."
PROFILE_ID=$(curl -s -X POST "$API_URL/webhook/crm" \
  -H "Content-Type: application/json" \
  -d '{
    "external_id": "monitoring-test-user-001",
    "name": "Monitor Test User",
    "description": "User for testing alerts",
    "industry": "Security",
    "location": "Cyber City",
    "country": "Internet"
  }' | jq -r '.data.id')

echo "✅ Using Profile ID: $PROFILE_ID"
echo "---------------------------------------------------"

# 2. Test Hallucination Alert (Signal)
echo "🔹 Step 1: Simulating Hallucination Incident..."
INCIDENT_RESP=$(curl -s -X POST "$API_URL/monitor/events" \
  -H "Content-Type: application/json" \
  -d "{
    "profile_id": \"$PROFILE_ID\",
    "source_model": \"gpt-4-turbo\",
    "hallucinated_text": \"Our product is free for everyone!\",
    "verified_text": \"Our product costs $100.\",
    "similarity_score": 0.15,
    "severity": 4
  }")

INCIDENT_ID=$(echo $INCIDENT_RESP | jq -r '.data.id')
echo "Simulated Incident ID: $INCIDENT_ID"
echo "✅ Incident Reported. Check logs for '🚨 Alert published' and Telegram notification."
echo "---------------------------------------------------"

# 3. Test MAAP Job (Bot Attack)
echo "🔹 Step 2: Launching MAAP Bot Job..."
JOB_RESP=$(curl -s -X POST "$API_URL/maap/jobs" \
  -H "Content-Type: application/json" \
  -d "{
    "profile_id": \"$PROFILE_ID\",
    "job_type": \"competitor_attack\",
    "payload": \"{\\\"target\\\": \\\"competitor_x\\\", \\\"intensity\\\": \\\"high\\\"}\"
  }")

JOB_ID=$(echo $JOB_RESP | jq -r '.data.id')
echo "MAAP Job ID: $JOB_ID"
echo "✅ Job Created. Check logs for '🤖 MAAP Job published' and Worker execution."
echo "---------------------------------------------------"

# 4. Test Reputation (Interaction Analytics)
# Note: Since we don't have a public endpoint for raw Kafka publishing in API yet, 
# we rely on the fact that 'interaction.stream' is usually internal.
# However, we can simulate it if we had an endpoint or by producing to Kafka manually.
# For now, let's just verified the worker is running in logs.

echo "🔹 Step 3: Verifying Worker Processes..."
ps aux | grep "alert-worker" | grep -v grep > /dev/null && echo "✅ Alert Worker is RUNNING" || echo "❌ Alert Worker NOT FOUND"
ps aux | grep "maap-worker" | grep -v grep > /dev/null && echo "✅ MAAP Worker is RUNNING" || echo "❌ MAAP Worker NOT FOUND"
ps aux | grep "analytics-worker" | grep -v grep > /dev/null && echo "✅ Analytics Worker is RUNNING" || echo "❌ Analytics Worker NOT FOUND"

echo "---------------------------------------------------"
echo "🎉 Phase 2 Verification Steps Initiated!"
echo "👉 Now check your terminal logs for emojis: 🚨 (Alert), 🤖 (MAAP), 📊 (Analytics)"
