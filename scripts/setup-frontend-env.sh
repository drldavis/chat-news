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

# Firebase secret names (hardcoded since they're only used by frontend)
API_KEY_SECRET="firebase-api-key"
AUTH_DOMAIN_SECRET="firebase-auth-domain"
APP_ID_SECRET="firebase-app-id"
MESSAGING_SENDER_ID_SECRET="firebase-messaging-sender-id"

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
API_KEY=$(get_secret "$API_KEY_SECRET")
AUTH_DOMAIN=$(get_secret "$AUTH_DOMAIN_SECRET")
APP_ID=$(get_secret "$APP_ID_SECRET")
MESSAGING_SENDER_ID=$(get_secret "$MESSAGING_SENDER_ID_SECRET")

# Check if we got the required values
if [ -z "$PROJECT_ID" ] || [ -z "$API_KEY" ] || [ -z "$AUTH_DOMAIN" ]; then
    echo "Error: Could not extract Firebase configuration from Secret Manager."
    echo "This might mean:"
    echo "1. You're not authenticated with GCP (run: gcloud auth login)"
    echo "2. The Firebase secrets don't exist in Secret Manager"
    echo "3. You don't have permission to access the secrets"
    echo ""
    echo "Required secrets in project $PROJECT_ID:"
    echo "  - $API_KEY_SECRET"
    echo "  - $AUTH_DOMAIN_SECRET"
    echo "  - $APP_ID_SECRET (optional)"
    echo "  - $MESSAGING_SENDER_ID_SECRET (optional)"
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
NEXT_PUBLIC_FIREBASE_MESSAGING_SENDER_ID=$MESSAGING_SENDER_ID
NEXT_PUBLIC_FIREBASE_APP_ID=$APP_ID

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