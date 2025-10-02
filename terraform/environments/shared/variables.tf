variable "project_id" {
  description = "GCP project ID"
  type        = string
}

variable "region" {
  description = "Default region for shared resources"
  type        = string
  default     = "us-central1"
}

variable "topics_bucket_name" {
  description = "Name for the shared topics bucket"
  type        = string
  default     = "chatnews-topics"
}

variable "github_repository" {
  description = "GitHub repository (owner/repo) used for CI deployments"
  type        = string
  default     = ""
}

variable "dev_project_id" {
  description = "Development GCP project ID for cross-project IAM grants"
  type        = string
}

variable "prod_domain_name" {
  description = "Primary custom domain mapped to the production Cloud Run service (optional)"
  type        = string
  default     = ""
}

variable "dev_domain_name" {
  description = "Custom domain mapped to the development Cloud Run service (optional)"
  type        = string
  default     = ""
}
