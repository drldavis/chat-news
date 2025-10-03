project_id = "chat-news-466102"

# Basic configuration
region      = "us-central1"
domain_name = "mychatnews.com"
firebase_authorized_domains = [
  "mychatnews.com"
]

# Database configuration
db_name     = "chatnews"
db_username = "postgres"

# Resource labels
labels = {
  project     = "chat-news"
  environment = "production"
  managed-by  = "terraform"
}
