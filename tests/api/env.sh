#!/bin/bash

# Configuration
API_URL="http://localhost:8080"
REDIS_PORT=6385
TIMESTAMP=$(date +%s)

# Colors for output
GREEN='\033[0;32m'
RED='\033[0;31m'
BLUE='\033[0;34m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# File to store session data between scripts
SESSION_FILE="/tmp/tedoo_session.env"

function log_success() {
  echo -e "${GREEN}[SUCCESS] $1${NC}"
}

function log_error() {
  echo -e "${RED}[ERROR] $1${NC}"
  if [ "$2" != "noexit" ]; then
    exit 1
  fi
}

function log_info() {
  echo -e "${BLUE}[INFO] $1${NC}"
}

function log_warn() {
  echo -e "${YELLOW}[WARN] $1${NC}"
}

function save_session_var() {
  local key=$1
  local value=$2
  # Create file if not exists
  touch "$SESSION_FILE"
  # Remove existing key if any
  sed -i "/^export $key=/d" "$SESSION_FILE"
  # Append new key
  echo "export $key=\"$value\"" >> "$SESSION_FILE"
}

function load_session() {
  if [ -f "$SESSION_FILE" ]; then
    source "$SESSION_FILE"
  fi
}

# Ensure session file is clean if requested
if [ "$1" == "--clean" ]; then
  rm -f "$SESSION_FILE"
  log_info "Cleaned session file."
fi
