VERSION ?= 5.0.0
REGISTRY_PUSH ?= 192.168.0.34:32000
REGISTRY_CLUSTER ?= localhost:32000
RELEASE_NAME ?= maths-platform
NAMESPACE ?= default

BACKEND_REPO := maths-lms-backend
FRONTEND_REPO := maths-lms-frontend

BACKEND_IMAGE_PUSH := $(REGISTRY_PUSH)/$(BACKEND_REPO):$(VERSION)
FRONTEND_IMAGE_PUSH := $(REGISTRY_PUSH)/$(FRONTEND_REPO):$(VERSION)

PLATFORM_ADMIN_REPO := maths-lms-platform-admin
PLATFORM_ADMIN_IMAGE_PUSH := $(REGISTRY_PUSH)/$(PLATFORM_ADMIN_REPO):$(VERSION)

.PHONY: help build build-backend build-frontend build-platform-admin push push-backend push-frontend push-platform-admin \
        helm-template helm-install helm-upgrade all test test-backend test-frontend

help:
	@echo "Maths LMS — Docker & Helm"
	@echo ""
	@echo "  make build          Build backend + frontend images"
	@echo "  make push           Build and push to $(REGISTRY_PUSH)"
	@echo "  make helm-install   Install/upgrade Helm release (prod values)"
	@echo "  make test           Run backend + frontend unit tests"
	@echo "  make all            push + helm-upgrade"
	@echo ""
	@echo "Variables:"
	@echo "  VERSION=$(VERSION)"
	@echo "  REGISTRY_PUSH=$(REGISTRY_PUSH)"
	@echo "  REGISTRY_CLUSTER=$(REGISTRY_CLUSTER) (used in helm/values-prod.yaml)"

build-backend:
	docker build -t $(BACKEND_IMAGE_PUSH) -f backend/Dockerfile .

build-frontend:
	docker build -t $(FRONTEND_IMAGE_PUSH) ./frontend

build-platform-admin:
	docker build -t $(PLATFORM_ADMIN_IMAGE_PUSH) ./platform-admin

build: build-backend build-frontend build-platform-admin

push-backend: build-backend
	docker push $(BACKEND_IMAGE_PUSH)

push-frontend: build-frontend
	docker push $(FRONTEND_IMAGE_PUSH)

push-platform-admin: build-platform-admin
	docker push $(PLATFORM_ADMIN_IMAGE_PUSH)

push: push-backend push-frontend push-platform-admin

helm-template:
	helm template $(RELEASE_NAME) ./helm \
		-f helm/values.yaml \
		-f helm/values-prod.yaml

helm-install:
	helm upgrade --install $(RELEASE_NAME) ./helm \
		--namespace $(NAMESPACE) \
		-f helm/values.yaml \
		-f helm/values-prod.yaml \
		--set imageRegistry=$(REGISTRY_CLUSTER) \
		--set imageTag=$(VERSION)

helm-upgrade: helm-install

test-backend:
	cd backend && go test ./...

test-frontend:
	cd frontend && npm test

test: test-backend test-frontend

all: push helm-upgrade
