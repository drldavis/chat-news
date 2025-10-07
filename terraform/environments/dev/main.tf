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

data "terraform_remote_state" "shared" {
  backend = "gcs"

  config = {
    bucket = "chatnews-terraform-state-shared"
    prefix = "terraform/state/shared"
  }
}

locals {
  github_repository        = try(data.terraform_remote_state.shared.outputs.github_repository, null)
  github_actions_principal = try(data.terraform_remote_state.shared.outputs.github_actions_wif_principal, null)
  github_actions_enabled   = coalesce(local.github_repository, "") != "" && coalesce(local.github_actions_principal, "") != ""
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
  domain_name                 = var.domain_name
  manage_custom_domain        = false
  firebase_authorized_domains = var.firebase_authorized_domains

  # Cloud Scheduler configuration
  ingestion_schedule = "0 0 * * 0" # Weekly on Sunday at midnight for dev

  # Resource labels
  labels = merge(var.labels, {
    environment = "dev"
  })
}

resource "google_service_account" "github_actions" {
  count = local.github_actions_enabled ? 1 : 0

  account_id   = "github-actions-sa"
  display_name = "GitHub Actions Service Account"
  description  = "Service account for GitHub Actions deployments to dev"
}

resource "google_project_iam_member" "github_actions_run_admin" {
  count = local.github_actions_enabled ? 1 : 0

  project = var.project_id
  role    = "roles/run.admin"
  member  = "serviceAccount:${google_service_account.github_actions[0].email}"
}

resource "google_project_iam_member" "github_actions_artifact_registry_writer" {
  count = local.github_actions_enabled ? 1 : 0

  project = var.project_id
  role    = "roles/artifactregistry.writer"
  member  = "serviceAccount:${google_service_account.github_actions[0].email}"
}

resource "google_project_iam_member" "github_actions_service_account_user" {
  count = local.github_actions_enabled ? 1 : 0

  project = var.project_id
  role    = "roles/iam.serviceAccountUser"
  member  = "serviceAccount:${google_service_account.github_actions[0].email}"
}

resource "google_project_iam_member" "github_actions_storage_admin" {
  count = local.github_actions_enabled ? 1 : 0

  project = var.project_id
  role    = "roles/storage.admin"
  member  = "serviceAccount:${google_service_account.github_actions[0].email}"
}

resource "google_project_iam_member" "github_actions_cloud_sql_client" {
  count = local.github_actions_enabled ? 1 : 0

  project = var.project_id
  role    = "roles/cloudsql.client"
  member  = "serviceAccount:${google_service_account.github_actions[0].email}"
}

# Allow GitHub Actions service account to read the database credentials stored in
# Secret Manager so CI/CD jobs can run migrations via the Cloud SQL proxy.
resource "google_secret_manager_secret_iam_member" "github_actions_db_username" {
  count = local.github_actions_enabled ? 1 : 0

  project   = var.project_id
  secret_id = "db-username"
  role      = "roles/secretmanager.secretAccessor"
  member    = "serviceAccount:${google_service_account.github_actions[0].email}"
}

resource "google_secret_manager_secret_iam_member" "github_actions_db_password" {
  count = local.github_actions_enabled ? 1 : 0

  project   = var.project_id
  secret_id = "db-password"
  role      = "roles/secretmanager.secretAccessor"
  member    = "serviceAccount:${google_service_account.github_actions[0].email}"
}

resource "google_service_account_iam_member" "github_actions_workload_identity_user" {
  count = local.github_actions_enabled ? 1 : 0

  service_account_id = google_service_account.github_actions[0].name
  role               = "roles/iam.workloadIdentityUser"
  member             = local.github_actions_principal
}

resource "google_service_account_iam_member" "github_actions_token_creator" {
  count = local.github_actions_enabled ? 1 : 0

  service_account_id = google_service_account.github_actions[0].name
  role               = "roles/iam.serviceAccountTokenCreator"
  member             = "serviceAccount:${google_service_account.github_actions[0].email}"
}
