#!/bin/bash

# Script to generate .env.local from Terraform outputs
# Usage: ./scripts/setup-frontend-env.sh [dev|prod|local]

set -e
set -o pipefail

ENVIRONMENT=${1:-dev}
FRONTEND_DIR="./frontend"
TERRAFORM_DIR="./terraform/environments/$ENVIRONMENT"

echo "Setting up frontend environment for: $ENVIRONMENT"

# Check if we're in the right directory
if [ ! -d "$FRONTEND_DIR" ]; then
    echo "Error: Frontend directory not found. Are you running this from the project root?"
    exit 1
fi

# For local environment, use dev Terraform config but localhost API
if [ "$ENVIRONMENT" = "local" ]; then
    TERRAFORM_DIR="./terraform/environments/dev"
fi

# Check if terraform directory exists
if [ ! -d "$TERRAFORM_DIR" ]; then
    echo "Error: Terraform environment directory not found: $TERRAFORM_DIR"
    exit 1
fi

API_KEY="${FIREBASE_API_KEY:-}"
AUTH_DOMAIN="${FIREBASE_AUTH_DOMAIN:-}"
PROJECT_ID="${FIREBASE_PROJECT_ID:-}"
MESSAGING_SENDER_ID="${FIREBASE_MESSAGING_SENDER_ID:-}"
APP_ID="${FIREBASE_APP_ID:-}"
API_BASE_URL="${FRONTEND_API_BASE_URL:-}"

# Report when portions of the config are already provided
if [ -n "$API_KEY" ] && [ -n "$AUTH_DOMAIN" ]; then
    echo "Using Firebase API key and auth domain from environment variables."
fi

# Helper to fetch simple Terraform outputs (assumes we are in the Terraform directory)
fetch_required_output() {
    local output_name="$1"
    local label="$2"
    local value

    if ! value=$(terraform output -raw "$output_name" 2>/dev/null); then
        echo "Error: Could not get $label from Terraform outputs" >&2
        exit 1
    fi

    if [ -z "$value" ]; then
        echo "Error: Terraform output $label is empty" >&2
        exit 1
    fi

    printf '%s' "$value"
}

# Fetch optional Terraform outputs, returning empty string when unavailable
fetch_optional_output() {
    local output_name="$1"
    terraform output -raw "$output_name" 2>/dev/null || true
}

NEEDS_TERRAFORM_FETCH=false

if [ -z "$API_KEY" ] || [ -z "$AUTH_DOMAIN" ] || [ -z "$PROJECT_ID" ] || [ -z "$MESSAGING_SENDER_ID" ] || [ -z "$APP_ID" ] || { [ "$ENVIRONMENT" != "local" ] && [ -z "$API_BASE_URL" ]; }; then
    NEEDS_TERRAFORM_FETCH=true
    echo "Retrieving configuration from Terraform outputs..."
fi

if [ "$NEEDS_TERRAFORM_FETCH" = true ]; then
    pushd "$TERRAFORM_DIR" > /dev/null

    # Check if terraform is initialized
    if [ ! -d ".terraform" ]; then
        echo "Error: Terraform not initialized in $TERRAFORM_DIR" >&2
        echo "Please run: cd $TERRAFORM_DIR && terraform init" >&2
        popd > /dev/null
        exit 1
    fi

    if [ -z "$API_KEY" ]; then
        API_KEY=$(fetch_required_output "firebase_api_key" "firebase_api_key")
    fi

    if [ -z "$AUTH_DOMAIN" ]; then
        AUTH_DOMAIN=$(fetch_required_output "firebase_auth_domain" "firebase_auth_domain")
    fi

    if [ -z "$PROJECT_ID" ]; then
        PROJECT_ID=$(fetch_required_output "firebase_project_id" "firebase_project_id")
    fi

    if [ -z "$MESSAGING_SENDER_ID" ]; then
        MESSAGING_SENDER_ID=$(fetch_required_output "firebase_messaging_sender_id" "firebase_messaging_sender_id")
    fi

    if [ -z "$APP_ID" ]; then
        APP_ID=$(fetch_required_output "firebase_app_id" "firebase_app_id")
    fi

    if [ "$ENVIRONMENT" != "local" ] && [ -z "$API_BASE_URL" ]; then
        custom_domain=$(fetch_optional_output "api_custom_domain")

        if [ -n "$custom_domain" ]; then
            API_BASE_URL="https://$custom_domain"
            echo "✓ Using custom domain for API base URL: $API_BASE_URL"
        else
            API_BASE_URL=$(fetch_required_output "cloud_run_service_url" "cloud_run_service_url")
            echo "✓ Using Cloud Run service URL for API base URL: $API_BASE_URL"
        fi
    fi

    popd > /dev/null
fi

if [ "$ENVIRONMENT" = "local" ] && [ -z "$API_BASE_URL" ]; then
    API_BASE_URL="http://localhost:8080"
fi

# Final validation to ensure we have all required values
if [ -z "$API_KEY" ] || [ -z "$AUTH_DOMAIN" ] || [ -z "$PROJECT_ID" ] || [ -z "$MESSAGING_SENDER_ID" ] || [ -z "$APP_ID" ]; then
    echo "Error: Missing Firebase configuration values. Please ensure Terraform outputs are available." >&2
    exit 1
fi

if [ -z "$API_BASE_URL" ]; then
    echo "Error: API base URL could not be determined. Set FRONTEND_API_BASE_URL to override." >&2
    exit 1
fi

echo "✓ Firebase configuration ready"

# Create environment-specific .env file
ENV_FILE="$FRONTEND_DIR/.env.$ENVIRONMENT"

echo "Creating $ENV_FILE..."

cat > "$ENV_FILE" << EOF
# Firebase Configuration - Generated from Terraform outputs
# Environment: $ENVIRONMENT
# Generated: $(date)

VITE_FIREBASE_API_KEY=$API_KEY
VITE_FIREBASE_AUTH_DOMAIN=$AUTH_DOMAIN
VITE_FIREBASE_PROJECT_ID=$PROJECT_ID
VITE_FIREBASE_MESSAGING_SENDER_ID=$MESSAGING_SENDER_ID
VITE_FIREBASE_APP_ID=$APP_ID

# API Configuration
VITE_API_BASE_URL=$API_BASE_URL
EOF

echo "✅ Frontend environment configured successfully!"
echo ""
echo "Generated $ENV_FILE with Firebase configuration for $ENVIRONMENT environment."
echo ""
echo "Configuration:"
echo "  - API Key: ${API_KEY:0:20}..." # Show first 20 chars only
echo "  - Auth Domain: $AUTH_DOMAIN"
echo "  - Project ID: $PROJECT_ID"
echo "  - Messaging Sender ID: $MESSAGING_SENDER_ID"
echo "  - App ID: $APP_ID"
echo "  - API Base URL: $API_BASE_URL"
echo ""
echo "Next steps:"
echo "1. Review the generated configuration"
echo "2. Commit the updated config file: git add $ENV_FILE"
echo "3. The frontend build will use this configuration automatically"
