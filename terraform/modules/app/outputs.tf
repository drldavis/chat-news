output "project_id" {
  description = "The GCP project ID"
  value       = var.project_id
}

output "region" {
  description = "The GCP region"
  value       = var.region
}

output "environment" {
  description = "The environment name"
  value       = var.environment
}

# Database outputs
output "database_instance_name" {
  description = "The name of the Cloud SQL instance"
  value       = google_sql_database_instance.main.name
}

output "database_connection_name" {
  description = "The connection name of the Cloud SQL instance"
  value       = google_sql_database_instance.main.connection_name
}

output "database_private_ip" {
  description = "The private IP address of the Cloud SQL instance"
  value       = google_sql_database_instance.main.private_ip_address
}

output "database_public_ip" {
  description = "The public IP address of the Cloud SQL instance"
  value       = google_sql_database_instance.main.public_ip_address
}

output "database_name" {
  description = "The name of the database"
  value       = google_sql_database.main.name
}

output "database_username" {
  description = "The database username"
  value       = var.db_username
}

# Firebase outputs
output "firebase_project_id" {
  description = "The Firebase project ID"
  value       = google_firebase_project.default.project
}

output "firebase_auth_domain" {
  description = "The Firebase auth domain"
  value       = "${var.project_id}.firebaseapp.com"
}

# Secret Manager outputs
output "db_username_secret_name" {
  description = "The name of the database username secret"
  value       = google_secret_manager_secret.db_username.secret_id
}

output "db_password_secret_name" {
  description = "The name of the database password secret"
  value       = google_secret_manager_secret.db_password.secret_id
}

# API Key secret outputs
output "openai_api_key_secret_name" {
  description = "The name of the OpenAI API key secret"
  value       = google_secret_manager_secret.openai_api_key.secret_id
}


output "firebase_api_key_secret_name" {
  description = "The name of the Firebase API key secret"
  value       = google_secret_manager_secret.firebase_api_key.secret_id
}

output "firebase_auth_domain_secret_name" {
  description = "The name of the Firebase auth domain secret"
  value       = google_secret_manager_secret.firebase_auth_domain.secret_id
}

output "jwt_secret_name" {
  description = "The name of the JWT secret"
  value       = google_secret_manager_secret.jwt_secret.secret_id
}

# Cloud Run outputs
output "cloud_run_service_url" {
  description = "The URL of the deployed Cloud Run service"
  value       = google_cloud_run_service.main.status[0].url
}

output "cloud_run_service_name" {
  description = "The name of the Cloud Run service"
  value       = google_cloud_run_service.main.name
}

# Artifact Registry outputs
output "docker_repository_url" {
  description = "The URL of the Docker repository"
  value       = "${var.region}-docker.pkg.dev/${var.project_id}/${google_artifact_registry_repository.main.repository_id}"
}

# GitHub Actions Workload Identity Federation outputs
output "github_actions_wif_provider" {
  description = "The Workload Identity Federation provider for GitHub Actions (use as WIF_PROVIDER secret)"
  value       = var.github_repository != "" ? google_iam_workload_identity_pool_provider.github_actions[0].name : null
}

output "github_actions_service_account" {
  description = "The service account email for GitHub Actions (use as WIF_SERVICE_ACCOUNT secret)"
  value       = var.github_repository != "" ? google_service_account.github_actions[0].email : null
}

# Cloud Scheduler outputs
output "scheduler_job_name" {
  description = "The name of the Cloud Scheduler job for article ingestion"
  value       = google_cloud_scheduler_job.article_ingestion.name
}

output "scheduler_service_account_email" {
  description = "The service account email for Cloud Scheduler"
  value       = google_service_account.scheduler.email
}

output "ingestion_schedule" {
  description = "The cron schedule for article ingestion"
  value       = google_cloud_scheduler_job.article_ingestion.schedule
}