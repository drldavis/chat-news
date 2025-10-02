#!/bin/bash

# Script to generate .env.local from Terraform outputs
# Usage: ./scripts/setup-frontend-env.sh [dev|prod]

set -e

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

if [ -n "$FIREBASE_API_KEY" ] && [ -n "$FIREBASE_AUTH_DOMAIN" ]; then
    echo "Using Firebase configuration from environment variables."
    API_KEY="$FIREBASE_API_KEY"
    AUTH_DOMAIN="$FIREBASE_AUTH_DOMAIN"
else
    echo "Getting Firebase configuration from Terraform outputs..."

    # Navigate to terraform directory
    cd "$TERRAFORM_DIR"

    # Check if terraform is initialized
    if [ ! -d ".terraform" ]; then
        echo "Error: Terraform not initialized in $TERRAFORM_DIR"
        echo "Please run: cd $TERRAFORM_DIR && terraform init"
        exit 1
    fi

    # Get Firebase configuration from Terraform outputs
    echo "Retrieving Firebase configuration..."
    API_KEY=$(terraform output -raw firebase_api_key 2>/dev/null)
    AUTH_DOMAIN=$(terraform output -raw firebase_auth_domain 2>/dev/null)

    # Navigate back to project root
    cd - > /dev/null

    # Verify required outputs
    if [ -z "$API_KEY" ]; then
        echo "Error: Could not get firebase_api_key from Terraform outputs"
        echo "Make sure your Terraform configuration includes this output"
        exit 1
    fi

    if [ -z "$AUTH_DOMAIN" ]; then
        echo "Error: Could not get firebase_auth_domain from Terraform outputs"
        echo "Make sure your Terraform configuration includes this output"
        exit 1
    fi

    echo "✓ Retrieved Firebase configuration from Terraform"
fi

# Create environment-specific .env file
ENV_FILE="$FRONTEND_DIR/.env.$ENVIRONMENT"

echo "Creating $ENV_FILE..."

# Set API base URL based on environment
if [ "$ENVIRONMENT" = "prod" ]; then
    API_BASE_URL="https://chatnews-prod-r2l4qevbiq-uc.a.run.app"
elif [ "$ENVIRONMENT" = "local" ]; then
    API_BASE_URL="http://localhost:8080"
else
    API_BASE_URL="https://chatnews-dev-r2l4qevbiq-uc.a.run.app"
fi

cat > "$ENV_FILE" << EOF
# Firebase Configuration - Generated from Terraform outputs
# Environment: $ENVIRONMENT
# Generated: $(date)

VITE_FIREBASE_API_KEY=$API_KEY
VITE_FIREBASE_AUTH_DOMAIN=$AUTH_DOMAIN
VITE_FIREBASE_PROJECT_ID=chat-news-466102
VITE_FIREBASE_MESSAGING_SENDER_ID=998911278481
VITE_FIREBASE_APP_ID=1:998911278481:web:1c1821be8a33dd6c762e30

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
echo "  - API Base URL: $API_BASE_URL"
echo ""
echo "Next steps:"
echo "1. Review the generated configuration"
echo "2. Commit the updated config file: git add $ENV_FILE"
echo "3. The frontend build will use this configuration automatically"
