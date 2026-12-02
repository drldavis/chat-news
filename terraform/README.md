# ChatNews Terraform Infrastructure

This directory contains the Terraform configuration for deploying ChatNews infrastructure to Google Cloud Platform (GCP).

## 🏗️ Structure

```
terraform/
├── modules/
│   └── app/              # Shared application module
│       ├── main.tf       # Core infrastructure resources
│       ├── variables.tf  # Module input variables
│       └── outputs.tf    # Module outputs
├── environments/
│   ├── dev/              # Development environment
│   │   ├── main.tf       # Dev-specific configuration
│   │   ├── variables.tf  # Dev variables
│   │   ├── outputs.tf    # Dev outputs
│   │   └── terraform.tfvars  # Dev values (not in git)
│   └── prod/             # Production environment
│       ├── main.tf       # Prod-specific configuration
│       ├── variables.tf  # Prod variables
│       ├── outputs.tf    # Prod outputs
│       └── terraform.tfvars.example  # Template for prod values
└── README.md             # This file
```

## 🚀 Quick Start

### Prerequisites

1. **Install Terraform**: Download from [terraform.io](https://terraform.io/downloads.html)
2. **Install Google Cloud SDK**: Follow [cloud.google.com/sdk/docs/install](https://cloud.google.com/sdk/docs/install)
3. **Authenticate with GCP**:
   ```bash
   gcloud auth login
   gcloud auth application-default login
   ```

### Deploy Development Environment

1. **Navigate to dev environment**:
   ```bash
   cd terraform/environments/dev
   ```

2. **Initialize Terraform**:
   ```bash
   terraform init
   ```

3. **Review and modify** `terraform.tfvars` with your project details

4. **Plan the deployment**:
   ```bash
   terraform plan
   ```

5. **Apply the configuration**:
   ```bash
   terraform apply
   ```

### Deploy Production Environment

1. **Navigate to prod environment**:
   ```bash
   cd terraform/environments/prod
   ```

2. **Create your tfvars file**:
   ```bash
   cp terraform.tfvars.example terraform.tfvars
   # Edit terraform.tfvars with your production values
   ```

3. **Initialize Terraform**:
   ```bash
   terraform init
   ```

4. **Plan and apply**:
   ```bash
   terraform plan
   terraform apply
   ```

## 🔧 Configuration

### Required Variables

- `project_id`: Your GCP project ID
- `region`: GCP region (default: us-central1)
- `db_name`: Database name (default: chatnews)
- `db_username`: Database username (default: app_user)

### Optional Variables

- `domain_name`: Your custom domain
- `google_client_id/secret`: Google OAuth credentials
- `apple_client_id/secret`: Apple OAuth credentials  
- `github_client_id/secret`: GitHub OAuth credentials

## 📦 Resources Created

### Core Infrastructure
- **Firebase Project**: Authentication and project configuration
- **Cloud SQL**: PostgreSQL database with automatic backups
- **Secret Manager**: Secure storage for database credentials
- **Identity Platform**: OAuth provider configurations

### Security Features
- Database credentials stored in Secret Manager
- Environment isolation with separate state files
- Deletion protection enabled for production database
- Automatic backups with point-in-time recovery (prod)

## 🗂️ State Management

Each environment uses separate GCS buckets for state storage:
- Dev: `chatnews-terraform-state-dev`
- Prod: `chatnews-terraform-state-prod`

**Note**: You'll need to create these buckets manually before running `terraform init`.

## 🔐 Security Best Practices

1. **Never commit** `terraform.tfvars` files
2. **Use separate GCP projects** for dev and prod
3. **Enable deletion protection** for production databases
4. **Store sensitive values** in Secret Manager
5. **Review plans carefully** before applying

## 🔑 Stripe Secret Manager Setup

- Create three plain-text secrets per environment for your Stripe credentials:
  - Secret key (e.g., `stripe-secret-key-dev` / `stripe-secret-key-prod`)
  - Publishable key (e.g., `stripe-publishable-key-dev` / `stripe-publishable-key-prod`)
  - Webhook signing secret (e.g., `stripe-webhook-signing-secret-dev` / `stripe-webhook-signing-secret-prod`)
- Wire the secret names into the corresponding `config.<env>.json` fields (`secret_key_name`, `publishable_key_name`, `webhook_signing_secret_name`).
- Grant the Cloud Run and GitHub Actions service accounts `roles/secretmanager.secretAccessor` so deployments can read the Stripe configuration during startup.

## 📋 Common Commands

```bash
# Initialize environment
terraform init

# View current state
terraform show

# Plan changes
terraform plan

# Apply changes
terraform apply

# Destroy resources (be careful!)
terraform destroy

# Format code
terraform fmt -recursive

# Validate configuration
terraform validate
```

## 🆘 Troubleshooting

### State Bucket Not Found
Create the GCS bucket for your environment:
```bash
gsutil mb gs://chatnews-terraform-state-dev
gsutil mb gs://chatnews-terraform-state-prod
```

### API Not Enabled
Some APIs may need manual enabling:
```bash
gcloud services enable identitytoolkit.googleapis.com
gcloud services enable sqladmin.googleapis.com
gcloud services enable run.googleapis.com
gcloud services enable secretmanager.googleapis.com
```

### Permission Issues
Ensure your account has the necessary IAM roles:
- Project Editor or Owner
- Firebase Admin
- Secret Manager Admin

## 🔄 Migration from Old Structure

If migrating from the old single `main.tf` approach:

1. **Export existing state** (if any):
   ```bash
   terraform state pull > terraform.tfstate.backup
   ```

2. **Follow the Quick Start** for your target environment

3. **Import existing resources** if needed:
   ```bash
   terraform import module.app.google_project_service.firebase_auth projects/PROJECT_ID/services/identitytoolkit.googleapis.com
   ```

## 📞 Support

For issues or questions:
1. Check the troubleshooting section above
2. Review Terraform and GCP documentation
3. Create an issue in the project repository

## Private OAuth configuration

The checked-in variable files contain public configuration only. Before planning
or applying an environment that uses Google sign-in, supply its client secret
through `TF_VAR_google_client_secret` from your private secret store. Use a separate
secret for each environment. Never put a client secret in a tracked `.tfvars` file.
Terraform state can also contain secrets; keep remote state access restricted and
never commit local state, plan files, or private variable overrides.
