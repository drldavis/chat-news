variable "project_id" {
  description = "The GCP project ID"
  type        = string
}

variable "region" {
  description = "The GCP region"
  type        = string
  default     = "us-central1"
}

variable "environment" {
  description = "Environment name (dev, staging, prod)"
  type        = string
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

# OAuth provider configuration
variable "google_client_id" {
  description = "Google OAuth client ID"
  type        = string
  default     = ""
}

variable "google_client_secret" {
  description = "Google OAuth client secret"
  type        = string
  default     = ""
  sensitive   = true
}

variable "apple_client_id" {
  description = "Apple OAuth client ID"
  type        = string
  default     = ""
}

variable "apple_client_secret" {
  description = "Apple OAuth client secret"
  type        = string
  default     = ""
  sensitive   = true
}

variable "github_client_id" {
  description = "GitHub OAuth client ID"
  type        = string
  default     = ""
}

variable "github_client_secret" {
  description = "GitHub OAuth client secret"
  type        = string
  default     = ""
  sensitive   = true
}

variable "domain_name" {
  description = "Domain name for the application"
  type        = string
  default     = ""
}

variable "labels" {
  description = "Labels to apply to resources"
  type        = map(string)
  default     = {}
}

# GitHub Actions CI/CD configuration
variable "github_repository" {
  description = "GitHub repository in the format 'owner/repo' for Workload Identity Federation"
  type        = string
  default     = ""
}

# Cloud Scheduler configuration
variable "ingestion_schedule" {
  description = "Cron schedule for article ingestion"
  type        = string
  default     = "0 * * * *"  # Default to hourly
}