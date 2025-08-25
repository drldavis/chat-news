#!/bin/bash

# Script to generate .env.local from Terraform outputs
# Usage: ./scripts/setup-frontend-env.sh [dev|prod]

set -e

ENVIRONMENT=${1:-dev}
FRONTEND_DIR="./frontend-nextjs"
TERRAFORM_DIR="./terraform/environments/$ENVIRONMENT"

echo "Setting up frontend environment for: $ENVIRONMENT"

# Check if terraform directory exists
if [ ! -d "$TERRAFORM_DIR" ]; then
    echo "Error: Terraform environment directory not found: $TERRAFORM_DIR"
    exit 1
fi

# Check if we're in the right directory
if [ ! -d "$FRONTEND_DIR" ]; then
    echo "Error: Frontend directory not found. Are you running this from the project root?"
    exit 1
fi

# Navigate to terraform directory and get outputs
cd "$TERRAFORM_DIR"

echo "Getting Firebase configuration from Terraform..."

# Check if terraform is initialized (remote state doesn't need local state file)
if [ ! -d ".terraform" ]; then
    echo "Error: Terraform not initialized. Running terraform init..."
    terraform init
fi

# Test if we can access terraform state (works with both local and remote state)
if ! terraform state list >/dev/null 2>&1; then
    echo "Error: Cannot access terraform state. Has 'terraform apply' been run?"
    echo "Please run: cd $TERRAFORM_DIR && terraform apply"
    exit 1
fi

# Extract Firebase configuration
PROJECT_ID=$(terraform output -raw firebase_project_id 2>/dev/null || echo "")
API_KEY=$(terraform output -raw firebase_api_key 2>/dev/null || echo "")
AUTH_DOMAIN=$(terraform output -raw firebase_auth_domain 2>/dev/null || echo "")
APP_ID=$(terraform output -raw firebase_app_id 2>/dev/null || echo "")
MESSAGING_SENDER_ID=$(terraform output -raw firebase_messaging_sender_id 2>/dev/null || echo "")

# Navigate back to project root
cd - > /dev/null

# Check if we got the required values
if [ -z "$PROJECT_ID" ] || [ -z "$API_KEY" ] || [ -z "$AUTH_DOMAIN" ]; then
    echo "Error: Could not extract Firebase configuration from Terraform outputs."
    echo "This might mean:"
    echo "1. Terraform hasn't been applied yet"
    echo "2. Firebase resources aren't created yet"
    echo "3. The Terraform state doesn't contain Firebase resources"
    echo ""
    echo "To fix this, run:"
    echo "  cd $TERRAFORM_DIR"
    echo "  terraform plan   # Review what will be created"
    echo "  terraform apply  # Create the resources"
    exit 1
fi

# Create .env.local file
ENV_FILE="$FRONTEND_DIR/.env.local"

echo "Creating $ENV_FILE..."

cat > "$ENV_FILE" << EOF
# Firebase Configuration - Generated from Terraform
# Environment: $ENVIRONMENT
# Generated: $(date)

NEXT_PUBLIC_FIREBASE_API_KEY=$API_KEY
NEXT_PUBLIC_FIREBASE_AUTH_DOMAIN=$AUTH_DOMAIN
NEXT_PUBLIC_FIREBASE_PROJECT_ID=$PROJECT_ID
NEXT_PUBLIC_FIREBASE_MESSAGING_SENDER_ID=$MESSAGING_SENDER_ID
NEXT_PUBLIC_FIREBASE_APP_ID=$APP_ID

# API Configuration
NEXT_PUBLIC_API_BASE_URL=${API_BASE_URL:-https://dev.mychatnews.com}
EOF

echo "✅ Frontend environment configured successfully!"
echo ""
echo "Generated $ENV_FILE with Firebase configuration for $ENVIRONMENT environment."
echo ""
echo "Next steps:"
echo "1. cd $FRONTEND_DIR"
echo "2. npm run dev"
echo "3. Open http://localhost:3000"
echo ""
echo "The app will now connect to your deployed Firebase project."