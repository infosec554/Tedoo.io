#!/bin/bash

# Configuration
API_URL="http://localhost:8085/api/v1"
TIMESTAMP=$(date +%s)
EXTERNAL_ID="phase1-test-user-$TIMESTAMP"

echo "🚀 Starting Phase 1 Full Test (Integration & Mirror)"
echo "---------------------------------------------------"

# 1. Test CRM Webhook (Ingestion)
echo "🔹 Step 1: Testing CRM Webhook Ingestion..."
PAYLOAD=$(cat <<EOF
{
  "external_id": "$EXTERNAL_ID",
  "name": "Phase 1 Test user",
  "description": "Created during phase 1 verification",
  "industry": "Technology",
  "location": "San Francisco, CA",
  "country": "USA"
}
EOF
)

RESPONSE=$(curl -s -X POST "$API_URL/profiles/webhook?source=phase1_test_script" \
  -H "Content-Type: application/json" \
  -d "$PAYLOAD")

echo "Response: $RESPONSE"

# Extract ID using jq (assuming standard response format)
PROFILE_ID=$(echo $RESPONSE | jq -r '.data.id')

if [ "$PROFILE_ID" == "null" ] || [ -z "$PROFILE_ID" ]; then
  echo "❌ Failed to get Profile ID from webhook response."
  exit 1
fi

echo "✅ Webhook Success! Created Profile ID: $PROFILE_ID"
echo "---------------------------------------------------"

# 2. Wait for async processing (optional but good practice if mirror relies on worker)
# The current implementation of HandleWebhook creates the profile synchronously in DB 
# before sending to Kafka, so we don't strictly need to wait for DB consistency 
# unless Mirror relies *only* on vector/redis which might be async.
# But GetMirrorData looks at Redis then DB. So it should be immediate.

# 3. Test Global Mirror Endpoint
echo "🔹 Step 2: Testing Global Mirror Endpoint..."
MIRROR_URL="$API_URL/mirror/$PROFILE_ID"
echo "Requesting: $MIRROR_URL"

MIRROR_RESPONSE=$(curl -s -X GET "$MIRROR_URL")
echo "Mirror Response: $MIRROR_RESPONSE"

# Verify content
NAME_CHECK=$(echo $MIRROR_RESPONSE | jq -r '.data.profile.name')

if [ "$NAME_CHECK" == "Phase 1 Test user" ]; then
  echo "✅ Mirror Endpoint Success! Data matches."
else
  echo "❌ Mirror Endpoint Verification Failed. Expected 'Phase 1 Test user', got '$NAME_CHECK'"
  exit 1
fi

echo "---------------------------------------------------"
echo "🎉 Phase 1 Fully Verified!"
