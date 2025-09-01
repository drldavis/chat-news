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

output "firebase_config" {
  description = "Complete Firebase configuration for frontend"
  value = {
    apiKey            = data.google_firebase_web_app_config.default.api_key
    authDomain        = "${var.project_id}.firebaseapp.com"
    projectId         = var.project_id
    storageBucket     = "${var.project_id}.appspot.com"
    messagingSenderId = data.google_firebase_web_app_config.default.messaging_sender_id
    appId             = google_firebase_web_app.default.app_id
  }
  sensitive = true
}

output "firebase_api_key" {
  description = "Firebase Web API key"
  value       = data.google_firebase_web_app_config.default.api_key
  sensitive   = true
}

output "firebase_app_id" {
  description = "Firebase App ID"
  value       = google_firebase_web_app.default.app_id
  sensitive   = true
}

output "firebase_messaging_sender_id" {
  description = "Firebase Messaging Sender ID"
  value       = data.google_firebase_web_app_config.default.messaging_sender_id
  sensitive   = true
}

# Secret Manager outputs
# Note: Secrets are now managed manually outside of Terraform for security

# Cloud Run outputs
output "cloud_run_service_url" {
  description = "The URL of the deployed Cloud Run service"
  value       = google_cloud_run_service.main.status[0].url
}

output "cloud_run_service_name" {
  description = "The name of the Cloud Run service"
  value       = google_cloud_run_service.main.name
}

output "domain_mapping_status" {
  description = "The status of the domain mapping (if configured)"
  value = length(google_cloud_run_domain_mapping.main) > 0 ? {
    domain_name = google_cloud_run_domain_mapping.main[0].name
    status      = google_cloud_run_domain_mapping.main[0].status
    dns_records = google_cloud_run_domain_mapping.main[0].status[0].resource_records
  } : null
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

output "frontend_config_updated" {
  description = "Indicates that frontend configuration has been updated"
  value       = "Frontend configuration updated in frontend-nextjs/.env.local for ${var.environment} environment"
  depends_on  = [null_resource.update_frontend_config]
}