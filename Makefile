CLUSTER_NAME := url-shortener
IMAGE_NAME := shortener-api:latest

.PHONY: help
help: ## Display this help.
	@awk 'BEGIN {FS = ":.*##"; printf "\nUsage:\n  make \033[36m<target>\033[0m\n"} /^[a-zA-Z_0-9-]+:.*?##/ { printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2 } /^##@/ { printf "\n\033[1m%s\033[0m\n", substr($$0, 5) } ' $(MAKEFILE_LIST)

##@ Development

.PHONY: dev
dev: ## Run the application locally (requires local Postgres/Redis).
	@echo "Starting local development server..."
	@export DATABASE_URL="postgres://user:password@localhost:5432/shortener?sslmode=disable" && \
	go run cmd/server/main.go

.PHONY: build
build: ## Build the Docker image.
	docker build -t $(IMAGE_NAME) .

##@ Kubernetes

.PHONY: cluster-up
cluster-up: ## Create the Kind cluster.
	kind create cluster --name $(CLUSTER_NAME) --config k8s/kind-config.yaml || true

.PHONY: cluster-down
cluster-down: ## Delete the Kind cluster.
	kind delete cluster --name $(CLUSTER_NAME)

.PHONY: load-image
load-image: build ## Load the Docker image into Kind.
	kind load docker-image $(IMAGE_NAME) --name $(CLUSTER_NAME)

.PHONY: install-ingress
install-ingress: ## Install NGINX Ingress Controller.
	kubectl apply -f https://raw.githubusercontent.com/kubernetes/ingress-nginx/main/deploy/static/provider/kind/deploy.yaml
	@echo "Waiting for Ingress Controller to be ready..."
	kubectl wait --namespace ingress-nginx \
	  --for=condition=ready pod \
	  --selector=app.kubernetes.io/component=controller \
	  --timeout=90s

.PHONY: deploy-base
deploy-base: ## Deploy namespace and config.
	kubectl apply -f k8s/00_base.yaml

.PHONY: deploy-db
deploy-db: deploy-base ## Deploy Postgres and Redis.
	kubectl apply -f k8s/10_postgres.yaml
	kubectl apply -f k8s/11_redis.yaml
	@echo "Waiting for Postgres and Redis..."
	kubectl wait --namespace url-shortener --for=condition=ready pod --selector=app=redis --timeout=60s
	# StatefulSet wait might need rollout status
	kubectl rollout status statefulset postgres -n url-shortener

.PHONY: deploy-app
deploy-app: load-image deploy-base ## Deploy the application.
	kubectl apply -f k8s/20_app.yaml
	kubectl apply -f k8s/30_ingress.yaml
	kubectl apply -f k8s/40_prometheus.yaml
	@echo "Waiting for App..."
	kubectl rollout status deployment shortener-api -n url-shortener

.PHONY: deploy
deploy: cluster-up install-ingress deploy-db deploy-app ## Deploy everything.
	@echo "Deployment complete! Access via http://short.local"
	@echo "Add '127.0.0.1 short.local' to /etc/hosts"

.PHONY: clean
clean: cluster-down ## Clean up everything.
