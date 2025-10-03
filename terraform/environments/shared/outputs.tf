output "topics_bucket_name" {
  description = "Shared topics bucket name"
  value       = google_storage_bucket.topics.name
}

output "github_actions_wif_provider" {
  description = "GitHub Actions Workload Identity Federation provider"
  value       = var.github_repository != "" ? google_iam_workload_identity_pool_provider.github_actions[0].name : null
}

output "github_actions_wif_principal" {
  description = "Principal set string for GitHub Actions Workload Identity Federation"
  value       = var.github_repository != "" ? "principalSet://iam.googleapis.com/projects/${data.google_project.project.number}/locations/global/workloadIdentityPools/github-actions-pool/attribute.repository/${var.github_repository}" : null
}

output "github_repository" {
  description = "GitHub repository configured for Workload Identity Federation"
  value       = var.github_repository != "" ? var.github_repository : null
}
