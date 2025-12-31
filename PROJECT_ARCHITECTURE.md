# Go Web Application Architecture Guide

This document describes the architecture and structure used in this news chat application, which can serve as a template for future Go-based web services.

## Overall Architecture

**3-Layer Architecture with Dependency Injection:**
```
Handler Layer → Service Layer → Store Layer
     ↓              ↓              ↓
HTTP Routing   Business Logic   Data Access
```

**External Dependencies:**
```
Connection Layer: External API calls (OpenAI, etc.)
Config Layer: Configuration management with secret loading
Middleware Layer: Authentication, recovery, logging
```

## Directory Structure

```
project-root/
├── main.go                    # Application entry point
├── go.mod, go.sum            # Go modules
├── Dockerfile                # Multi-stage container build
├── config/
│   └── config.go             # Configuration struct and loading
├── handler/                  # HTTP request handlers
│   ├── health.go
│   ├── auth.go
│   └── user.go
├── service/                  # Business logic layer
│   ├── health.go
│   ├── user.go
│   └── [domain].go
├── store/                    # Data access layer
│   ├── health.go
│   ├── user.go
│   └── [domain].go
├── middleware/               # HTTP middleware
│   ├── auth.go
│   └── recover.go
├── types/                    # Shared data structures
│   └── user.go
├── connection/              # External API clients
│   └── [service].go
├── migrations/              # Database migrations
│   ├── 000001_initial_schema.up.sql
│   └── 000001_initial_schema.down.sql
├── frontend/                # Vite + React Router app (built assets served from ./frontend/dist)
├── config.dev.json         # Development configuration
├── config.local.json       # Local development configuration
├── terraform/              # Infrastructure as Code
│   ├── modules/
│   │   └── app/            # Reusable application module
│   └── environments/
│       ├── dev/            # Development environment
│       └── prod/           # Production environment
├── .github/
│   └── workflows/
│       └── deploy.yml      # CI/CD pipeline
└── specs/                  # Documentation and specifications
    ├── v0.md
    ├── v1.md
    └── v2.md
```

## Layer Responsibilities

### Handler Layer (`handler/`)
- **Purpose**: HTTP request/response handling and routing
- **Dependencies**: Services only (never stores directly)
- **Responsibilities**:
  - Request validation and parsing
  - Response formatting (JSON)
  - HTTP status codes
  - Route parameter extraction
- **Pattern**: Each domain gets its own handler file

### Service Layer (`service/`)
- **Purpose**: Business logic and orchestration
- **Dependencies**: Stores and external connections
- **Responsibilities**:
  - Business rule validation
  - Data transformation
  - External API coordination
  - Transaction management
  - Error handling and logging
- **Pattern**: Each domain gets its own service file

### Store Layer (`store/`)
- **Purpose**: Data persistence and retrieval
- **Dependencies**: Database only
- **Responsibilities**:
  - SQL queries and database operations
  - Data mapping (DB ↔ Go structs)
  - Query optimization
  - Database-specific error handling
- **Pattern**: Each domain gets its own store file

### Middleware Layer (`middleware/`)
- **Purpose**: Cross-cutting concerns
- **Common Middleware**:
  - Authentication (Firebase token validation)
  - Request recovery (panic handling)
  - Logging and metrics
  - CORS handling
  - Rate limiting

### Connection Layer (`connection/`)
- **Purpose**: External service integration
- **Responsibilities**:
  - HTTP client management
  - API authentication
  - Request/response transformation
- **Pattern**: One file per external service

## Configuration Management

### Multi-Environment Config
```go
type Config struct {
    // Server
    Port           string   `json:"port"`
    Local          bool     `json:"local"`
    Environment    string   `json:"environment"`
    AllowedOrigins []string `json:"allowed_origins"`
    DisableSignup  bool     `json:"disable_signup"`
    AppBaseURL     string   `json:"app_base_url"`

    // Database
    DBHost               string `json:"db_host"`
    DBInstanceConnection string `json:"db_instance_connection"`
    DBName               string `json:"db_name"`
    DBUsernameSecret     string `json:"db_username_secret"`
    DBPasswordSecret     string `json:"db_password_secret"`

    // GCP/Firebase
    GCPProjectID string `json:"gcp_project_id"`

    // External APIs
    OpenAIAPIKeySecret string       `json:"openai_api_key_secret"`
    Stripe             StripeConfig `json:"stripe"`
}

type StripeConfig struct {
    SecretKeyName            string                     `json:"secret_key_name"`
    PublishableKeyName       string                     `json:"publishable_key_name"`
    WebhookSigningSecretName string                     `json:"webhook_signing_secret_name"`
    PriceIDs                 map[string]string          `json:"price_ids"`
    UsageCaps                map[string]StripeUsageCaps `json:"usage_caps"`
}

type StripeUsageCaps struct {
    UnlimitedFeed      bool `json:"unlimited_feed"`
    ArticlesPerDay     int  `json:"articles_per_day"`
    ChatRequestsPerDay int  `json:"chat_requests_per_day"`
}
```

