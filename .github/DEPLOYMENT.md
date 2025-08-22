# Secure Deployment Strategy

This project uses **separate workflows** for each environment, following industry best practices for security and clarity.

## 🔧 Development Deployment (Automatic)

**Workflow**: `deploy-dev.yml`  
**Triggers**: Push to `main` branch  
**Permissions**: Minimal (only application deployment)

### What it does:
- ✅ Builds and tests code
- ✅ Builds Docker images 
- ✅ Deploys to dev Cloud Run service
- ✅ Runs health checks

## 🚀 Production Deployment (Controlled)

**Workflow**: `deploy-prod.yml`  
**Triggers**: GitHub releases OR manual with confirmation  
**Permissions**: Minimal (only application deployment)

### What it does:
- ✅ Builds and tests code
- ✅ Builds Docker images 
- ✅ Deploys to existing Cloud Run service
- ✅ Runs health checks

### What it DOESN'T do:
- ❌ Create/modify infrastructure
- ❌ Change IAM permissions
- ❌ Modify databases schemas
- ❌ Create new services

## 🏗️ Infrastructure Deployment (Local/Manual)

**Method**: Local Terraform execution  
**Location**: `terraform/environments/dev/` or `terraform/environments/prod/`  
**Permissions**: Uses your personal GCP credentials

### How to deploy infrastructure:
```bash
# For dev environment
cd terraform/environments/dev
terraform init -backend-config="bucket=chatnews-terraform-state-dev"
terraform plan -var-file=terraform.tfvars
terraform apply -var-file=terraform.tfvars

# For prod environment  
cd terraform/environments/prod
terraform init -backend-config="bucket=chatnews-terraform-state-prod"
terraform plan -var-file=terraform.tfvars
terraform apply -var-file=terraform.tfvars
```

### When to run:
- Adding new services or resources
- Modifying IAM permissions  
- Database schema changes
- DNS configuration updates
- Major infrastructure changes

**Note**: The `deploy-infrastructure.yml` workflow exists but is currently disabled due to permission restrictions. Manual execution is more secure for infrastructure changes.

## 🚀 Deployment Workflow

### Normal Development:
1. **Code changes** → Push to `main` → Automatic application deployment
2. **Infrastructure changes** → Manual infrastructure deployment → Then code deployment

### Setting up new environments:
1. Run infrastructure pipeline manually for the environment
2. Application pipeline will work automatically afterward

## 🔐 Security Benefits

### Principle of Least Privilege:
- **Application CI/CD**: Only permissions needed to deploy code
- **Infrastructure CI/CD**: High permissions but manually controlled

### Reduced Attack Surface:
- Most deployments use minimal permissions
- Infrastructure changes require human oversight
- No automatic infrastructure modifications

### Audit Trail:
- Infrastructure changes are explicit and logged
- Manual approval creates accountability
- Separation makes it easier to track what changed

## 📝 Required GitHub Secrets

- `WIF_PROVIDER`: Workload Identity Federation provider
- `WIF_SERVICE_ACCOUNT`: Service account for application deployment

## ⚙️ GitHub Actions Service Account Permissions

The service account used by the application CI/CD pipeline has minimal permissions:

- `roles/run.admin` - Deploy to Cloud Run
- `roles/artifactregistry.writer` - Push Docker images
- `roles/storage.admin` - Manage build artifacts

**Note**: Infrastructure deployment uses a separate service account with higher permissions, but only runs manually.