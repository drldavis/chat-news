# Pass through outputs from the app module
output "project_id" {
  description = "The GCP project ID"
  value       = module.app.project_id
}

output "region" {
  description = "The GCP region"
  value       = module.app.region
}

output "environment" {
  description = "The environment name"
  value       = module.app.environment
}

# Database outputs
output "database_instance_name" {
  description = "The name of the Cloud SQL instance"
  value       = module.app.database_instance_name
}

output "database_connection_name" {
  description = "The connection name of the Cloud SQL instance"
  value       = module.app.database_connection_name
}

output "database_host" {
  description = "Database host (public IP:port)"
  value       = "${module.app.database_public_ip}:5432"
}

output "database_name" {
  description = "The name of the database"
  value       = module.app.database_name
}

output "database_username" {
  description = "The database username"
  value       = module.app.database_username
  sensitive   = true
}

# Firebase outputs
output "firebase_project_id" {
  description = "The Firebase project ID"
  value       = module.app.firebase_project_id
}

output "firebase_auth_domain" {
  description = "The Firebase auth domain"
  value       = module.app.firebase_auth_domain
}

# Firebase outputs (sensitive)
output "firebase_api_key" {
  description = "Firebase Web API key"
  value       = module.app.firebase_api_key
  sensitive   = true
}

output "firebase_app_id" {
  description = "Firebase App ID"
  value       = module.app.firebase_app_id
  sensitive   = true
}

output "firebase_messaging_sender_id" {
  description = "Firebase Messaging Sender ID"
  value       = module.app.firebase_messaging_sender_id
  sensitive   = true
}

output "firebase_config" {
  description = "Complete Firebase configuration for frontend"
  value       = module.app.firebase_config
  sensitive   = true
}

# Secret Manager outputs
output "db_username_secret_name" {
  description = "The name of the database username secret"
  value       = module.app.db_username_secret_name
}

output "db_password_secret_name" {
  description = "The name of the database password secret"
  value       = module.app.db_password_secret_name
}

# Configuration outputs for the Go application
output "go_app_config" {
  description = "Configuration values for the Go application"
  value = {
    gcp_project_id       = module.app.project_id
    db_host              = "${module.app.database_public_ip}:5432"
    db_name              = module.app.database_name
    firebase_auth_domain = module.app.firebase_auth_domain
  }
}

# Cloud Run outputs
output "cloud_run_service_url" {
  description = "The URL of the deployed Cloud Run service"
  value       = module.app.cloud_run_service_url
}

output "cloud_run_service_name" {
  description = "The name of the Cloud Run service"
  value       = module.app.cloud_run_service_name
}

output "domain_mapping_status" {
  description = "Domain mapping configuration and DNS setup instructions"
  value       = module.app.domain_mapping_status
}

# GitHub Actions CI/CD outputs
output "github_actions_wif_provider" {
  description = "Workload Identity Federation provider for GitHub Actions (add as WIF_PROVIDER secret)"
  value       = module.app.github_actions_wif_provider
}

output "github_actions_service_account" {
  description = "Service account email for GitHub Actions (add as WIF_SERVICE_ACCOUNT secret)"
  value       = module.app.github_actions_service_account
}
