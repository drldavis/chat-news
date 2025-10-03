# Terraform Guide for News Chat Project

This guide walks you through the Terraform setup for the News Chat project, explaining the structure, concepts, and common workflows.

## Table of Contents
- [Project Structure](#project-structure)
- [Key Concepts](#key-concepts)
- [Initial Setup](#initial-setup)
- [Common Workflows](#common-workflows)
- [Understanding Our Infrastructure](#understanding-our-infrastructure)
- [Environment Management](#environment-management)
- [Troubleshooting](#troubleshooting)

## Project Structure

```
terraform/
├── environments/           # Environment-specific configurations
│   ├── dev/               # Development environment
│   │   ├── main.tf        # Main configuration (calls modules)
│   │   ├── variables.tf   # Input variables for dev
│   │   ├── outputs.tf     # Output values from dev deployment
│   │   └── terraform.tfvars # Variable values (your settings)
│   └── prod/              # Production environment (similar structure)
├── modules/               # Reusable Terraform modules
│   └── app/               # Main application module
│       ├── main.tf        # All infrastructure resources
│       ├── variables.tf   # Module input variables
│       └── outputs.tf     # Module output values
└── README.md             # Basic setup instructions
```

## Key Concepts

### 1. **Environments vs Modules**
- **Environments** (`environments/dev/`, `environments/prod/`): Different deployments (dev, staging, prod)
- **Modules** (`modules/app/`): Reusable infrastructure templates

Think of modules as "blueprints" and environments as "instances" of those blueprints.

### 2. **State Management**
Your Terraform state is stored in Google Cloud Storage:
```hcl
backend "gcs" {
  bucket = "chatnews-terraform-state-dev"
  prefix = "terraform/state"
}
```
This means your infrastructure state is safely stored in the cloud and can be shared with team members.

### 3. **Input Variables vs Outputs**
- **Variables** (`variables.tf`): Configuration inputs (like function parameters)
- **Outputs** (`outputs.tf`): Values you want to extract after deployment (like return values)

## Initial Setup

### 1. **Prerequisites**
```bash
# Install Terraform
brew install terraform

# Authenticate with Google Cloud
gcloud auth login
gcloud auth application-default login

# Set your project
gcloud config set project chat-news-466102
```

### 2. **First Time Setup**
```bash
cd terraform/environments/dev
terraform init    # Downloads providers and sets up backend
```

### 3. **Configure Your Settings**
Edit `terraform.tfvars` with your specific values:
```hcl
project_id = "chat-news-466102"
region = "us-central1"
domain_name = "yourdomain.com"  # Optional
github_repository = "yourusername/yourrepo"
```

## Common Workflows

### 1. **Planning Changes** (Always do this first!)
```bash
cd terraform/environments/dev
terraform plan
```
This shows you what Terraform will do WITHOUT making changes. Always review this output!

### 2. **Applying Changes**
```bash
terraform apply
# Review the plan output
# Type "yes" to confirm
```

### 3. **Checking Current State**
```bash
terraform show           # Show current state
terraform output         # Show all outputs
terraform output db_host # Show specific output
```

### 4. **Destroying Resources** (⚠️ Dangerous!)
```bash
terraform destroy
# Only use this when you want to delete EVERYTHING
```

## Understanding Our Infrastructure

### What Gets Created

When you run `terraform apply`, here's what gets deployed:

#### 1. **Database Layer**
- **Cloud SQL PostgreSQL instance** (`chatnews-dev`)
- **Database** (`chatnews`) 
- **Database user** (`app_user`)
- **Connection security** (private IP, authorized networks)

#### 2. **Secret Management**
- **Google Secret Manager secrets** for:
  - Database credentials
  - API keys (OpenAI)
  - Firebase configuration

#### 3. **Application Layer**
- **Cloud Run service** (`chatnews-dev`)
- **Service account** with proper permissions
- **Artifact Registry** for Docker images
- **Public access** configuration

#### 4. **CI/CD Layer**
- **Workload Identity Federation** for GitHub Actions
- **Service account** for deployment
- **IAM permissions** for GitHub to deploy

#### 5. **Firebase Integration**
- **Firebase project** setup
- **Identity Platform** configuration
- **Authentication** domain
- **Authorized domains** managed via the module's `firebase_authorized_domains` variable (dev defaults to `localhost` for local testing)

### How Components Connect

```mermaid
graph TB
    GHA[GitHub Actions] --> |WIF Auth| GAR[Artifact Registry]
    GHA --> |Deploy| CR[Cloud Run]
    CR --> |Secrets| SM[Secret Manager]
    CR --> |Database| SQL[Cloud SQL]
    CR --> |Auth| FB[Firebase]
    U[Users] --> |HTTPS| CR
```

## Environment Management

### Dev vs Prod

The same module (`modules/app/`) is used for both environments, but with different configurations:

**Dev Environment:**
- Smaller database instance
- Development domain
- Less strict security
- Auto-scaling limits

**Prod Environment:**
- Larger, more reliable database
- Production domain
- Stricter security
- Higher auto-scaling limits

### Adding a New Environment

1. Copy `environments/dev/` to `environments/staging/`
2. Update `terraform.tfvars` with staging-specific values
3. Change the GCS bucket name in `main.tf` backend configuration
4. Run `terraform init` and `terraform apply`

## Common Tasks

### 1. **Adding Environment Variables to Cloud Run**

Add to `modules/app/main.tf` in the Cloud Run service:
```hcl
env {
  name  = "NEW_ENV_VAR"
  value = "some-value"
}
```

### 2. **Adding a New Secret**

Add to `modules/app/main.tf`:
```hcl
resource "google_secret_manager_secret" "my_new_secret" {
  secret_id = "my-new-secret"
  replication {
    auto {}
  }
}

resource "google_secret_manager_secret_version" "my_new_secret" {
  secret      = google_secret_manager_secret.my_new_secret.id
  secret_data = var.my_new_secret_value
}
```

Add the variable to `modules/app/variables.tf`:
```hcl
variable "my_new_secret_value" {
  description = "Value for my new secret"
  type        = string
  sensitive   = true
}
```

### 3. **Updating Database Configuration**

Database settings are in `modules/app/main.tf` under `google_sql_database_instance`:
```hcl
settings {
  tier              = "db-f1-micro"  # Change instance size
  availability_type = "ZONAL"       # or "REGIONAL" for HA
  disk_size         = 20            # GB
  
  backup_configuration {
    enabled    = true
    start_time = "03:00"  # UTC
  }
}
```

## Troubleshooting

### Common Issues

#### 1. **"Resource already exists" errors**
```bash
# Import existing resource
terraform import google_project_service.example projects/PROJECT_ID/services/SERVICE_NAME
```

#### 2. **State lock issues**
```bash
# If terraform gets stuck
terraform force-unlock LOCK_ID
```

#### 3. **Permission denied errors**
- Check `gcloud auth list`
- Ensure your account has proper IAM roles
- Try `gcloud auth application-default login`

#### 4. **Backend initialization issues**
```bash
# Re-initialize backend
terraform init -reconfigure
```

### Getting Help

#### 1. **Check Terraform docs**
```bash
terraform plan -help
terraform apply -help
```

#### 2. **Validate configuration**
```bash
terraform validate
terraform fmt  # Format code
```

#### 3. **Debug with logs**
```bash
export TF_LOG=DEBUG
terraform apply
```

## Best Practices

### 1. **Always Plan First**
Never run `terraform apply` without running `terraform plan` first.

### 2. **Use Version Control**
Always commit your `.tf` files to git. Never commit `terraform.tfvars` if it contains secrets.

### 3. **Environment Isolation**
Keep environments completely separate. Never share state files between environments.

### 4. **Backup Strategy**
Your state is in GCS, but consider:
- Regular backups of your bucket
- Versioning enabled on state bucket
- Multiple environments as natural backups

### 5. **Variable Management**
- Use `terraform.tfvars` for environment-specific values
- Use `variables.tf` for variable definitions
- Mark sensitive variables as `sensitive = true`

## Understanding Outputs

After `terraform apply`, you get output values. Here's what they mean:

```hcl
# Database connection info
database_host = "34.30.73.15:5432"           # IP:port to connect
database_name = "chatnews"                    # Database name
database_connection_name = "project:region:instance"  # For Cloud SQL proxy

# Application URLs
cloud_run_service_url = "https://chatnews-dev-xxx.run.app"  # Your app URL

# GitHub Actions secrets (for CI/CD)
github_actions_wif_provider = "projects/.../workloadIdentityPools/..."
github_actions_service_account = "github-actions-sa@project.iam.gserviceaccount.com"

# Configuration for your Go app
go_app_config = {
  gcp_project_id = "chat-news-466102"
  db_host = "34.30.73.15:5432"
  # ... other config values
}
```

## Next Steps

1. **Explore the Code**: Look through `modules/app/main.tf` to see what resources are created
2. **Make Small Changes**: Try updating a Cloud Run environment variable
3. **Add Monitoring**: Consider adding Cloud Monitoring resources
4. **Security Review**: Review IAM permissions and network security
5. **Cost Optimization**: Monitor usage and adjust resource sizes

Remember: Terraform is infrastructure as code. Treat it like any other code - review changes, test in dev first, and keep it version controlled!
