terraform {
  required_version = ">= 1.0"

  # Configure remote state for dev environment
  backend "gcs" {
    bucket = "chatnews-terraform-state-dev"
    prefix = "terraform/state"
  }

  required_providers {
    google = {
      source  = "hashicorp/google"
      version = "~> 5.0"
    }
    google-beta = {
      source  = "hashicorp/google-beta"
      version = "~> 5.0"
    }
  }
}

# Configure the Google provider
provider "google" {
  project               = var.project_id
  region                = var.region
  billing_project       = var.project_id
  user_project_override = true
}

provider "google-beta" {
  project               = var.project_id
  region                = var.region
  billing_project       = var.project_id
  user_project_override = true
}

# Use the shared app module
module "app" {
  source = "../../modules/app"

  project_id  = var.project_id
  region      = var.region
  environment = "dev"

  # Database configuration
  db_name     = var.db_name
  db_username = var.db_username

  # OAuth configuration (optional)
  google_client_id     = var.google_client_id
  google_client_secret = var.google_client_secret
  apple_client_id      = var.apple_client_id
  apple_client_secret  = var.apple_client_secret
  github_client_id     = var.github_client_id
  github_client_secret = var.github_client_secret

  # Domain configuration
  domain_name = var.domain_name

  # GitHub Actions CI/CD configuration
  github_repository = var.github_repository

  # Cloud Scheduler configuration
  ingestion_schedule = "0 0 * * 0"  # Weekly on Sunday at midnight for dev

  # Resource labels
  labels = merge(var.labels, {
    environment = "dev"
  })
}