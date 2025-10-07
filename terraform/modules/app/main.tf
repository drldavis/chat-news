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

# Enable required project services for this environment
locals {
  required_services = [
    "firebase.googleapis.com",
    "identitytoolkit.googleapis.com",
    "sqladmin.googleapis.com",
    "run.googleapis.com",
    "domains.googleapis.com",
    "dns.googleapis.com",
    "secretmanager.googleapis.com",
    "storage.googleapis.com",
    "artifactregistry.googleapis.com",
    "iam.googleapis.com",
    "iamcredentials.googleapis.com",
    "sts.googleapis.com",
    "cloudscheduler.googleapis.com"
  ]
}

resource "google_project_service" "core" {
  for_each           = toset(local.required_services)
  project            = var.project_id
  service            = each.value
  disable_on_destroy = false
}

# Firebase project configuration
resource "google_firebase_project" "default" {
  provider = google-beta
  project  = var.project_id

  depends_on = [google_project_service.core["identitytoolkit.googleapis.com"]]
}

# Firebase Authentication configuration per environment
resource "google_identity_platform_config" "auth" {
  project = var.project_id

  authorized_domains = distinct(
    concat([
      "${var.project_id}.firebaseapp.com"
    ], compact(var.firebase_authorized_domains))
  )

  sign_in {
    allow_duplicate_emails = false

    email {
      enabled           = true
      password_required = true
    }

    phone_number {
      enabled = true
    }

    anonymous {
      enabled = true
    }
  }

  depends_on = [google_firebase_project.default]
}

# Configure OAuth providers if credentials are provided
resource "google_identity_platform_oauth_idp_config" "google_oauth" {
  project      = var.project_id
  name         = "oidc.google"
  display_name = "Google"
  enabled      = var.google_client_id != ""
  issuer       = "https://accounts.google.com"

  client_id     = var.google_client_id
  client_secret = var.google_client_secret

  depends_on = [google_identity_platform_config.auth]

  count = var.google_client_id != "" ? 1 : 0
}

resource "google_identity_platform_oauth_idp_config" "apple_oauth" {
  project      = var.project_id
  name         = "oidc.apple"
  display_name = "Apple"
  enabled      = var.apple_client_id != ""
  issuer       = "https://appleid.apple.com"

  client_id     = var.apple_client_id
  client_secret = var.apple_client_secret

  depends_on = [google_identity_platform_config.auth]

  count = var.apple_client_id != "" ? 1 : 0
}

resource "google_identity_platform_oauth_idp_config" "github_oauth" {
  project      = var.project_id
  name         = "oidc.github"
  display_name = "GitHub"
  enabled      = var.github_client_id != ""
  issuer       = "https://github.com"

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

    disk_type       = "PD_SSD"
    disk_size       = var.environment == "prod" ? 20 : 10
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

      dynamic "authorized_networks" {
        for_each = var.db_authorized_networks
        content {
          name  = authorized_networks.value.name
          value = authorized_networks.value.cidr
        }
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

# Firebase Web App for client configuration
resource "google_firebase_web_app" "default" {
  provider     = google-beta
  project      = var.project_id
  display_name = "ChatNews ${title(var.environment)}"

  depends_on = [google_firebase_project.default]
}

# Firebase Web App configuration (contains API key)
data "google_firebase_web_app_config" "default" {
  provider   = google-beta
  project    = var.project_id
  web_app_id = google_firebase_web_app.default.app_id
}

# Note: Secrets are managed manually outside of CI/CD for security
# Database credentials are handled by the application via environment variables
# API keys (OpenAI, Firebase) are stored in Secret Manager manually


# Create Artifact Registry repository for Docker images
resource "google_artifact_registry_repository" "main" {
  location      = var.region
  repository_id = "chatnews-${var.environment}"
  description   = "Docker repository for ChatNews ${var.environment} environment"
  format        = "DOCKER"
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
            cpu    = "2000m" # Increase CPU for Playwright rendering
            memory = "2Gi"   # Increase memory for Chromium browser
          }
        }
      }

      service_account_name = google_service_account.cloud_run.email
    }

    metadata {
      annotations = {
        "autoscaling.knative.dev/maxScale"      = "10"
        "run.googleapis.com/cloudsql-instances" = google_sql_database_instance.main.connection_name
      }
    }
  }

  traffic {
    percent         = 100
    latest_revision = true
  }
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

