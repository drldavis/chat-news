project_id = "chat-news-466102"

# Basic configuration
region      = "us-central1"
domain_name = "mychatnews.com"

# Database configuration
db_name     = "chatnews"
db_username = "postgres"

# Resource labels
labels = {
  project     = "chat-news"
  environment = "production"
  managed-by  = "terraform"
}

# GitHub Actions CI/CD - set your GitHub repository
# Format: "username/repository-name"
# Example: "johndoe/news-chat"
github_repository = "drldavis/chat-news"
