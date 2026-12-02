# REQUIRED: Your DEV GCP Project ID (dedicated project for non-prod)
project_id = "chat-news-dev-473721"

# Basic configuration
region      = "us-central1"        # Iowa - generally cheapest region
domain_name = "dev.mychatnews.com" # Dev subdomain
firebase_authorized_domains = [
  "localhost",
  "dev.mychatnews.com"
]

# Database configuration
db_name     = "chatnews"
db_username = "postgres"

# Resource labels
labels = {
  project     = "chat-news"
  environment = "development"
  managed-by  = "terraform"
}

# Google OAuth configuration
google_client_id     = "1053779555693-g2vfgc3cr82fqn881k6a8rp1ucic4v1o.apps.googleusercontent.com"
# Supply google_client_secret through TF_VAR_google_client_secret; never commit it.
