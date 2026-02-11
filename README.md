# Kubernetes-Native URL Shortener

A scalable, observable URL shortener built with Go, Postgres, Redis, and running on Kubernetes.

## Prerequisites

- Docker
- Kind (Kubernetes in Docker)
- kubectl
- Make

## Quick Start
1.  **Start the Cluster & Deploy**:
    ```bash
    make cluster-up      # Create Kind cluster
    make install-ingress # Install NGINX Ingress Controller
    make load-image      # Build and load Go app image
    make deploy-db       # Deploy Postgres & Redis
    make deploy-app      # Deploy API & Prometheus
    ```
    *Or simply run:* `make deploy` (runs all steps)

2.  **Configure Local DNS**:
    Add the following to your `/etc/hosts` file:
    ```
    127.0.0.1 short.local
    ```

3.  **Test the API**:
    - **Shorten a URL**:
      ```bash
      curl -X POST -H "Content-Type: application/json" \
           -d '{"target_url":"https://google.com"}' \
           http://short.local/shorten
      ```
      Response: `{"short_code":"...","short_url":"http://short.local/..."}`

    - **Resolve a URL**:
      ```bash
      curl -v http://short.local/<short_code>
      ```

## Observability (Prometheus)
Prometheus is deployed in the cluster.
To access the UI:
```bash
kubectl port-forward svc/prometheus 9090:9090 -n url-shortener
```
Open [http://localhost:9090](http://localhost:9090).
Query `http_requests_total` to see metrics.

## Development
To run locally without Kubernetes (requires local Postgres/Redis):
```bash
export DATABASE_URL="postgres://user:password@localhost:5432/shortener?sslmode=disable"
go run cmd/server/main.go
```

## Architecture
- **Go API**: Chi router, PGX driver, Redis client.
- **Postgres**: Permanent storage.
- **Redis**: Caching layer for fast redirects.
- **HPA**: Horizontal Pod Autoscaler based on CPU usage.
- **Prometheus**: Metrics scraping.

## Cleanup
```bash
make clean
```