- `price_ids` map subscription tiers (`free`, `paid`) to Stripe Price identifiers. Placeholder values such as `STRIPE_PRICE_FREE_DEV` keep the config deployable until real IDs are issued.
- `usage_caps` capture the daily allowances for each tier. Both environments currently share the same limits (free: 1 article/20 chats, paid: 20 articles/100 chats) with unlimited feed browsing.
- `app_base_url` defines the canonical URL used for Stripe success/cancel/portal return links; keep it aligned with your deployed frontend host.

### Frontend Environment
- `VITE_API_BASE_URL`: Backend base URL used by the web client.
- `VITE_FEEDBACK_URL` (optional): External form link opened by the header Feedback button.
- `VITE_FEEDBACK_RECIPIENT` (optional): Email address used for the mailto fallback when no form URL is set.

### Runtime Configuration Selection
- The container image bundles a single `config.json`, copied from either `config.dev.json` or `config.prod.json` via the `CONFIG_FILE` Docker build argument (defaults to dev).
- The binary accepts `-config <path>`; locally it defaults to `config.dev.json`, while the container executes `./main -config config.json` so deployments stay explicit without relying on environment variables.

### Secret Management
- **Development**: Secrets in config files
- **Production**: Google Secret Manager integration
- **Pattern**: `*_secret` suffix for secret names, actual values loaded at runtime (Firebase issues end-user JWTs, so the backend no longer maintains its own signing key)
- **Stripe credentials**: Stripe keys are stored as three separate Secret Manager entries per environment (secret key, publishable key, webhook signing secret). Local development reuses the dev secrets so credential sourcing stays consistent across environments.

## Database Management

### Migration Strategy
- **Tool**: SQL-based migrations (numbered)
- **Up/Down**: Each migration has both directions
- **Indexing**: Strategic indexes for performance
- **Pattern**: `YYYYMMDD_description.up.sql` / `.down.sql`

### Database Schema Patterns
```sql
-- Users table with Firebase integration
CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    firebase_user_id VARCHAR(255) UNIQUE,  -- Links to Firebase Auth
    email VARCHAR(255) UNIQUE,
    created_at TIMESTAMP DEFAULT NOW(),
    last_active TIMESTAMP DEFAULT NOW()
);

-- Indexes for performance
CREATE INDEX idx_users_firebase_user_id ON users(firebase_user_id);
CREATE INDEX idx_users_email ON users(email);
```

### Subscription & Usage Tracking

- **User subscription columns** live on the `users` table: `plan_tier`, `plan_status`, `stripe_customer_id`, `stripe_subscription_id`, `plan_renews_at`, `current_period_start`, and `current_period_end`. Defaults assume a free active plan so legacy users continue to operate without manual data fixes.
- **Plan constraints** enforce the allowed status values (`free`, `trialing`, `active`, `past_due`, `canceled`) while keeping tier values normalized to lower-case tokens (`free`, `pro`, `team`).
- **Stripe lookups** benefit from dedicated indexes on `stripe_customer_id` and `stripe_subscription_id` to support webhook reconciliation flows.
- **Stripe cancellations**: Webhooks that carry `status=canceled` (including `customer.subscription.deleted`) downgrade users to `plan_tier=free` and `plan_status=canceled`, clearing `stripe_subscription_id` but retaining `stripe_customer_id`.
- **Daily usage accounting** lives in the `user_daily_usage` table (primary key: `(user_id, usage_date)`), which stores `chat_requests` and `articles_started` counters alongside timestamps for auditing. Upserts increment the counters so the service layer can track quotas without race conditions.
- **Backfill guarantees**: migrations seed existing users with `plan_tier=free`, `plan_status=active`, null Stripe identifiers, and a zeroed usage row for the current UTC date so quota enforcement code can assume the data exists.

## Authentication Architecture

### Firebase Authentication Flow
```
Client → Firebase Auth SDK → Firebase ID Token → Go API
                                      ↓
Go Middleware → Validate Token → Extract User ID → Database Lookup
```

### Implementation Pattern
- **Client**: Firebase Auth SDK handles OAuth flows
- **Backend**: Firebase Admin SDK validates ID tokens
- **Database**: Store user data with `firebase_user_id` as foreign key
- **Middleware**: Token validation on protected routes

