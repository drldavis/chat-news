# REQUIRED: Your DEV GCP Project ID (dedicated project for non-prod)
project_id = "chat-news-dev-473721"

# Basic configuration
region      = "us-central1"        # Iowa - generally cheapest region
domain_name = "dev.mychatnews.com" # Dev subdomain

# Database configuration
db_name     = "chatnews"
db_username = "postgres"

# Resource labels
labels = {
  project     = "chat-news"
  environment = "development"
  managed-by  = "terraform"
}