# Custom domain mapping for Cloud Run service
resource "google_cloud_run_domain_mapping" "main" {
  count    = (var.domain_name != "" && var.manage_custom_domain) ? 1 : 0
  name     = var.domain_name
  location = var.region

  metadata {
    namespace = var.project_id
  }

  spec {
    route_name = google_cloud_run_service.main.name
  }

  depends_on = [google_cloud_run_service.main]
}

# DNS records for custom domains
locals {
  domain_is_subdomain = var.domain_name != "" && var.manage_custom_domain && can(regex("^[^.]+\\.mychatnews\\.com$", var.domain_name))
  domain_is_apex      = var.domain_name != "" && var.manage_custom_domain && !local.domain_is_subdomain
  cloud_run_apex_ipv4 = [
    "216.239.32.21",
    "216.239.34.21",
    "216.239.36.21",
    "216.239.38.21"
  ]
  cloud_run_apex_ipv6 = [
    "2001:4860:4802:32::15",
    "2001:4860:4802:34::15",
    "2001:4860:4802:36::15",
    "2001:4860:4802:38::15"
  ]
}

resource "google_dns_record_set" "domain_mapping" {
  count = local.domain_is_subdomain ? 1 : 0

  name         = "${var.domain_name}."
  managed_zone = "mychatnews-com"
  type         = "CNAME"
  ttl          = 300
  rrdatas      = ["ghs.googlehosted.com."]

  depends_on = [google_cloud_run_domain_mapping.main]
}

resource "google_dns_record_set" "domain_mapping_apex_a" {
  count = local.domain_is_apex ? 1 : 0

  name         = "${var.domain_name}."
  managed_zone = "mychatnews-com"
  type         = "A"
  ttl          = 300
  rrdatas      = local.cloud_run_apex_ipv4

  depends_on = [google_cloud_run_domain_mapping.main]
}

resource "google_dns_record_set" "domain_mapping_apex_aaaa" {
  count = local.domain_is_apex ? 1 : 0

  name         = "${var.domain_name}."
  managed_zone = "mychatnews-com"
  type         = "AAAA"
  ttl          = 300
  rrdatas      = local.cloud_run_apex_ipv6

  depends_on = [google_cloud_run_domain_mapping.main]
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

# Cloud Scheduler job for article ingestion
resource "google_cloud_scheduler_job" "article_ingestion" {
  name             = "chatnews-ingest-${var.environment}"
  description      = "Article ingestion from HackerNews"
  schedule         = var.ingestion_schedule
  time_zone        = "UTC"
  region           = var.region
  attempt_deadline = "300s" # 5 minute timeout

  retry_config {
    retry_count          = 3
    max_retry_duration   = "600s" # 10 minutes max retry duration
    min_backoff_duration = "60s"  # 1 minute min backoff
    max_backoff_duration = "300s" # 5 minutes max backoff
  }

  http_target {
    http_method = "POST"
    uri         = "${google_cloud_run_service.main.status[0].url}/api/ingest?limit=200"

    oidc_token {
      service_account_email = google_service_account.scheduler.email
      audience              = google_cloud_run_service.main.status[0].url
    }

    headers = {
      "Content-Type" = "application/json"
    }
  }

  depends_on = [
    google_service_account.scheduler,
    google_cloud_run_service.main
  ]
}

# Automatically update frontend configuration when Firebase resources change
resource "null_resource" "update_frontend_config" {
  # Trigger only when Firebase configuration actually changes
  triggers = {
    config_hash = sha256(join("", [
      data.google_firebase_web_app_config.default.api_key,
      "${var.project_id}.firebaseapp.com",
      var.environment
    ]))
  }

  # Run the frontend setup script after Terraform changes
  provisioner "local-exec" {
    # Navigate to project root (two levels up from terraform/modules/app)
    working_dir = "../../.."
    environment = {
      FIREBASE_API_KEY     = data.google_firebase_web_app_config.default.api_key
      FIREBASE_AUTH_DOMAIN = "${var.project_id}.firebaseapp.com"
    }

    command = "./scripts/setup-frontend-env.sh ${var.environment}${var.environment == "dev" ? " && ./scripts/setup-frontend-env.sh local" : ""}"
  }

  # Only run this after Firebase resources are created
  depends_on = [
    google_firebase_web_app.default,
    data.google_firebase_web_app_config.default
  ]
}
