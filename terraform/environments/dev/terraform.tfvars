# REQUIRED: Your GCP Project ID
# Get this from: https://console.cloud.google.com
project_id = "chat-news-466102"

# Basic configuration
region      = "us-central1"              # Iowa - generally cheapest region
domain_name = "dev.mychatnews.com"      # Dev subdomain

# Database configuration
db_name     = "chatnews"
db_username = "postgres"

# Resource labels
labels = {
  project     = "chat-news"
  environment = "development"
  managed-by  = "terraform"
}

# GitHub Actions CI/CD - set your GitHub repository
# Format: "username/repository-name"
# Example: "johndoe/news-chat" 
github_repository = "drldavis/chat-news"
