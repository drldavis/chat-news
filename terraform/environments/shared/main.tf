terraform {
  required_version = ">= 1.0"

  backend "gcs" {
    bucket = "chatnews-terraform-state-shared"
    prefix = "terraform/state/shared"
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

provider "google" {
  alias                 = "dev"
  project               = var.dev_project_id
  region                = var.region
  billing_project       = var.dev_project_id
  user_project_override = true
}

provider "google-beta" {
  alias                 = "dev"
  project               = var.dev_project_id
  region                = var.region
  billing_project       = var.dev_project_id
  user_project_override = true
}

locals {
  required_services = [
    "iamcredentials.googleapis.com",
    "sts.googleapis.com"
  ]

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

resource "google_project_service" "core" {
  for_each           = toset(local.required_services)
  project            = var.project_id
  service            = each.value
  disable_on_destroy = false
}

resource "google_storage_bucket" "topics" {
  name     = var.topics_bucket_name
  location = "US"
  project  = var.project_id

  versioning {
    enabled = true
  }

  lifecycle_rule {
    condition {
      num_newer_versions = 5
    }
    action {
      type = "Delete"
    }
  }

  lifecycle {
    prevent_destroy = true
  }
}

resource "google_storage_bucket_iam_member" "topics_dev_github_actions" {
  bucket = google_storage_bucket.topics.name
  role   = "roles/storage.objectViewer"
  member = "serviceAccount:github-actions-sa@${var.dev_project_id}.iam.gserviceaccount.com"
}

resource "google_cloud_run_domain_mapping" "prod" {
  provider = google-beta
  count    = var.prod_domain_name != "" ? 1 : 0
  name     = var.prod_domain_name
  location = var.region

  metadata {
    namespace = var.project_id
  }

  spec {
    route_name = "chatnews-prod"
  }
}

resource "google_dns_record_set" "prod_domain_apex_a" {
  count        = var.prod_domain_name != "" ? 1 : 0
  name         = "${var.prod_domain_name}."
  managed_zone = "mychatnews-com"
  project      = var.project_id
  ttl          = 300
  type         = "A"
  rrdatas      = local.cloud_run_apex_ipv4

  depends_on = [google_cloud_run_domain_mapping.prod]
}

resource "google_dns_record_set" "prod_domain_apex_aaaa" {
  count        = var.prod_domain_name != "" ? 1 : 0
  name         = "${var.prod_domain_name}."
  managed_zone = "mychatnews-com"
  project      = var.project_id
  ttl          = 300
  type         = "AAAA"
  rrdatas      = local.cloud_run_apex_ipv6

  depends_on = [google_cloud_run_domain_mapping.prod]
}

resource "google_cloud_run_domain_mapping" "dev" {
  provider = google-beta.dev
  count    = var.dev_domain_name != "" ? 1 : 0
  name     = var.dev_domain_name
  location = var.region

  metadata {
    namespace = var.dev_project_id
  }

  spec {
    route_name = "chatnews-dev"
  }
}

resource "google_dns_record_set" "dev_domain" {
  count        = var.dev_domain_name != "" && can(regex("^[^.]+\\.mychatnews\\.com$", var.dev_domain_name)) ? 1 : 0
  name         = "${var.dev_domain_name}."
  managed_zone = "mychatnews-com"
  project      = var.project_id
  ttl          = 300
  type         = "CNAME"
  rrdatas      = ["ghs.googlehosted.com."]

  depends_on = [google_cloud_run_domain_mapping.dev]
}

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

data "google_project" "project" {
  project_id = var.project_id
}
