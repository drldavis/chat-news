# Core GCP project configuration
variable "project_id" {
  description = "Your GCP Project ID (e.g., news-chat-12345)"
  type        = string
}

variable "project_name" {
  description = "Name of the project - used as prefix for all resources"
  type        = string
  default     = "news-chat"
}

variable "region" {
  description = "GCP region where all resources will be created"
  type        = string
  default     = "us-central1" # Iowa - generally cheapest
}

variable "domain_name" {
  description = "Your production domain name (e.g., mynewsapp.com)"
  type        = string
  default     = "localhost:3000" # Default for development
}

# Database configuration
variable "db_name" {
  description = "Name of the PostgreSQL database"
  type        = string
  default     = "chatnews"
}

variable "db_username" {
  description = "Username for the PostgreSQL database"
  type        = string
  default     = "app_user"
}

# Google OAuth configuration
# To get these values:
# 1. Go to Google Cloud Console (console.cloud.google.com)
# 2. Go to APIs & Services > Credentials
# 3. Create Credentials > OAuth 2.0 Client ID
# 4. Choose "Web application"
# 5. Add authorized redirect URIs for Firebase Auth
variable "google_client_id" {
  description = "Google OAuth Client ID from Google Cloud Console"
  type        = string
  default     = "" # Leave empty if not using Google login
}

variable "google_client_secret" {
  description = "Google OAuth Client Secret from Google Cloud Console"
  type        = string
  sensitive   = true # Terraform won't show this value in logs
  default     = ""
}

# Apple OAuth configuration
# To get these values:
# 1. Go to Apple Developer portal (developer.apple.com)
# 2. Go to Certificates, Identifiers & Profiles
# 3. Create an App ID and enable Sign In with Apple
# 4. Create a Services ID for web authentication
# Note: Apple setup with Firebase is simpler than with Cognito
variable "apple_client_id" {
  description = "Apple Services ID (e.g., com.yourcompany.yourapp.signin)"
  type        = string
  default     = ""
}

variable "apple_client_secret" {
  description = "Apple private key content (for Firebase Auth)"
  type        = string
  sensitive   = true
  default     = ""
}

# GitHub OAuth configuration
# To get these values:
# 1. Go to GitHub Settings > Developer settings > OAuth Apps
# 2. Click "New OAuth App"
# 3. Set Authorization callback URL to your Firebase Auth callback
# 4. Copy the Client ID and generate a Client Secret
variable "github_client_id" {
  description = "GitHub OAuth App Client ID"
  type        = string
  default     = ""
}

variable "github_client_secret" {
  description = "GitHub OAuth App Client Secret"
  type        = string
  sensitive   = true
  default     = ""
}

# Resource tagging for organization and billing
variable "labels" {
  description = "Labels to apply to all GCP resources"
  type        = map(string)
  default = {
    project     = "news-chat"
    environment = "production"
    managed-by  = "terraform"
  }
}

# GitHub Actions CI/CD configuration
variable "github_repository" {
  description = "GitHub repository in the format 'owner/repo' for Workload Identity Federation (e.g., 'username/news-chat')"
  type        = string
  default     = ""
}