## Infrastructure as Code (Terraform)

### Module Structure
```
terraform/
├── modules/
│   └── app/                 # Reusable application infrastructure
│       ├── main.tf          # Resources (Cloud Run, Cloud SQL, Firebase, scheduler)
│       ├── variables.tf     # Input parameters
│       └── outputs.tf       # Output values
└── environments/
    ├── shared/              # Global assets that prod owns (topics bucket, WIF)
    │   ├── main.tf
    │   ├── outputs.tf
    │   └── terraform.tfvars
    ├── dev/                 # Development environment (separate GCP project)
    │   ├── main.tf          # Uses app module with dev values
    │   ├── variables.tf     # Environment-specific variables
    │   ├── outputs.tf       # Environment outputs
    │   └── terraform.tfvars # Points at dedicated dev project ID
    └── prod/                # Production environment
        └── ... (same structure)
```

**Project layout:**
- `shared` and `prod` target the production GCP project (`chat-news-466102`).
- `dev` targets its own non-prod GCP project (e.g., `chat-news-dev-123456`) so Firebase/Auth and Cloud SQL data stay isolated.
- Shared resources such as the topics bucket, GitHub Actions Workload Identity Federation, and all Cloud Run custom domain/DNS mappings live in the prod project and are provisioned by the `shared` stack once.

### Key Infrastructure Components
- **Cloud Run**: Serverless container hosting
- **Cloud SQL**: Managed PostgreSQL database
- **Secret Manager**: Secure secret storage
- **Firebase**: Authentication and project setup (managed per-environment in its own GCP project; additional sign-in domains are configured through the Terraform `firebase_authorized_domains` input)
- **IAM**: Service accounts and permissions

## CI/CD Pipeline (GitHub Actions)

### Deployment Strategy
```yaml
# Triggered on main branch push
Checkout → Go Tests → Build Docker → Push to GCR → Deploy to Cloud Run
```

### Multi-stage Docker Build
```dockerfile
# Stage 1: Build (large Go image)
FROM golang:1.24-alpine AS builder
# ... build static binary

# Stage 2: Runtime (minimal Alpine)
FROM alpine:latest
# ... copy binary only (15MB vs 300MB+)
```

### Environment Variables
- **Build-time**: Project ID, region, service name
- **Runtime**: Database connections, secret names, API configurations

## Development Workflow

### Local Development
1. **Setup**: `go mod download`, local PostgreSQL
2. **Config**: Use `config.local.json` with local database
3. **Build frontend** (for local UI): `cd frontend && npm install && npm run build`
4. **Run**: `go run main.go -config config.local.json`
5. **Test**: `curl http://localhost:8080/api/health`

### Deployment
1. **Push to main**: Triggers GitHub Actions
2. **Build**: Multi-stage Docker build
3. **Deploy**: Automatic Cloud Run deployment
4. **Verify**: Health check endpoints

## Key Patterns and Principles

### Dependency Injection
- **Constructor pattern**: Each layer receives its dependencies
- **Interface segregation**: Handlers depend on service interfaces
- **Testability**: Easy to mock dependencies for testing

### Error Handling
- **Wrapped errors**: Use `fmt.Errorf("context: %w", err)`
- **Logging**: Structured logging at service layer
- **HTTP errors**: Proper status codes and error responses

### Configuration
- **Environment-aware**: Different configs for dev/prod
- **Secret separation**: Never commit secrets to git
- **Validation**: Config validation on startup
- **Signup toggle**: Set `disable_signup` to `true` to block automatic user creation; middleware rejects requests for unknown users.

### Security
- **Authentication**: Firebase ID token validation
- **Authorization**: Database-based permission checks
- **Secrets**: Google Secret Manager integration
- **Network**: Cloud Run with IAM service accounts

## Scalability Considerations

### Horizontal Scaling
- **Stateless**: No session state in application
- **Database**: Cloud SQL with connection pooling
- **Caching**: Can add Redis for session/data caching

### Performance
- **Database indexes**: Strategic indexing for queries
- **Connection pooling**: Shared database connections
- **Static builds**: CGO disabled for smaller, faster containers

## Monitoring and Observability

### Health Checks
- **Endpoint**: `/health` for basic service health
- **Database**: Connection validation
- **External services**: Dependency health checks

### Logging
- **Structured**: JSON-formatted logs
- **Context**: Request IDs for tracing
- **Levels**: INFO, WARN, ERROR with appropriate usage

This architecture provides a solid foundation for building scalable, maintainable Go web applications with modern cloud deployment practices.
