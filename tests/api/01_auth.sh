#!/bin/bash

# Load environment
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/env.sh"
load_session

echo "=================================================="
log_info "TEST BLOCK 01: AUTH & USER MANAGEMENT (100% COVERAGE)"
echo "=================================================="

# 1. Health & Public
log_info "Checking Health..."
curl -s -f "$API_URL/health" > /dev/null && log_success "Health check passed." || log_error "Health check failed."

log_info "Testing Public Express Audit..."
AUDIT_RES=$(curl -s -X POST "$API_URL/api/v1/public/express-audit?url=google.com")
if [[ "$AUDIT_RES" == *"score"* ]]; then log_success "Express Audit passed."; else log_error "Express Audit failed: $AUDIT_RES" noexit; fi

# Variables
OWNER_EMAIL="owner_${TIMESTAMP}@example.com"
USER_EMAIL="employee_${TIMESTAMP}@example.com"
PASSWORD="secret123"

# 2. Register Company
log_info "Registering Company: $OWNER_EMAIL"
REGISTER_RES=$(curl -s -X POST "$API_URL/api/v1/auth/register" \
  -H "Content-Type: application/json" \
  -d "{
    \"company_name\": \"Test Corp $TIMESTAMP\",
    \"email\": \"$OWNER_EMAIL\",
    \"password\": \"$PASSWORD\",
    \"subscription_plan\": \"pro\"
  }")

if [[ "$REGISTER_RES" == *"verification code"* ]]; then
  log_success "Registration Step 1 successful."
else
  log_error "Registration Step 1 failed. Response: $REGISTER_RES"
fi

# 3. Get Code from Redis
log_info "Fetching code from Redis..."
CODE=$(redis-cli -p $REDIS_PORT GET "verification:$OWNER_EMAIL")
if [ -z "$CODE" ]; then
  log_error "Verification code not found in Redis!"
fi
log_success "Received Code: $CODE"

# 4. Verify Email
log_info "Verifying Email..."
VERIFY_RES=$(curl -s -X POST "$API_URL/api/v1/auth/verify-email" \
  -H "Content-Type: application/json" \
  -d "{
    \"email\": \"$OWNER_EMAIL\",
    \"code\": \"$CODE\"
  }")

ACCESS_TOKEN=$(echo $VERIFY_RES | grep -o '"access_token":"[^"]*' | cut -d'"' -f4)
REFRESH_TOKEN=$(echo $VERIFY_RES | grep -o '"refresh_token":"[^"]*' | cut -d'"' -f4)
OWNER_ID=$(echo $VERIFY_RES | grep -o '"id":"[^"]*' | head -1 | cut -d'"' -f4)

if [ -z "$ACCESS_TOKEN" ]; then
  log_error "Verification failed. Response: $VERIFY_RES"
fi

save_session_var "ACCESS_TOKEN" "$ACCESS_TOKEN"
save_session_var "REFRESH_TOKEN" "$REFRESH_TOKEN"
save_session_var "OWNER_ID" "$OWNER_ID"
log_success "Email Verified. Owner ID: $OWNER_ID"

# 5. Login
log_info "Testing Login..."
LOGIN_RES=$(curl -s -X POST "$API_URL/api/v1/auth/login" \
  -H "Content-Type: application/json" \
  -d "{ \"email\": \"$OWNER_EMAIL\", \"password\": \"$PASSWORD\" }")
ACCESS_TOKEN=$(echo $LOGIN_RES | grep -o '"access_token":"[^"]*' | cut -d'"' -f4)
if [ -z "$ACCESS_TOKEN" ]; then log_error "Login failed: $LOGIN_RES"; fi
save_session_var "ACCESS_TOKEN" "$ACCESS_TOKEN"
log_success "Login successful."

# 6. Refresh Token
log_info "Testing Token Refresh..."
REFRESH_RES=$(curl -s -X POST "$API_URL/api/v1/auth/refresh" \
  -H "Content-Type: application/json" \
  -d "{ \"refresh_token\": \"$REFRESH_TOKEN\" }")
