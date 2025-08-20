# Terraform configuration for the ChatNews application module
terraform {
  required_providers {
    google = {
      source  = "hashicorp/google"
      version = "~> 5.0"
    }
    google-beta = {
      source  = "hashicorp/google-beta"
      version = "~> 5.0"
    }
    random = {
      source  = "hashicorp/random"
      version = "~> 3.0"
    }
  }
}

# Enable required APIs for the project
resource "google_project_service" "firebase_auth" {
  project = var.project_id
  service = "identitytoolkit.googleapis.com" # Firebase Authentication
  disable_on_destroy = false
}

resource "google_project_service" "cloud_sql" {
  service = "sqladmin.googleapis.com" # Cloud SQL
}

resource "google_project_service" "cloud_run" {
  service = "run.googleapis.com" # Cloud Run for hosting
}

resource "google_project_service" "secret_manager" {
  service = "secretmanager.googleapis.com" # Secret Manager
}

# Firebase project configuration
resource "google_firebase_project" "default" {
  provider = google-beta
  project  = var.project_id
}

# Firebase Authentication configuration
resource "google_identity_platform_config" "auth" {
  project  = var.project_id
  
  # Enable sign-in methods
  sign_in {
    allow_duplicate_emails = false
    
    # Enable email/password authentication
    email {
      enabled           = true
      password_required = true
    }
    
    # Enable phone number authentication
    phone_number {
      enabled = true
    }
    
    # Enable anonymous authentication (optional, for guest users)
    anonymous {
      enabled = true
    }
  }
  
  depends_on = [
    google_firebase_project.default,
    google_project_service.firebase_auth
  ]
}

# Configure OAuth providers if credentials are provided
resource "google_identity_platform_oauth_idp_config" "google_oauth" {
  project       = var.project_id
  name          = "google.com"
  display_name  = "Google"
  enabled       = var.google_client_id != ""
  issuer        = "https://accounts.google.com"
  
  client_id     = var.google_client_id
  client_secret = var.google_client_secret
  
  depends_on = [google_identity_platform_config.auth]
  
  count = var.google_client_id != "" ? 1 : 0
}

resource "google_identity_platform_oauth_idp_config" "apple_oauth" {
  project       = var.project_id
  name          = "apple.com"
  display_name  = "Apple"
  enabled       = var.apple_client_id != ""
  issuer        = "https://appleid.apple.com"
  
  client_id     = var.apple_client_id
  client_secret = var.apple_client_secret
  
  depends_on = [google_identity_platform_config.auth]
  
  count = var.apple_client_id != "" ? 1 : 0
}

resource "google_identity_platform_oauth_idp_config" "github_oauth" {
  project       = var.project_id
  name          = "github.com"
  display_name  = "GitHub"
  enabled       = var.github_client_id != ""
  issuer        = "https://github.com"
  
  client_id     = var.github_client_id
  client_secret = var.github_client_secret
  
  depends_on = [google_identity_platform_config.auth]
  
  count = var.github_client_id != "" ? 1 : 0
}

# Generate a random password for the database user
resource "random_password" "db_password" {
  length  = 32
  special = true
}

# Create Cloud SQL instance
resource "google_sql_database_instance" "main" {
  name             = "chatnews-${var.environment}"
  database_version = "POSTGRES_15"
  region           = var.region
  
  settings {
    tier = var.environment == "prod" ? "db-f1-micro" : "db-f1-micro"
    
    disk_type    = "PD_SSD"
    disk_size    = var.environment == "prod" ? 20 : 10
    disk_autoresize = true
    
    backup_configuration {
      enabled                        = true
      start_time                     = "02:00"
      point_in_time_recovery_enabled = var.environment == "prod"
      backup_retention_settings {
        retained_backups = var.environment == "prod" ? 7 : 3
      }
    }
    
    ip_configuration {
      ipv4_enabled = true
      authorized_networks {
        name  = "all"
        value = "0.0.0.0/0"
      }
    }
  }
  
  deletion_protection = var.environment == "prod"
}

# Create the database
resource "google_sql_database" "main" {
  name     = var.db_name
  instance = google_sql_database_instance.main.name
}

# Create database user
resource "google_sql_user" "main" {
  name     = var.db_username
  instance = google_sql_database_instance.main.name
  password = random_password.db_password.result
}

# Store database credentials in Secret Manager
resource "google_secret_manager_secret" "db_username" {
  secret_id = "db-username"
  
  replication {
    auto {}
  }
}

resource "google_secret_manager_secret_version" "db_username" {
  secret      = google_secret_manager_secret.db_username.id
  secret_data = var.db_username
}

resource "google_secret_manager_secret" "db_password" {
  secret_id = "db-password"
  
  replication {
    auto {}
  }
}

resource "google_secret_manager_secret_version" "db_password" {
  secret      = google_secret_manager_secret.db_password.id
  secret_data = random_password.db_password.result
}

# OpenAI API Key secret (empty - populate manually after creation)
resource "google_secret_manager_secret" "openai_api_key" {
  secret_id = "openai-api-key"
  
  replication {
    auto {}
  }
}


