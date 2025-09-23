#!/usr/bin/env python3
"""
Update topics script - generates embeddings and uploads to GCS bucket.

This script:
1. Reads topic definitions from topics.yaml
2. Checks current version in GCS bucket metadata (no download)
3. Auto-increments version
4. Generates embeddings via OpenAI API
5. Uploads to bucket with new version in metadata

Usage:
  export OPENAI_API_KEY="your-openai-api-key"
  python update-topics.py

Requirements:
  pip install openai pyyaml google-cloud-storage
"""

import os
import sys
import argparse
import json
import yaml
from datetime import datetime
from openai import OpenAI
from typing import List, Dict, Any
from topics_common import TOPICS_BUCKET, setup_gcp_environment, get_bucket_and_blob, get_blob_version, blob_exists

def load_topics_from_yaml(yaml_path: str) -> List[Dict[str, str]]:
    """Load topic definitions from YAML file"""
    with open(yaml_path, 'r') as f:
        data = yaml.safe_load(f)
    return data['topics']

def get_current_version(bucket_name: str, blob_name: str = "topics.json") -> str:
    """Get current version from GCS bucket metadata without downloading content"""
    try:
        if not blob_exists(bucket_name, blob_name):
            print(f"📂 No existing topics file found in bucket. Starting at version 1.0")
            return "0.0"

        version = get_blob_version(bucket_name, blob_name)
        current_version = version or "0.0"
        print(f"📋 Current version in bucket: {current_version}")
        return current_version

    except Exception as e:
        print(f"❌ Error checking bucket version: {e}")
        raise

def increment_version(current_version: str) -> str:
    """Auto-increment version number (e.g., 1.2 -> 1.3)"""
    try:
        major, minor = map(int, current_version.split("."))
        new_version = f"{major}.{minor + 1}"
        print(f"📈 Incrementing version: {current_version} → {new_version}")
        return new_version
    except:
        print(f"⚠️  Invalid version format: {current_version}, using 1.0")
        return "1.0"

def generate_embeddings(topics: List[Dict[str, str]], api_key: str) -> List[Dict[str, Any]]:
    """Generate embeddings for topics using OpenAI API"""
    client = OpenAI(api_key=api_key)
    results = []

    print(f"🤖 Generating embeddings for {len(topics)} topics...")

    for i, topic in enumerate(topics, 1):
        print(f"  [{i}/{len(topics)}] {topic['name']}")

        # Create comprehensive text for embedding
        text = f"{topic['name']}. {topic['description']}"

        try:
            response = client.embeddings.create(
                model="text-embedding-3-small",
                input=text
            )

            embedding = response.data[0].embedding

            results.append({
                "name": topic["name"],
                "description": topic["description"],
                "embedding": embedding
            })

        except Exception as e:
            print(f"❌ Error generating embedding for '{topic['name']}': {e}")
            sys.exit(1)

    print(f"✅ Generated {len(results)} embeddings successfully")
    return results

def upload_to_bucket(bucket_name: str, topics_data: List[Dict[str, Any]], version: str, blob_name: str = "topics.json"):
    """Upload topics with embeddings to GCS bucket with version metadata"""
    try:
        _, blob = get_bucket_and_blob(bucket_name, blob_name)

        # Prepare data structure
        upload_data = {
            "version": version,
            "topics": topics_data,
            "metadata": {
                "updated_at": datetime.utcnow().isoformat() + "Z",
                "model": "text-embedding-3-small",
                "topic_count": len(topics_data),
                "generator": "update-topics.py"
            }
        }

        # Convert to JSON
        json_content = json.dumps(upload_data, separators=(',', ':'))

        # Set blob metadata (for efficient version checking)
        blob.metadata = {
            "version": version,
            "updated_at": upload_data["metadata"]["updated_at"],
            "model": "text-embedding-3-small",
            "topic_count": str(len(topics_data))
        }

        # Upload content
        blob.upload_from_string(
            json_content,
            content_type="application/json"
        )

        print(f"🚀 Uploaded topics to gs://{bucket_name}/{blob_name}")
        print(f"   Version: {version}")
        print(f"   Size: {len(json_content):,} bytes")
        print(f"   Topics: {len(topics_data)}")

    except Exception as e:
        print(f"❌ Error uploading to bucket: {e}")
        sys.exit(1)

def main():
    parser = argparse.ArgumentParser(description="Update topics with embeddings in GCS bucket")
    parser.add_argument("--topics-file", default="topics.yaml", help="Topics YAML file path")

    args = parser.parse_args()

    setup_gcp_environment()

    # Get OpenAI API key from environment
    api_key = os.getenv('OPENAI_API_KEY')
    if not api_key:
        print("❌ OpenAI API key required. Set OPENAI_API_KEY environment variable")
        sys.exit(1)

    # Check if topics file exists
    topics_file = os.path.join(os.path.dirname(__file__), args.topics_file)
    if not os.path.exists(topics_file):
        print(f"❌ Topics file not found: {topics_file}")
        sys.exit(1)

    try:
        print(f"🔄 Starting topics update process...")
        print(f"📁 Bucket: gs://{TOPICS_BUCKET}")
        print(f"📄 Topics file: {topics_file}")

        # Load topics from YAML
        topics = load_topics_from_yaml(topics_file)
        print(f"📋 Loaded {len(topics)} topics from {args.topics_file}")

        # Get current version and increment
        current_version = get_current_version(TOPICS_BUCKET)
        new_version = increment_version(current_version)

        # Generate embeddings
        topics_with_embeddings = generate_embeddings(topics, api_key)

        # Upload to bucket
        upload_to_bucket(TOPICS_BUCKET, topics_with_embeddings, new_version)

        print(f"🎉 Topics update completed successfully!")
        print(f"   New version: {new_version}")
        print(f"   Next deployment will automatically sync this version to database")

    except KeyboardInterrupt:
        print(f"\n⏹️  Update cancelled by user")
        sys.exit(1)
    except Exception as e:
        print(f"❌ Unexpected error: {e}")
        sys.exit(1)

if __name__ == "__main__":
    main()