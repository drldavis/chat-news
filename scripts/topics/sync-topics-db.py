#!/usr/bin/env python3
"""
Database topic sync script for CI/CD pipeline.

This script:
1. Checks bucket version vs database version
2. Downloads topics from GCS bucket if needed
3. Syncs topics to PostgreSQL database
4. Updates database version metadata

Usage:
  python sync-topics-db.py --database-url $DATABASE_URL

Requirements:
  pip install google-cloud-storage psycopg2-binary
"""

import sys
import argparse
import json
import psycopg2
from typing import Dict, Any
from topics_common import TOPICS_BUCKET, setup_gcp_environment, get_bucket_and_blob, get_blob_version


def get_database_topics_version(database_url: str) -> str:
    """Get current topics version from database metadata"""
    try:
        conn = psycopg2.connect(database_url)
        cursor = conn.cursor()

        cursor.execute("SELECT value FROM topic_metadata WHERE key = 'version'")
        result = cursor.fetchone()

        cursor.close()
        conn.close()

        if not result:
            raise Exception("No topics version metadata found in database. Topics may not be initialized.")

        version = result[0]
        print(f"📊 Database topics version: {version}")
        return version

    except psycopg2.Error as e:
        print(f"❌ Database topics version check failed: {e}")
        raise Exception(f"Cannot determine database topics version: {e}")

def download_topics_from_bucket(bucket_name: str, blob_name: str = "topics.json") -> Dict[str, Any]:
    """Download topics data from GCS bucket"""
    try:
        _, blob = get_bucket_and_blob(bucket_name, blob_name)

        if not blob.exists():
            raise Exception(f"Topics file not found in bucket gs://{bucket_name}/{blob_name}")

        print(f"⬇️  Downloading topics from gs://{bucket_name}/{blob_name}")

        # Download content
        content = blob.download_as_text()
        data = json.loads(content)

        print(f"✅ Downloaded topics data ({len(content):,} bytes)")
        print(f"   Version: {data.get('version', 'unknown')}")
        print(f"   Topics: {len(data.get('topics', []))}")

        return data

    except Exception as e:
        print(f"❌ Error downloading topics: {e}")
        raise

def sync_topics_to_database(database_url: str, topics_data: Dict[str, Any]):
    """Sync topics to PostgreSQL database"""
    try:
        conn = psycopg2.connect(database_url)
        cursor = conn.cursor()

        if 'topics' not in topics_data:
            raise Exception("Downloaded data is missing 'topics' field. Bucket data may be corrupted.")
        if 'version' not in topics_data:
            raise Exception("Downloaded data is missing 'version' field. Bucket data may be corrupted.")

        topics = topics_data['topics']
        version = topics_data['version']

        if not isinstance(topics, list):
            raise Exception("Topics data is not a list. Bucket data may be corrupted.")
        if not isinstance(version, str):
            raise Exception("Version data is not a string. Bucket data may be corrupted.")

        print(f"🔄 Syncing {len(topics)} topics to database...")

        # Start transaction
        cursor.execute("BEGIN")

        # Clear existing topics
        cursor.execute("DELETE FROM topics")
        print(f"   Cleared existing topics")

        # Insert new topics
        insert_query = """
            INSERT INTO topics (name, description, embedding)
            VALUES (%s, %s, %s)
        """

        for i, topic in enumerate(topics, 1):
            # Convert embedding list to PostgreSQL vector format
            embedding_str = '[' + ','.join(map(str, topic['embedding'])) + ']'

            cursor.execute(insert_query, (
                topic['name'],
                topic['description'],
                embedding_str
            ))

            if i % 5 == 0 or i == len(topics):
                print(f"   Inserted {i}/{len(topics)} topics")

        # Update version metadata
        cursor.execute("""
            INSERT INTO topic_metadata (key, value, updated_at)
            VALUES ('version', %s, NOW())
            ON CONFLICT (key) DO UPDATE SET
                value = EXCLUDED.value,
                updated_at = EXCLUDED.updated_at
        """, (version,))

        # Commit transaction
        cursor.execute("COMMIT")

        cursor.close()
        conn.close()

        print(f"✅ Successfully synced topics to database")
        print(f"   Updated database to version: {version}")

    except psycopg2.Error as e:
        print(f"❌ Database sync failed: {e}")
        try:
            cursor.execute("ROLLBACK")
            cursor.close()
            conn.close()
        except:
            pass
        raise

def main():
    parser = argparse.ArgumentParser(description="Sync topics from GCS bucket to database")
    parser.add_argument("--database-url", required=True, help="PostgreSQL database URL")
    parser.add_argument("--force", action="store_true", help="Force sync even if versions match")

    args = parser.parse_args()

    setup_gcp_environment()

    # Get database URL
    database_url = args.database_url
    if not database_url:
        print("❌ Database URL required. Set DATABASE_URL environment variable or use --database-url")
        sys.exit(1)

    try:
        print(f"🔄 Starting database sync process...")
        print(f"📁 Bucket: gs://{TOPICS_BUCKET}")
        print(f"🗄️  Database: {database_url.split('@')[1] if '@' in database_url else 'configured'}")

        # Check versions
        bucket_version = get_blob_version(TOPICS_BUCKET)
        if bucket_version is None:
            print("❌ Topics file not found in bucket")
            sys.exit(1)
        print(f"📊 Bucket version: {bucket_version}")

        database_topics_version = get_database_topics_version(database_url)

        # Compare versions
        if bucket_version == database_topics_version and not args.force:
            print(f"✅ Database topics are up to date (version {database_topics_version})")
            print("   No sync needed")
            return

        print(f"🔄 Topics version mismatch detected:")
        print(f"   Bucket topics version: {bucket_version}")
        print(f"   Database topics version: {database_topics_version}")
        print(f"   Syncing required...")

        # Download and sync
        topics_data = download_topics_from_bucket(TOPICS_BUCKET)
        sync_topics_to_database(database_url, topics_data)

        print(f"🎉 Database topics sync completed successfully!")
        print(f"   Database topics updated to version: {bucket_version}")

    except KeyboardInterrupt:
        print(f"\n⏹️  Sync cancelled by user")
        sys.exit(1)
    except Exception as e:
        print(f"❌ Sync failed: {e}")
        sys.exit(1)

if __name__ == "__main__":
    main()