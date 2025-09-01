#!/bin/bash

# Script to generate .env.local from GCP Secret Manager
# Usage: ./scripts/setup-frontend-env.sh [dev|prod]

set -e

ENVIRONMENT=${1:-dev}
FRONTEND_DIR="./frontend-nextjs"
CONFIG_FILE="./config.${ENVIRONMENT}.json"

echo "Setting up frontend environment for: $ENVIRONMENT"

# Check if we're in the right directory
if [ ! -d "$FRONTEND_DIR" ]; then
    echo "Error: Frontend directory not found. Are you running this from the project root?"
    exit 1
fi

# Check if config file exists
if [ ! -f "$CONFIG_FILE" ]; then
    echo "Error: Config file not found: $CONFIG_FILE"
    exit 1
fi

echo "Getting Firebase configuration from GCP Secret Manager..."

# Extract project ID from config
PROJECT_ID=$(grep -o '"gcp_project_id": *"[^"]*"' "$CONFIG_FILE" | cut -d'"' -f4)

# Verify project ID was extracted successfully
if [ -z "$PROJECT_ID" ]; then
    echo "Error: Could not extract project ID from config file: $CONFIG_FILE"
    echo "Make sure the file contains a 'gcp_project_id' field"
    exit 1
fi

echo "Using GCP project: $PROJECT_ID"

# Firebase secret names (hardcoded since they're only used by frontend)
API_KEY_SECRET="firebase-api-key"
AUTH_DOMAIN_SECRET="firebase-auth-domain"

# Function to get secret from Secret Manager
get_secret() {
    local secret_name=$1
    if [ -n "$secret_name" ]; then
        gcloud secrets versions access latest --secret="$secret_name" --project="$PROJECT_ID" 2>/dev/null || echo ""
    else
        echo ""
    fi
}

# Get Firebase configuration from Secret Manager
echo "Retrieving Firebase API key..."
API_KEY=$(get_secret "$API_KEY_SECRET")
if [ -z "$API_KEY" ]; then
    echo "Error: Could not retrieve secret '$API_KEY_SECRET' from project '$PROJECT_ID'"
    echo "Make sure the secret exists and you have permission to access it"
    exit 1
fi

echo "Retrieving Firebase auth domain..."
AUTH_DOMAIN=$(get_secret "$AUTH_DOMAIN_SECRET")
if [ -z "$AUTH_DOMAIN" ]; then
    echo "Error: Could not retrieve secret '$AUTH_DOMAIN_SECRET' from project '$PROJECT_ID'"
    echo "Make sure the secret exists and you have permission to access it"
    exit 1
fi

# Create .env.local file
ENV_FILE="$FRONTEND_DIR/.env.local"

echo "Creating $ENV_FILE..."

# Set API base URL based on environment
if [ "$ENVIRONMENT" = "prod" ]; then
    API_BASE_URL="https://chatnews-prod-r2l4qevbiq-uc.a.run.app"
else
    API_BASE_URL="https://chatnews-dev-r2l4qevbiq-uc.a.run.app"
fi

cat > "$ENV_FILE" << EOF
# Firebase Configuration - Generated from GCP Secret Manager
# Environment: $ENVIRONMENT
# Generated: $(date)

NEXT_PUBLIC_FIREBASE_API_KEY=$API_KEY
NEXT_PUBLIC_FIREBASE_AUTH_DOMAIN=$AUTH_DOMAIN
NEXT_PUBLIC_FIREBASE_PROJECT_ID=$PROJECT_ID

# API Configuration
NEXT_PUBLIC_API_BASE_URL=$API_BASE_URL
EOF

echo "✅ Frontend environment configured successfully!"
echo ""
echo "Generated $ENV_FILE with Firebase configuration for $ENVIRONMENT environment."
echo ""
echo "Configuration:"
echo "  - Project ID: $PROJECT_ID"
echo "  - Auth Domain: $AUTH_DOMAIN"
echo "  - API Base URL: $API_BASE_URL"
echo ""
echo "Next steps:"
echo "1. cd $FRONTEND_DIR"
echo "2. npm run dev"
echo "3. Open http://localhost:3000"
echo ""
echo "The app will now connect to your deployed Firebase project via Secret Manager."