# Firebase API Key secret (empty - populate manually after creation)
resource "google_secret_manager_secret" "firebase_api_key" {
  secret_id = "firebase-api-key"
  
  replication {
    auto {}
  }
}

# Firebase Auth Domain secret
resource "google_secret_manager_secret" "firebase_auth_domain" {
  secret_id = "firebase-auth-domain"
  
  replication {
    auto {}
  }
}

resource "google_secret_manager_secret_version" "firebase_auth_domain" {
  secret      = google_secret_manager_secret.firebase_auth_domain.id
  secret_data = "${var.project_id}.firebaseapp.com"
}

# JWT Secret
resource "google_secret_manager_secret" "jwt_secret" {
  secret_id = "jwt-secret"
  
  replication {
    auto {}
  }
}

# Generate a random JWT secret
resource "random_password" "jwt_secret" {
  length  = 64
  special = true
}

resource "google_secret_manager_secret_version" "jwt_secret" {
  secret      = google_secret_manager_secret.jwt_secret.id
  secret_data = random_password.jwt_secret.result
}


# Enable Artifact Registry API
resource "google_project_service" "artifact_registry" {
  service = "artifactregistry.googleapis.com"
}

# Create Artifact Registry repository for Docker images
resource "google_artifact_registry_repository" "main" {
  location      = var.region
  repository_id = "chatnews-${var.environment}"
  description   = "Docker repository for ChatNews ${var.environment} environment"
  format        = "DOCKER"
  
  depends_on = [google_project_service.artifact_registry]
}

# Cloud Run service
resource "google_cloud_run_service" "main" {
  name     = "chatnews-${var.environment}"
  location = var.region

  template {
    spec {
      containers {
        image = "${var.region}-docker.pkg.dev/${var.project_id}/${google_artifact_registry_repository.main.repository_id}/chatnews:latest"
        
        ports {
          container_port = 8080
        }
        
        env {
          name  = "GCP_PROJECT_ID"
          value = var.project_id
        }
        
        resources {
          limits = {
            cpu    = "1000m"
            memory = "512Mi"
          }
        }
      }
      
      service_account_name = google_service_account.cloud_run.email
    }
    
    metadata {
      annotations = {
        "autoscaling.knative.dev/maxScale" = "10"
        "run.googleapis.com/cloudsql-instances" = google_sql_database_instance.main.connection_name
      }
    }
  }

  traffic {
    percent         = 100
    latest_revision = true
  }
  
  depends_on = [google_project_service.cloud_run]
}

# Create service account for Cloud Run
resource "google_service_account" "cloud_run" {
  account_id   = "chatnews-${var.environment}"
  display_name = "ChatNews ${var.environment} Cloud Run Service Account"
}

# Grant Cloud Run service account access to Secret Manager
resource "google_project_iam_member" "cloud_run_secret_accessor" {
  project = var.project_id
  role    = "roles/secretmanager.secretAccessor"
  member  = "serviceAccount:${google_service_account.cloud_run.email}"
}

# Grant Cloud Run service account access to Cloud SQL
resource "google_project_iam_member" "cloud_run_sql_client" {
  project = var.project_id
  role    = "roles/cloudsql.client"
  member  = "serviceAccount:${google_service_account.cloud_run.email}"
}

# Allow unauthenticated access to Cloud Run service (for public API)
resource "google_cloud_run_service_iam_member" "public_access" {
  service  = google_cloud_run_service.main.name
  location = google_cloud_run_service.main.location
  role     = "roles/run.invoker"
  member   = "allUsers"
}

# Enable additional APIs for Workload Identity Federation
resource "google_project_service" "iam_credentials" {
  service = "iamcredentials.googleapis.com"
}

resource "google_project_service" "sts" {
  service = "sts.googleapis.com"
}

# Workload Identity Federation for GitHub Actions
resource "google_iam_workload_identity_pool" "github_actions" {
  count = var.github_repository != "" ? 1 : 0
  
  workload_identity_pool_id = "github-actions-pool"
  display_name              = "GitHub Actions Pool"
  description               = "Pool for GitHub Actions authentication"
}

resource "google_iam_workload_identity_pool_provider" "github_actions" {
  count = var.github_repository != "" ? 1 : 0
  
  workload_identity_pool_id          = google_iam_workload_identity_pool.github_actions[0].workload_identity_pool_id
  workload_identity_pool_provider_id = "github-actions-provider"
  display_name                       = "GitHub Actions Provider"
  description                        = "Provider for GitHub Actions OIDC tokens"
  
  attribute_mapping = {
    "google.subject"             = "assertion.sub"
    "attribute.actor"            = "assertion.actor"
    "attribute.repository"       = "assertion.repository"
    "attribute.repository_owner" = "assertion.repository_owner"
  }
  
  attribute_condition = "assertion.repository == '${var.github_repository}'"
  
  oidc {
    issuer_uri = "https://token.actions.githubusercontent.com"
  }
}

# Service Account for GitHub Actions
resource "google_service_account" "github_actions" {
  count = var.github_repository != "" ? 1 : 0
  
  account_id   = "github-actions-sa"
  display_name = "GitHub Actions Service Account"
  description  = "Service account for GitHub Actions deployment"
}

