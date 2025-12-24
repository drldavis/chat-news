# Standardized build automation for News Chat Docker images.

.PHONY: help build-image tag-latest push-image migrate-up

REGION ?= us-central1
PROJECT_ID ?= chat-news-dev-473721
REPOSITORY ?= chatnews-dev
IMAGE_NAME ?= chatnews
PLATFORM ?= linux/amd64
TAG ?= $(shell git rev-parse --short HEAD)
REGISTRY := $(REGION)-docker.pkg.dev/$(PROJECT_ID)/$(REPOSITORY)
IMAGE_PATH := $(REGISTRY)/$(IMAGE_NAME)
IMAGE := $(IMAGE_PATH):$(TAG)
LATEST := $(IMAGE_PATH):latest
DB_URL ?= postgres://postgres:password@localhost:5432/chatnews?sslmode=disable
MIGRATE ?= migrate
MIGRATIONS_PATH ?= $(abspath $(CURDIR)/migrations)

help:
	@echo "News Chat build targets:"
	@echo "  make build-image   # Build the Docker image with TAG (defaults to git sha)"
	@echo "  make push-image    # Build, tag, and push the image"
	@echo "  make migrate-up    # Run database migrations locally"
	@echo "Variables: REGION, PROJECT_ID, REPOSITORY, IMAGE_NAME, PLATFORM, TAG, MIGRATIONS_PATH"

build-image:
	@echo "Building $(IMAGE) for $(PLATFORM)"
	docker build --platform=$(PLATFORM) -t $(IMAGE) .

# Tag the current build as latest for Cloud Run deployments.
tag-latest: build-image
	docker tag $(IMAGE) $(LATEST)

push-image: build-image tag-latest
	@echo "Pushing $(IMAGE)"
	docker push $(IMAGE)
	@if [ "$(PUSH_LATEST)" = "false" ]; then \
		echo "Skipping latest tag push (set PUSH_LATEST=true to enable)"; \
	else \
		echo "Pushing $(LATEST)"; \
		docker push $(LATEST); \
	fi

migrate-up:
	$(MIGRATE) -path $(MIGRATIONS_PATH) -database "$(DB_URL)" up
