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

variable "db_authorized_networks" {
  description = "CIDR ranges that may reach the Cloud SQL public IP; leave empty to disallow public access"
  type = list(object({
    name = string
    cidr = string
  }))
  default = []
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

variable "manage_custom_domain" {
  description = "Whether this environment should configure custom domain mapping and DNS"
  type        = bool
  default     = true
}

variable "labels" {
  description = "Labels to apply to resources"
  type        = map(string)
  default     = {}
}

variable "firebase_authorized_domains" {
  description = "Additional domains allowed to authenticate via Firebase"
  type        = list(string)
  default     = []
}

# Cloud Scheduler configuration
variable "ingestion_schedule" {
  description = "Cron schedule for article ingestion"
  type        = string
  default     = "0 * * * *" # Default to hourly
}
