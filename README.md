# MyChatNews

Go service that powers ChatNews: fetches and summarizes news articles, handles chat conversations via OpenAI, and manages subscriptions with Stripe. Authentication is handled through Firebase ID tokens and data is stored in PostgreSQL.

## Local Development
- Prereqs: Go 1.24+, Docker (for Postgres), `migrate` CLI (`go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest`), Google Cloud SDK with application-default credentials, Stripe CLI (optional for webhooks).
- Start Postgres: `docker-compose up -d postgres`.
- Run migrations: `migrate -path migrations -database "postgres://postgres:password@localhost:5432/chatnews?sslmode=disable" up`.
- Launch the API: `go run main.go -config config.local.json`. Local runs still read secrets from Google Secret Manager. Create your own Google Cloud/Firebase project, configure application-default credentials, and update `config.local.json` with your project ID and secret names. The checked-in project IDs describe the original deployment; access to that deployment is not included.
- Health check: `curl http://localhost:8080/api/health`.

## Configuration
- Config lives in JSON files: `config.local.json` (local), `config.dev.json`, and `config.prod.json`. The Docker image copies one of these via the `CONFIG_FILE` build arg (defaults to `config.dev.json`).
- Key sections:
  - Server: `port`, `environment`, `allowed_origins`, `app_base_url`, `disable_signup`, `local`.
  - Database: `db_host` (used when `local` is true), `db_instance_connection` (Cloud SQL connection name when `local` is false), `db_name`, `db_username_secret`, `db_password_secret`.
  - GCP/Firebase: `gcp_project_id` for Secret Manager and Identity Platform.
  - External: `openai_api_key_secret` for chat/summarization requests.
  - Stripe (`stripe` block): `secret_key_name`, `publishable_key_name`, `webhook_signing_secret_name`, `price_ids` (map of `free`/`paid` price IDs), and `usage_caps` limits per tier. `app_base_url` is used for Checkout success/cancel/portal return URLs.

## Stripe Integration
- Checkout and billing portal endpoints are under `/api/billing/checkout` and `/api/billing/portal` (require authentication).
- Webhooks are received at `/stripe/webhook` and verified with `stripe.webhook_signing_secret_name` from Secret Manager.
- For local testing, you can forward Stripe events with `stripe listen --forward-to localhost:8080/stripe/webhook` and seed the signing secret into the dev Secret Manager entry referenced in `config.local.json`.

## Testing
- Run all tests with `go test ./...`.

## Deployment Notes
- Build the container with `make build-image` (or `CONFIG_FILE=config.prod.json make build-image` for prod). The image bundles the selected config as `config.json` and runs `./main -config config.json`.
- Infrastructure definitions live in `terraform/`; see `terraform/README.md` for environment-specific workflows.

## Frontend

The React/TypeScript app lives in `frontend/`. Run `npm ci` there, copy
`.env.example` to `.env.local`, fill in your own Firebase web app settings, then run
`npm run dev`. Run `npm run build` to build the frontend. Configure the backend's
allowed origins for the local frontend URL.

## Configuration and credentials

Backend configuration names secrets in Google Secret Manager; it does not embed
the secret values. Use your own OpenAI and Stripe credentials and secret names.
This application is retired. Its original Firebase API keys have been removed
from the public source and history. Environment files contain removal markers;
supply your own Firebase configuration in an ignored local environment file.

Google OAuth client secrets must be supplied privately through
`TF_VAR_google_client_secret` when using Terraform. See [infrastructure setup](terraform/README.md).
Do not commit local environment overrides, generated binaries, logs, or state.
