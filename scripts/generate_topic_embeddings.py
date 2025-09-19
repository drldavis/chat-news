#!/usr/bin/env python3
"""
Generate embeddings for HackerNews-specific topics using OpenAI API
This script creates the embeddings that will be inserted into the migration
"""

import os
import json
from openai import OpenAI

# HackerNews-specific topics based on what actually gets upvoted
topics = [
    {
        "name": "Artificial Intelligence & Machine Learning",
        "description": "AI research, LLMs, neural networks, machine learning frameworks, AGI discussions, AI safety, and breakthrough AI applications"
    },
    {
        "name": "Programming Languages & Tools",
        "description": "New programming languages, language design, compilers, development tools, IDEs, and programming paradigms"
    },
    {
        "name": "Startups & Entrepreneurship",
        "description": "Startup launches, funding rounds, business models, YC companies, entrepreneur stories, and startup advice"
    },
    {
        "name": "Open Source Projects",
        "description": "Open source software releases, GitHub projects, developer tools, libraries, frameworks, and community-driven development"
    },
    {
        "name": "Web Development & Frontend",
        "description": "JavaScript frameworks, web technologies, browser developments, CSS innovations, and modern web development practices"
    },
    {
        "name": "Systems & Infrastructure",
        "description": "System design, distributed systems, databases, cloud computing, DevOps, containers, and infrastructure scaling"
    },
    {
        "name": "Security & Privacy",
        "description": "Cybersecurity research, privacy tools, encryption, security vulnerabilities, hacking incidents, and digital rights"
    },
    {
        "name": "Science & Research",
        "description": "Scientific discoveries, research papers, breakthrough studies, space exploration, and academic publications"
    },
    {
        "name": "Career & Work Culture",
        "description": "Software engineering careers, remote work, tech industry culture, hiring practices, and workplace discussions"
    },
    {
        "name": "Show HN & Product Launches",
        "description": "Show HN submissions, product launches, side projects, creative tools, and community-built applications"
    }
]

def generate_embeddings():
    """Generate embeddings for each topic"""
    # Check for API key - try environment variable first, then ask for input
    api_key = os.getenv('OPENAI_API_KEY')
    if not api_key:
        print("OPENAI_API_KEY environment variable not found")
        print("Please provide your OpenAI API key:")
        api_key = input().strip()
        if not api_key:
            print("Error: No API key provided")
            exit(1)

    # Initialize OpenAI client
    client = OpenAI(api_key=api_key)

    results = []

    for topic in topics:
        print(f"Generating embedding for: {topic['name']}")

        # Create a comprehensive text for embedding
        text = f"{topic['name']}. {topic['description']}"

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

    return results

if __name__ == "__main__":
    print("Generating embeddings for HackerNews topics...")
    topic_embeddings = generate_embeddings()

    # Save to JSON file
    with open('topic_embeddings.json', 'w') as f:
        json.dump(topic_embeddings, f, indent=2)

    print(f"Generated embeddings for {len(topic_embeddings)} topics")
    print("Saved to topic_embeddings.json")

    # Generate SQL INSERT statements
    print("\nGenerating SQL migration...")
    with open('../migrations/000002_seed_topics.up.sql', 'w') as f:
        f.write("-- Seed HackerNews-specific topics with embeddings\n")
        f.write("-- Generated automatically - do not edit manually\n\n")

        for topic in topic_embeddings:
            name = topic['name'].replace("'", "''")  # Escape quotes
            description = topic['description'].replace("'", "''")  # Escape quotes
            embedding_str = str(topic['embedding']).replace("'", "")  # Convert list to string

            f.write(f"INSERT INTO topics (name, description, embedding) VALUES (\n")
            f.write(f"    '{name}',\n")
            f.write(f"    '{description}',\n")
            f.write(f"    '{embedding_str}'\n")
            f.write(f");\n\n")

    print("SQL migration saved to ../migrations/000002_seed_topics.up.sql")
    print("You can now run: migrate -path migrations -database $DATABASE_URL up")