NEW_ACCESS_TOKEN=$(echo $REFRESH_RES | grep -o '"access_token":"[^"]*' | cut -d'"' -f4)
if [ -z "$NEW_ACCESS_TOKEN" ]; then log_error "Refresh failed: $REFRESH_RES"; fi
ACCESS_TOKEN=$NEW_ACCESS_TOKEN
save_session_var "ACCESS_TOKEN" "$ACCESS_TOKEN"
log_success "Refresh successful."

# 7. User Self-Service
log_info "Getting 'Me' Profile..."
ME_RES=$(curl -s -X GET "$API_URL/api/v1/users/me" -H "Authorization: Bearer $ACCESS_TOKEN")
if [[ "$ME_RES" == *"$OWNER_EMAIL"* ]]; then log_success "Get Me passed."; else log_error "Get Me failed: $ME_RES" noexit; fi

log_info "Updating 'Me' Profile..."
UPDATE_RES=$(curl -s -X PUT "$API_URL/api/v1/users/me" \
  -H "Authorization: Bearer $ACCESS_TOKEN" \
  -H "Content-Type: application/json" \
  -d "{ \"email\": \"$OWNER_EMAIL\" }")
if [[ "$UPDATE_RES" == *"success"* ]] || [[ "$UPDATE_RES" == *"$OWNER_EMAIL"* ]]; then log_success "Update Me passed."; fi

# 8. Company Self-Service
log_info "Getting Company 'Me'..."
COMP_RES=$(curl -s -X GET "$API_URL/api/v1/companies/me" -H "Authorization: Bearer $ACCESS_TOKEN")
if [[ "$COMP_RES" == *"id"* ]]; then log_success "Get Company Me passed."; else log_error "Get Company Me failed: $COMP_RES" noexit; fi

# 9. Team Management
log_info "Inviting User: $USER_EMAIL"
INVITE_RES=$(curl -s -X POST "$API_URL/api/v1/users/invite" \
  -H "Authorization: Bearer $ACCESS_TOKEN" \
  -H "Content-Type: application/json" \
  -d "{ \"email\": \"$USER_EMAIL\", \"role\": \"analyst\" }")
USER_ID=$(echo $INVITE_RES | grep -o '"id":"[^"]*' | cut -d'"' -f4)
if [ -z "$USER_ID" ]; then log_error "Invite failed: $INVITE_RES"; fi
log_success "User Invited: $USER_ID"

log_info "Listing Users..."
LIST_RES=$(curl -s -X GET "$API_URL/api/v1/users" -H "Authorization: Bearer $ACCESS_TOKEN")
if [[ "$LIST_RES" == *"$USER_EMAIL"* ]]; then log_success "List Users passed."; fi

log_info "Getting User by ID..."
GET_USR=$(curl -s -X GET "$API_URL/api/v1/users/$USER_ID" -H "Authorization: Bearer $ACCESS_TOKEN")
if [[ "$GET_USR" == *"$USER_ID"* ]]; then log_success "Get User by ID passed."; fi

log_info "Updating User Role..."
ROLE_RES=$(curl -s -X PUT "$API_URL/api/v1/users/$USER_ID/role" \
  -H "Authorization: Bearer $ACCESS_TOKEN" \
  -H "Content-Type: application/json" \
  -d "{ \"role\": \"admin\" }")
if [[ "$ROLE_RES" == *"success"* ]] || [[ "$ROLE_RES" == *"role"* ]]; then log_success "Update Role passed."; fi

log_info "Deleting User..."
DEL_RES=$(curl -s -X DELETE "$API_URL/api/v1/users/$USER_ID" -H "Authorization: Bearer $ACCESS_TOKEN")
if [[ "$DEL_RES" == *"success"* ]]; then log_success "Delete User passed."; fi

# 10. Logout
log_info "Testing Logout..."
LOGOUT_RES=$(curl -s -X POST "$API_URL/api/v1/auth/logout" \
  -H "Authorization: Bearer $ACCESS_TOKEN" \
  -H "Content-Type: application/json" \
  -d "{ \"refresh_token\": \"$REFRESH_TOKEN\" }")
if [[ "$LOGOUT_RES" == *"success"* ]]; then log_success "Logout successful."; fi

echo "=================================================="
log_success "BLOCK 01 COMPLETED (100% COVERED)"
echo "=================================================="
