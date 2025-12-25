# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## 🚨 CRITICAL: BRANCHING WORKFLOW

**BEFORE STARTING ANY NEW TASK OR FEATURE:**

1. **ALWAYS check current branch first**: `git status`
2. **NEVER work directly on main**: If on main, immediately create a new branch
3. **ALWAYS start from latest main**: 
   ```bash
   git checkout main
   git pull origin main
   git checkout -b feature/brief-description
   ```
4. **Each task gets its own branch**: Never mix unrelated changes
5. **Create PR when done**: Each branch should result in a focused PR

**COMMON MISTAKE TO AVOID:**
- Claude frequently forgets to create new branches and works directly on existing branches
- This mixes unrelated changes and makes PRs confusing
- ALWAYS start with branch creation, no exceptions

## Architecture

This is a Go-based news chat application using a 3-layered architecture:

- **Handler layer** (`handler/`): HTTP request handling and routing
- **Service layer** (`service/`): Business logic 
- **Store layer** (`store/`): Data persistence 
- **Connection layer** (`connection/`): External API calls and content extraction
  - `OpenAIClient`: Handles OpenAI API interactions for analysis, summaries, and chat
  - `ContentExtractor`: Playwright + Readability for direct article content extraction

The layers follow dependency injection patterns where handlers depend on services, and services depend on stores. Each layer is in its own package directory.

## Common Commands

```bash
# Run migrations first (app does NOT auto-migrate)
migrate -path migrations -database "postgres://postgres:password@localhost:5432/chatnews?sslmode=disable" up

# Run the server locally with the local config
go run main.go -config config.local.json

# Test the health endpoint after starting server
curl http://localhost:8080/api/health

# Stop background server (if started with &)
kill %1

# Kill process on port 8080 if needed
lsof -ti:8080 | xargs kill -9
```

## Push Changes Workflow

```bash
# 1. Ensure we're up to date with main
git checkout main
git pull origin main

# 2. Create and switch to new feature branch
git checkout -b feature/brief-description

# 3. Stage all changes
git add -A

# 4. Commit with descriptive message
git commit -m "Brief description of changes"

# 5. Push branch to remote
git push -u origin feature/brief-description

# 6. Create pull request
gh pr create --title "Brief description" --body "## Summary
- Change 1
- Change 2

🤖 Generated with Claude Code"
```

## Database Migrations

Database migrations use the industry-standard `migrate` CLI tool for production safety:

**Local Development:**
```bash
# Install migrate CLI tool
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest

# Start database (creates 'chatnews' database automatically)
docker-compose up -d postgres

# Run migrations
migrate -path migrations -database "postgres://postgres:password@localhost:5432/chatnews?sslmode=disable" up

# Start server (no auto-migration)
go run main.go -config config.local.json
```

**Production:**
- Database must be created manually before deployment
- Migrations run as separate CI/CD step before app deployment
- App only connects to database (no migration logic)

**Migration Commands:**
```bash
# Apply all pending migrations
migrate -path migrations -database $DATABASE_URL up

# Rollback one migration
migrate -path migrations -database $DATABASE_URL down 1

# Check migration status
migrate -path migrations -database $DATABASE_URL version
```

**Best Practices:**
- Migrations handled by dedicated CLI tool, not application code
- CI/CD pipeline runs migrations before deploying app
- Separation of concerns: migration vs application runtime
- Production-safe: no auto-migration conflicts during rolling deployments

## Development Notes

- Server runs on port 8080 by default
- Please feel free to disagree with me. If you disagree with something I say, tell me. Your critical feedback is essential.
- Use Go's standard library structured logging
## IMPORTANT: Server Testing Protocol

**ALWAYS follow this sequence when testing server changes:**
1. Start server: `go run main.go -config config.local.json > /dev/null 2>&1 &`
2. Test endpoint: `curl http://localhost:8080/api/health`
3. Verify response: Should return `{"status":"healthy"}`
4. Stop server: `lsof -ti:8080 | xargs kill -9`
5. Verify stopped: `lsof -ti:8080` (should show error/no output)

**The `kill %1` method is unreliable. Always use `lsof -ti:8080 | xargs kill -9` for consistent cleanup.**

**Never leave servers running unattended after testing.**
- When you run the server redirect logs to a file so that you can read them

## Content Extraction Flow

The application uses a hybrid approach for article content extraction:

**Primary Method: Playwright + Readability**
- Articles are processed during ingestion using `ContentExtractor`
- Playwright renders the full page (handles JavaScript, paywalls, etc.)
- go-readability extracts clean article content
- Content is validated (minimum 5 sentences) and stored in database

**Fallback Method: OpenAI Web Search**  
- If Playwright extraction fails or returns empty content
- Chat service falls back to OpenAI's web search capability
- Provides reliable content access for problematic sites

**Benefits:**
- Eliminates duplicate OpenAI web searches during chat
- Provides full article content (not summaries) for better conversations  
- Reduces API costs and improves chat response times
- Maintains reliability through intelligent fallback

## Frontend Configuration

Frontend Firebase configuration is managed via Terraform and committed to the repository:

**Workflow:**
1. Make infrastructure changes with Terraform
2. Run `terraform apply` (automatically generates frontend config via post-apply hook)  
3. Commit the updated `frontend/.env.local` file
4. CI/CD uses the committed configuration (no secrets or external dependencies)

**Manual generation:**
```bash
# If needed, manually generate frontend config:
./scripts/setup-frontend-env.sh dev   # or 'prod'
git add frontend/.env.local
git commit -m "Update frontend config from Terraform"
```

**Architecture:**
- **Terraform** manages Firebase resources and generates configuration locally
- **Frontend config** committed as `.env.local` (Firebase client config is public)
- **CI/CD** has no dependencies on secrets or external services for frontend builds
