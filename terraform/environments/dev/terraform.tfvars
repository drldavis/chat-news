# REQUIRED: Your GCP Project ID
# Get this from: https://console.cloud.google.com
project_id = "chat-news-466102"

# Basic configuration
project_name = "chat-news"
region       = "us-central1" # Iowa - generally cheapest region
domain_name  = "dev.mychatnews.com"        # Dev subdomain

# Database configuration
db_name     = "chatnews"
db_username = "app_user"

# Google OAuth (optional - leave empty to disable)
# Get these from Google Cloud Console > APIs & Services > Credentials
google_client_id     = ""
google_client_secret = ""

# Apple OAuth (optional - leave empty to disable)
# Get these from Apple Developer portal
apple_client_id     = ""
apple_client_secret = ""

# GitHub OAuth (optional - leave empty to disable)
# Get these from GitHub Settings > Developer settings > OAuth Apps
github_client_id     = ""
github_client_secret = ""

# Resource labels
labels = {
  project     = "chat-news"
  environment = "development"
  managed-by  = "terraform"
  owner       = "your-name"
}

# GitHub Actions CI/CD - set your GitHub repository
# Format: "username/repository-name"
# Example: "johndoe/news-chat" 
github_repository = "drldavis/chat-news"