# Grant necessary permissions to GitHub Actions Service Account
resource "google_project_iam_member" "github_actions_run_admin" {
  count = var.github_repository != "" ? 1 : 0
  
  project = var.project_id
  role    = "roles/run.admin"
  member  = "serviceAccount:${google_service_account.github_actions[0].email}"
}

resource "google_project_iam_member" "github_actions_artifact_registry_writer" {
  count = var.github_repository != "" ? 1 : 0
  
  project = var.project_id
  role    = "roles/artifactregistry.writer"
  member  = "serviceAccount:${google_service_account.github_actions[0].email}"
}

resource "google_project_iam_member" "github_actions_service_account_user" {
  count = var.github_repository != "" ? 1 : 0
  
  project = var.project_id
  role    = "roles/iam.serviceAccountUser"
  member  = "serviceAccount:${google_service_account.github_actions[0].email}"
}

resource "google_project_iam_member" "github_actions_storage_admin" {
  count = var.github_repository != "" ? 1 : 0
  
  project = var.project_id
  role    = "roles/storage.admin"
  member  = "serviceAccount:${google_service_account.github_actions[0].email}"
}

# Bind GitHub repository to Service Account for Workload Identity
resource "google_service_account_iam_member" "github_actions_workload_identity_user" {
  count = var.github_repository != "" ? 1 : 0
  
  service_account_id = google_service_account.github_actions[0].name
  role               = "roles/iam.workloadIdentityUser"
  member             = "principalSet://iam.googleapis.com/projects/${data.google_project.project.number}/locations/global/workloadIdentityPools/github-actions-pool/attribute.repository/${var.github_repository}"
  
  depends_on = [google_iam_workload_identity_pool.github_actions]
}

# Allow GitHub Actions service account to impersonate itself for token creation
resource "google_service_account_iam_member" "github_actions_token_creator" {
  count = var.github_repository != "" ? 1 : 0
  
  service_account_id = google_service_account.github_actions[0].name
  role               = "roles/iam.serviceAccountTokenCreator"
  member             = "serviceAccount:${google_service_account.github_actions[0].email}"
}

# Data source to get project number
data "google_project" "project" {
  project_id = var.project_id
}

# Enable Cloud Scheduler API
resource "google_project_service" "cloud_scheduler" {
  service = "cloudscheduler.googleapis.com"
}

# Create service account for Cloud Scheduler
resource "google_service_account" "scheduler" {
  account_id   = "chatnews-scheduler-${var.environment}"
  display_name = "ChatNews Scheduler Service Account"
  description  = "Service account for Cloud Scheduler to trigger article ingestion"
}

# Grant Cloud Scheduler service account permission to invoke Cloud Run
resource "google_project_iam_member" "scheduler_run_invoker" {
  project = var.project_id
  role    = "roles/run.invoker"
  member  = "serviceAccount:${google_service_account.scheduler.email}"
}

# Cloud Scheduler job for hourly article ingestion
resource "google_cloud_scheduler_job" "article_ingestion" {
  name             = "chatnews-ingest-${var.environment}"
  description      = "Hourly article ingestion from HackerNews"
  schedule         = "0 * * * *"  # Every hour at minute 0
  time_zone        = "UTC"
  region           = var.region
  attempt_deadline = "300s"       # 5 minute timeout
  
  retry_config {
    retry_count          = 3
    max_retry_duration   = "600s"  # 10 minutes max retry duration
    min_backoff_duration = "60s"   # 1 minute min backoff
    max_backoff_duration = "300s"  # 5 minutes max backoff
  }

  http_target {
    http_method = "POST"
    uri         = "${google_cloud_run_service.main.status[0].url}/ingest?limit=200"
    
    oidc_token {
      service_account_email = google_service_account.scheduler.email
      audience             = google_cloud_run_service.main.status[0].url
    }
    
    headers = {
      "Content-Type" = "application/json"
    }
  }

  depends_on = [
    google_project_service.cloud_scheduler,
    google_cloud_run_service.main
  ]
}

# Enable Cloud DNS API
resource "google_project_service" "dns" {
  service = "dns.googleapis.com"
}

# Get the existing DNS zone for mychatnews.com
data "google_dns_managed_zone" "main" {
  count = var.domain_name != "" ? 1 : 0
  name  = "mychatnews-com"
}

# Create CNAME record for custom domain
resource "google_dns_record_set" "main" {
  count = var.domain_name != "" ? 1 : 0
  
  name         = "${var.domain_name}."
  type         = "CNAME"
  ttl          = 300
  managed_zone = data.google_dns_managed_zone.main[0].name
  rrdatas      = [trimsuffix(trimprefix(google_cloud_run_service.main.status[0].url, "https://"), "/")]
  
  depends_on = [google_project_service.dns]
}

# Create domain mapping for Cloud Run
resource "google_cloud_run_domain_mapping" "main" {
  count = var.domain_name != "" ? 1 : 0
  
  location = var.region
  name     = var.domain_name
  
  metadata {
    namespace = var.project_id
  }
  
  spec {
    route_name = google_cloud_run_service.main.name
  }
}