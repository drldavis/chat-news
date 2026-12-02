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

# Google OAuth configuration
google_client_id     = "998911278481-r3ncni2utqnr6n99n8h4pfcqjibs72v8.apps.googleusercontent.com"
# Supply google_client_secret through TF_VAR_google_client_secret; never commit it.
