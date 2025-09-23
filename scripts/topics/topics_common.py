#!/usr/bin/env python3
"""
Common utilities and constants for topic management scripts.

This module provides shared functionality for:
- update-topics.py: Generate embeddings and upload to GCS
- sync-topics-db.py: Download from GCS and sync to database
"""

import os
from google.cloud import storage
from typing import Optional, Tuple

# Shared constants
TOPICS_BUCKET = "chatnews-topics"
PROJECT_ID = "chat-news-466102"
TOPICS_BLOB_NAME = "topics.json"

def setup_gcp_environment() -> None:
    """Set up GCP environment variables"""
    os.environ["GOOGLE_CLOUD_PROJECT"] = PROJECT_ID

def get_bucket_and_blob(bucket_name: str = TOPICS_BUCKET, blob_name: str = TOPICS_BLOB_NAME) -> Tuple[storage.Bucket, storage.Blob]:
    """
    Get GCS bucket and blob references.

    Returns:
        Tuple of (bucket, blob) objects
    """
    client = storage.Client()
    bucket = client.bucket(bucket_name)
    blob = bucket.blob(blob_name)
    return bucket, blob

def get_blob_version(bucket_name: str = TOPICS_BUCKET, blob_name: str = TOPICS_BLOB_NAME) -> Optional[str]:
    """
    Get version from blob metadata without downloading content.

    Returns:
        Version string if found, None if blob doesn't exist or no version metadata
    """
    try:
        _, blob = get_bucket_and_blob(bucket_name, blob_name)

        if not blob.exists():
            return None

        # Reload to fetch metadata only
        blob.reload()
        return blob.metadata.get("version") if blob.metadata else None

    except Exception:
        # Let calling code handle specific error scenarios
        raise

def blob_exists(bucket_name: str = TOPICS_BUCKET, blob_name: str = TOPICS_BLOB_NAME) -> bool:
    """Check if blob exists in bucket"""
    try:
        _, blob = get_bucket_and_blob(bucket_name, blob_name)
        return blob.exists()
    except Exception:
        return False