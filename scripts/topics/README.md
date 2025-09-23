# Topic Management Scripts

This directory contains Python scripts for managing topic embeddings used in the news chat application.

## Scripts Overview

- **`update-topics.py`** - Local script to generate embeddings and upload to GCS bucket
- **`sync-topics-db.py`** - CI/CD script to download from GCS and sync to database
- **`topics_common.py`** - Shared utilities and constants
- **`topics.yaml`** - Topic definitions (name and description)

## Setup

### 1. Create Virtual Environment

```bash
cd scripts/topics
python3 -m venv .venv
source .venv/bin/activate
```

### 2. Install Dependencies

```bash
pip install -r requirements.txt
```

### 3. Environment Variables

For **local development** (`update-topics.py`):
```bash
export OPENAI_API_KEY="your-openai-api-key"
export GOOGLE_APPLICATION_CREDENTIALS="/path/to/service-account.json"
```

For **CI/CD** (`sync-topics-db.py`):
```bash
export DATABASE_URL="postgresql://user:password@host:port/database"
export GOOGLE_APPLICATION_CREDENTIALS="/path/to/service-account.json"
```

## Usage

### Update Topics (Local Development)

```bash
# Activate virtual environment
source .venv/bin/activate

# Update topics from YAML file
python update-topics.py

# Or specify custom topics file
python update-topics.py --topics-file custom-topics.yaml
```

This script:
1. Reads topic definitions from `topics.yaml`
2. Checks current version in GCS bucket
3. Auto-increments version number
4. Generates embeddings via OpenAI API
5. Uploads to bucket with new version metadata

### Sync Database (CI/CD)

```bash
# Activate virtual environment
source .venv/bin/activate

# Sync topics from GCS to database
python sync-topics-db.py --database-url $DATABASE_URL

# Force sync even if versions match
python sync-topics-db.py --database-url $DATABASE_URL --force
```

This script:
1. Checks bucket version vs database version
2. Downloads topics from GCS bucket if needed
3. Syncs topics to PostgreSQL database
4. Updates database version metadata

## Workflow

1. **Developer** modifies `topics.yaml` locally
2. **Developer** runs `update-topics.py` to generate embeddings and upload to GCS
3. **CI/CD pipeline** runs `sync-topics-db.py` during deployment to sync database
4. **Application** uses topics from database for semantic matching

## Architecture Notes

- **Shared dependencies**: Both scripts use identical core packages (GCS, PostgreSQL, OpenAI, YAML)
- **Version management**: Automatic versioning prevents unnecessary syncs and tracks changes
- **Separation of concerns**: Generation (local) vs sync (CI/CD) are separate processes
- **Fallback handling**: Chat service can fallback to OpenAI web search if topics fail

## Dependencies

Core packages (see `requirements.txt` for full list):
- `google-cloud-storage` - GCS operations
- `psycopg2-binary` - PostgreSQL connections
- `openai` - Embedding generation
- `pyyaml` - Topic file parsing