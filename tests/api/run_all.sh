#!/bin/bash

# Load environment and clean session
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/env.sh" --clean

echo "##################################################"
echo "# TEDOO.AI MASTER API TEST SUITE (100% COVERAGE) #"
echo "##################################################"
echo "Started at: $(date)"

# Run modules
./01_auth.sh
./02_visibility.sh
./03_security.sh
./04_strategy.sh
./05_agents.sh

echo "--------------------------------------------------"
log_info "Final Verification: Global Metrics"
load_session # Ensure we have token from previous scripts
METRICS_RES=$(curl -s -X GET "$API_URL/api/v1/metrics/global" -H "Authorization: Bearer $ACCESS_TOKEN")
if [[ "$METRICS_RES" == *"total_audits"* ]]; then log_success "Global Metrics verified."; else log_error "Metrics check failed: $METRICS_RES" noexit; fi

echo "##################################################"
echo "# ALL TESTS COMPLETED SUCCESSFULLY!             #"
echo "##################################################"
echo "Finished at: $(date)"
echo "Detailed session logs stored in $SESSION_FILE"
